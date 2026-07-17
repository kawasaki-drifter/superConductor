#!/bin/sh
# MUTANT (G-L3.2b) — NewTool stops refusing a nil handler at construction.
#
# docs/04 #3: the constructor is the ONLY door (Go cannot make a nil func a compile error), so if
# it does not check, there is no check, and NewTool("x","desc",nil) yields a name pointing at
# nothing. This mutant deletes the `if h == nil` guard — the exact regression G-L3.2b exists to
# catch. It must go RED.
#
# Verified against CODE: the guard's marker text must be GONE from the file. Run from the repo root.
set -eu
f=services/agent/registry.go

perl -0777 -pi -e 's/\tif h == nil \{.*?\n\t\}\n//s' "$f"

if grep -q 'pointing at nothing' "$f"; then
    echo "g-l32b: the nil-handler guard is still present — mutation did not apply" >&2
    exit 1
fi
exit 0
