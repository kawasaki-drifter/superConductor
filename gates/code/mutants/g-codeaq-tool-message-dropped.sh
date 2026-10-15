#!/usr/bin/env sh
# MUTANT (G-CODEaq, D-C7/24CODE-P46 ruling 5 — "drop the tool message") — removes openAIRole's
# `agent.ToolReply -> "tool"` branch (D-16's own addition, ollama.go), so a ToolReply transcript entry
# falls through to the `default: return "user"` case instead. The follow-up request still carries an
# entry with the tool's result as content, but mislabeled as the OPERATOR's own words rather than the
# tool's — the engine is never told what role that content actually has, which is the same blindness
# D-C7 named ("the engine is never told what the tool it asked to call actually returned") by a
# different mechanism than literally omitting the message. A real ship-able regression: a refactor of
# openAIRole's switch (e.g. collapsing cases, or a bad merge with the ask/report path which has no
# ToolReply case at all) drops this one arm silently — nothing else in this tree's build would catch it,
# since the message count and ordering are both unchanged.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codeaq-tool-message-dropped.sh
set -eu

target=services/inference/ollama.go
if [ ! -f "${target}" ]; then
    echo "g-codeaq-tool-message-dropped: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '\tcase agent.ToolReply:\n\t\treturn "tool"\n'
replacement = '\t// MUTANT g-codeaq-tool-message-dropped: agent.ToolReply case removed, falls to default "user"\n'
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeaq-tool-message-dropped: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codeaq-tool-message-dropped' "${target}" || { echo "g-codeaq-tool-message-dropped: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
