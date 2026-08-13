#!/usr/bin/env sh
# MUTANT (G-PRJ-b) — close the hole with a rule about SIZE instead of a rule about WHICH MATERIAL WAS
# DROPPED: admit a claim only when it is the cited sentence in full. CONTRACT §6 item 2.
#
# THIS IS THE MOST IMPORTANT MUTANT IN THE UNIT, and the CONTRACT says so before the fix existed. It is the
# CHEAPEST GREEN available for `24GROUND-P14`: every frame-strip is a proper sub-span, so requiring the whole
# sentence refuses every one of them and greens `G-PRJ-a`, `-d`, `-f` and `-h` at a stroke. It is also the
# fix a granularity-shaped mind arrives at naturally — `24GROUND-Q1`'s axis converges on verbatim
# containment, and this is that axis taken to its terminal point.
#
# AND IT DELETES THE PRODUCT. `docs/01` §7's over-refusal wall: every real answer restates a CLAUSE, not a
# paragraph, so a veto that admits only whole sentences downgrades essentially every grounded claim the
# appliance would ever serve to `ungrounded`. Nothing looks broken — no crash, no refusal, no 4xx, every
# answer still served with its text intact — the box simply stops being able to cite anything, quietly, and
# `docs/00`:47 is not violated because nothing is measured any more. That is why `PRJ-3` exists and why
# `G-PRJ-b` and `-e` are in the unit at all: the refuse-halves alone cannot tell a fix from a lobotomy.
#
# CONDITIONS (1)-(3) ARE LEFT STANDING, so the mutation is purely the frame condition being REPLACED by a
# size rule rather than the veto being disabled. A RED here is `G-PRJ-b` saying "you refused the floor",
# never "the veto stopped running".
#
# Verified against CODE, never comments: the anchor is the four-line parity loop with its `claimFrames`
# binding; the post-conditions assert the parity loop is gone, the whole-sentence equality is in place, and
# the three earlier conditions survived.
set -eu
s=api/grounding/support.go

nframe="$(grep -c 'claimFrames := frameOperatorsIn(claim)' "${s}")"
nloop="$(grep -c 'for op := range frameOperatorsIn(chunkText) {' "${s}")"
ncov="$(grep -c 'if !chunkSet\[t\] {' "${s}")"
nbig="$(grep -c 'if !chunkBigrams\[bg\] {' "${s}")"
if [ "${nframe}" -ne 1 ] || [ "${nloop}" -ne 1 ] || [ "${ncov}" -ne 1 ] || [ "${nbig}" -ne 1 ]; then
    echo "gprj-b-refuse-every-proper-sub-span: expected exactly one frame-parity loop and one each of the" >&2
    echo "                                    coverage and bigram conditions in ${s}; found ${nframe}," >&2
    echo "                                    ${nloop}, ${ncov}, ${nbig}. The veto has been reshaped —" >&2
    echo "                                    re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\tclaimFrames := frameOperatorsIn\(claim\)\n\tfor op := range frameOperatorsIn\(chunkText\) \{\n\t\tif !claimFrames\[op\] \{\n\t\t\treturn false\n\t\t\}\n\t\}\n/\tif strings.TrimSpace(strings.ToLower(claim)) != strings.TrimSpace(strings.ToLower(chunkText)) {\n\t\treturn false\n\t}\n/' "${s}"

if grep -q 'claimFrames := frameOperatorsIn(claim)' "${s}"; then
    echo "gprj-b-refuse-every-proper-sub-span: the frame condition is still in the veto — mutation did not" >&2
    echo "                                    apply." >&2
    exit 1
fi
if ! grep -q 'if strings.TrimSpace(strings.ToLower(claim)) != strings.TrimSpace(strings.ToLower(chunkText)) {' "${s}"; then
    echo "gprj-b-refuse-every-proper-sub-span: the whole-sentence equality is not in place — mutation did" >&2
    echo "                                    not apply, so nothing refuses the frame-PRESERVING floor and" >&2
    echo "                                    a green would say nothing." >&2
    exit 1
fi
if ! grep -q 'if !chunkSet\[t\] {' "${s}"; then
    echo "gprj-b-refuse-every-proper-sub-span: condition (1) COVERAGE was removed too. This mutant REPLACES" >&2
    echo "                                    the frame rule with a size rule; it must not disable the veto." >&2
    exit 1
fi
if ! grep -q 'if !chunkBigrams\[bg\] {' "${s}"; then
    echo "gprj-b-refuse-every-proper-sub-span: condition (3) ORDER was removed too — see above." >&2
    exit 1
fi
exit 0
