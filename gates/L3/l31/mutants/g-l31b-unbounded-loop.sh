#!/bin/sh
# MUTANT (G-L3.1b) — the step bound is neutralised by an always-true guard.
#
# v1's double-Wait wearing a while(true): the bound is still "there" (maxSteps is referenced) but
# the loop condition can never be false — `step >= 0` is always true — so a model that never
# finalizes spins forever. This is the mirror of the S-1a "gated behind a condition that is always
# false" defect. G-L3.1b must go RED (the model here never finalizes; the loop must terminate at
# maxSteps, and now it does not — the gate's 5s hang-guard fires).
#
# Verified against CODE: the loop condition must now carry the always-true `step >= 0`. Run from
# the repo root.
set -eu
f=services/agent/loop.go

perl -pi -e 's/for step := 0; step < l\.maxSteps; step\+\+ \{/for step := 0; step >= 0 || step < l.maxSteps; step++ {/' "$f"

if ! grep -q 'for step := 0; step >= 0 || step < l.maxSteps; step++ {' "$f"; then
    echo "g-l31b: the loop bound was not neutralised — mutation did not apply" >&2
    exit 1
fi
exit 0
