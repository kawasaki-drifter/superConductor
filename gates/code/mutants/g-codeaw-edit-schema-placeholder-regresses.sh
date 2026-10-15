#!/usr/bin/env sh
# MUTANT (G-CODEaw, D-19, D-C10, 24CODE-P48) -- the `edit` tool's frozen nested `ops[]` item schema
# regresses back to the bare `{"type":"object"}` placeholder D-19 replaced: no `properties`, no
# `required`, no `op` enum. A real ship-able bug: a schema-table edit (e.g. someone "simplifying" the
# map literal, or a merge that reverts just this one entry) silently drops the nested item shape the
# model relies on to know an op needs `op`/`path`/`data` fields and that `op` is a closed vocabulary
# -- the exact hole D-17's own CONTRACT section named before D-19 closed it.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codeaw-edit-schema-placeholder-regresses.sh
set -eu

target=services/codeagent/tools.go
if [ ! -f "${target}" ]; then
    echo "g-codeaw-edit-schema-placeholder-regresses: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '\t"edit":      `{"type":"object","properties":{"ops":{"type":"array","items":{"type":"object","properties":{"op":{"type":"string","enum":["create","modify","delete"]},"path":{"type":"string"},"data":{"type":"string"}},"required":["op","path"],"description":"data is required for create/modify; omit only for delete. An absent data key is refused as an error; an explicit empty string truncates the file."}}},"required":["ops"]}`,\n'
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeaw-edit-schema-placeholder-regresses: anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
replacement = '\t"edit":      `{"type":"object","properties":{"ops":{"type":"array","items":{"type":"object"}}},"required":["ops"]}`, // MUTANT g-codeaw-edit-schema-placeholder-regresses\n'
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

[ "$(grep -cF 'MUTANT g-codeaw-edit-schema-placeholder-regresses' "${target}")" = "1" ] || { echo "g-codeaw-edit-schema-placeholder-regresses: expected 1 marker -- mutation did not fully apply" >&2; exit 1; }
exit 0
