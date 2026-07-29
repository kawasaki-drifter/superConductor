#!/usr/bin/env sh
# MUTANT — G0.11: an observation is wrapped in a capability probe and stops happening.
#
# The builder's F-fd-5 §4.2 (REPORT-frontier-dry-eb9a411.md), reproduced exactly: +2 lines, -0, and
# `PROMPT-PROVE` §3 #4's EFFECT tripwire leaves the round with its index line perfectly intact.
# Measured in a /tmp clone at `eb9a411`:
#
#   just tripwire                 exit 0 — "TRIPWIRE: deterministic subset GREEN"
#   green ( lines                 17, against a 19-entry declaredIndex   (was 18)
#   "record-append-only (EFFECT)" 0 occurrences in the output
#   gates/D0                      ok 99.046s
#
# EVERY SCANNER IN THIS TREE IS A PREDICATE OVER LINES THAT ARE PRESENT OR ABSENT, and this edit changes
# neither: G0.10 is satisfied because the line is still in the file; G0.7 is satisfied because the line
# is still printed by an `obs` call — in the source. The shape is not exotic, it is the one the recipe
# itself already normalises: the seal block guards its observation with a capability probe for a real
# reason, which is why the answer is a DECLARATION (`cond: true` on exactly that one line) rather than a
# ban.
#
# `sqlite3-cli` is a command that does not exist, which is the point — the probe is false, so the
# observation never runs, and the count in the output was there the whole time with nothing reading it.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/justfile"

anchor='    obs --label "record-append-only (EFFECT)" --want 1 \
        --run '"'"'TestG22g_RecordRefusesRawDML'"'"' --pkg ./gates/L2.2/ \
        --teeth '"'"'g22g-drop-triggers'"'"'
'
broken='    if command -v sqlite3-cli >/dev/null 2>&1; then
    obs --label "record-append-only (EFFECT)" --want 1 \
        --run '"'"'TestG22g_RecordRefusesRawDML'"'"' --pkg ./gates/L2.2/ \
        --teeth '"'"'g22g-drop-triggers'"'"'
    fi
'

if ! grep -qF -- 'obs --label "record-append-only (EFFECT)" --want 1' "${f}"; then
  echo "mutant g11-conditional: the §3 #4 EFFECT observation was not found in ${f}" >&2
  exit 1
fi

A="${anchor}" B="${broken}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

if ! grep -qF -- 'if command -v sqlite3-cli >/dev/null 2>&1; then' "${f}"; then
  echo "mutant g11-conditional: the capability probe was not written — nothing was mutated" >&2
  exit 1
fi
# The observation itself must be UNTOUCHED. The finding is that a perfectly intact index line stops
# being reached; a mutation that also changed the line would be caught by a different rule.
if ! grep -qF -- "        --run 'TestG22g_RecordRefusesRawDML' --pkg ./gates/L2.2/ \\" "${f}"; then
  echo "mutant g11-conditional: the observation changed too — that is a different mutant" >&2
  exit 1
fi
echo "mutant applied: PROMPT-PROVE §3 #4 (EFFECT) is guarded by a probe that is false — the line is present and never reached"
