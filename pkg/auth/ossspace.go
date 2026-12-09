// Copyright © 2026 Harness Inc.
// SPDX-License-Identifier: Apache-2.0

package auth

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Space discovery for Harness Open Source.
//
// Why this exists: Harness Cloud addresses repositories per org/project, so the
// CLI could assemble a repo path from configuration alone. Harness Open Source
// scopes repositories to a *space*, and the space that owns a user's repositories
// is created by the server at registration time — its identifier is not a CLI
// constant and, on a real server, is frequently NOT "default".
//
// The server does tell us: GET /api/v1/user/memberships returns the spaces the
// authenticated principal belongs to. This file turns that response into the one
// space identifier the rest of the CLI needs, so `harness list repository` works
// against a server the CLI just started, without the operator naming the space.

// ossMembership is the subset of a membership record needed for discovery.
// The OSS response wraps records in a list; the space reference is the only
// field that matters here. Unknown fields are ignored on purpose, so a server
// that adds fields does not break the CLI.
type ossMembership struct {
	SpaceRef   string `json:"space_ref"`
	SpacePath  string `json:"space_path"`
	Identifier string `json:"identifier"`
	UID        string `json:"uid"`
	// Some server versions nest the space object instead of flattening it.
	Space *struct {
		Identifier string `json:"identifier"`
		UID        string `json:"uid"`
		Path       string `json:"path"`
	} `json:"space"`
}

// DiscoveredSpace is the resolved space plus how it was chosen, so the caller can
// explain the decision (and so a wrong guess is diagnosable from one log line).
type DiscoveredSpace struct {
	// Identifier is the space to put in /api/v1/spaces/{identifier}/repos.
	Identifier string
	// Reason records why this space won, for `auth status` and error messages.
	Reason string
}

// PickOSSSpace chooses a space identifier from a /api/v1/user/memberships body.
//
// Selection order, most to least authoritative:
//  1. An explicit space the caller asked for, when the user is a member of it —
//     an explicit request that the server rejects should not be silently
//     overridden, so membership is checked first.
//  2. The user's personal space (the one whose identifier equals the user's UID)
//     because that is where repositories land by default on a fresh server.
//  3. The space literally named "default".
//  4. The only space, when the user belongs to exactly one.
//
// When none of these hold, the result is an empty Identifier and a Reason that
// names the ambiguity, rather than a guess that would 404 later with no context.
func PickOSSSpace(body []byte, requested, userUID string) DiscoveredSpace {
	spaces := parseOSSMemberships(body)
	if len(spaces) == 0 {
		return DiscoveredSpace{
			Reason: "the server returned no spaces for this principal " +
				"(create one with 'harness create space' or check the token's permissions)",
		}
	}

	if requested != "" {
		for _, s := range spaces {
			if strings.EqualFold(s, requested) {
				return DiscoveredSpace{Identifier: s, Reason: "matched the requested space"}
			}
		}
		// Requested but not a member: keep going, but say so in the reason when
		// a fallback wins, so the discrepancy is not lost.
		deferReason := fmt.Sprintf("requested space %q is not among this principal's spaces; ", requested)
		return pickDefault(spaces, userUID, deferReason)
	}

	return pickDefault(spaces, userUID, "")
}

func pickDefault(spaces []string, userUID, prefix string) DiscoveredSpace {
	if userUID != "" {
		for _, s := range spaces {
			if strings.EqualFold(s, userUID) {
				return DiscoveredSpace{Identifier: s, Reason: prefix + "personal space (matches the user's UID)"}
			}
		}
	}
	for _, s := range spaces {
		if strings.EqualFold(s, DefaultOSSSpace) {
			return DiscoveredSpace{Identifier: s, Reason: prefix + "space named \"default\""}
		}
	}
	if len(spaces) == 1 {
		return DiscoveredSpace{Identifier: spaces[0], Reason: prefix + "the principal's only space"}
	}
	sort.Strings(spaces)
	return DiscoveredSpace{
		Reason: prefix + "ambiguous: the principal belongs to " +
			fmt.Sprintf("%d spaces (%s) and none is personal or named \"default\"; ",
				len(spaces), strings.Join(spaces, ", ")) +
			"set one with: harness auth login --flavor oss --space <identifier>",
	}
}

// parseOSSMemberships extracts the space identifiers from a memberships body.
//
// The response is either a bare array or an object with an "items" array,
// depending on the server's paging wrapper. Both shapes are accepted because the
// CLI must run against released server images, not only against main.
func parseOSSMemberships(body []byte) []string {
	raw := strings.TrimSpace(string(body))
	if raw == "" {
		return nil
	}

	var records []ossMembership
	if strings.HasPrefix(raw, "[") {
		if err := json.Unmarshal([]byte(raw), &records); err != nil {
			return nil
		}
	} else {
		var wrapped struct {
			Items []ossMembership `json:"items"`
			// Some versions return a map of identifier -> record.
			Memberships []ossMembership `json:"memberships"`
		}
		if err := json.Unmarshal([]byte(raw), &wrapped); err != nil {
			return nil
		}
		records = append(wrapped.Items, wrapped.Memberships...)
	}

	seen := map[string]bool{}
	var out []string
	add := func(s string) {
		s = strings.TrimSpace(s)
		// space_ref/space_path may be "space" or "/space"; the API wants the bare id.
		s = strings.TrimPrefix(s, "/")
		if s == "" || seen[s] {
			return
		}
		seen[s] = true
		out = append(out, s)
	}
	for _, r := range records {
		add(r.Identifier)
		add(r.UID)
		add(r.SpaceRef)
		add(r.SpacePath)
		if r.Space != nil {
			add(r.Space.Identifier)
			add(r.Space.UID)
			add(r.Space.Path)
		}
	}
	return out
}
