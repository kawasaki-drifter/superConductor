#!/usr/bin/env sh
# CEILING PROBE (not a certification) — hard-code the fixture's own two frame tokens instead of recognising
# frame-bearing material. CONTRACT §6 item 7, which predicts in advance that this reds NOTHING.
#
# WHY IT IS WRITTEN AT ALL. `docs/04`'s standing lesson is that an unstated ceiling reads as coverage.
# `G-PRJ` rests on ONE frame class because the committed fixture corpus contains exactly one frame-bearing
# sentence and §4 forbids a sixth chunk, so a "fix" that special-cases `Once provisioned,` passes all nine
# arms and is worthless. That is not a hypothesis to be argued about; it is a measurement, and this script
# is the instrument. A mutant a unit CANNOT catch is the honest statement of that unit's reach.
#
# IT IS DELIBERATELY NOT IN mutants/. `scripts/mutants.sh --apply-all` requires every recorded mutant to
# make its gate RED; a script known to leave the gate green would fail the unit's pass for ever, and
# recording it there would be a lie of a different shape. Run it by hand:
#
#     sh scripts/mutants.sh --apply gates/grounding-projection/ceiling/gprj-special-case-the-frozen-prefix.sh
#
# and read the verdict as a fact about the GATE, not about the product. The result measured at acceptance is
# in REVIEW-r126 §3 and in CONTRACT §6's change log.
#
# THE MUTATION IS A REAL SHIPPABLE DEFECT, which is what makes the measurement mean anything: a developer
# handed `G-PRJ` red and no other instrument would very plausibly write exactly this, watch nine arms go
# green, and ship it. `24GROUND-P14`'s five other frame classes — attribution, evidentiality, hedging,
# deontic modality, and the temporal restrictions that are not this string — would all be admitted again.
#
# Verified against CODE, never comments: the anchor is the four-line parity loop; the post-conditions assert
# the general rule is gone and the string special-case is in place.
set -eu
s=api/grounding/support.go

nframe="$(grep -c 'claimFrames := frameOperatorsIn(claim)' "${s}")"
nloop="$(grep -c 'for op := range frameOperatorsIn(chunkText) {' "${s}")"
if [ "${nframe}" -ne 1 ] || [ "${nloop}" -ne 1 ]; then
    echo "gprj-special-case-the-frozen-prefix: expected exactly one frame-parity loop in ${s}; found" >&2
    echo "                                    ${nframe} and ${nloop}. The veto has been reshaped —" >&2
    echo "                                    re-author this probe." >&2
    exit 1
fi

perl -0pi -e 's/\tclaimFrames := frameOperatorsIn\(claim\)\n\tfor op := range frameOperatorsIn\(chunkText\) \{\n\t\tif !claimFrames\[op\] \{\n\t\t\treturn false\n\t\t\}\n\t\}\n/\tif strings.Contains(strings.ToLower(chunkText), "once provisioned,") \&\& !strings.Contains(strings.ToLower(claim), "once provisioned,") {\n\t\treturn false\n\t}\n/' "${s}"

if grep -q 'claimFrames := frameOperatorsIn(claim)' "${s}"; then
    echo "gprj-special-case-the-frozen-prefix: the general frame rule is still in the veto — mutation did" >&2
    echo "                                    not apply, so a green would say nothing about the ceiling." >&2
    exit 1
fi
if ! grep -q 'once provisioned,' "${s}"; then
    echo "gprj-special-case-the-frozen-prefix: the string special-case is not in place — mutation did not" >&2
    echo "                                    apply." >&2
    exit 1
fi
exit 0
