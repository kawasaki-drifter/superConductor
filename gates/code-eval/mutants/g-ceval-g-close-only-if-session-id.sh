#!/usr/bin/env sh
# MUTANT (G-CEVAL-g, D-C11 item 2, 24CODE-P50) -- reverts BOTH halves of this round's close/retry fix
# in run_one_task: the close condition from `if workspace_opened:` back to the PRE-FIX
# `if session_id:`, AND disables the belt-and-suspenders supersedes-retry (CONTRACT.md §1's own HOLE
# note) that the SAME commit also added.
#
# MEASURED, not assumed (gates/README.md / docs/03 discipline): reverting ONLY the close condition,
# alone, measured VACUOUS -- the retry (triggered by the 422-with-no-named-refusal-code shape
# errCodeSessionMismatch produces) silently catches the follow-up task's workspace POST and the gate
# stays green, because that retry is reachable in exactly this scenario, not the "unreachable through
# this driver's own normal flow" HOLE the CONTRACT/REPORT both called it. Reverting ONLY the retry,
# alone (close fix left intact), measured GREEN as expected -- the primary close fix alone is
# sufficient and the retry is a genuine backstop under ordinary operation, not covering a hole in it.
# Only the COMBINED revert (both halves gone, i.e. this round's fix entirely absent) reproduces run-2's
# actual historical state and goes RED for the right reason. See CONTRACT.md §4's G-CEVAL-g entry and
# REVIEW-CODE-r72.md for the full measurement.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code-eval/mutants/g-ceval-g-close-only-if-session-id.sh
set -eu

target=eval/code_bakeoff.py
if [ ! -f "${target}" ]; then
    echo "g-ceval-g-close-only-if-session-id: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path) as f:
    src = f.read()

retry_anchor = '        if ws_status == 422 and not (ws_body or {}).get("refusal"):'
if src.count(retry_anchor) != 1:
    print("g-ceval-g-close-only-if-session-id: retry anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(
    retry_anchor,
    '        if False and ws_status == 422 and not (ws_body or {}).get("refusal"):  '
    '# MUTANT g-ceval-g-close-only-if-session-id: supersedes retry disabled',
    1,
)

close_anchor = "    if workspace_opened:\n        close_session_id = session_id\n"
if src.count(close_anchor) != 1:
    print("g-ceval-g-close-only-if-session-id: close anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(
    close_anchor,
    "    if session_id:  # MUTANT g-ceval-g-close-only-if-session-id: pre-fix condition restored\n"
    "        close_session_id = session_id\n",
    1,
)

with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-ceval-g-close-only-if-session-id' "${target}" || { echo "g-ceval-g-close-only-if-session-id: marker absent — mutation did not apply" >&2; exit 1; }
[ "$(grep -cF 'MUTANT g-ceval-g-close-only-if-session-id' "${target}")" -eq 2 ] || { echo "g-ceval-g-close-only-if-session-id: expected both markers, found a different count — rotted or partially applied" >&2; exit 1; }
python3 -c "import ast; ast.parse(open('${target}').read())" || { echo "g-ceval-g-close-only-if-session-id: mutated file is not valid Python" >&2; exit 1; }
exit 0
