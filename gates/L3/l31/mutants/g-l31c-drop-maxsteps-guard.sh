#!/bin/sh
# MUTANT (G-L3.1c) — NewLoop stops refusing a non-positive maxSteps.
#
# docs/04 #1: a required bound that is not actually required is a defaulted no-op. This mutant
# deletes NewLoop's `if maxSteps <= 0` guard, so NewLoop(model, reg, 0) — an unbounded loop —
# constructs successfully. G-L3.1c must go RED (it asserts maxSteps=0 and maxSteps=-1 are refused).
#
# Verified against CODE: the guard's marker text must be GONE. Run from the repo root.
set -eu
f=services/agent/loop.go

perl -0777 -pi -e 's/\tif maxSteps <= 0 \{.*?\n\t\}\n//s' "$f"

if grep -q 'an agent loop must be bounded' "$f"; then
    echo "g-l31c: the maxSteps guard is still present — mutation did not apply" >&2
    exit 1
fi
exit 0
