#!/usr/bin/env sh
# CEILING PROBE (NOT a certifying mutant — see ./README.md) — the FRONTED-adjunct condition, deleted
# outright, and the question is whether ANY arm of `G-FPS` notices.
#
# WHY IT IS HERE. `gates/grounding-frame-class/ceiling/gfrc-x-delete-condition-five.sh` measured this same
# condition invisible to all seven arms of the unit filed to gate it (`REVIEW-r127` §3). `G-FPS` was written
# afterwards and its `G-FPS-c` arm was argued — in that probe's own README — to be "the first arm anywhere
# that can observe condition (5) doing anything at all". **That argument is a claim about a gate, and a claim
# about a gate is worth nothing until it is run.** The builder then measured the opposite in
# `REPORT-24GROUND-P16-builder.md` HOLE 5: condition (5) has four sole witnesses left and **none of them is
# in `gates/`**, so it is "still deletable without moving any gate, including this new one".
#
# This probe is the run. Its verdict is recorded in `./README.md` and in `REVIEW-r128` §3, whichever way it
# goes, because an unstated ceiling reads as coverage (`docs/04`).
#
# The `.gate` pattern is the WHOLE unit — every arm, not one — because the question is whether the unit as a
# body observes the condition. A GREEN here means VACUOUS and is the expected, publishable result.
set -eu
s=api/grounding/support.go

nfronted="$(grep -c -F '	if dropsFrontedAdjunct(chunkText, claimToks) {' "${s}")"
nscope="$(grep -c -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}")"
nfunc="$(grep -c -F 'func dropsFrontedAdjunct(sentence string, claimToks []string) bool {' "${s}")"
if [ "${nfronted}" -ne 1 ] || [ "${nscope}" -ne 1 ] || [ "${nfunc}" -ne 1 ]; then
    echo "gfps-x-delete-condition-five: expected exactly one condition-(5) guard, one condition-(6)" >&2
    echo "        guard and one dropsFrontedAdjunct definition in ${s}; found ${nfronted}," >&2
    echo "        ${nscope}, ${nfunc}. The veto has been reshaped — re-author this probe." >&2
    exit 1
fi

# The guard, out. The function survives (unused) so the tree builds and the verdict is behavioural.
perl -0pi -e 's/\tif dropsFrontedAdjunct\(chunkText, claimToks\) \{\n\t\treturn false\n\t\}\n\n//' "${s}"

if grep -q -F '	if dropsFrontedAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gfps-x-delete-condition-five: the condition-(5) guard survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F 'func dropsFrontedAdjunct(sentence string, claimToks []string) bool {' "${s}"; then
    echo "gfps-x-delete-condition-five: dropsFrontedAdjunct was deleted as well. It must SURVIVE" >&2
    echo "        unused, so a RED could only be behavioural." >&2
    exit 1
fi
if ! grep -q -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gfps-x-delete-condition-five: the condition-(6) guard was removed as well, which measures a" >&2
    echo "        different question entirely (that is gfps-b, a certifying mutant)." >&2
    exit 1
fi
