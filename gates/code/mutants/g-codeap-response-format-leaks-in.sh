#!/usr/bin/env sh
# MUTANT (G-CODEap, D-C7/24CODE-P46 ruling 5 — "leave `response_format` in") — adds a
# `response_format` field to codeChatRequest and populates it on every Code-bound Turn, exactly the
# ask/report path's own `ResponseFormat: map[string]any{"type": "json_schema", ...}` literal
# (ollama.go). A real ship-able regression: a future merge that shares more of ollama.go's chatRequest
# shape with codeChatRequest (the two structs already carry near-identical D-14/D-15 fields) copies this
# field across too, and the engine is sent conflicting instructions — "answer via a tool call" (tools)
# and "answer as this fixed claims-JSON shape" (response_format) — on the same request.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codeap-response-format-leaks-in.sh
set -eu

target=services/inference/ollama_code.go
if [ ! -f "${target}" ]; then
    echo "g-codeap-response-format-leaks-in: ${target} missing — D-16 unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
field_anchor = '\tToolChoice      string        `json:"tool_choice"`\n}'
# Re-anchored 24CODE-P66 (reviewer round r87): D-C15 (G-CODEbk) changed the construction site from a
# direct `json.Marshal(codeChatRequest{...})` literal to `chatReq := codeChatRequest{...}` (a plain
# struct-literal close, "\n\t}", not the marshal call's own "\n\t})") so the noTools override below it
# can mutate the field afterward. The mutation's own intent — a response_format field leaking into the
# struct AND being populated at construction — is unchanged.
literal_anchor = '\t\tToolChoice:      "auto",\n\t}\n'
with open(path) as f:
    src = f.read()
if src.count(field_anchor) != 1:
    print("g-codeap-response-format-leaks-in: field anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
if src.count(literal_anchor) != 1:
    print("g-codeap-response-format-leaks-in: literal anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(
    field_anchor,
    '\tToolChoice      string        `json:"tool_choice"`\n'
    '\tResponseFormat  map[string]any `json:"response_format"` // MUTANT g-codeap-response-format-leaks-in\n}',
    1,
)
src = src.replace(
    literal_anchor,
    '\t\tToolChoice:      "auto",\n'
    '\t\tResponseFormat:  map[string]any{"type": "json_schema"}, // MUTANT g-codeap-response-format-leaks-in\n\t}\n',
    1,
)
with open(path, "w") as f:
    f.write(src)
PYEOF

[ "$(grep -cF 'MUTANT g-codeap-response-format-leaks-in' "${target}")" = "2" ] || { echo "g-codeap-response-format-leaks-in: expected 2 markers (field + literal) — mutation did not fully apply" >&2; exit 1; }
exit 0
