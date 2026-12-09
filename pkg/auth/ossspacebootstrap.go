// Copyright © 2026 Harness Inc.
// SPDX-License-Identifier: Apache-2.0

package auth

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Space bootstrap for Harness Open Source.
//
// A freshly registered OSS user belongs to NO space. Measured against
// harness/harness in Docker:
//
//	GET  /api/v1/user/memberships  → 200 []
//	GET  /api/v1/spaces/default    → 404 {"message":"Not Found"}
//	POST /api/v1/spaces            → 201, and memberships then lists it
//	                                  with role "space_owner"
//
// That is why `harness list repository` 404'd against a server the CLI had just
// started: there was no space to list, and no request the CLI could make to find
// one. Creating it is the recovery step, and it is exactly what the OSS web UI
// does on first use.
//
// The bootstrap is idempotent: a 409 means someone else created it first, which
// is a success from the caller's point of view.

// OSSSpaceCreateBody is the payload POST /api/v1/spaces accepts. Measured: the
// server derives uid from identifier and ignores unknown fields, so this stays
// deliberately minimal.
func OSSSpaceCreateBody(identifier, description string) map[string]any {
	body := map[string]any{"identifier": identifier}
	if description != "" {
		body["description"] = description
	}
	return body
}

// OSSSpaceBootstrapDescription is what a CLI-created space says about itself, so
// an operator who finds it in the UI knows where it came from.
const OSSSpaceBootstrapDescription = "created by the Harness CLI as the default space for repositories"

// ShouldBootstrapSpace reports whether a memberships response means "this
// principal has nowhere to put repositories". A parse failure is not a bootstrap
// signal: the CLI must not create spaces on a server it does not understand.
func ShouldBootstrapSpace(body []byte) bool {
	spaces := parseOSSMemberships(body)
	return len(spaces) == 0 && isEmptyMembershipList(body)
}

// isEmptyMembershipList accepts only JSON that parses to an empty list, so a
// malformed or error body cannot trigger a write.
func isEmptyMembershipList(body []byte) bool {
	raw := strings.TrimSpace(string(body))
	if raw == "" {
		return false
	}
	if raw == "[]" || raw == "null" {
		return true
	}
	// A paged response must be recognisable AS a paged response: it needs an
	// "items" key. An arbitrary JSON object ({"error":"boom"}) is not an empty
	// list, and must never authorize a write against the server.
	if !strings.HasPrefix(raw, "{") {
		return false
	}
	var env struct {
		Items *[]json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal([]byte(raw), &env); err != nil {
		return false
	}
	return env.Items != nil && len(*env.Items) == 0
}

// OSSSpaceCreateOutcome classifies the result of the bootstrap POST, so the caller
// can distinguish "created" from "already there" without string matching errors.
type OSSSpaceCreateOutcome int

const (
	// OSSSpaceCreated means the server answered 2xx.
	OSSSpaceCreated OSSSpaceCreateOutcome = iota
	// OSSSpaceAlreadyExists means the server answered 409: someone won the race.
	// That is success for a bootstrap.
	OSSSpaceAlreadyExists
	// OSSSpaceCreateFailed means anything else.
	OSSSpaceCreateFailed
)

// ClassifyOSSSpaceCreate maps an HTTP status code to an outcome.
func ClassifyOSSSpaceCreate(status int) OSSSpaceCreateOutcome {
	switch {
	case status >= 200 && status < 300:
		return OSSSpaceCreated
	case status == 409:
		return OSSSpaceAlreadyExists
	default:
		return OSSSpaceCreateFailed
	}
}

// OSSSpaceBootstrapError explains a failed bootstrap in one actionable line.
func OSSSpaceBootstrapError(status int, body string) error {
	detail := strings.TrimSpace(body)
	if len(detail) > 200 {
		detail = detail[:200]
	}
	if detail == "" {
		detail = fmt.Sprintf("HTTP %d", status)
	}
	return fmt.Errorf("cannot create the default space on this Harness Open Source server (%s).\n\n"+
		"Create one in the UI and pin it explicitly:\n"+
		"  harness auth login --flavor oss --space <space> --overwrite", detail)
}
