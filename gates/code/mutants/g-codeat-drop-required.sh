#!/usr/bin/env sh
# MUTANT (G-CODEat, D-17/D-C9, 24CODE-P47) — drops "path" from the "read" tool's frozen schema's
# "required" list (`services/codeagent/tools.go`'s `toolSchema` map), leaving "properties" untouched.
# A real ship-able regression: the engine is told the argument NAME but never told it is mandatory, so
# a model free to omit it reproduces the exact ambiguous `{}` call G-CODEau's own fixture scripts --
# this mutant proves G-CODEat catches that on the SCHEMA side, independent of G-CODEau catching it on
# the loop side.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codeat-drop-required.sh
set -eu

target=services/codeagent/tools.go
if [ ! -f "${target}" ]; then
    echo "g-codeat-drop-required: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '\t"read":      `{"type":"object","properties":{"path":{"type":"string"}},"required":["path"]}`,\n'
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeat-drop-required: anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
replacement = '\t"read":      `{"type":"object","properties":{"path":{"type":"string"}},"required":[]}`, // MUTANT g-codeat-drop-required\n'
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

[ "$(grep -cF 'MUTANT g-codeat-drop-required' "${target}")" = "1" ] || { echo "g-codeat-drop-required: expected 1 marker -- mutation did not fully apply" >&2; exit 1; }
exit 0
