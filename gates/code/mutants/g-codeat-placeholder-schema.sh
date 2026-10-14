#!/usr/bin/env sh
# MUTANT (G-CODEat, D-17/D-C9, 24CODE-P47) — replaces the real per-tool schema read back from the
# registry (`tools.Schema(name)`) with H-code-m's exact universal placeholder
# (`{"type":"object"}`), the pre-fix shape `24CODE-P47` was filed against. A real ship-able
# regression: the wire tool entry still carries a well-formed, non-empty "parameters" object (so the
# construction-time refusal G-CODEau/av do not touch stays silent), but every tool loses its argument
# names and required list, returning the engine to guessing `arguments:"{}"` exactly as the prover's
# pass 17 measured.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codeat-placeholder-schema.sh
set -eu

target=services/inference/ollama_code.go
if [ ! -f "${target}" ]; then
    echo "g-codeat-placeholder-schema: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '\t\t\t\tParameters:  schema,\n'
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeat-placeholder-schema: anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
replacement = '\t\t\t\tParameters:  agent.ToolSchema(`{"type":"object"}`), // MUTANT g-codeat-placeholder-schema\n'
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

[ "$(grep -cF 'MUTANT g-codeat-placeholder-schema' "${target}")" = "1" ] || { echo "g-codeat-placeholder-schema: expected 1 marker -- mutation did not fully apply" >&2; exit 1; }
exit 0
