// Copyright © 2026 Harness Inc.
// SPDX-License-Identifier: Apache-2.0

package auth

import (
	"fmt"
	"strings"

	"github.com/harness/cli/v3/pkg/config"
)

// OSS flavor adaptation.
//
// Harness Cloud and Harness Open Source are the same product with different API
// contracts:
//
//   Cloud: /gateway/*, /ng/api/*, /code/api/v1/*, ?accountIdentifier=…
//   OSS:   /api/v1/*                       (no account concept; spaces instead)
//
// The specs describe the Cloud contract, because that is the complete one. When a
// profile declares flavor: oss, the CLI translates at the single URL-assembly
// point instead of forking 20 spec files. Paths with no OSS counterpart are
// rejected with an actionable error rather than being sent — the OSS frontend
// answers unknown paths with HTTP 200 HTML, so a silent pass-through would look
// like success and then fail while parsing.

// ossRewritePrefix is the one Cloud prefix that maps onto the OSS API root.
const (
	ossRewritePrefix = "/code/api/v1"
	ossAPIRoot       = "/api/v1"

	// CloudOnlyReason is the message used when a path has no OSS counterpart.
	cloudOnlyReason = "not available in Harness Open Source (this endpoint exists only on Harness Cloud)"
)

// cloudOnlyPrefixes are Cloud API roots that Harness Open Source does not serve.
// Kept as an explicit list (not a heuristic) so the error names the real reason.
var cloudOnlyPrefixes = []string{
	"/gateway/",
	"/ng/",
	"/pipeline/api",
	"/ccm/",
	"/fme/",
	"/sto/",
	"/gitops/",
	"/iacm/",
	"/scs/",
	"/adlc/",
	"/pm/",
	"/authz/",
	"/vibe-orchestrator/",
	"/query-service/",
	"/schema-service/",
	"/har/",
	"/audit/",
}

// OSSPathResult is the outcome of translating one Cloud path to the OSS contract.
type OSSPathResult struct {
	// Path is the path to request (unchanged when the input is already OSS-shaped).
	Path string
	// Supported reports whether Harness Open Source serves this operation.
	Supported bool
	// Reason explains a rejection; empty when Supported.
	Reason string
}

// IsOSSFlavor reports whether a profile flavor means "Harness Open Source".
// An empty flavor is Cloud: existing profiles keep their exact behavior.
func IsOSSFlavor(flavor string) bool {
	return strings.EqualFold(strings.TrimSpace(flavor), config.FlavorOSS)
}

// DefaultOSSSpace is where Harness Open Source puts repositories when no space
// is configured. The server creates it on first login.
const DefaultOSSSpace = "default"

// ToOSSPath translates a Cloud API path to the Harness Open Source contract.
//
// Rules, in order:
//  1. Already /api/v1… → returned unchanged (idempotent, so retries are safe).
//  2. /code/api/v1… → /api/v1…   (the OSS repo/PR API lives at the API root).
//  3. A known Cloud-only prefix → Supported=false with the reason.
//  4. Anything else → Supported=false, because guessing is worse than refusing.
//
// Repository listing is the one shape that differs structurally: OSS scopes
// repositories to a space (GET /api/v1/spaces/{space}/repos), while Cloud lists
// them per org/project at /repos. Use ToOSSPathInSpace when a space is known.
func ToOSSPath(cloudPath string) OSSPathResult {
	return toOSSPath(cloudPath, "", false)
}

// ToOSSPathInSpace is ToOSSPath with the OSS space applied to repo listing.
func ToOSSPathInSpace(cloudPath, space string) OSSPathResult {
	return toOSSPath(cloudPath, space, true)
}

// ToOSSPathInSpaceForMethod is ToOSSPathInSpace with the verb taken into account,
// because one Cloud path can map to two OSS shapes:
//
//	GET  /code/api/v1/repos  -> GET  /api/v1/spaces/{space}/repos  (list)
//	POST /code/api/v1/repos  -> POST /api/v1/repos                 (create)
//
// Rewriting the POST as a listing made the server answer 405 Method Not Allowed.
func ToOSSPathInSpaceForMethod(cloudPath, space, method string) OSSPathResult {
	isRead := strings.EqualFold(method, "GET") || strings.EqualFold(method, "HEAD")
	return toOSSPath(cloudPath, space, isRead)
}

func toOSSPath(cloudPath, space string, listCollection bool) OSSPathResult {
	p := cloudPath
	if p == "" {
		return OSSPathResult{Path: p, Supported: false, Reason: "empty path"}
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}

	// 1. Already OSS-shaped. Still qualified, so the rewrite is idempotent: a
	// caller that already speaks /api/v1 must not be exempt from the repo-id
	// rule, or retrying a qualified request would produce a different path.
	if p == ossAPIRoot || strings.HasPrefix(p, ossAPIRoot+"/") || strings.HasPrefix(p, ossAPIRoot+"?") {
		if space != "" {
			if qualified, ok := qualifyOSSRepoPath(p, space); ok {
				return OSSPathResult{Path: qualified, Supported: true}
			}
		}
		return OSSPathResult{Path: p, Supported: true}
	}

	// 2. Code module maps onto the API root.
	if strings.HasPrefix(p, ossRewritePrefix+"/") {
		mapped := ossAPIRoot + strings.TrimPrefix(p, ossRewritePrefix)
		// OSS scopes repository LISTING to a space; Cloud lists per org/project.
		// Only a read of the collection is a listing. A POST to the same path is
		// a create, which lives at /repos with the space in the body — rewriting
		// it to /spaces/{space}/repos produced a 405 from the server.
		if listCollection && space != "" && mapped == ossAPIRoot+"/repos" {
			return OSSPathResult{Path: ossAPIRoot + "/spaces/" + space + "/repos", Supported: true}
		}
		// OSS addresses a repository as "{space}/{repo}" — a single path segment,
		// percent-encoded. Cloud calls the same object "/repos/{repo}". Measured
		// against harness/harness in Docker: /repos/{space}/{repo} answers
		// "404 page not found" (router miss), while /repos/{space}%2F{repo}
		// answers 200. So a repo-scoped request needs the repo id qualified.
		if space != "" {
			if qualified, ok := qualifyOSSRepoPath(mapped, space); ok {
				return OSSPathResult{Path: qualified, Supported: true}
			}
		}
		return OSSPathResult{Path: mapped, Supported: true}
	}
	if p == ossRewritePrefix {
		return OSSPathResult{Path: ossAPIRoot, Supported: true}
	}

	// 3. Known Cloud-only surface: name the reason.
	// Some specs declare paths without the leading slash (e.g. "v1/orgs/..."),
	// so the prefix list is checked against both forms.
	stripped := strings.TrimPrefix(p, "/")
	for _, prefix := range cloudOnlyPrefixes {
		if strings.HasPrefix(p, prefix) || strings.HasPrefix("/"+stripped, prefix) {
			return OSSPathResult{Path: p, Supported: false, Reason: cloudOnlyReason}
		}
	}

	// 4. Unknown prefix: refuse instead of guessing.
	return OSSPathResult{
		Path:      p,
		Supported: false,
		Reason:    "unrecognized API path for Harness Open Source: no /api/v1 counterpart is known",
	}
}

// OSSUnsupportedError builds the user-facing error for an unsupported path.
// One line, actionable, no stack trace.
func OSSUnsupportedError(method, path, reason string) error {
	// staticcheck ST1005: an error string must not end with punctuation or a
	// newline, so the guidance is formatted separately and joined in the message.
	return fmt.Errorf("%s %s: %s\n\n%s",
		method, path, reason,
		"the active profile uses flavor: oss and Harness Open Source serves only /api/v1/*; "+
			"run 'harness get server:status' to confirm the server contract, "+
			"or switch to a Cloud profile with 'harness auth login --profile <cloud-profile>'")
}

// qualifyOSSRepoPath rewrites /api/v1/repos/{id}[/subresource] into the OSS
// repository address /api/v1/repos/{space}%2F{id}[/subresource].
//
// Measured against harness/harness in Docker:
//
//	GET /api/v1/repos/default%2Fdemo            → 200
//	GET /api/v1/repos/default%2Fdemo/branches   → 200 []
//	GET /api/v1/repos/default/demo              → 404 page not found
//
// The server declares {repo_ref} as a single path segment (app/api/openapi/repo.go),
// so the space and the repo are joined by a percent-encoded slash rather than a
// real one. The trailing "+" form (/repos/{space}/{repo}/+) also answers 200 but
// is longer and not what the OpenAPI contract declares, so it is not used.
//
// It returns ok=false when the path is not repo-scoped, so listing and creating —
// which legitimately own /repos itself — are left alone.
func qualifyOSSRepoPath(mapped, space string) (string, bool) {
	prefix := ossAPIRoot + "/repos/"
	if !strings.HasPrefix(mapped, prefix) {
		return "", false
	}
	rest := strings.TrimPrefix(mapped, prefix)
	if rest == "" || rest == "+" || rest == "%2B" {
		return "", false
	}

	// Split the repo id from the sub-resource. In the Cloud contract the id is a
	// single segment; anything after it is a sub-resource path.
	id := rest
	sub := ""
	if i := strings.Index(rest, "/"); i >= 0 {
		id, sub = rest[:i], rest[i:]
	}
	// The "/+" separator may follow the id directly.
	sub = strings.TrimPrefix(sub, "/+")
	if id == "" {
		return "", false
	}
	// Already qualified by the caller: report "nothing to do" so the caller
	// returns the original path untouched (not the half-qualified rewrite).
	if strings.Contains(id, "%2F") || strings.Contains(id, "%2f") {
		return "", false
	}

	return ossAPIRoot + "/repos/" + space + "%2F" + id + sub, true
}

// OSSUIContext is where an Open Source profile expects to find a resource in
// the UI. The repository identifier is not part of it: it is already present in
// the Cloud path being translated.
type OSSUIContext struct {
	Base  string // UI base URL (no trailing slash)
	Space string
}

// ossCurrentRepoMarker is the one segment both UI shapes share. A Cloud profile
// addresses a repository sub-page as
// /ng/account/{account}/all/code[/orgs/{org}/projects/{proj}]/repos/{repo}/{page};
// Open Source serves /spaces/{space}/repos/{repo}/{page} instead. Everything up
// to and including /repos/ is therefore disposable.
const ossCurrentRepoMarker = "/repos/"

// OSSUIPath translates a Cloud UI path into the Open Source equivalent.
//
// Measured in the OSS end-to-end job: `create pr` succeeded against the server
// and then printed
// http://localhost:3000/ng/account//all/code/repos/e2e-repo/pulls/1/conversation
// — double slash where the account id is empty, and an /ng/ route the OSS UI
// does not serve. A correct result with a dead link is still a broken result,
// so the path is rebuilt rather than patched.
//
// Only the repository-scoped shapes are translated. Anything else returns ""
// and the caller keeps the original path: guessing at UI routes that were never
// measured would be worse than printing a link that does not resolve.
func OSSUIPath(cloudUIPath string, c OSSUIContext) string {
	if c.Base == "" {
		return ""
	}
	i := strings.Index(cloudUIPath, ossCurrentRepoMarker)
	if i < 0 {
		return ""
	}
	rest := cloudUIPath[i+len(ossCurrentRepoMarker):]
	// The Cloud path carries the repository identifier immediately after
	// /repos/, already substituted by the template, so it is read from the path
	// rather than re-derived from the response item.
	repo := rest
	sub := ""
	if j := strings.Index(rest, "/"); j >= 0 {
		repo, sub = rest[:j], rest[j+1:]
	}
	if repo == "" {
		return ""
	}
	space := c.Space
	if space == "" {
		space = DefaultOSSSpace
	}
	out := strings.TrimRight(c.Base, "/") + "/spaces/" + space + "/repos/" + repo
	// Sub-resources are addressed with a slash, not the percent-encoded repo
	// separator: this is the UI route, not the API one.
	if sub != "" {
		out += "/" + sub
	}
	return out
}
