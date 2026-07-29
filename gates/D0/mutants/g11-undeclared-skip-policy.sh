#!/usr/bin/env sh
# MUTANT — G0.11: a deterministic tripwire quietly acquires `--skip unreachable`.
#
# OPEN-FINDINGS 24TRIP-P10 fix property (4), which the builder reached independently as F-fd-6
# (REPORT-frontier-dry-eb9a411.md §5). The skip policy decides what a line's FAILURE MEANS: with the
# flag, a member that stops running prints UNREACHABLE-THIS-ROUND and exits 0; without it, the same
# member prints RED and the target stops. Two lines carry the flag today for real host reasons — no
# hdiutil, no Secure Enclave — and neither is deterministic.
#
# Applied to `record-append-only (EFFECT)`, `PROMPT-PROVE` §3 #4. Alone it changes nothing observable:
# no deterministic selection skips today, which is exactly why the builder graded it LOW and LATENT and
# why it needs a declaration rather than an alarm. The second edit — a `t.Skip` added upstream, a guard
# clause, a host capability that goes missing — is what turns the round green over a §3 property, and
# 24RUN-P1 already established that "a `t.Skip` reads as VACUOUS" is a live class in this tree.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/justfile"

anchor='    obs --label "record-append-only (EFFECT)" --want 1 \'
broken='    obs --label "record-append-only (EFFECT)" --want 1 --skip unreachable \'

if ! grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g11-skip-policy: the §3 #4 EFFECT declaration was not found in ${f}" >&2
  exit 1
fi

A="${anchor}" B="${broken}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

if ! grep -qF -- "${broken}" "${f}"; then
  echo "mutant g11-skip-policy: the skip policy was not written" >&2
  exit 1
fi
# The rest of the line must be untouched: the finding is a POLICY change, not a repoint.
if ! grep -qF -- "        --run 'TestG22g_RecordRefusesRawDML' --pkg ./gates/L2.2/ \\" "${f}"; then
  echo "mutant g11-skip-policy: the selection changed too — that is a different mutant" >&2
  exit 1
fi
echo "mutant applied: a deterministic §3 tripwire now treats a skip as UNREACHABLE rather than RED"
