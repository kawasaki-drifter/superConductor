#!/usr/bin/env sh
# MUTANT (G-L4.2a, negative half) — the Grant FAILS OPEN on capabilities.
#
# docs/04 #13 reproduced — THE disease of L4.2. v1's available==nil / -caller-pubkey-file="" both
# fell OPEN by default. Here Allows returns true for ANY capability, so a pack is granted a
# capability its manifest never declared (least privilege defeated). TestGL42a_GrantFailsClosed
# must go RED at the negative check: g.Allows(router.Code) — an undeclared-but-valid capability —
# now returns true. A one-line "default allow" slip a tired dev ships.
#
# Companion: g-l42a-grant-deny-all proves the POSITIVE half is load-bearing. Verified against CODE.
set -eu

perl -pi -e 's/Allows\(c router\.Capability\) bool \{ return g\.caps\[c\] \}/Allows(c router.Capability) bool { return true }/' services/plugin/grant.go

if ! grep -q 'Allows(c router.Capability) bool { return true }' services/plugin/grant.go; then
    echo "g-l42a-cap-fail-open: Allows was not forced open — mutation did not apply" >&2
    exit 1
fi
exit 0
