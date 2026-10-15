#!/usr/bin/env sh
# MUTANT (G-CODEaq, D-21, 24CODE-P54) — ollamaCodeModel.Turn stops propagating the outgoing
# ToolReply message's ToolCallID onto the wire chatMessage, so the follow-up request's "tool"
# entry carries an empty "tool_call_id" even though agent.Loop.Run recorded the real one. A real
# ship-able bug: dropping one field off a struct literal while refactoring the message-building
# loop (e.g. "simplify cm construction") -- everything else about the pairing (the assistant's own
# tool_calls echo) stays intact, isolating this mutant to the SECOND half of D-21's property.
#
# .gate: the wire-pairing round-trip test.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codeaq-wire-drops-toolcallid.sh
set -eu

target=services/inference/ollama_code.go
if [ ! -f "${target}" ]; then
    echo "g-codeaq-wire-drops-toolcallid: ${target} missing — D-21 unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '\t\tcm := chatMessage{Role: openAIRole(t.Role), Content: t.Content, ToolCallID: t.ToolCallID}\n'
replacement = (
    '\t\tcm := chatMessage{Role: openAIRole(t.Role), Content: t.Content} '
    '// MUTANT g-codeaq-wire-drops-toolcallid\n'
)
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeaq-wire-drops-toolcallid: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codeaq-wire-drops-toolcallid' "${target}" || { echo "g-codeaq-wire-drops-toolcallid: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
