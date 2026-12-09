// Copyright © 2026 Harness Inc.
// SPDX-License-Identifier: Apache-2.0

package auth

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// The OSS contract is a committed document (pkg/auth/osscontract.json) that both
// the CLI and the CI verifier read. A contract nobody reads is a comment, so
// these tests bind the code to the document: if either side is edited alone,
// the build fails with a message naming the divergence.

func loadContract(t *testing.T) map[string]any {
	t.Helper()
	path := filepath.Join("osscontract.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("contrato ausente (%s): %v", path, err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("contrato não é JSON válido: %v", err)
	}
	return doc
}

func dig(t *testing.T, doc map[string]any, keys ...string) string {
	t.Helper()
	var cur any = doc
	for _, k := range keys {
		m, ok := cur.(map[string]any)
		if !ok {
			t.Fatalf("contrato: %q não é objeto", k)
		}
		cur, ok = m[k]
		if !ok {
			t.Fatalf("contrato: caminho %v ausente", keys)
		}
	}
	s, ok := cur.(string)
	if !ok {
		t.Fatalf("contrato: %v não é string", keys)
	}
	return s
}

func TestContract_DocumentIsComplete(t *testing.T) {
	doc := loadContract(t)
	required := []string{"server", "auth", "space", "repo", "cloud_only"}
	for _, k := range required {
		if _, ok := doc[k]; !ok {
			t.Fatalf("contrato sem a seção %q", k)
		}
	}
}

// The adapter must produce exactly the path the contract documents. This is the
// bug that cost the most time in this repository: /repos/{space}/{repo} is a
// router 404, while /repos/{space}%2F{repo} is the object.
func TestContract_RepoFindPathMatchesAdapter(t *testing.T) {
	doc := loadContract(t)
	want := dig(t, doc, "repo", "find", "path") // /api/v1/repos/{space}%2F{repo}

	got := ToOSSPathInSpace("/code/api/v1/repos/my-repo", "default")
	expected := replaceAll(want, "{space}", "default", "{repo}", "my-repo")
	if got.Path != expected {
		t.Fatalf("adapter produziu %q, contrato exige %q", got.Path, expected)
	}
}

func TestContract_RepoListPathMatchesAdapter(t *testing.T) {
	doc := loadContract(t)
	want := dig(t, doc, "repo", "list", "path") // /api/v1/spaces/{space}/repos
	got := ToOSSPathInSpace("/code/api/v1/repos", "default")
	expected := replaceAll(want, "{space}", "default")
	if got.Path != expected {
		t.Fatalf("list: adapter produziu %q, contrato exige %q", got.Path, expected)
	}
}

func TestContract_SpaceCreateBodyMatchesBootstrap(t *testing.T) {
	doc := loadContract(t)
	path := dig(t, doc, "space", "create", "path")
	if path != "/api/v1/spaces" {
		t.Fatalf("contrato mudou o path de criação de espaço: %s", path)
	}
	body := OSSSpaceCreateBody("default", "x")
	if _, ok := body["identifier"]; !ok {
		t.Fatal("bootstrap não envia identifier")
	}
}

func TestContract_ReadinessIsNotA200(t *testing.T) {
	// A 200 proves nothing: the OSS SPA answers HTML for unknown paths. The
	// readiness rule must stay "401 or 405 on the control path".
	doc := loadContract(t)
	raw, _ := json.Marshal(doc["server"])
	var srv struct {
		Readiness struct {
			UnauthenticatedStatus []int `json:"unauthenticated_status"`
		} `json:"readiness"`
	}
	if err := json.Unmarshal(raw, &srv); err != nil {
		t.Fatalf("readiness ilegível: %v", err)
	}
	if len(srv.Readiness.UnauthenticatedStatus) == 0 {
		t.Fatal("readiness precisa declarar os status que provam prontidão")
	}
	for _, st := range srv.Readiness.UnauthenticatedStatus {
		if st == 200 {
			t.Fatal("200 não pode provar prontidão: a SPA responde 200 a qualquer path")
		}
	}
}

func TestContract_CloudOnlyPrefixesMatchCode(t *testing.T) {
	doc := loadContract(t)
	list, ok := doc["cloud_only"].(map[string]any)["prefixes"].([]any)
	if !ok {
		t.Fatal("cloud_only.prefixes ausente")
	}
	for _, raw := range list {
		prefix := raw.(string)
		// Every documented Cloud-only prefix must be refused by the adapter.
		got := ToOSSPath(prefix + "anything")
		if got.Supported {
			t.Fatalf("%s é documentado como Cloud-only mas o adapter aceita", prefix)
		}
	}
}

func replaceAll(s string, pairs ...string) string {
	for i := 0; i+1 < len(pairs); i += 2 {
		s = replaceOnce(s, pairs[i], pairs[i+1])
	}
	return s
}

func replaceOnce(s, old, new string) string {
	for i := 0; i+len(old) <= len(s); i++ {
		if s[i:i+len(old)] == old {
			return s[:i] + new + s[i+len(old):]
		}
	}
	return s
}
