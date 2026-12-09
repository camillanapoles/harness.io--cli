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
  return 1
}

# 1. Formatting. `gofmt -l` lists offending files without rewriting them.
check_gofmt() {
  local bad
  bad=$(gofmt -l . 2>&1)
  local rc=$?
  if [ -n "$bad" ]; then
    echo "these files are not gofmt-clean:"
    echo "$bad" | sed 's/^/    /'
    echo "fix with: gofmt -w \$(gofmt -l .)"
    return 1
  fi
  [ "$rc" -eq 0 ] && echo "all files formatted"
  return $rc
}

# This repository has TWO Go modules: the CLI at the root and the har plugin
# under modules/har, which PR CI builds too (go.sum and modules/har/go.sum are
# both cache inputs). `./...` from the root silently ignores the nested module,
# so vet and build visit each one explicitly.
MODULES="./ modules/har"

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

run_step() {
  local name="$1" fn="$2" start out rc
  start=$(date +%s)
  out=$("$fn" 2>&1)
  rc=$?
  report "$name" "$rc" "$out" "$start"
}

# 4. Tests. Opt-in: the suite is the slow one and CI already gates it after
#    lint, so it is not worth blocking a quick local iteration on.
check_test() {
  local rc=0 m sub src
  for m in $MODULES; do
    echo "-- test $m"
    sub=$( cd "$m" && go test ./... -count=1 2>&1 )
    src=$?
    printf '%s\n' "$sub"
    [ "$src" -eq 0 ] || rc=1
  done
  return $rc
}

run_step "gofmt" check_gofmt
run_step "go vet" check_vet
run_step "go build" check_build

if [ "$FULL" -eq 1 ]; then
  run_step "go test" check_test
fi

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
