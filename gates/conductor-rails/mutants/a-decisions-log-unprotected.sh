#!/usr/bin/env sh
# MUTANT (G-RAIL-a — THE MEASURED DEFECT UNDONE, D-19). Drops the `decisions-log` clause from
# `reason()` in `scripts/hooks/guard-paths.sh`, reverting to exactly the pre-fix state D-19 found:
# `ops/conductor/decisions-log.md` is an ordinary markdown file to the path guard, so any non-adjudicator
# conductor role (builder, prover, reviewer, auditor) can `Write`/`Edit`/`MultiEdit`/`NotebookEdit` it —
# the gap `24CONF-P21` exploited when a builder-role session wrote a fully-formed adjudicator ruling
# straight into the ledger. The CONTRACT (§1) and the toolPaths/forbidden() table in
# `g_rail_a_tools_test.go` are untouched; only the hook's own rule is undone, the same shape as
# `a-notebookedit-unguarded`: the file most reviewers would read looks right, and the gap is in what one
# specific clause fails to cover.
#
# MEASURED, NOT PREDICTED (tree pinned to the commit this mutant ships with):
#   TestGRail_a_WriteToolsPerRoleAndZone — RED: every (role != adjudicator, operator) cell for
#     `ops/conductor/decisions-log.md`, every spelling, every write tool, reports blocked=false, want=true.
#   TestGRail_a_CaseFoldedSpellings — RED: the two decisions-log case-folded cells (`reviewer`/`auditor`).
#   TestGRail_a_OverrideIsTheOnlyBypass — unaffected: it does not exercise decisions-log.md.
#   TestGRail_b/c/d/e — unaffected: none dispatch through the Write/Edit/NotebookEdit matcher.
set -eu
s=scripts/hooks/guard-paths.sh

nold="$(grep -c -F -- 'if rel == "ops/conductor/decisions-log.md" and role != "adjudicator":' "${s}" || true)"
if [ "${nold}" -ne 1 ]; then
    echo "a-decisions-log-unprotected: expected exactly one decisions-log clause in ${s}; found ${nold}." >&2
    echo "        Re-author this mutant." >&2
    exit 1
fi

python3 - "${s}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path, encoding="utf-8") as f:
    s = f.read()
old = '    if rel == "ops/conductor/decisions-log.md" and role != "adjudicator":\n        return "decisions-log"\n'
assert s.count(old) == 1, "decisions-log clause not found exactly once"
s = s.replace(old, "", 1)
with open(path, "w", encoding="utf-8") as f:
    f.write(s)
PYEOF

if grep -q -F -- 'if rel == "ops/conductor/decisions-log.md" and role != "adjudicator":' "${s}"; then
    echo "a-decisions-log-unprotected: the reason() clause still present in ${s} — mutation did not apply." >&2
    exit 1
fi
# MESSAGES/message() still name "decisions-log" (the unreachable dict entry/branch) — that is expected and
# harmless: with the reason() clause gone, reason() never returns "decisions-log", so neither is exercised.
