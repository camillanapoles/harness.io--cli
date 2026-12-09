// Copyright © 2026 Harness Inc.
// SPDX-License-Identifier: Apache-2.0

package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/harness/cli/v3/pkg/auth"
	"github.com/harness/cli/v3/pkg/cmdctx"
	"github.com/harness/cli/v3/pkg/hbase"
	"github.com/harness/cli/v3/pkg/hlog"
	"github.com/harness/cli/v3/pkg/httpclient"
)

// DoWithProxyCheck fails on an unparseable proxy env var, which http.ProxyFromEnvironment would silently ignore.
func DoWithProxyCheck(hc *http.Client, req *http.Request) (*http.Response, error) {
	return httpclient.DoWithProxyCheck(hc, req)
}

func networkError(err error, apiURL string) error {
	if _, ok := errors.AsType[*net.DNSError](err); ok {
		return fmt.Errorf("cannot reach %s — host not found. Check the API URL in your profile.", apiURL)
	}
	var uerr *url.Error
	if errors.As(err, &uerr) {
		return uerr.Err
	}
	return err
}

func isHTML(body []byte) bool {
	if len(body) == 0 {
		return false
	}
	prefix := strings.ToLower(string(body[:min(len(body), 100)]))
	return body[0] == '<' || strings.Contains(prefix, "<!doctype") || strings.Contains(prefix, "<html")
}

func APIErrorMessage(status int, body []byte) string {
	if isHTML(body) {
		switch status {
		case 401:
			return "Unauthorized — API key is invalid or expired. Verify your token with 'harness auth status'."
		case 403:
			return "Forbidden — access denied. Check your account ID, RBAC permissions, or network restrictions."
		default:
			return "Harness returned an HTML page (possible redirect, proxy, or WAF). Check your API URL and credentials."
		}
	}
	// Try to extract a message from JSON
	var parsed struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(body, &parsed) == nil && parsed.Message != "" {
		return parsed.Message
	}
	if len(body) > 200 {
		return string(body[:200]) + "..."
	}
	return string(body)
}

// logCorrelationIDs debug-logs server-side IDs (the X-Harness-Trace-Id header and
// the correlationId field of a JSON error body) so a CLI run can be matched to
// server logs. Best effort: it never returns an error and never reads or consumes
// a response body. Pass body only when it is already in memory (nil for streams).
func logCorrelationIDs(method, path string, h http.Header, body []byte) {
	traceID, correlationID := extractCorrelationIDs(h, body)
	if traceID == "" && correlationID == "" {
		return
	}
	args := []any{}
	if traceID != "" {
		args = append(args, "trace_id", traceID)
	}
	if correlationID != "" {
		args = append(args, "correlation_id", correlationID)
	}
	hlog.Debug("server correlation ids "+method+" "+path, args...)
}

// extractCorrelationIDs returns the trace ID from the response header and the
// correlationId from a JSON body, either of which may be empty.
func extractCorrelationIDs(h http.Header, body []byte) (traceID, correlationID string) {
	traceID = h.Get("X-Harness-Trace-Id")
	// Cheap pre-check: valid JSON containing the field must contain this key
	// verbatim, so skip the parse otherwise. Invalid JSON fails fast in Unmarshal.
	if bytes.Contains(body, []byte(`"correlationId"`)) {
		var parsed struct {
			CorrelationID string `json:"correlationId"`
		}
		if json.Unmarshal(body, &parsed) == nil {
			correlationID = parsed.CorrelationID
		}
	}
	return traceID, correlationID
}

// APIError is a non-2xx response from the Harness API. Error() keeps the short
// "API error <status>: <message>" form that callers match on; the full request and
// response are logged at debug level.
type APIError struct {
	Status int
	Msg    string
	Method string
	URL    string
	Header http.Header
	Body   []byte
}

func (e *APIError) Error() string {
	// The URL is part of the message, not just of the debug log.
	//
	// A 404 from an OSS server is ambiguous by nature: it can mean the object
	// is missing, that the router does not know the path, or that the path was
	// assembled differently than intended. Without the URL the user cannot tell
	// which, and the debug log is not where someone looks first. This repository
	// spent multiple sessions on exactly that ambiguity.
	msg := fmt.Sprintf("API error %d: %s", e.Status, e.Msg)
	if e.Method != "" && e.URL != "" {
		msg += fmt.Sprintf(" (%s %s)", e.Method, e.URL)
	}
	return msg
}

func redactHeaders(h http.Header) http.Header {
	out := h.Clone()
	for _, k := range []string{"Set-Cookie", "Authorization"} {
		if out.Get(k) != "" {
			out.Set(k, "[redacted]")
		}
	}
	return out
}

// BodyFunc rewrites a request body just before it is sent. It receives the body
// round-tripped through JSON (maps are map[string]any, numbers are float64).
type BodyFunc func(body any) (any, error)

// Request describes a single HTTP request to the Harness API.
type Request struct {
	Method      string
	Path        string
	QueryParams map[string]string
	// Body is always fully materialized: string → sent as-is with BodyContentType;
	// any other type → JSON-marshaled, BodyContentType defaults to "application/json".
	Body            any
	BodyContentType string
	// BodyStream, when non-nil, is sent as the raw body instead of Body. It is read at
	// most once, so a request with a stream body is not retried or replayed.
	BodyStream io.Reader
	// BodyFn, when non-nil, rewrites a JSON Body after it is assembled and before it is
	// marshaled. It requires a non-string Body and no BodyStream.
	BodyFn BodyFunc
	// BodyLength is the byte length of BodyStream, sent as Content-Length.
	BodyLength int64
	Headers    map[string]string
	// NoAccountID, when true, omits the accountIdentifier query param for this request.
	NoAccountID bool
}

// Client makes authenticated HTTP requests to the Harness API.
type Client struct {
	ctx        context.Context
	resolved   *auth.ResolvedAuth
	http       *http.Client
	previewOut io.Writer
	cliCommand string // value for X-CLI-Command header; "completion" for completion requests
	// NoAccountID, when true, omits the accountIdentifier query param from every
	// request made by this Client. Set by callers that build requests via the
	// Get/Post/Put/Delete/etc. shorthand methods, which don't accept per-request options.
	NoAccountID bool

	// spaceCache memoizes the Harness Open Source space discovered from
	// GET /api/v1/user/memberships. One CLI invocation makes many requests; the
	// membership list cannot change mid-invocation in any way that matters, so it
	// is fetched at most once per client (and never when --space was given).
	spaceCache string
}

// New creates a Client from a command context.
func New(cc *cmdctx.Ctx) *Client {
	parts := []string{}
	if cc.Verb != "" {
		parts = append(parts, cc.Verb)
	}
	if cc.Noun != "" {
		parts = append(parts, cc.Noun)
	}
	cmd := strings.Join(parts, " ")
	if cc.IsCompletion {
		cmd = "completion"
	}
	return &Client{
		ctx:        cc.Context,
		resolved:   cc.Auth,
		http:       &http.Client{Timeout: 30 * time.Second},
		previewOut: cc.RequestPreview,
		cliCommand: cmd,
	}
}

// NewWithAuth creates a Client from a bare context and resolved auth, with no
// CLI command metadata. Used for pre-command flows like login that have no Ctx.
func NewWithAuth(ctx context.Context, resolved *auth.ResolvedAuth) *Client {
	return &Client{
		ctx:      ctx,
		resolved: resolved,
		http:     &http.Client{Timeout: 30 * time.Second},
	}
}

// Get performs a GET request.
func (c *Client) Get(path string, queryParams map[string]string) (any, http.Header, error) {
	return c.do("GET", path, queryParams, nil)
}

// Post performs a POST request with an optional JSON body.
func (c *Client) Post(path string, queryParams map[string]string, body any) (any, http.Header, error) {
	return c.do("POST", path, queryParams, body)
}

// Put performs a PUT request with an optional JSON body.
func (c *Client) Put(path string, queryParams map[string]string, body any) (any, http.Header, error) {
	return c.do("PUT", path, queryParams, body)
}

// Delete performs a DELETE request.
func (c *Client) Delete(path string, queryParams map[string]string) (any, http.Header, error) {
	return c.do("DELETE", path, queryParams, nil)
}

// DeleteWithBody performs a DELETE request with a JSON body.
func (c *Client) DeleteWithBody(path string, queryParams map[string]string, body any) (any, http.Header, error) {
	return c.do("DELETE", path, queryParams, body)
}

// PostRaw performs a POST request with a raw string body and explicit Content-Type.
func (c *Client) PostRaw(path string, queryParams map[string]string, body, contentType string) (any, http.Header, error) {
	return c.DoRequest(Request{Method: "POST", Path: path, QueryParams: queryParams, Body: body, BodyContentType: contentType})
}

// PutRaw performs a PUT request with a raw string body and explicit Content-Type.
func (c *Client) PutRaw(path string, queryParams map[string]string, body, contentType string) (any, http.Header, error) {
	return c.DoRequest(Request{Method: "PUT", Path: path, QueryParams: queryParams, Body: body, BodyContentType: contentType})
}

// Patch performs a PATCH request with an optional JSON body.
func (c *Client) Patch(path string, queryParams map[string]string, body any) (any, http.Header, error) {
	return c.do("PATCH", path, queryParams, body)
}

// PatchRaw performs a PATCH request with a raw string body and explicit Content-Type.
func (c *Client) PatchRaw(path string, queryParams map[string]string, body, contentType string) (any, http.Header, error) {
	return c.DoRequest(Request{Method: "PATCH", Path: path, QueryParams: queryParams, Body: body, BodyContentType: contentType})
}

// DoRequest executes a Request and returns the decoded JSON response body, response headers, and any error.
// If Body is a string, it is sent as-is using BodyContentType. Otherwise Body is JSON-marshaled and
// BodyContentType defaults to "application/json". Extra per-request headers may be set via Headers.
func (c *Client) DoRequest(r Request) (any, http.Header, error) {
	req, u, err := c.buildRequest(r)
	if err != nil {
		return nil, nil, err
	}
	if err := c.previewRequest(req); err != nil {
		return nil, nil, err
	}

	start := time.Now()
	resp, err := DoWithProxyCheck(c.http, req)
	elapsed := time.Since(start).Milliseconds()
	if err != nil {
		nerr := networkError(err, c.resolved.APIUrl)
		hlog.Info(r.Method+" "+u.Path, "ms", elapsed, "error", nerr)
		return nil, nil, fmt.Errorf("API request failed: %w", nerr)
	}
	defer resp.Body.Close()
	hlog.Info(r.Method+" "+u.Path, "status", resp.StatusCode, "ms", elapsed, "url", u.String(), "jwt", c.resolved.AuthType == auth.AuthTypeSSO)

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("reading API response: %w", err)
	}
	logCorrelationIDs(r.Method, u.Path, resp.Header, respBody)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr := &APIError{
			Status: resp.StatusCode,
			Msg:    APIErrorMessage(resp.StatusCode, respBody),
			Method: r.Method,
			URL:    u.String(),
			Header: resp.Header,
			Body:   respBody,
		}
		hlog.Debug("API error", "status", apiErr.Status, "method", apiErr.Method, "url", apiErr.URL,
			"headers", redactHeaders(apiErr.Header), "body", string(apiErr.Body))
		return nil, resp.Header, apiErr
	}
	if len(respBody) == 0 {
		return nil, resp.Header, nil
	}
	var result any
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, nil, fmt.Errorf("malformed API response: %w", err)
	}
	return result, resp.Header, nil
}

// DoTransform is DoRequest with fn set as the request's BodyFn.
func (c *Client) DoTransform(r Request, fn BodyFunc) (any, http.Header, error) {
	r.BodyFn = fn
	return c.DoRequest(r)
}

// DoRaw executes a Request and returns the raw *http.Response. The caller is responsible
// for closing resp.Body. Use this for binary responses or large downloads.
func (c *Client) DoRaw(r Request) (*http.Response, error) {
	req, u, err := c.buildRequest(r)
	if err != nil {
		return nil, err
	}
	if err := c.previewRequest(req); err != nil {
		return nil, err
	}
	resp, err := DoWithProxyCheck(c.http, req)
	if err != nil {
		nerr := networkError(err, c.resolved.APIUrl)
		hlog.Info(r.Method+" "+u.Path, "error", nerr)
		return nil, fmt.Errorf("API request failed: %w", nerr)
	}
	hlog.Info(r.Method+" "+u.Path, "status", resp.StatusCode, "url", u.String(), "jwt", c.resolved.AuthType == auth.AuthTypeSSO)
	logCorrelationIDs(r.Method, u.Path, resp.Header, nil)
	return resp, nil
}

// DoStream executes a Request using a long-lived HTTP client suitable for streaming responses
// (e.g. SSE). Returns the raw *http.Response; the caller is responsible for closing resp.Body.
func (c *Client) DoStream(r Request, timeout time.Duration) (*http.Response, error) {
	req, u, err := c.buildRequest(r)
	if err != nil {
		return nil, err
	}
	if err := c.previewRequest(req); err != nil {
		return nil, err
	}
	hc := &http.Client{Timeout: timeout}
	resp, err := DoWithProxyCheck(hc, req)
	if err != nil {
		nerr := networkError(err, c.resolved.APIUrl)
		hlog.Info(r.Method+" "+u.Path, "error", nerr)
		return nil, fmt.Errorf("API request failed: %w", nerr)
	}
	hlog.Info(r.Method+" "+u.Path, "status", resp.StatusCode, "url", u.String(), "jwt", c.resolved.AuthType == auth.AuthTypeSSO)
	logCorrelationIDs(r.Method, u.Path, resp.Header, nil)
	return resp, nil
}

var ErrRequestPreviewed = errors.New("request previewed")

func isSafeMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodTrace:
		return true
	}
	return false
}

func (c *Client) previewRequest(req *http.Request) error {
	if c.previewOut == nil || isSafeMethod(req.Method) {
		return nil
	}
	var out bytes.Buffer
	fmt.Fprintf(&out, "%s %s\n", req.Method, req.URL.String())
	if req.Body != nil && req.GetBody == nil {
		fmt.Fprintf(&out, "<binary %d bytes>\n", req.ContentLength)
	} else if req.Body != nil {
		body, err := req.GetBody()
		if err != nil {
			return fmt.Errorf("reading request preview: %w", err)
		}
		defer body.Close()
		data, err := io.ReadAll(body)
		if err != nil {
			return fmt.Errorf("reading request preview: %w", err)
		}
		if len(data) > 0 {
			var pretty bytes.Buffer
			if json.Indent(&pretty, data, "", "  ") == nil {
				data = pretty.Bytes()
			}
			out.Write(data)
			out.WriteByte('\n')
		}
	}
	if _, err := c.previewOut.Write(out.Bytes()); err != nil {
		return fmt.Errorf("writing request preview: %w", err)
	}
	return ErrRequestPreviewed
}

func decodeMultiParam(v string) ([]string, bool) {
	rest, ok := strings.CutPrefix(v, hbase.MultiParamPrefix)
	if !ok {
		return nil, false
	}
	var values []string
	if err := json.Unmarshal([]byte(rest), &values); err != nil {
		return nil, false
	}
	return values, true
}

// buildRequest prepares an authenticated *http.Request from r, including token refresh.
// resolveOSSSpace returns the Harness Open Source space to use for repo-scoped
// requests, discovering it from the server when the profile does not name one.
//
// An explicit space (auth login --flavor oss --space X) is authoritative and
// costs no request. Otherwise GET /api/v1/user/memberships tells us which spaces
// this principal belongs to, and auth.PickOSSSpace selects one deterministically.
// The result is memoized: a single command issues many requests and must not ask
// the server the same question repeatedly (the "cache and recovery" requirement).
//
// Discovery failure is never fatal. It falls back to auth.DefaultOSSSpace so that
// a server that predates the memberships endpoint still gets a real request, whose
// error message will be more informative than a CLI-side refusal.
func (c *Client) resolveOSSSpace() string {
	if c.spaceCache != "" {
		return c.spaceCache
	}

	// A configured space is authoritative for WHICH space to use, not for
	// whether it exists. Measured: with a space that was never created, listing
	// answers 404 {"message":"Not Found"} and creating answers 405 — errors that
	// look like permission problems and are not. The CLI therefore verifies the
	// space once and recovers it, so a profile written before the space existed
	// (or a data directory wiped between runs) does not require manual repair.
	if s := strings.TrimSpace(c.resolved.Space); s != "" {
		if c.ossSpaceExists(s) {
			c.spaceCache = s
			return s
		}
		hlog.Debug("oss configured space missing; creating it", "space", s)
		if created := c.bootstrapOSSSpaceNamed(s); created != "" {
			c.spaceCache = created
			return created
		}
		// Recovery failed: still try with the configured value so the server's
		// own error reaches the user instead of a CLI-side guess.
		c.spaceCache = s
		return s
	}

	space := ""
	if body, ok := c.fetchOSSMemberships(); ok {
		picked := auth.PickOSSSpace(body, "", c.resolved.UserID)
		if picked.Identifier != "" {
			space = picked.Identifier
			hlog.Debug("oss space discovered", "space", space, "reason", picked.Reason)
		} else if auth.ShouldBootstrapSpace(body) {
			// A fresh OSS user owns no space at all (measured: memberships = []).
			// Creating one is the recovery step that makes the CLI usable.
			space = c.bootstrapOSSSpace()
		} else {
			hlog.Debug("oss space discovery inconclusive", "reason", picked.Reason)
		}
	}
	if space == "" {
		space = auth.DefaultOSSSpace
	}
	c.spaceCache = space
	return space
}

// bootstrapOSSSpace creates the default space for a principal that owns none.
// Returns the space identifier on success, or "" so the caller falls back.
func (c *Client) bootstrapOSSSpace() string {
	return c.bootstrapOSSSpaceNamed(auth.DefaultOSSSpace)
}

// bootstrapOSSSpaceNamed creates one named space, if the server allows it.
func (c *Client) bootstrapOSSSpaceNamed(space string) string {
	body := auth.OSSSpaceCreateBody(space, auth.OSSSpaceBootstrapDescription)
	status, respBody, err := c.ossPost("/api/v1/spaces", body)
	if err != nil {
		hlog.Debug("oss space bootstrap failed", "error", err)
		return ""
	}
	switch auth.ClassifyOSSSpaceCreate(status) {
	case auth.OSSSpaceCreated:
		hlog.Debug("oss space created", "space", space)
		return space
	case auth.OSSSpaceAlreadyExists:
		// Someone else created it between our GET and our POST.
		hlog.Debug("oss space already existed", "space", space)
		return space
	default:
		hlog.Debug("oss space bootstrap rejected",
			"status", status, "error", auth.OSSSpaceBootstrapError(status, respBody))
		return ""
	}
}

// ossSpaceExists reports whether the server serves GET /api/v1/spaces/{space}.
func (c *Client) ossSpaceExists(space string) bool {
	u, err := url.Parse(auth.JoinAPIURL(c.resolved.APIUrl, "/api/v1/spaces/"+space))
	if err != nil {
		return true // do not let a parse bug trigger writes
	}
	req, err := http.NewRequestWithContext(c.ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return true
	}
	req.Header.Set("Accept", "application/json")
	c.resolved.SetAuthHeader(req)
	resp, err := c.http.Do(req)
	if err != nil {
		return true // a network failure is not a signal to create spaces
	}
	defer func() { _ = resp.Body.Close() }()
	// Only an explicit 404 proves absence. 401/403/405 mean "exists but this
	// request is not allowed", which must not authorize a write.
	return resp.StatusCode != http.StatusNotFound
}

// ossPost issues a JSON POST that bypasses buildRequest's URL translation, so
// discovery/bootstrap cannot recurse into the logic that calls it.
func (c *Client) ossPost(path string, body any) (int, string, error) {
	u, err := url.Parse(auth.JoinAPIURL(c.resolved.APIUrl, path))
	if err != nil {
		return 0, "", err
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return 0, "", err
	}
	req, err := http.NewRequestWithContext(c.ctx, http.MethodPost, u.String(), bytes.NewReader(payload))
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	c.resolved.SetAuthHeader(req)
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return resp.StatusCode, string(raw), nil
}

// fetchOSSMemberships GETs /api/v1/user/memberships once, bypassing buildRequest so
// that discovery cannot recurse into the URL translation that calls it.
func (c *Client) fetchOSSMemberships() ([]byte, bool) {
	u, err := url.Parse(auth.JoinAPIURL(c.resolved.APIUrl, "/api/v1/user/memberships"))
	if err != nil {
		return nil, false
	}
	req, err := http.NewRequestWithContext(c.ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, false
	}
	c.resolved.SetAuthHeader(req)
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, false
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, false
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, false
	}
	return body, true
}

func (c *Client) buildRequest(r Request) (*http.Request, *url.URL, error) {
	// A previewed write must not refresh SSO credentials as a side effect.
	if c.previewOut == nil || isSafeMethod(r.Method) {
		if err := auth.CheckAndUpdateAccessToken(c.resolved, time.Now()); err != nil {
			return nil, nil, err
		}
	}

	// Harness Open Source serves /api/v1/* only, and has no account concept.
	// Translate once, here, instead of forking every spec for the second flavor.
	ossFlavor := auth.IsOSSFlavor(c.resolved.Flavor)
	reqPath := r.Path
	if ossFlavor {
		space := c.resolveOSSSpace()
		tr := auth.ToOSSPathInSpaceForMethod(r.Path, space, r.Method)
		if !tr.Supported {
			return nil, nil, auth.OSSUnsupportedError(r.Method, r.Path, tr.Reason)
		}
		reqPath = tr.Path
	}

	// The path must survive verbatim. OSS addresses a repository as one
	// percent-encoded segment (/repos/{space}%2F{repo}), and round-tripping that
	// through url.Parse -> String() decodes %2F to 2F, producing a request to
	// /repos/default2Fe2e-repo — a 404 that looks exactly like a missing repo.
	// So the path is taken literally and url.Parse is used only for the query.
	rawURL := auth.JoinAPIURL(c.resolved.APIUrl, reqPath)

	// Two things must both survive query assembly:
	//   1. the path is reattached VERBATIM, because its encoding is semantic —
	//      "/repos/{space}%2F{repo}" is one segment, and url.String() decodes it;
	//   2. a query already present in the path must be preserved, while the
	//      params added below are merged in, because callers rely on multi-value
	//      params keeping their internal delimiters (%2C, %26).
	rawPath, rawQuery := rawURL, ""
	if i := strings.Index(rawURL, "?"); i >= 0 {
		rawPath, rawQuery = rawURL[:i], rawURL[i+1:]
	}
	u, err := url.Parse(rawPath)
	if err != nil {
		return nil, nil, fmt.Errorf("building URL: %w", err)
	}
	q := u.Query()
	if rawQuery != "" {
		if existing, qErr := url.ParseQuery(rawQuery); qErr == nil {
			for k, vs := range existing {
				for _, v := range vs {
					q.Add(k, v)
				}
			}
		}
	}
	if !ossFlavor && !r.NoAccountID && !c.NoAccountID {
		q.Set("accountIdentifier", c.resolved.AccountID)
	}
	for k, v := range r.QueryParams {
		if values, ok := decodeMultiParam(v); ok {
			q.Del(k)
			for _, item := range values {
				q.Add(k, item)
			}
		} else if v != "" {
			q.Set(k, v)
		}
	}
	u.RawQuery = q.Encode()

	body := r.Body
	if r.BodyFn != nil {
		var err error
		if body, err = applyBodyFn(r); err != nil {
			return nil, nil, err
		}
	}

	// Harness Open Source refuses standalone repositories ("Parent space
	// required"), so a repository create carries the space in the body.
	if ossFlavor && r.Method == "POST" && reqPath == "/api/v1/repos" {
		if m, ok := body.(map[string]any); ok {
			if _, exists := m["parent_ref"]; !exists {
				m["parent_ref"] = c.resolveOSSSpace()
			}
		}
	}

	var bodyReader io.Reader
	contentType := r.BodyContentType
	if r.BodyStream != nil {
		bodyReader = r.BodyStream
		hlog.Debug(r.Method+" "+u.Path, "body_stream_bytes", r.BodyLength)
	} else if body != nil {
		if s, ok := body.(string); ok {
			bodyReader = strings.NewReader(s)
			hlog.Debug(r.Method + " " + u.Path)
		} else {
			b, err := json.Marshal(body)
			if err != nil {
				return nil, nil, fmt.Errorf("encoding API request body: %w", err)
			}
			hlog.Debug(r.Method+" "+u.Path, "body_bytes", len(b), "body", string(b))
			bodyReader = strings.NewReader(string(b))
			if contentType == "" {
				contentType = "application/json"
			}
		}
	} else {
		hlog.Debug(r.Method + " " + u.Path)
	}

	req, err := http.NewRequestWithContext(c.ctx, r.Method, u.String(), bodyReader)
	if err != nil {
		return nil, nil, fmt.Errorf("creating API request: %w", err)
	}
	req.Header.Set("X-Harness-CLI-Request", hbase.Version)
	req.Header.Set("X-Harness-CLI-Run-ID", hbase.RunID)
	if c.cliCommand != "" {
		req.Header.Set("X-CLI-Command", c.cliCommand)
	}
	if r.BodyStream != nil {
		req.ContentLength = r.BodyLength
		req.GetBody = nil
		if r.BodyLength == 0 {
			req.Body = http.NoBody
		}
	}
	c.resolved.SetAuthHeader(req)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for k, v := range r.Headers {
		req.Header.Set(k, v)
	}
	return req, u, nil
}

func applyBodyFn(r Request) (any, error) {
	if r.BodyStream != nil || r.Body == nil {
		return nil, errors.New("BodyFn requires a JSON body")
	}
	if _, isString := r.Body.(string); isString {
		return nil, errors.New("BodyFn requires a JSON body")
	}
	raw, err := json.Marshal(r.Body)
	if err != nil {
		return nil, fmt.Errorf("encoding API request body: %w", err)
	}
	var generic any
	if err := json.Unmarshal(raw, &generic); err != nil {
		return nil, fmt.Errorf("decoding API request body: %w", err)
	}
	out, err := r.BodyFn(generic)
	if err != nil {
		return nil, fmt.Errorf("transforming request body: %w", err)
	}
	if out == nil {
		return nil, errors.New("BodyFn returned a nil body")
	}
	b, err := json.Marshal(out)
	if err != nil {
		return nil, fmt.Errorf("encoding transformed request body: %w", err)
	}
	// RawMessage is not a string, so a transformed JSON string never takes the raw-string path.
	return json.RawMessage(b), nil
}

func (c *Client) do(method, path string, queryParams map[string]string, body any) (any, http.Header, error) {
	return c.DoRequest(Request{Method: method, Path: path, QueryParams: queryParams, Body: body})
}
