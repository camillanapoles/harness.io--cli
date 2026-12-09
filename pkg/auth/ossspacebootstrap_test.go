// Copyright © 2026 Harness Inc.
// SPDX-License-Identifier: Apache-2.0

package auth

import "testing"

func TestShouldBootstrapSpace_EmptyListTriggers(t *testing.T) {
	// Measured shape on a fresh OSS server: the principal owns no space.
	for _, body := range []string{"[]", "null", `{"items":[]}`} {
		if !ShouldBootstrapSpace([]byte(body)) {
			t.Fatalf("%q should signal bootstrap", body)
		}
	}
}

func TestShouldBootstrapSpace_NeverOnUnparseableBodies(t *testing.T) {
	// A server the CLI does not understand must not receive writes.
	for _, body := range []string{"", "not json", "<html>", `{"error":"boom"}`} {
		if ShouldBootstrapSpace([]byte(body)) {
			t.Fatalf("%q must not signal bootstrap", body)
		}
	}
}

func TestShouldBootstrapSpace_NonEmptyListDoesNot(t *testing.T) {
	body := []byte(`[{"role":"space_owner","space":{"identifier":"default"}}]`)
	if ShouldBootstrapSpace(body) {
		t.Fatal("an existing membership must not trigger creation")
	}
}

func TestClassifyOSSSpaceCreate(t *testing.T) {
	cases := map[int]OSSSpaceCreateOutcome{
		201: OSSSpaceCreated,
		200: OSSSpaceCreated,
		409: OSSSpaceAlreadyExists,
		400: OSSSpaceCreateFailed,
		401: OSSSpaceCreateFailed,
		500: OSSSpaceCreateFailed,
	}
	for status, want := range cases {
		if got := ClassifyOSSSpaceCreate(status); got != want {
			t.Fatalf("status %d: got %v, want %v", status, got, want)
		}
	}
}

func TestOSSSpaceCreateBody(t *testing.T) {
	if got := OSSSpaceCreateBody("default", ""); len(got) != 1 || got["identifier"] != "default" {
		t.Fatalf("identifier only, got %v", got)
	}
	got := OSSSpaceCreateBody("default", "why")
	if got["description"] != "why" {
		t.Fatalf("description dropped: %v", got)
	}
}

func TestOSSSpaceBootstrapError_Actionable(t *testing.T) {
	err := OSSSpaceBootstrapError(403, "")
	if err == nil {
		t.Fatal("expected an error")
	}
	msg := err.Error()
	if !contains(msg, "space") || !contains(msg, "--space") {
		t.Fatalf("error must name the fix: %s", msg)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
