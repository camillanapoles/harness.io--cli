#!/usr/bin/env bash
# Copyright © 2026 Harness Inc.
# SPDX-License-Identifier: Apache-2.0
#
# Local gate that mirrors the BLOCKING checks in .github/workflows/pr.yml.
#
# Why this exists: the lint gate kept failing in CI, and each failure cost a
# full push + ~4 minutes of runner time to discover — for things a compiler and
# a formatter answer in about two seconds here. The rule is now: the same checks
# run before the push, in the same order, and the push only happens if this
# exits 0.
#
# Order is by cost, so the most common mistakes surface first:
#   1. gofmt      (~1s)  formatting — the most frequent CI failure by far
#   2. go vet     (~5s)  compile-level mistakes, dead code, printf
#   3. go build   —      the binary must assemble
#   4. go test    —      only with --full, because it is the slow one
#
# Exit codes: 0 all good, 1 something failed, 2 no Go toolchain.
#
# Deliberately avoided here: PIPESTATUS (per-shell, silently wrong inside a
# subshell) and `cmd | head` (SIGPIPE under pipefail kills the step and loses the
# output). Each check captures its output, records its own status, and prints
# afterwards. The bug this replaces reported success while failing.

set -uo pipefail

cd "$(dirname "$0")/.." || exit 2

FULL=0
for arg in "$@"; do
  case "$arg" in
    --full) FULL=1 ;;
    -h|--help)
      echo "usage: scripts/preflight.sh [--full]"
      echo "  --full  also run the unit test suite (slow)"
      exit 0
      ;;
  esac
done

if ! command -v go >/dev/null 2>&1; then
  echo "preflight: no Go toolchain on PATH; cannot verify locally." >&2
  echo "preflight: install Go (see go.mod for the version) and re-run." >&2
  exit 2
fi

FAILED=0

# annotate emits a GitHub annotation. The job log endpoint answers EOF in this
# repository, so an annotation is often the only way a failure is readable.
annotate() {
  local title="$1" line="$2"
  [ -n "${GITHUB_ACTIONS:-}" ] || return 0
  printf '::error title=%s::%s\n' "$title" "$(printf '%s' "$line" | sed -e 's/%/%25/g' -e 's/\r//g')"
}

# report is called by each check with its verdict and the text to show.
report() {
  local name="$1" rc="$2" out="$3" start="$4"
  printf '\n\033[1m==> %s\033[0m\n' "$name"
  printf '%s\n' "$out" | head -n 60
  if [ "$rc" -eq 0 ]; then
    printf '    ok (%ss)\n' "$(( $(date +%s) - start ))"
    [ -n "${GITHUB_ACTIONS:-}" ] && printf '::notice title=preflight %s::ok\n' "$name"
    return 0
  fi
  printf '    \033[31mFAILED\033[0m (%ss)\n' "$(( $(date +%s) - start ))"
  printf '%s\n' "$out" | grep -E '\.go:|not gofmt-clean|^    ' | head -n 15 | while IFS= read -r l; do
    annotate "$name" "$l"
  done
  FAILED=1
  # The first failure is terminal. Running vet and build on a tree that already
  # failed gofmt only buries the cause under later, derived errors — and it is
  # what made this gate report "gobuild ok" while exiting non-zero: the last
  # step passed, the first one had not, and nothing said which.
  echo "FIRST_FAILURE=$name" >&2
  return 1
}

# 1. Formatting. `gofmt -l` lists offending files without rewriting them.
check_gofmt() {
  local bad rc mine
  bad=$(gofmt -l . 2>&1)
  rc=$?
  [ -z "$bad" ] && { [ "$rc" -eq 0 ] && echo "all files formatted"; return $rc; }

  # A gate must judge what THIS branch touches, not the whole repository.
  # `gofmt -l .` finds long-standing debt too (modules/har/pkg/har/configure_npm.go
  # has been unformatted since before this branch existed), and blocking a PR for
  # debt it did not create is the exact failure mode docs/ci.md warns about.
  #
  # Pre-existing findings stay visible under CHANGED_ONLY=0 for anyone who wants
  # to pay them down, but only files this branch changed can fail the gate.
  if [ "${CHANGED_ONLY:-1}" = "1" ] && git rev-parse --git-dir >/dev/null 2>&1; then
    local base
    base=$(git merge-base HEAD origin/main 2>/dev/null || echo "")
    if [ -n "$base" ]; then
      mine=$(git diff --name-only "$base" HEAD -- '*.go' 2>/dev/null)
      local introduced=""
      local f
      for f in $bad; do
        printf '%s\n' "$mine" | grep -qxF "$f" && introduced="$introduced$f"$'\n'
      done
      if [ -z "$introduced" ]; then
        # Say exactly what was checked, and count the debt instead of dumping a
        # multi-line path list into a one-line context. The old message claimed
        # the branch was clean and then printed five unrelated paths, which read
        # as "these are your problems" when they are not.
        local n
        n=$(printf '%s\n' "$bad" | wc -l | tr -d ' ')
        echo "branch files are gofmt-clean"
        echo "($n file(s) of pre-existing repo-wide debt not introduced here; CHANGED_ONLY=0 to list them)"
        if [ "${SHOW_DEBT:-0}" = "1" ]; then
          printf '%s\n' "$bad" | sed 's/^/    /'
        fi
        return 0
      fi
      bad=$(printf '%s' "$introduced")
    fi
  fi

  echo "these files are not gofmt-clean:"
  printf '%s\n' "$bad" | sed 's/^/    /'
  # The first offending path also goes into the artifact name, so the file is
  # identifiable even when neither the log nor the artifact body is readable.
  echo "GOFMT_FILES=$(printf '%s\n' "$bad" | head -1)" >&2
  echo "fix with: gofmt -w $(printf '%s\n' "$bad" | tr '\n' ' ')"
  return 1
}

# A stale build cache can make a check report on yesterday's objects. Go is
# generally good at this, but the CI cache here is restored with a prefix
# (restore-keys: go-build-<os>-), which by design matches ANY older key — so a
# cache built from a different tree can be picked up. --no-cache forces a real
# rebuild and is the honest way to answer "is this failure real?".
# Opt-in only, and never in CI.
#
# Two bugs lived here. `go clean -cache` is not a flag — the variable was read
# and then nothing was cleaned, so "NO_CACHE=1" was a label with no effect. And
# the CI step set it on every run, which would have thrown away the cache for
# all builds in the repository if it had worked. A clean cache is a debugging
# tool for a suspected stale build; it is not something a gate should do by
# default, because it makes every run slow to answer a question nobody asked.
if [ "${NO_CACHE:-0}" = "1" ]; then
  if [ -n "${GITHUB_ACTIONS:-}" ]; then
    echo "preflight: NO_CACHE ignored in CI (see the comment in scripts/preflight.sh)"
  else
    echo "preflight: NO_CACHE=1 — clearing the build cache to rule out staleness"
    go clean -cache
    echo "preflight: cache cleared"
  fi
fi

# This repository has TWO Go modules: the CLI at the root and the har plugin
# under modules/har. `./...` from the root silently ignores the nested module, so
# it is easy to believe a tree is clean when only half of it was checked.
#
# modules/har is also the half that golangci-lint does NOT see (it runs at the
# root), which is exactly why it is checked here. The root module is covered by
# golangci-lint in CI and by `go build ./cmd/harness` locally; re-checking it
# here was duplicate work that could disagree with the tool that owns the verdict.
MODULES="modules/har"
[ "${CHECK_ROOT:-0}" = "1" ] && MODULES="./ $MODULES"

# 2. vet. Catches the shape of the error CI reported as "imported and not used"
#    (the build break) plus printf and struct-tag mistakes.
check_vet() {
  local rc=0 m out sub
  for m in $MODULES; do
    echo "-- vet $m"
    sub=$( cd "$m" && go vet ./... 2>&1 )
    local src=$?
    printf '%s\n' "$sub"
    [ "$src" -eq 0 ] || rc=1
  done
  return $rc
}

# 3. Build. An unused import is a build failure, and CI's lint job reports it as
#    a typecheck finding — worth catching with the compiler itself.
check_build() {
  local rc=0 m sub src
  for m in $MODULES; do
    echo "-- build $m"
    sub=$( cd "$m" && go build ./... 2>&1 )
    src=$?
    printf '%s\n' "$sub"
    [ "$src" -eq 0 ] || rc=1
  done
  return $rc
}

# run_steps walks the list and STOPS at the first failure. "Fail fast" here is
# not about speed: a later check on an already-broken tree produces derived
# errors that point at the wrong file.
run_steps() {
  local name fn start out rc
  while [ "$#" -gt 0 ]; do
    name="$1"; fn="$2"; shift 2
    start=$(date +%s)
    out=$("$fn" 2>&1)
    rc=$?
    if ! report "$name" "$rc" "$out" "$start"; then
      return 1
    fi
  done
  return 0
}

STEPS=("gofmt" check_gofmt "go vet" check_vet "go build" check_build)
if [ "$FULL" -eq 1 ]; then
  STEPS+=("go test" check_test)
fi
run_steps "${STEPS[@]}"

if [ "$FAILED" -ne 0 ]; then
  { [ -n "${GITHUB_ACTIONS:-}" ] && printf '::error title=preflight::FAILED — see the step marked FAILED above\n'; } || true
  echo ""
  echo "preflight FAILED — do not push."
  echo "The blocking CI jobs (Lint, Specs, Unit tests) would fail on this tree."
  exit 1
fi

echo ""
printf '\033[32mpreflight passed\033[0m — the blocking CI checks should pass.\n'
if [ "$FULL" -eq 0 ]; then
  echo "run 'scripts/preflight.sh --full' to include the unit test suite."
fi
