#!/usr/bin/env sh
# MUTANT (G-CODEan, D-15/D-C6, 24CODE-P44) — removes the Options field from both chatRequest's type
# definition and Turn's literal, so the outbound JSON body carries no "options" object and no num_ctx
# key anywhere — the exact pre-fix shape `24CODE-P44` was filed against. A real ship-able regression:
# C11's model review names an explicit context window a requirement, not tuning, because the runtime
# default silently truncates an agent's transcript; dropping the field returns every real Turn call to
# whatever Ollama's own unset default is, with no error anywhere else in this tree able to see it.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codean-drop-num-ctx.sh
set -eu

target=services/inference/ollama.go
if [ ! -f "${target}" ]; then
    echo "g-codean-drop-num-ctx: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
field_anchor = '\tOptions        chatOptions    `json:"options"`\n'   # re-anchored 2026-10-15 (D-C16 merge: gofmt realigned the struct)
literal_anchor = '\t\tOptions:         chatOptions{NumCtx: turnContextWindow},\n'
with open(path) as f:
    src = f.read()
if src.count(field_anchor) != 1:
    print("g-codean-drop-num-ctx: field anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
if src.count(literal_anchor) != 1:
    print("g-codean-drop-num-ctx: literal anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(field_anchor, "\t// MUTANT g-codean-drop-num-ctx: Options field removed\n", 1)
src = src.replace(literal_anchor, "\t\t// MUTANT g-codean-drop-num-ctx: Options literal removed\n", 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

[ "$(grep -cF 'MUTANT g-codean-drop-num-ctx' "${target}")" = "2" ] || { echo "g-codean-drop-num-ctx: expected 2 markers (field + literal) — mutation did not fully apply" >&2; exit 1; }
exit 0
