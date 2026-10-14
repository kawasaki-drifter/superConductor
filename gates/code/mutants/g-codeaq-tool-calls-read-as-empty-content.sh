#!/usr/bin/env sh
# MUTANT (G-CODEaq, D-C7/24CODE-P46 ruling 5 — "treat `tool_calls` as empty content") — guards the
# tool-call branch on `choice.Message.Content != ""` as well as a non-empty `ToolCalls` slice. A real
# engine's tool-call reply carries empty `content` alongside a populated `tool_calls` array (the exact
# shape G-CODEaq's fixture sends, and the shape D-C7's own prose names: "stray content alongside it is
# never misread as a finished answer" — this mutant is the inverse failure, reading the ABSENCE of
# content as reason to ignore a present tool_calls array). The reply then falls through to the
# finish_reason switch, which has no case for "tool_calls" with no tool call recognized, so Turn
# returns a Turn error instead of an agent.Step{ToolCall} — a real ship-able regression a reviewer of
# the branch order could easily introduce by reading "empty content" as "nothing to do here".
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codeaq-tool-calls-read-as-empty-content.sh
set -eu

target=services/inference/ollama_code.go
if [ ! -f "${target}" ]; then
    echo "g-codeaq-tool-calls-read-as-empty-content: ${target} missing — D-16 unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '\tif len(choice.Message.ToolCalls) > 0 {\n'
replacement = (
    '\tif choice.Message.Content != "" && len(choice.Message.ToolCalls) > 0 { '
    '// MUTANT g-codeaq-tool-calls-read-as-empty-content\n'
)
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeaq-tool-calls-read-as-empty-content: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codeaq-tool-calls-read-as-empty-content' "${target}" || { echo "g-codeaq-tool-calls-read-as-empty-content: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
