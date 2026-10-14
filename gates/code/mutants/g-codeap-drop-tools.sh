#!/usr/bin/env sh
# MUTANT (G-CODEap, D-C7/24CODE-P46 ruling 5 — "drop `tools`") — removes the `Tools:` assignment from
# the codeChatRequest literal in ollamaCodeModel.Turn, so the outbound JSON body carries no live tool
# set at all (the field's zero value, a nil slice with no `omitempty` tag, marshals to
# `"tools":null`, not a populated array). A real ship-able regression: a refactor of Turn's marshal
# literal (e.g. reordering fields, or a merge that drops one line) silently returns the Code-bound
# path to exactly the pre-D-16 defect D-C7 was ruled against — the engine is never told it may call a
# tool, so every live session ends after one turn.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codeap-drop-tools.sh
set -eu

target=services/inference/ollama_code.go
if [ ! -f "${target}" ]; then
    echo "g-codeap-drop-tools: ${target} missing — D-16 unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '\t\tTools:           m.provider.tools,\n'
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeap-drop-tools: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, "\t\t// MUTANT g-codeap-drop-tools: Tools assignment removed\n", 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codeap-drop-tools' "${target}" || { echo "g-codeap-drop-tools: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
