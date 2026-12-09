// Copyright © 2026 Harness Inc.
// SPDX-License-Identifier: Apache-2.0

package auth

import "testing"

func TestPickOSSSpace_PersonalSpaceWins(t *testing.T) {
	// Real shape from GET /api/v1/user/memberships: flat records with space_path.
	body := []byte(`[
		{"space_path":"/default","identifier":"default"},
		{"space_path":"/e2e","identifier":"e2e"}
	]`)
	got := PickOSSSpace(body, "", "e2e")
	if got.Identifier != "e2e" {
		t.Fatalf("want the personal space e2e, got %q (%s)", got.Identifier, got.Reason)
	}
}

func TestPickOSSSpace_ExplicitRequestWins(t *testing.T) {
	body := []byte(`[{"identifier":"default"},{"identifier":"team"}]`)
	got := PickOSSSpace(body, "team", "e2e")
	if got.Identifier != "team" {
		t.Fatalf("want the requested space team, got %q", got.Identifier)
	}
}

func TestPickOSSSpace_FallsBackToDefault(t *testing.T) {
	body := []byte(`[{"identifier":"alpha"},{"identifier":"default"}]`)
	got := PickOSSSpace(body, "", "someone-else")
	if got.Identifier != DefaultOSSSpace {
		t.Fatalf("want default, got %q (%s)", got.Identifier, got.Reason)
	}
}

func TestPickOSSSpace_SingleSpaceIsUnambiguous(t *testing.T) {
	body := []byte(`{"items":[{"identifier":"only-one"}]}`)
	got := PickOSSSpace(body, "", "")
	if got.Identifier != "only-one" {
		t.Fatalf("want only-one, got %q (%s)", got.Identifier, got.Reason)
	}
}

func TestPickOSSSpace_AmbiguousRefusesToGuess(t *testing.T) {
	body := []byte(`[{"identifier":"alpha"},{"identifier":"beta"}]`)
	got := PickOSSSpace(body, "", "carol")
	if got.Identifier != "" {
		t.Fatalf("want an empty identifier on ambiguity, got %q", got.Identifier)
	}
	if got.Reason == "" {
		t.Fatal("ambiguity must explain itself")
	}
}

func TestPickOSSSpace_NestedSpaceObject(t *testing.T) {
	body := []byte(`[{"space":{"identifier":"nested-space"}}]`)
	got := PickOSSSpace(body, "", "")
	if got.Identifier != "nested-space" {
		t.Fatalf("want nested-space, got %q", got.Identifier)
	}
}

func TestPickOSSSpace_EmptyOrGarbage(t *testing.T) {
	for _, body := range [][]byte{nil, []byte(""), []byte("not json"), []byte("{}")} {
		if got := PickOSSSpace(body, "", "u"); got.Identifier != "" {
			t.Fatalf("body %q: want no identifier, got %q", body, got.Identifier)
		}
	}
}

func TestParseOSSMemberships_TrimsLeadingSlash(t *testing.T) {
	got := parseOSSMemberships([]byte(`[{"space_path":"/team"}]`))
	if len(got) != 1 || got[0] != "team" {
		t.Fatalf("want [team], got %v", got)
	}
}
