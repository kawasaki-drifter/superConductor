#!/usr/bin/env bash
# verify.sh — scoped SPILL/STAGE re-measurement pass (prover-only, verification mode).
#
# Runs VERIFY-SPILL-STAGE.md N times. The prover re-measures ONE finding per pass and appends its
# classification (STALE-FIXED / REPRODUCIBLE / BLOCKED) to VERIFY-REPORT.md. The operator adjudicates every
# close from that report; this loop NEVER edits OPEN-FINDINGS.md, gates/, code, or docs. A per-pass guard
# enforces that: if the prover touches anything but VERIFY-REPORT.md, the run stops.
#
# Usage:  ./verify.sh 8      (bounded 1..12, like drive.sh)
set -uo pipefail
cd "$(dirname "$0")"

ROUNDS="${1:-0}"
if [ "$ROUNDS" -lt 1 ] || [ "$ROUNDS" -gt 12 ]; then
  echo "verify: pass a bounded round count 1..12, e.g. ./verify.sh 8" >&2
  exit 3
fi

SC_LOGDIR="${SC_LOGDIR:-$HOME/logs/superconductor}"
mkdir -p "$SC_LOGDIR"
SC_LOG="$SC_LOGDIR/verify-$(date +%Y%m%d-%H%M).log"
exec > >(tee -a "$SC_LOG") 2>&1
echo "verify: logging to $SC_LOG"

if [ -n "$(git status --porcelain)" ]; then
  echo "verify: working tree is dirty — commit or clean it first, so 'only VERIFY-REPORT.md changed' is a" >&2
  echo "        meaningful per-pass signal. Refusing to start." >&2
  exit 4
fi

n=0
while [ "$n" -lt "$ROUNDS" ]; do
  n=$((n+1))
  echo "=== verify pass $n/$ROUNDS ==============================================="
  cat VERIFY-SPILL-STAGE.md | claude -p --model sonnet --dangerously-skip-permissions 2>&1

  # The ONLY file the prover may touch is VERIFY-REPORT.md. Anything else is a constraint violation.
  dirty="$(git status --porcelain | grep -vE 'VERIFY-REPORT\.md$' || true)"
  if [ -n "$dirty" ]; then
    echo "verify: STOP — the prover touched something other than VERIFY-REPORT.md:" >&2
    echo "$dirty" >&2
    echo "verify: this violates verification-mode constraints. Not committing; repair by hand." >&2
    exit 5
  fi

  if [ -n "$(git status --porcelain)" ]; then
    git add VERIFY-REPORT.md
    git commit -q -m "verify: SPILL/STAGE re-measurement pass $n"
    echo "verify: committed pass $n"
  else
    echo "verify: pass $n added nothing (all findings classified, or the prover idled)"
  fi
done
echo "verify: done ($ROUNDS passes). Operator adjudicates closes from VERIFY-REPORT.md."
