// Copyright © 2026 Harness Inc.
// SPDX-License-Identifier: Apache-2.0

package auth

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	pkgauth "github.com/harness/cli/v3/pkg/auth"
	"github.com/harness/cli/v3/pkg/config"
	"github.com/harness/cli/v3/pkg/hbase"
)

// ossServer stands in for Harness Open Source: it answers /api/v1/user and
// nothing else. Tracking every path it is asked for is the point of the test —
// the bug being guarded against was a request to /ng/api/accounts/ leaving the
// CLI on a connection that can only serve /api/v1.
type ossServer struct {
	*httptest.Server
	mu   sync.Mutex      // the handler runs on server goroutines; CI runs -race
	seen []string
}

// paths returns a snapshot of everything the server was asked for.
func (o *ossServer) paths() []string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return append([]string(nil), o.seen...)
}

func newOSSServer(t *testing.T) *ossServer {
	t.Helper()
	o := &ossServer{}
	o.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		o.mu.Lock()
		o.seen = append(o.seen, r.URL.Path)
		o.mu.Unlock()
		switch r.URL.Path {
		case "/api/v1/user":
			// handled below
		case "/api/v1/user/memberships":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte("[]"))
			return
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"page not found"}`))
			return
		}
		if r.Header.Get("Authorization") == "" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"message":"unauthorized"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"uid":"e2e","email":"e2e@example.com","display_name":"E2E","admin":true}`))
	}))
	t.Cleanup(o.Close)
	return o
}

// writeOSSProfile writes a profile the same way `auth login --flavor oss` does,
// so the test reads flavor and token through the real config path instead of
// constructing ResolvedAuth by hand and hiding a persistence bug.
func writeOSSProfile(t *testing.T, apiURL, token string) {
	t.Helper()
	home := t.TempDir()
	// HARNESS_CLI_HOME is what the CLI resolves ~/.harness from, so pointing it
	// at a temp dir keeps the test off the developer's real config.
	t.Setenv("HARNESS_CLI_HOME", home)
	t.Setenv("HARNESS_API_KEY", "")
	t.Setenv("HARNESS_API_TOKEN", "")

	cfg := config.Config{Profiles: map[string]*config.Profile{
		"default": {
			APIUrl: apiURL,
			Flavor: config.FlavorOSS,
			Space:  "default",
		},
	}}
	if err := config.SaveConfig(&cfg); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}
	// The token lives in its own file, written by the same login flow.
	if err := pkgauth.SaveCredentials(map[string]*pkgauth.ProfileCredentials{
		"default": {Token: token},
	}); err != nil {
		t.Fatalf("SaveCredentials: %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, hbase.ConfigFileName)); err != nil {
		t.Fatalf("profile file was not written: %v", err)
	}
}

// TestRunStatusChecks_OSSNeverTouchesCloudEndpoints is the regression gate for
// the failure measured in the OSS end-to-end job: `auth login --flavor oss`
// returned 0 and the very next command, `auth status`, returned 1 because the
// account check followed the Cloud path onto an /api/v1-only server.
func TestRunStatusChecks_OSSNeverTouchesCloudEndpoints(t *testing.T) {
	srv := newOSSServer(t)
	writeOSSProfile(t, srv.URL, "opaque-oss-token")

	r := runStatusChecks("", "", "")

	for _, p := range srv.paths() {
		if strings.HasPrefix(p, "/ng/") {
			t.Fatalf("OSS status asked for a Cloud endpoint %q; served paths: %v", p, srv.paths())
		}
	}
	if !r.Status.Profile.OK {
		t.Fatalf("profile check failed: %+v", r.Status.Profile)
	}
	if !r.Status.User.OK {
		t.Fatalf("user check failed: %+v", r.Status.User)
	}
	if r.UserEmail != "e2e@example.com" {
		t.Errorf("UserEmail = %q, want the email the OSS server returned", r.UserEmail)
	}
	if err := checkErrors(r); err != nil {
		t.Fatalf("checkErrors = %v, want nil: an OSS profile with valid credentials must exit 0", err)
	}
}

// TestStatusValue_SkippedIsNotAFailure pins the display side of the same
// problem: account/org/project are marked "skipped" on OSS, and rendering that
// as a red X made a healthy profile look broken.
func TestStatusValue_SkippedIsNotAFailure(t *testing.T) {
	got := statusValue(false, false, "", skipMarker)
	if strings.Contains(got, "skipped") {
		t.Errorf("statusValue = %q, want no raw %q leaked to the user", got, skipMarker)
	}
	if !strings.Contains(got, "not applicable") {
		t.Errorf("statusValue = %q, want it to say the check does not apply", got)
	}

	// A real failure must keep its error text.
	if got := statusValue(false, false, "", "boom"); !strings.Contains(got, "boom") {
		t.Errorf("statusValue = %q, want the real error preserved", got)
	}
}

// TestFetchOSSIdentity_LoginGetsAnEmail closes the second half of the same bug.
// At login the CLI asked /ng/api/user/currentUser, which OSS does not serve, so
// the profile was saved with an empty email. That stayed invisible until the
// first git operation, which needs the email as its basic-auth user.
func TestFetchOSSIdentity_LoginGetsAnEmail(t *testing.T) {
	srv := newOSSServer(t)

	id := fetchOSSIdentity(srv.URL, "opaque-oss-token")
	if id.Email != "e2e@example.com" {
		t.Fatalf("Email = %q, want e2e@example.com: the profile is written from this value", id.Email)
	}
	if id.UserID != "e2e" {
		t.Errorf("UserID = %q, want e2e", id.UserID)
	}
	if id.UserType == "" {
		t.Error("UserType is empty; downstream code distinguishes user from service account")
	}
	for _, p := range srv.paths() {
		if strings.HasPrefix(p, "/ng/") {
			t.Fatalf("login identity lookup touched a Cloud endpoint %q", p)
		}
	}
}

// TestFetchOSSIdentity_UnreachableIsNotFatal keeps login working when the server
// is briefly unavailable: an empty identity degrades git auth, but failing the
// login would discard a credential the user just pasted correctly.
func TestFetchOSSIdentity_UnreachableIsNotFatal(t *testing.T) {
	srv := newOSSServer(t)
	deadURL := srv.URL
	srv.Close()

	if id := fetchOSSIdentity(deadURL, "tok"); id.Email != "" {
		t.Fatalf("expected an empty identity, got %+v", id)
	}
}
