#!/bin/sh
# MUTANT (G-L3.2f) — Register stops refusing a DUPLICATE name.
#
# A live name silently rebinding to a new handler is the drift the single map exists to prevent
# (docs/04 #3). This mutant deletes the duplicate-name guard, so a second Register("alpha")
# overwrites the first. G-L3.2f must go RED.
#
# Verified against CODE: the duplicate-name error must be GONE. Run from the repo root.
set -eu
f=services/agent/registry.go

perl -0777 -pi -e 's/\tif _, dup := r\.tools\[t\.name\]; dup \{.*?\n\t\}\n//s' "$f"

if grep -q 'already registered' "$f"; then
    echo "g-l32f: the duplicate-name guard is still present — mutation did not apply" >&2
    exit 1
fi
exit 0
