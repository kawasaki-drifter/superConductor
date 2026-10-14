#!/usr/bin/env sh
# MUTANT (G-CEVAL-g, D-C11 item 2, 24CODE-P50) -- reverts run_one_task's close condition from
# `if workspace_opened:` back to the PRE-FIX `if session_id:`. This is the exact run-2 defect, not an
# adjacent one: before this round's fix, the session was only ever closed when the task's own terminal
# `result` had named one, so any task whose result never arrived (a watchdog-cut SSE read, a non-200 at
# the task POST, an `error` SSE event) left the session open and the NEXT task's own workspace POST
# found it still there, refused, with nothing naming it in `supersedes` -- exactly run-2's 0/8 shape.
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
anchor = "    if workspace_opened:\n        close_session_id = session_id\n"
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-ceval-g-close-only-if-session-id: anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
replacement = (
    "    if session_id:  # MUTANT g-ceval-g-close-only-if-session-id: pre-fix condition restored\n"
    "        close_session_id = session_id\n"
)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-ceval-g-close-only-if-session-id' "${target}" || { echo "g-ceval-g-close-only-if-session-id: marker absent — mutation did not apply" >&2; exit 1; }
python3 -c "import ast; ast.parse(open('${target}').read())" || { echo "g-ceval-g-close-only-if-session-id: mutated file is not valid Python" >&2; exit 1; }
exit 0
