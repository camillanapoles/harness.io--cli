// Copyright © 2026 Harness Inc.
// SPDX-License-Identifier: Apache-2.0

package code

import (
	"encoding/base64"
	"strings"
	"testing"
)

// TestGitCredentialEnv_MatchesRemoteScheme is the regression gate for a bug only
// a real server exposed: the git extraheader key hard-coded https://, so a
// plain-http remote was never matched. Harness Open Source advertises
// http://host:3000/git/{space}/{repo}.git out of the box, and the clone then
// died with "could not read Username" even though a valid PAT was present.
func TestGitCredentialEnv_MatchesRemoteScheme(t *testing.T) {
	cases := []struct {
		name   string
		url    string
		scheme string
	}{
		{"oss plain http", "http://localhost:3000/git/default/demo.git", "http"},
		{"cloud https", "https://git.harness.io/acct/org/proj/demo.git", "https"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env, err := gitCredentialEnv(tc.url, "e2e@example.com", "tok")
			if err != nil {
				t.Fatalf("gitCredentialEnv: %v", err)
			}
			joined := strings.Join(env, "\n")
			wantKey := "GIT_CONFIG_KEY_0=http." + tc.scheme + "://"
			if !strings.Contains(joined, wantKey) {
				t.Fatalf("env does not scope the header to %s:\n%s", wantKey, joined)
			}
			// The other scheme must not be what the key matched on.
			if tc.scheme == "http" && strings.Contains(joined, "http.https://localhost:3000") {
				t.Fatalf("plain-http remote got an https-scoped credential:\n%s", joined)
			}
			wantAuth := base64.StdEncoding.EncodeToString([]byte("e2e@example.com:tok"))
			if !strings.Contains(joined, wantAuth) {
				t.Fatalf("missing basic auth header value in:\n%s", joined)
			}
		})
	}
}

// TestGitCredentialEnv_RefusesUnusableInputs keeps the failure diagnosable at the
// CLI instead of surfacing as git's "could not read Username".
func TestGitCredentialEnv_RefusesUnusableInputs(t *testing.T) {
	if _, err := gitCredentialEnv("http://localhost:3000/git/x/y.git", "", "tok"); err == nil {
		t.Fatal("empty email must be refused: basic auth would send ':tok' and the server sees no account")
	} else if !strings.Contains(err.Error(), "auth status") {
		t.Errorf("error should name the fix, got %v", err)
	}
	if _, err := gitCredentialEnv("ftp://example.com/x.git", "a@b.c", "tok"); err == nil {
		t.Fatal("non-http(s) scheme must be refused")
	}
	if _, err := gitCredentialEnv("not a url", "a@b.c", "tok"); err == nil {
		t.Fatal("unparseable URL must be refused")
	}
}
