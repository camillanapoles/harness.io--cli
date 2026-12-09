#!/usr/bin/env python3
# Copyright © 2026 Harness Inc.
# SPDX-License-Identifier: Apache-2.0
"""Print the commit sha from `harness get branch <repo>/<branch> -o json`.

Exists as a file rather than an inline heredoc because the inline version broke
the workflow YAML: a Python `try:` on its own line inside a block scalar is
indented the same as a mapping key, and YAML gave up at that column.

The CLI's branch payload has carried the sha under more than one key as the
spec evolved, so all known spellings are accepted and the first one found wins.
An empty line means "not found", which the caller must treat as a failure.
"""
import json
import sys


def sha_of(item):
    if not isinstance(item, dict):
        return ""
    for key in ("commit_sha", "sha", "commit_id"):
        v = item.get(key)
        if isinstance(v, str) and v:
            return v
    commit = item.get("commit")
    if isinstance(commit, dict):
        for key in ("sha", "commit_sha", "id"):
            v = commit.get(key)
            if isinstance(v, str) and v:
                return v
    return ""


def main():
    try:
        data = json.load(sys.stdin)
    except Exception:
        print("")
        return 1
    items = data if isinstance(data, list) else [data]
    for item in items:
        sha = sha_of(item)
        if sha:
            print(sha)
            return 0
    print("")
    return 1


if __name__ == "__main__":
    sys.exit(main())
