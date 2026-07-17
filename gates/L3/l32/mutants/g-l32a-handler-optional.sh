#!/bin/sh
# MUTANT (G-L3.2a) — make the tool handler OPTIONAL (variadic), reopening the name-only door.
#
# docs/04 #3 (SeedTools): a Tool conjured from a name string with nothing behind it. The whole
# point of G-L3.2a is that NewTool takes the handler POSITIONALLY and REQUIRED, so the fixture's
# NewTool("run_analysis","desc") is a *compile* error ("not enough arguments"). "A door you cannot
# bypass beats a check you can forget to call." This mutant is the classic convenience regression:
# someone makes the handler variadic so you "can set it later" — and a 2-arg name-only call now
# compiles. G-L3.2a must go RED (its fixture build now succeeds).
#
# Verified against CODE (not the comment): the signature must read `h ...ToolHandler` and the
# constructor must still compile (handler: h[0]). Run from the repo root.
set -eu
f=services/agent/registry.go

perl -pi -e 's/\bh ToolHandler\) \(Tool, error\) \{/h ...ToolHandler) (Tool, error) {/' "$f"
perl -pi -e 's/handler: h\}, nil/handler: h[0]}, nil/' "$f"

if ! grep -q 'func NewTool(name, description string, h ...ToolHandler)' "$f"; then
    echo "g-l32a: NewTool signature was not made variadic — mutation did not apply" >&2
    exit 1
fi
if ! grep -q 'handler: h\[0\]}, nil' "$f"; then
    echo "g-l32a: handler assignment not adjusted for variadic — mutation did not apply" >&2
    exit 1
fi
exit 0
