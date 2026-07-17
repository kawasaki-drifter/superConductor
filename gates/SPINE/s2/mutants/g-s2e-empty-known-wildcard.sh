#!/usr/bin/env sh
# MUTANT (G-S2e) — the FORBIDDEN VACUITY: an empty known-set becomes "everything valid".
#
# The dangling test is guarded by `len(known) > 0`, so citations are only checked for resolution
# when the known-set is non-empty. When the caller supplies an empty set — the exact case where
# nothing should resolve — every citation now waves through. This is the plausible "guard against
# a nil/empty known-set to avoid over-flagging" bug, and it is precisely CONTRACT §S.2's forbidden
# "treating an empty known as everything valid". G-S2b (non-empty known) stays GREEN under this
# mutant, which is why G-S2e had to be added. G-S2e must go RED.
#
# Verified against CODE: the membership test is now gated on a non-empty known-set.
set -eu

perl -0pi -e 's/\t\tif !known\[id\] \{/\t\tif len(known) > 0 && !known[id] {/' api/grounding/grounding.go

if ! grep -q 'if len(known) > 0 && !known\[id\] {' api/grounding/grounding.go; then
    echo "g-s2e: the empty-known wildcard was not introduced — mutation did not apply" >&2
    exit 1
fi
exit 0
