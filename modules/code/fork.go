// Copyright © 2026 Harness Inc.
// SPDX-License-Identifier: Apache-2.0

package code

import (
	"fmt"

	"github.com/harness/cli/v3/pkg/cmdctx"
)

// The fork commands are the one place in the code module whose inputs are not
// repo fields: the nouns `fork` and `fork_sync` describe what the server
// returns, so there is nothing for --set to validate against. Both bodies are
// therefore built directly from ctx.SetArgs, with no_fields: true in the spec.
//
// The server-side structs are the contract:
//
//	CreateForkInput {parent_ref, identifier, fork_branch}
//	ForkSyncInput   {branch, branch_commit_sha, branch_upstream}
//
// app/api/controller/repo/{create_fork,fork_sync}.go

// createForkBody builds CreateForkInput.
//
// parent_ref is the space the fork is created in — not the upstream repo, which
// arrives in the URL. The name invites the opposite reading, and the server can
// only answer with a 400, so the flag is named in the error to make the mistake
// self-correcting.
func createForkBodyFn(ctx *cmdctx.Ctx) (any, error) {
	identifier := ctx.SetArgs["identifier"]
	if identifier == "" {
		return nil, fmt.Errorf("--set identifier=<fork_id> is required")
	}
	parentRef := ctx.SetArgs["parent_ref"]
	if parentRef == "" {
		return nil, fmt.Errorf("--set parent_ref=<space_ref> is required (the space to create the fork in, not the upstream repo)")
	}

	body := map[string]any{
		"identifier": identifier,
		"parent_ref": parentRef,
	}
	// Optional: fork_branch defaults on the server to the upstream default
	// branch. Sending "" would ask for a branch named empty.
	if branch := ctx.SetArgs["fork_branch"]; branch != "" {
		body["fork_branch"] = branch
	}
	return body, nil
}

// forkSyncBody builds ForkSyncInput.
//
// branch_commit_sha is the sha the caller believes the *upstream* branch is at;
// the server rejects an empty one rather than resolving it itself, so it is
// required here too instead of being defaulted to something wrong.
func forkSyncBodyFn(ctx *cmdctx.Ctx) (any, error) {
	branch := ctx.SetArgs["branch"]
	if branch == "" {
		return nil, fmt.Errorf("--set branch=<branch> is required")
	}
	sha := ctx.SetArgs["branch_commit_sha"]
	if sha == "" {
		return nil, fmt.Errorf("--set branch_commit_sha=<sha> is required (the upstream branch's current sha)")
	}

	body := map[string]any{
		"branch":            branch,
		"branch_commit_sha": sha,
	}
	// The server defaults this to branch; omitting it keeps that default visible
	// in the request instead of restating it.
	if upstream := ctx.SetArgs["branch_upstream"]; upstream != "" {
		body["branch_upstream"] = upstream
	}
	return body, nil
}
