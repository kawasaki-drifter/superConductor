#!/bin/sh
# MUTANT (G-L3.2c) — Register stops refusing the zero-value (nil-handler) Tool.
#
# The unexported fields make NewTool the only door; a registerable zero value is a SECOND entrance
# around it (docs/04 #3). This mutant deletes Register's `if t.handler == nil` guard, so
# Register(Tool{}) — a name-less, handler-less tool — succeeds. G-L3.2c must go RED.
#
# Verified against CODE: the guard's marker text must be GONE. Run from the repo root.
set -eu
f=services/agent/registry.go

perl -0777 -pi -e 's/\tif t\.handler == nil \{.*?\n\t\}\n//s' "$f"

if grep -q 'refusing a tool with no handler' "$f"; then
    echo "g-l32c: the zero-value guard is still present — mutation did not apply" >&2
    exit 1
fi
exit 0
