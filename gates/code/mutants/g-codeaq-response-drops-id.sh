#!/usr/bin/env sh
# MUTANT (G-CODEaq, D-21, 24CODE-P54) — reverts the tool-call response branch to the pre-D-21 read:
# `tc.ID` is parsed off the engine's reply and then discarded, so `agent.ToolCall.ID` stays empty.
# Both halves of the OUTGOING wire-building (g-codeaq-wire-drops-toolcallid.sh /
# -toolcalls-echo.sh) stay correct under this mutant -- the bug is one step earlier, on the READ
# side: there is no real id left anywhere in the transcript to echo, so the assistant's own
# tool_calls[0].id on the SECOND request comes back empty instead of "call_1". A real ship-able
# bug: a future edit to this response-parsing line (e.g. "simplify the ToolCall literal") drops the
# one new field D-21 added and keeps the two pre-existing ones.
#
# .gate: the wire-pairing round-trip test.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codeaq-response-drops-id.sh
set -eu

target=services/inference/ollama_code.go
if [ ! -f "${target}" ]; then
    echo "g-codeaq-response-drops-id: ${target} missing — D-21 unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = (
    '\t\treturn agent.Step{ToolCall: &agent.ToolCall{ID: tc.ID, Name: tc.Function.Name, '
    'Args: []byte(tc.Function.Arguments)}}, nil\n'
)
replacement = (
    '\t\treturn agent.Step{ToolCall: &agent.ToolCall{Name: tc.Function.Name, '
    'Args: []byte(tc.Function.Arguments)}}, nil // MUTANT g-codeaq-response-drops-id\n'
)
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeaq-response-drops-id: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codeaq-response-drops-id' "${target}" || { echo "g-codeaq-response-drops-id: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
