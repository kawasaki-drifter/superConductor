#!/usr/bin/env sh
# MUTANT (G1.1d) — tier eligibility is dropped, so availability alone decides selection.
#
# Order is load-bearing: an INELIGIBLE model that happens to be warm must never be substituted
# for an eligible one that is cold. This deletes the eligibility filter from resolve, leaving
# only the availability filter — so at "top-secret" the sole warm entry (the T3-ineligible one)
# is selected. That is the "availability is a performance fact treated as a policy fact" bug.
# TestG11d_TierPrecedesAvailability must go RED.
#
# `eligible`/`classCeiling` become unused package funcs, which Go permits — the code still
# compiles and ships. Verified against CODE: the eligibility filter is gone. Explicit if/then.
set -eu

perl -0pi -e 's/\t\tif !eligible\(e\.Tier, class\) \{.*?\n\t\t\}\n//s' services/router/router.go

if grep -qE '!eligible\(e\.Tier, class\)' services/router/router.go; then
    echo "g11d: the eligibility filter is still present in resolve — mutation did not apply" >&2
    exit 1
fi
exit 0
