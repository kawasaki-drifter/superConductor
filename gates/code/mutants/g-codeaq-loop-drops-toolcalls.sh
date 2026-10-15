#!/usr/bin/env sh
# MUTANT (G-CODEaq, D-21, 24CODE-P54) — reverts Loop.Run's tool-exchange recording to the exact
# pre-fix shape the finding named: a bare "tool_call:<name>" string on the Assistant turn, no
# ToolCalls array, no ToolCallID on the ToolReply. This is not a synthetic deletion — it is the
# literal regression that produced 0/120 served bake-off rows converging (gpt-oss:20b, gemma4:26b
# re-issuing their first tool call every turn, OPEN-FINDINGS.md 24CODE-P54).
#
# A real ship-able bug: a future refactor of this loop (e.g. "simplify the transcript entries")
# reverting to a plain Content string, exactly as the pre-D-21 code read.
#
# .gate: the wire-pairing round-trip test, the one gate this property's fix exists for.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codeaq-loop-drops-toolcalls.sh
set -eu

target=services/agent/loop.go
if [ ! -f "${target}" ]; then
    echo "g-codeaq-loop-drops-toolcalls: ${target} missing — unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''		transcript = append(transcript,
			Message{Role: Assistant, ToolCalls: []ToolCall{*tc}},
			Message{Role: ToolReply, Content: reply, ToolCallID: tc.ID},
		)'''
replacement = '''		transcript = append(transcript, // MUTANT g-codeaq-loop-drops-toolcalls: reverts to the pre-D-21 bare string.
			Message{Role: Assistant, Content: fmt.Sprintf("tool_call:%s", tc.Name)},
			Message{Role: ToolReply, Content: reply},
		)'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeaq-loop-drops-toolcalls: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codeaq-loop-drops-toolcalls' "${target}" || { echo "g-codeaq-loop-drops-toolcalls: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
