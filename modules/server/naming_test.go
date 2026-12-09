// Copyright © 2026 Harness Inc.
// SPDX-License-Identifier: Apache-2.0

package server

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The naming invariant, enforced rather than documented.
//
// The server is github.com/harness/harness. The CLI is a client. "gitness" is
// the historical module path inside the server's own go.mod, not the name of
// the server and never the name of anything in this repository. Instructions
// that told people to clone "gitness" caused real confusion about what lives
// where, and the project owner has said it must not happen again.
//
// The only allowed mentions are:
//   - the literal in-server path ./cmd/gitness, which cannot be invented;
//   - the HARNESS_SERVER_BIN migration fallback for the old env var name;
//   - historical planning records under .planning/, which are a log.
var allowedGitnessMentions = []string{
	"cmd/gitness",
	"GITNESS_BIN",
}

// scannedExtensions are the files a user reads or runs. Markdown under
// .planning/ is excluded because it records history, and the guard would
// otherwise forbid recording that the confusion happened.
func TestNaming_ServerIsHarnessNotGitness(t *testing.T) {
	root := filepath.Join("..", "..")
	// .gsd and .planning are continuity logs: they must be able to record that
	// the confusion happened. This test file itself names the forbidden word, so
	// it skips itself rather than needing an escape hatch.
	skipDirs := map[string]bool{
		".git": true, "node_modules": true, ".gsd-graph": true, "bin": true,
		"dist": true, ".claude": true, ".planning": true, ".gsd": true, ".arena": true,
	}
	self := "naming_test.go"
	checked := 0

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			if skipDirs[info.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if info.Name() == self {
			return nil
		}
		switch strings.ToLower(filepath.Ext(path)) {
		case ".go", ".yaml", ".yml", ".md", ".sh", ".json":
		default:
			return nil
		}
		raw, readErr := os.ReadFile(path)
		if readErr != nil {
			return nil
		}
		checked++
		for i, line := range strings.Split(string(raw), "\n") {
			if !strings.Contains(strings.ToLower(line), "gitness") {
				continue
			}
			if containsAny(line, allowedGitnessMentions) {
				continue
			}
			t.Errorf("%s:%d mentions gitness as if it were the server.\n"+
				"  line: %s\n"+
				"  The server is github.com/harness/harness; this repo is its client.\n"+
				"  Allowed: ./cmd/gitness (a path inside the server) and the GITNESS_BIN migration fallback.",
				path, i+1, strings.TrimSpace(line))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
	if checked == 0 {
		t.Fatal("guard scanned no files — it would pass vacuously")
	}
}

func containsAny(s string, subs []string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}
