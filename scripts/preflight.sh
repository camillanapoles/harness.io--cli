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
step() {
  local name="$1"; shift
  printf '\n\033[1m==> %s\033[0m\n' "$name"
  local start
  start=$(date +%s)
  if "$@"; then
    printf '    ok (%ss)\n' "$(( $(date +%s) - start ))"
  else
    printf '    \033[31mFAILED\033[0m (%ss)\n' "$(( $(date +%s) - start ))" >&2
    FAILED=1
  fi
}

# 1. Formatting. `gofmt -l` lists offending files without rewriting them, so the
#    developer sees exactly what CI would have said.
check_gofmt() {
  local bad
  bad=$(gofmt -l . 2>/dev/null | grep -v '^$' || true)
  if [ -n "$bad" ]; then
    echo "these files are not gofmt-clean:" >&2
    echo "$bad" | sed 's/^/    /' >&2
    echo "fix with: gofmt -w \$(gofmt -l .)" >&2
    return 1
  fi
  return 0
}

# 2. vet. Catches the shape of error CI reported as "imported and not used"
#    (the build break) plus printf and struct-tag mistakes.
check_vet() {
  go vet ./... 2>&1 | head -40
  return "${PIPESTATUS[0]}"
}

# 3. Build. An unused import is a build failure, and CI's lint job reports it as
#    a typecheck finding — worth catching with the compiler itself.
check_build() {
  go build ./... 2>&1 | head -40
  return "${PIPESTATUS[0]}"
}

step "gofmt" check_gofmt
step "go vet" check_vet
step "go build" check_build

if [ "$FULL" -eq 1 ]; then
  step "go test" go test ./... -count=1
fi

if [ "$FAILED" -ne 0 ]; then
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
