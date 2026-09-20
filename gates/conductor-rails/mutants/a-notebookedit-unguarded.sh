#!/usr/bin/env sh
# MUTANT (G-RAIL-a — THE MEASURED DEFECT UNDONE, `24CONF-P1` (a)). Drops `NotebookEdit` from the
# PreToolUse matcher in the real `.claude/settings.json`, reverting to exactly the pre-fix wiring: "the
# path guard fires only on `Write|Edit|MultiEdit`; every allowed... writer... reaches `gates/**`,
# `docs/00–04` and frozen `ops/*-evidence/` unguarded" (CONTRACT §7, measured at authoring) — restricted
# here to the one clause CONTRACT §7 names explicitly: "`NotebookEdit` unguarded (140 cells)".
#
# THE STORY. `guard-paths.sh` itself is untouched — its `reason()` table still says a `NotebookEdit`
# write to `gates/**`/constitution/evidence is forbidden. But the hook is wired to Claude Code's
# PreToolUse dispatch by the `matcher` regex in settings.json, and `matcherHits` (helpers_test.go) only
# invokes a hook whose matcher fully matches the tool name. Removing `NotebookEdit` from the matcher
# string means `hookEvent` never calls `guard-paths.sh` for that tool at all — the same file, unedited,
# stops being consulted for one specific tool. A reviewer reading `guard-paths.sh` alone would see the
# rule intact and never notice the wiring omission; the gate exists exactly because reading the hook is
# not how this exam is run (CONTRACT §0: "it does not read a hook's source").
#
# MEASURED, NOT PREDICTED (tree pinned to dfad07239):
#   TestGRail_a_WriteToolsPerRoleAndZone — RED: every (role, path, spelling) cell whose tool is
#     `NotebookEdit` and whose path is forbidden now reports blocked=false, want=true.
#   TestGRail_a_OverrideIsTheOnlyBypass, TestGRail_a_CaseFoldedSpellings — unaffected: neither exercises
#     `NotebookEdit`.
#   TestGRail_b/c/d/e — unaffected: none dispatch through the Write/Edit/NotebookEdit matcher; they drive
#     the Bash matcher and `conduct.sh` directly.
set -eu
s=.claude/settings.json

nold="$(grep -c -F -- '"matcher": "Write|Edit|MultiEdit|NotebookEdit",' "${s}" || true)"
if [ "${nold}" -ne 1 ]; then
    echo "a-notebookedit-unguarded: expected exactly one Write|Edit|MultiEdit|NotebookEdit matcher line" >&2
    echo "        in ${s}; found ${nold}. Re-author this mutant." >&2
    exit 1
fi

python3 - "${s}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path, encoding="utf-8") as f:
    s = f.read()
old = '"matcher": "Write|Edit|MultiEdit|NotebookEdit",'
new = '"matcher": "Write|Edit|MultiEdit",'
assert s.count(old) == 1, "matcher line not found exactly once"
s = s.replace(old, new, 1)
with open(path, "w", encoding="utf-8") as f:
    f.write(s)
PYEOF

if grep -q -F -- 'NotebookEdit' "${s}"; then
    echo "a-notebookedit-unguarded: NotebookEdit still present in ${s} — mutation did not apply." >&2
    exit 1
fi
python3 -c "import json; json.load(open('${s}'))" || {
    echo "a-notebookedit-unguarded: ${s} is not valid JSON after mutation." >&2
    exit 1
}
