#!/usr/bin/env bash
# Copyright © 2026 Harness Inc.
# SPDX-License-Identifier: Apache-2.0
#
# Local gate that mirrors the BLOCKING checks in .github/workflows/pr.yml.
#
# Why this exists: the lint gate kept failing in CI, and each failure cost a
# full push + ~4 minutes of runner time to discover — for things a compiler and
# a formatter can answer in about two seconds here. The rule is now: the same
# checks run before the push, in the same order, and the push only happens if
# this exits 0.
#
# Order is by cost, so the most common mistakes surface first:
#   1. gofmt      (~1s)  formatting — the single most frequent CI failure
#   2. go vet     (~5s)  compile-level mistakes, dead code, shadowed errors
#   3. go build   —      the binary must assemble
#   4. go test    —      only with --full, because it is the slow one
#
# Exit codes: 0 all good, 1 something failed (details on stderr), 2 no Go toolchain.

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
# annotate turns one output line into a GitHub annotation. The job log service
# has repeatedly answered EOF in this repository, so an annotation is often the
# only way a failure is readable at all.
annotate() {
  local title="$1" line="$2"
  [ -n "${GITHUB_ACTIONS:-}" ] || return 0
  printf '::error title=%s::%s\n' "$title" "$(printf '%s' "$line" | sed -e 's/%/%25/g' -e 's/\r//g')"
}

step() {
  local name="$1"; shift
  printf '\n\033[1m==> %s\033[0m\n' "$name"
  local start out rc
  start=$(date +%s)
  out=$("$@" 2>&1); rc=$?
  printf '%s\n' "$out"
  if [ "$rc" -eq 0 ]; then
    printf '    ok (%ss)\n' "$(( $(date +%s) - start ))"
    [ -n "${GITHUB_ACTIONS:-}" ] && printf '::notice title=preflight %s::ok\n' "$name"
  else
    printf '    \033[31mFAILED\033[0m (%ss)\n' "$(( $(date +%s) - start ))" >&2
    # Surface the concrete lines, not just the step name: "preflight failed"
    # alone is what made the earlier CI failures undiagnosable.
    printf '%s\n' "$out" | grep -E '\.go:|not gofmt-clean|^/' | head -n 15 | while IFS= read -r l; do
      annotate "$name" "$l"
    done
    FAILED=1
  fi
}

# 1. Formatting. `gofmt -l` lists offending files without rewriting them, so the
#    developer sees exactly what CI would have said.
check_gofmt() {
  local bad
  bad=$(gofmt -l . 2>/dev/null | grep -v '^$' || true)
  if [ -n "$bad" ]; then
    echo "these files are not gofmt-clean:"
    echo "$bad" | sed 's/^/    /'
    echo "fix with: gofmt -w \$(gofmt -l .)"
    return 1
  fi
  return 0
}

# This repository has TWO Go modules: the CLI at the root and the har plugin
# under modules/har, which PR CI builds as well (go.sum and modules/har/go.sum
# are both cache inputs). `./...` from the root silently ignores the nested
# module, so vet and build have to visit each one explicitly — otherwise
# preflight says "clean" for a tree CI would reject.
MODULES="./ modules/har"

# 2. vet. Catches the shape of error CI reported as "imported and not used"
#    (the build break) plus printf and struct-tag mistakes.
check_vet() {
  local rc=0 m out
  for m in $MODULES; do
    echo "-- vet $m"
    # No pipe into head here on purpose: PIPESTATUS is per-shell, and inside a
    # subshell it refers to that subshell's pipelines — an earlier version wrote
    # `( cd ... && go vet | head; exit "${PIPESTATUS[0]}" )`, where PIPESTATUS
    # described the `cd`, so a failing vet reported success and the gate lied.
    out=$( cd "$m" && go vet ./... 2>&1 ); [ $? -eq 0 ] || rc=1
    printf '%s\n' "$out" | head -40
  done
  return $rc
}

# 3. Build. An unused import is a build failure, and CI's lint job reports it as
#    a typecheck finding — worth catching with the compiler itself.
check_build() {
  local rc=0 m out
  for m in $MODULES; do
    echo "-- build $m"
    out=$( cd "$m" && go build ./... 2>&1 ); [ $? -eq 0 ] || rc=1
    printf '%s\n' "$out" | head -40
  done
  return $rc
}

step "gofmt" check_gofmt
step "go vet" check_vet
step "go build" check_build

if [ "$FULL" -eq 1 ]; then
  step "go test" go test ./... -count=1
fi

if [ "$FAILED" -ne 0 ]; then
  # The summary is an annotation on purpose: this repository's job log endpoint
  # answers EOF, so anything only written to stdout is unreadable afterwards.
  [ -n "${GITHUB_ACTIONS:-}" ] && printf '::error title=preflight::FAILED — see the step marked FAILED above\n'
  cat >&2 <<'EOF'

preflight FAILED — do not push.
The blocking CI jobs (Lint, Specs, Unit tests) would fail on this tree.
EOF
  exit 1
fi

printf '\n\033[32mpreflight passed\033[0m — the blocking CI checks should pass.\n'
if [ "$FULL" -eq 0 ]; then
  echo "run 'scripts/preflight.sh --full' to include the unit test suite."
fi
