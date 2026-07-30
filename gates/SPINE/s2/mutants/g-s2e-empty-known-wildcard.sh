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
# RE-AUTHORED 2026-07-30: 24GROUND-P1 moved the rule into one home, so the test firstDangling applies is
# now `!Citable(id, known)`. The wildcard this mutant introduces is the same forbidden vacuity.
set -eu

f="api/grounding/grounding.go"
[ -f "${f}" ] || { echo "g-s2e: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'if !Citable(id, known) {' "${f}")" != "1" ]; then
    echo "g-s2e: firstDangling's test is not where this mutant expects it — it has ROTTED against the" >&2
    echo "  source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's/\t\tif !Citable\(id, known\) \{/\t\tif len(known) > 0 \&\& !Citable(id, known) { \/\/ MUTANT g-s2e: an empty known-set waves everything through/' "${f}"

if [ "$(grep -cF 'if len(known) > 0 && !Citable(id, known) {' "${f}")" != "1" ]; then
    echo "g-s2e: the empty-known wildcard was not introduced exactly once — mutation did not apply" >&2
    exit 1
fi
grep -qF 'MUTANT g-s2e' "${f}" || { echo "g-s2e: marker absent" >&2; exit 1; }
exit 0
