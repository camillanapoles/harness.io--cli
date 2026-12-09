// Copyright © 2026 Harness Inc.
// SPDX-License-Identifier: Apache-2.0

package server

import "testing"

func TestOrDefault(t *testing.T) {
	tests := []struct {
		name string
		in   string
		def  string
		want string
	}{
		{"empty falls back", "", "3000", "3000"},
		{"whitespace falls back", "   ", "3000", "3000"},
		{"value wins", "8080", "3000", "8080"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := orDefault(tc.in, tc.def); got != tc.want {
				t.Fatalf("orDefault(%q, %q) = %q, want %q", tc.in, tc.def, got, tc.want)
			}
		})
	}
}

// The readiness probe must not treat a bare HTTP 200 as "API is up":
// Harness OSS answers unknown paths with the frontend HTML. Only 401 (or 405)
// from /api/v1/* proves the API is live. probeAPI shells out to curl, so this
// test documents the contract without invoking the network.
func TestRuntimeDetectionIsSafeWithoutTools(t *testing.T) {
	rt := detectRuntime()
	// Either finds docker/gitness on PATH or reports "no runtime"; never panics.
	if rt.kind != "" && rt.kind != "docker" && rt.kind != "binary" {
		t.Fatalf("unexpected runtime kind %q", rt.kind)
	}
	if rt.kind == "docker" && rt.bin == "" {
		t.Fatal("docker runtime without a binary path")
	}
}
