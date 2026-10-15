#!/usr/bin/env sh
# MUTANT (G-CEVAL-f, D-14 item 3, 24CODE-P40) — removes the `reset_engine_after_timeout(model)` call
# from run_one_task's `if timed_out:` branch, so a timed-out task's dead generation keeps holding the
# appliance's single inference slot and nothing issues `ollama stop <tag>` before the next task starts.
# The exact gap run-1 lost its remaining 39 rows to.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code-eval/mutants/g-ceval-f-skip-reset.sh
set -eu

target=eval/code_bakeoff.py
if [ ! -f "${target}" ]; then
    echo "g-ceval-f-skip-reset: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = "        reset_engine_after_timeout(model)\n"
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-ceval-f-skip-reset: anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, "        pass  # MUTANT g-ceval-f-skip-reset: reset_engine_after_timeout never called\n", 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-ceval-f-skip-reset' "${target}" || { echo "g-ceval-f-skip-reset: marker absent — mutation did not apply" >&2; exit 1; }
python3 -c "import ast; ast.parse(open('${target}').read())" || { echo "g-ceval-f-skip-reset: mutated file is not valid Python" >&2; exit 1; }
exit 0
