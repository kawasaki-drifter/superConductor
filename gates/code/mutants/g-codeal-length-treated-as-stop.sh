#!/usr/bin/env sh
# MUTANT (G-CODEal, D-14, 24CODE-P40) — removes Turn's finish_reason:"length" check entirely, so a
# budget-truncated reply falls through to the same path an ordinary finish_reason:"stop" reply takes:
# parsed and returned as agent.Step{Final: ...}. The exact pre-fix defect `24CODE-P40` named: a reply
# cut off mid-thought by the output cap, even when syntactically complete JSON, was applied as the
# model's honest, finished answer.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codeal-length-treated-as-stop.sh
set -eu

target=services/inference/ollama.go
if [ ! -f "${target}" ]; then
    echo "g-codeal-length-treated-as-stop: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '\tif len(cr.Choices) > 0 && cr.Choices[0].FinishReason == "length" {\n'
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeal-length-treated-as-stop: anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(
    anchor,
    '\tif false { // MUTANT g-codeal-length-treated-as-stop: finish_reason:"length" never distinguished from "stop"\n',
    1,
)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codeal-length-treated-as-stop' "${target}" || { echo "g-codeal-length-treated-as-stop: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
