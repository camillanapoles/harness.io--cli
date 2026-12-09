// Copyright © 2026 Harness Inc.
// SPDX-License-Identifier: Apache-2.0

package code

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"strings"

	"github.com/harness/cli/v3/pkg/client"
	"github.com/harness/cli/v3/pkg/cmdctx"
	"github.com/harness/cli/v3/pkg/hlog"
)

const pullRepositoryWorkflowID = "pull_repository"

// scopeQueryParams builds orgIdentifier/projectIdentifier query params from ctx.Auth,
// narrowed by ctx.Level ("org" drops projectIdentifier, "account" drops both) — the
// same narrowing CallEndpoint applies for endpoint-driven commands. accountIdentifier
// is added by client.Client itself, so it's not included here.
func scopeQueryParams(cc *cmdctx.Ctx) map[string]string {
	params := map[string]string{}
	switch cc.Level {
	case "account":
	case "org":
		params["orgIdentifier"] = cc.Auth.OrgID
	default:
		params["orgIdentifier"] = cc.Auth.OrgID
		params["projectIdentifier"] = cc.Auth.ProjectID
	}
	return params
}

// gitCredentialEnv builds the env vars that inject HTTPS basic auth (email:pat)
// for a git URL into a subprocess, without touching argv, ~/.gitconfig, or the
// URL itself.
//
// The scope key must carry the SAME scheme the remote uses. Hard-coding https://
// meant the extraheader silently never matched a plain-http remote — which is
// exactly what an unconfigured Harness Open Source advertises
// (http://host:3000/git/{space}/{repo}.git). git then fell back to prompting,
// found GIT_TERMINAL_PROMPT=0, and failed with "could not read Username"
// even though a valid PAT was available.
func gitCredentialEnv(rawURL, email, pat string) ([]string, error) {
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("could not parse host from git URL %q", rawURL)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("git URL %q uses unsupported scheme %q; only http and https are supported", rawURL, u.Scheme)
	}
	// Basic auth is "user:password", so an empty user still sends ":pat" and the
	// server sees no account. The OSS status populates Email from /api/v1/user,
	// but a profile written by an older login may not have it yet.
	if email == "" {
		return nil, fmt.Errorf("this operation needs the account email for git auth, but the profile has none; run 'harness auth status' once to populate it")
	}
	basic := base64.StdEncoding.EncodeToString([]byte(email + ":" + pat))
	return []string{
		"GIT_CONFIG_COUNT=1",
		"GIT_CONFIG_KEY_0=http." + u.Scheme + "://" + u.Host + "/.extraheader",
		"GIT_CONFIG_VALUE_0=Authorization: Basic " + basic,
	}, nil
}

// runGitCommand execs git with args, streaming stdio through. When credURL is
// non-empty, it injects PAT credentials scoped to credURL's host.
func runGitCommand(cc *cmdctx.Ctx, credURL string, args ...string) error {
	env := append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	if credURL != "" {
		if cc.Auth.PATToken == "" {
			return fmt.Errorf("this operation requires PAT-based auth (email + PAT); the current auth session has no PAT")
		}
		credEnv, err := gitCredentialEnv(credURL, cc.Auth.Email, cc.Auth.PATToken)
		if err != nil {
			return err
		}
		env = append(env, credEnv...)
	}

	hlog.Debug("git " + strings.Join(args, " "))

	cmd := exec.CommandContext(cc.Context, "git", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = env
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return nil
}


// repoGitURL fetches the clone URL for a repository.
func repoGitURL(cc *cmdctx.Ctx, repoID string) (string, error) {
	c := client.New(cc)
	raw, _, err := c.Get("/code/api/v1/repos/"+repoID, scopeQueryParams(cc))
	if err != nil {
		return "", fmt.Errorf("fetching repo %q: %w", repoID, err)
	}
	m, ok := raw.(map[string]any)
	if !ok {
		return "", fmt.Errorf("unexpected response type from repo endpoint")
	}
	gitURL, ok := m["git_url"].(string)
	if !ok || gitURL == "" {
		return "", fmt.Errorf("repo %q has no git_url in response", repoID)
	}
	return gitURL, nil
}

// pullRepositoryWorkflow implements "pull repository <repo_id> [<dest-dir>]" (git clone).
func pullRepositoryWorkflow(ctx *cmdctx.Ctx) error {
	if err := requireGit(); err != nil {
		return err
	}

	gitURL, err := repoGitURL(ctx, ctx.Id)
	if err != nil {
		return err
	}

	args := []string{"clone", gitURL}
	if len(ctx.Args) > 0 {
		args = append(args, ctx.Args[0])
	}
	return runGitCommand(ctx, gitURL, args...)
}
