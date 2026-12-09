// Copyright © 2026 Harness Inc.
// SPDX-License-Identifier: Apache-2.0

package server

import (
	"os"
	"path/filepath"
	"regexp"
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

// The server reads its configuration from GITNESS_* environment variables and
// does not accept a HARNESS_ prefix (measured in harness/harness
// types/config.go: envconfig tags are literal). Quoting `GITNESS_REDIS_ENDPOINT`
// is therefore not "using the old name for the server" — it is the only way to
// configure the server at all, and renaming it would silently do nothing.
//
// So the distinction is: GITNESS_ as an environment-variable PREFIX is a fact
// about the server's interface. GITNESS as the NAME of the server is forbidden.
// The regex is what keeps those apart, because a substring list cannot.
var allowedGitnessEnvVar = regexp.MustCompile(`GITNESS_[A-Z0-9_]+`)

// rejectionMarkers mark a line as EXPLAINING the distinction rather than using
// the old name as if it were the server. A guard that forbids the word outright
// would also forbid the sentence that tells people not to use it, and the
// correction would be impossible to document.
var rejectionMarkers = []string{
	// The distinction being explained.
	"not the name", "não é o nome", "never", "nunca",
	"redirect", "redireciona", "merely", "apenas",
	"module path", "históric", "historical",
	"harness/harness", // a line naming both is drawing the distinction
	// Continuations of an explanation wrapped across lines: the second line of
	// a prose paragraph does not repeat its own subject, so these would
	// otherwise be flagged as usage.
	"detalhe", "detail", "legitimate", "legítim", "says this", "diz",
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
			if !isNamingViolation(line) {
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

// A guard that only ever passes is decoration. This asserts the rule still
// rejects a line that presents the old name as the server, and still accepts a
// line that draws the distinction — so the guard cannot rot into a no-op.
func TestNaming_GuardStillDiscriminates(t *testing.T) {
	violation := `Clone gitness and run the server from it.`
	if isNamingViolation(violation) != true {
		t.Fatalf("guard accepted a violation: %q", violation)
	}

	explanation := `github.com/harness/gitness merely redirects to harness/harness.`
	if isNamingViolation(explanation) {
		t.Fatalf("guard rejected an explanation: %q", explanation)
	}

	allowedPath := `build it with: go build -o harness-server ./cmd/gitness`
	if isNamingViolation(allowedPath) {
		t.Fatalf("guard rejected the in-server path: %q", allowedPath)
	}

	// The server only reads GITNESS_* variables. Citing one is configuration,
	// not naming, and must never fail the build.
	envVar := `      GITNESS_REDIS_ENDPOINT: redis:6379`
	if isNamingViolation(envVar) {
		t.Fatalf("guard rejected a configuration variable: %q", envVar)
	}
	envVarProse := `// GITNESS_EVENTS_MODE default e inmemory`
	if isNamingViolation(envVarProse) {
		t.Fatalf("guard rejected a configuration variable in prose: %q", envVarProse)
	}

	// But prose that makes it the server's NAME is still a violation.
	stillWrong := `The gitness server runs on port 3000.`
	if !isNamingViolation(stillWrong) {
		t.Fatalf("guard accepted naming prose as if it were configuration: %q", stillWrong)
	}
}

// isNamingViolation reports whether one line presents the old name as the
// server. Shared by the walk and by the self-test above, so the rule that is
// asserted and the rule that is applied cannot diverge.
func isNamingViolation(line string) bool {
	// Configuration prefixes are not a naming claim: remove them first.
	line = allowedGitnessEnvVar.ReplaceAllString(line, "<env>")
	if !strings.Contains(strings.ToLower(line), "gitness") {
		return false
	}
	if containsAny(line, allowedGitnessMentions) || strings.Contains(line, "`./cmd/gitness`") {
		return false
	}
	return !containsAny(line, rejectionMarkers)
}
