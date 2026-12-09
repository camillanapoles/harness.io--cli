// Copyright © 2026 Harness Inc.
// SPDX-License-Identifier: Apache-2.0

package auth

import (
	"strings"
	"testing"
)

func TestIsOSSFlavor(t *testing.T) {
	tests := []struct {
		flavor string
		want   bool
	}{
		{"", false},        // legacy/Cloud profile
		{"cloud", false},   // explicit Cloud
		{"oss", true},      // Open Source
		{"OSS", true},      // case-insensitive
		{" oss ", true},    // trimmed
		{"on-prem", false}, // unknown values stay Cloud
	}
	for _, tc := range tests {
		if got := IsOSSFlavor(tc.flavor); got != tc.want {
			t.Errorf("IsOSSFlavor(%q) = %v, want %v", tc.flavor, got, tc.want)
		}
	}
}

func TestToOSSPathRewrites(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"repos", "/code/api/v1/repos", "/api/v1/repos"},
		{"repo by id", "/code/api/v1/repos/r1", "/api/v1/repos/r1"},
		{"fork", "/code/api/v1/repos/r1/fork", "/api/v1/repos/r1/fork"},
		{"fork-sync", "/code/api/v1/repos/r1/fork-sync", "/api/v1/repos/r1/fork-sync"},
		{"nested pullreq", "/code/api/v1/repos/r1/pullreq/7/merge", "/api/v1/repos/r1/pullreq/7/merge"},
		// Idempotent: already-OSS paths survive a second pass.
		{"already oss", "/api/v1/repos", "/api/v1/repos"},
		{"oss root", "/api/v1", "/api/v1"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ToOSSPath(tc.in)
			if !got.Supported {
				t.Fatalf("ToOSSPath(%q) not supported: %s", tc.in, got.Reason)
			}
			if got.Path != tc.want {
				t.Fatalf("ToOSSPath(%q) = %q, want %q", tc.in, got.Path, tc.want)
			}
		})
	}
}

func TestToOSSPathRejectsCloudOnly(t *testing.T) {
	cloudOnly := []string{
		"/gateway/pipeline/api/pipelines",
		"/ng/api/accounts/acc",
		"/pipeline/api/pipeline/execute",
		"/ccm/api/budgets",
		"/iacm/api/workspaces",
		"/gitops/api/apps",
		"/har/api/v3/system/info",
	}
	for _, path := range cloudOnly {
		t.Run(path, func(t *testing.T) {
			got := ToOSSPath(path)
			if got.Supported {
				t.Fatalf("ToOSSPath(%q) should be rejected on OSS", path)
			}
			if !strings.Contains(got.Reason, "Open Source") {
				t.Fatalf("reason for %q should name Harness Open Source, got %q", path, got.Reason)
			}
		})
	}
}

// An unknown prefix is refused rather than guessed: the OSS frontend answers
// unknown paths with HTTP 200 HTML, so sending it would look like success.
func TestToOSSPathRefusesUnknown(t *testing.T) {
	got := ToOSSPath("/something/unmapped")
	if got.Supported {
		t.Fatal("unknown prefix must not be treated as supported")
	}
	if !strings.Contains(got.Reason, "no /api/v1 counterpart") {
		t.Fatalf("reason should explain the missing counterpart, got %q", got.Reason)
	}
}

func TestOSSUnsupportedErrorIsActionable(t *testing.T) {
	err := OSSUnsupportedError("GET", "/gateway/x", cloudOnlyReason)
	msg := err.Error()
	for _, want := range []string{"GET /gateway/x", "flavor: oss", "/api/v1/", "server:status"} {
		if !strings.Contains(msg, want) {
			t.Errorf("error message missing %q:\n%s", want, msg)
		}
	}
	// One actionable block, not a stack trace.
	if strings.Count(msg, "\n") > 6 {
		t.Errorf("error too long (%d newlines); keep it one actionable block:\n%s", strings.Count(msg, "\n"), msg)
	}
}

func TestValidateAPIURLForFlavor(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		flavor  string
		wantErr bool
	}{
		{"cloud https ok", "https://app.harness.io", "", false},
		{"cloud http rejected", "http://localhost:3000", "", true},
		{"oss http localhost ok", "http://localhost:3000", "oss", false},
		{"oss https ok", "https://harness.example.com", "oss", false},
		{"oss garbage rejected", "not-a-url", "oss", true},
		{"no host rejected", "https://", "oss", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateAPIURLForFlavor(tc.url, tc.flavor)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ValidateAPIURLForFlavor(%q, %q) err=%v, wantErr=%v", tc.url, tc.flavor, err, tc.wantErr)
			}
		})
	}
}

// Some specs declare paths without the leading slash ("v1/orgs/...").
// The rejection must still fire, with the same actionable reason.
func TestToOSSPathRejectsRelativeCloudPaths(t *testing.T) {
	for _, path := range []string{"v1/orgs/o/projects/p/pipelines", "ng/api/accounts/x"} {
		got := ToOSSPath(path)
		if got.Supported {
			t.Fatalf("ToOSSPath(%q) should be rejected on OSS", path)
		}
	}
}

func TestToOSSPathInSpace(t *testing.T) {
	// Repository listing is space-scoped on OSS; everything else is unchanged.
	if got := ToOSSPathInSpace("/code/api/v1/repos", "team-a"); got.Path != "/api/v1/spaces/team-a/repos" {
		t.Fatalf("space listing = %q", got.Path)
	}
	// Without a space the path stays at the API root (server may still accept it).
	if got := ToOSSPathInSpace("/code/api/v1/repos", ""); got.Path != "/api/v1/repos" {
		t.Fatalf("no-space listing = %q", got.Path)
	}
	// A repo-scoped path gains the space as a percent-encoded prefix (measured:
	// the two-segment form is a router 404).
	if got := ToOSSPathInSpace("/code/api/v1/repos/r1", "team-a"); got.Path != "/api/v1/repos/team-a%2Fr1" {
		t.Fatalf("repo by id = %q", got.Path)
	}
	if got := ToOSSPathInSpace("/code/api/v1/repos/r1/pullreq", "team-a"); got.Path != "/api/v1/repos/team-a%2Fr1/pullreq" {
		t.Fatalf("pullreq list = %q", got.Path)
	}
}

// Measured against harness/harness in Docker: OSS addresses a repository by a
// single percent-encoded "space/repo" segment (app/api/openapi/repo.go declares
// {repo_ref} as one path segment). /repos/{space}/{repo} answers
// "404 page not found" (router miss); /repos/{space}%2F{repo} answers 200.
func TestToOSSPathInSpace_QualifiesRepoID(t *testing.T) {
	cases := map[string]string{
		"/code/api/v1/repos/demo":                   "/api/v1/repos/default%2Fdemo",
		"/code/api/v1/repos/demo/branches":          "/api/v1/repos/default%2Fdemo/branches",
		"/code/api/v1/repos/demo/+":                 "/api/v1/repos/default%2Fdemo",
		"/code/api/v1/repos/demo/+/pullreq/4":       "/api/v1/repos/default%2Fdemo/pullreq/4",
		"/code/api/v1/repos/demo/commits":           "/api/v1/repos/default%2Fdemo/commits",
		"/code/api/v1/repos/demo/content/README.md": "/api/v1/repos/default%2Fdemo/content/README.md",
	}
	for in, want := range cases {
		if got := ToOSSPathInSpace(in, "default"); got.Path != want {
			t.Fatalf("%s: got %q, want %q", in, got.Path, want)
		}
	}
}

func TestToOSSPathInSpace_DoesNotQualifyCollectionOps(t *testing.T) {
	// Listing owns /spaces/{space}/repos; creating owns /repos itself.
	if got := ToOSSPathInSpace("/code/api/v1/repos", "default"); got.Path != "/api/v1/spaces/default/repos" {
		t.Fatalf("list: got %q", got.Path)
	}
	if got := ToOSSPathInSpace("/code/api/v1/repos", ""); got.Path != "/api/v1/repos" {
		t.Fatalf("create without space: got %q", got.Path)
	}
}

func TestToOSSPathInSpace_LeavesAlreadyQualifiedIDsAlone(t *testing.T) {
	// Both entry shapes must be idempotent: the CLI rewrites Cloud paths on the
	// way out, and a retry may already carry the qualified id.
	for _, in := range []string{
		"/code/api/v1/repos/default%2Fdemo/branches",
		"/api/v1/repos/default%2Fdemo/branches",
	} {
		want := "/api/v1/repos/default%2Fdemo/branches"
		if got := ToOSSPathInSpace(in, "default"); got.Path != want {
			t.Fatalf("%s: got %q, want %q", in, got.Path, want)
		}
	}
}

// One Cloud path, two OSS shapes. Measured: POST to /spaces/{space}/repos is a
// 405, because creating owns /repos and carries the space in the body.
func TestToOSSPathInSpaceForMethod(t *testing.T) {
	if got := ToOSSPathInSpaceForMethod("/code/api/v1/repos", "default", "GET"); got.Path != "/api/v1/spaces/default/repos" {
		t.Fatalf("GET list = %q", got.Path)
	}
	if got := ToOSSPathInSpaceForMethod("/code/api/v1/repos", "default", "POST"); got.Path != "/api/v1/repos" {
		t.Fatalf("POST create = %q", got.Path)
	}
	// Repo-scoped paths are unaffected by the verb.
	for _, m := range []string{"GET", "PATCH", "DELETE"} {
		if got := ToOSSPathInSpaceForMethod("/code/api/v1/repos/demo", "default", m); got.Path != "/api/v1/repos/default%2Fdemo" {
			t.Fatalf("%s repo = %q", m, got.Path)
		}
	}
}

// TestOSSUIPath_RebuildsRepoScopedLinks is the regression gate for a link the
// OSS end-to-end job printed after a successful `create pr`:
//
//	http://localhost:3000/ng/account//all/code/repos/e2e-repo/pulls/1/conversation
//
// The command worked and the link was dead: an /ng/ route Open Source does not
// serve, with an empty account segment because OSS has no account.
func TestOSSUIPath_RebuildsRepoScopedLinks(t *testing.T) {
	cases := []struct {
		name string
		in   string
		ctx  OSSUIContext
		want string
	}{
		{
			name: "pull request conversation",
			in:   "/ng/account//all/code/repos/e2e-repo/pulls/1/conversation",
			ctx:  OSSUIContext{Base: "http://localhost:3000", Space: "default"},
			want: "http://localhost:3000/spaces/default/repos/e2e-repo/pulls/1/conversation",
		},
		{
			name: "org and project scoped cloud path",
			in:   "/ng/account/acct/all/code/orgs/org/projects/proj/repos/demo/pulls/7",
			ctx:  OSSUIContext{Base: "http://localhost:3000", Space: "team"},
			want: "http://localhost:3000/spaces/team/repos/demo/pulls/7",
		},
		{
			name: "default space when the profile has none",
			in:   "/ng/account//all/code/repos/demo/files",
			ctx:  OSSUIContext{Base: "http://localhost:3000"},
			want: "http://localhost:3000/spaces/default/repos/demo/files",
		},
		{
			name: "repo with no sub-page",
			in:   "/ng/account//all/code/repos/demo",
			ctx:  OSSUIContext{Base: "http://localhost:3000", Space: "default"},
			want: "http://localhost:3000/spaces/default/repos/demo",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := OSSUIPath(tc.in, tc.ctx); got != tc.want {
				t.Errorf("OSSUIPath(%q)\n got: %s\nwant: %s", tc.in, got, tc.want)
			}
		})
	}
}

// TestOSSUIPath_LeavesUnmeasuredRoutesAlone pins the conservative half: a UI
// route this translation was never measured against must not be guessed at.
func TestOSSUIPath_LeavesUnmeasuredRoutesAlone(t *testing.T) {
	if got := OSSUIPath("/ng/account/acct/settings/audit-trail", OSSUIContext{Base: "http://x", Space: "default"}); got != "" {
		t.Errorf("expected no translation for a non-repo route, got %q", got)
	}
	if got := OSSUIPath("/ng/account//all/code/repos/demo/x", OSSUIContext{}); got != "" {
		t.Errorf("expected no translation without a base URL, got %q", got)
	}
}
