#!/bin/sh
# MUTANT (G-L3.1a) — the loop feeds the CALL ARGS back into the transcript, not the tool RESULT.
#
# The tool still runs through the registry (the handler fires), but the loop appends the raw args
# instead of what the tool returned — so the agent is blind to its tool's output. A real,
# shippable "I appended the call, forgot the result" bug. The gate's tool transforms its input
# ("HANDLED:"+args); with this mutation the next model turn sees "PAYLOAD", never "HANDLED:PAYLOAD".
# G-L3.1a must go RED (its second assertion: the transformed output must reach the next turn).
#
# Verified against CODE: the transcript must now carry string(tc.Args). Run from the repo root.
#
# It must red by EFFECT, not by a compile break: `err` is already declared in the loop body
# (`s, err := l.model.Turn(...)`), so dropping `result` must reassign with `=`, NOT `:=` — a `_, err :=`
# has no new variable on its left and fails to compile, which the runner rightly rejects as
# "gate did not execute" rather than a caught mutant (docs/04 #5: red-by-effect, never red-by-compile).
set -eu
f=services/agent/loop.go

perl -pi -e 's/result, err := l\.registry\.Invoke/_, err = l.registry.Invoke/' "$f"
perl -pi -e 's/Content: string\(result\)/Content: string(tc.Args)/' "$f"

if ! grep -q '_, err = l.registry.Invoke' "$f"; then
    echo "g-l31a: Invoke result was not dropped — mutation did not apply" >&2
    exit 1
fi
if ! grep -q 'Content: string(tc.Args)' "$f"; then
    echo "g-l31a: transcript was not switched to the raw args — mutation did not apply" >&2
    exit 1
fi
exit 0
