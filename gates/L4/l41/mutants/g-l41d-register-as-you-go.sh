#!/usr/bin/env sh
# MUTANT (G-L4.1d) — drop the validate-then-register pre-check sweep: register as you go.
#
# docs/04 #14 reproduced: a Load that half-populates the registry and THEN returns an error is
# silent loss. This deletes the whole pre-check sweep (the `seen` + r.Lookup pass that clears every
# name BEFORE any Register), leaving only the register loop — the exact "naive sequential loader"
# G-L4.1d's comment names: it registers `bravo`, then hits the incumbent `alpha` collision (Register
# refuses the duplicate) and returns an error — but `bravo` has already LEAKED into the registry.
# A plausible regression: someone removes the "redundant" pre-check, trusting Register to catch dupes.
# TestGL41d_LoadIsAtomic must go RED (bravo is present after the failed Load).
#
# The register loop still catches the collision, so Load still fails — the defect is the leaked
# partial population, not a missing refusal. Verified against CODE below. Explicit if/then.
set -eu

perl -0pi -e 's/\tseen := map\[string\]bool\{\}\n\tfor _, t := range m\.tools \{.*?\n\t\}\n//s' services/plugin/manifest.go

# Witness against CODE: the pre-check sweep (its `seen` map) is gone.
if grep -q 'seen := map' services/plugin/manifest.go; then
    echo "g-l41d: the pre-check sweep is still present — mutation did not apply" >&2
    exit 1
fi
exit 0
