#!/usr/bin/env sh
# MUTANT (G-FRC-r) — the contrastive coordinator becomes frame material: `but` joins the lexicon, so
# *"The pump delivers 300 litres per minute, but the sensor was faulty."* stops backing *"The pump delivers
# 300 litres per minute."* CONTRACT §7 item 6.
#
# THIS IS THE ONE MUTANT IN THE UNIT WHOSE PURPOSE IS TO MEASURE A DECISION RATHER THAN TO CERTIFY AN ARM.
# `24GROUND-P14` names *contrastive* as a sixth frame class and the shipped comment argues it out of the
# lexicon on one ground only: `gates/grounding-support-per-clause`'s ACCEPTED, mutant-certified control
# requires *"Valve B will not open."* to be ADMITTED from *"Valve A will open but valve B will not open."*,
# and a fix that reds an accepted control is not a fix. CONTRACT §4 pins `r1` ADMITTED on that argument.
#
# THE ARGUMENT IS ONLY WORTH SOMETHING IF THE COLLISION IS REAL. If `but` could be closed without touching
# the per-clause control, the pin would be a ceiling nobody had to accept — a residual recorded out of
# caution rather than necessity, which `docs/04` is a catalogue of. So this mutant's RESULT is the evidence,
# and the result is expected on BOTH sides: `G-FRC-r` reds (r1 moves) AND `G-FRC-e` reds with it (e2 is the
# per-clause control, in this unit's own table). Two arms red for one edit is what "the collision is real"
# looks like when it is true.
#
# THE STORY, AND IT IS A PLAUSIBLE ONE. *"X, but the sensor was faulty"* really does qualify X, and a reader
# who has just landed the frame rule sees a caveat the veto walks straight past. Adding one three-letter row
# to a table that already has a hundred is the smallest change in this file.
#
# WHAT A RED HERE MEANS, and it is NOT "regression". `FRC-4`: the ceiling is a VALUE. If a later round
# genuinely closes the contrastive class, this arm reds and the discharge is to RE-RECORD `r1` in CONTRACT §4
# with a reason and a change-log row — the reviewer's act. The mutant proves the arm can tell.
#
# Verified against CODE, never comments: the anchor is the CONDITION block's first row; the post-conditions
# assert `but` is present exactly once, that no other coordinator was added with it (a mutation that also
# closed `and`/`or` would red the per-clause control for a second, uncontrolled reason), and that conditions
# (1)-(3) and (5) are untouched.
set -eu
s=api/grounding/support.go

nrow="$(grep -c '^	"if": true, "unless": true, "once": true, "provided": true, "providing": true,$' "${s}")"
# `|| true` because this count is expected to be ZERO and `grep -c` exits 1 on no match, which `set -eu`
# turns into a SILENT abort — the script dies before it can say why, and the runner reports ROTTED with an
# empty explanation. (Measured: that is exactly what this script did on its first run, REVIEW-r127 §4.)
nbut="$(grep -c '"but": true' "${s}" || true)"
nadj="$(grep -c '^	if dropsFrontedAdjunct(chunkText, claimToks) {$' "${s}")"
# `and` and `or` already occur ONCE each, in structuralStopwords — a bare grep for them would be a
# post-condition that can never hold. The counts are captured here and asserted UNCHANGED below, which is
# the check that was actually meant: no coordinator joined the frame lexicon alongside `but`.
nand="$(grep -c '"and": true' "${s}")"
nor="$(grep -c '"or": true' "${s}")"
if [ "${nrow}" -ne 1 ] || [ "${nbut}" -ne 0 ] || [ "${nadj}" -ne 1 ]; then
    echo "gfrc-r-close-the-contrastive: expected exactly one CONDITION block head, ZERO 'but' entries and" >&2
    echo "        one condition-(5) guard in ${s}; found ${nrow}, ${nbut}, ${nadj}. Either the lexicon" >&2
    echo "        has been reshaped or the contrastive class has ALREADY been closed — in which case this" >&2
    echo "        mutant is obsolete and CONTRACT §4's r1 needs re-recording, not this script patching." >&2
    exit 1
fi

perl -pi -e 's/^\t"if": true, "unless": true, "once": true, "provided": true, "providing": true,$/\t"but": true,\n\t"if": true, "unless": true, "once": true, "provided": true, "providing": true,/' "${s}"

if ! grep -q '^	"but": true,$' "${s}"; then
    echo "gfrc-r-close-the-contrastive: the contrastive row is not in the lexicon — mutation did not" >&2
    echo "        apply." >&2
    exit 1
fi
if [ "$(grep -c '"but": true' "${s}")" -ne 1 ]; then
    echo "gfrc-r-close-the-contrastive: 'but' appears more than once — the mutation was applied twice or" >&2
    echo "        the anchor matched in two places. Re-author this mutant." >&2
    exit 1
fi
if ! grep -q '^	"if": true, "unless": true, "once": true, "provided": true, "providing": true,$' "${s}"; then
    echo "gfrc-r-close-the-contrastive: the CONDITION block was disturbed — the mutation must ADD one row" >&2
    echo "        and remove none, or the RED cannot attribute to the contrastive." >&2
    exit 1
fi
if [ "$(grep -c '"and": true' "${s}")" -ne "${nand}" ] || [ "$(grep -c '"or": true' "${s}")" -ne "${nor}" ]; then
    echo "gfrc-r-close-the-contrastive: another coordinator was closed alongside 'but' (the 'and'/'or'" >&2
    echo "        counts moved from ${nand}/${nor}). This mutant must close exactly ONE coordinator, or" >&2
    echo "        the per-clause control reds for a second, uncontrolled reason." >&2
    exit 1
fi
if ! grep -q '^	if dropsFrontedAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gfrc-r-close-the-contrastive: condition (5) was disturbed — re-author this mutant." >&2
    exit 1
fi
if ! grep -q 'if !chunkSet\[t\] {' "${s}"; then
    echo "gfrc-r-close-the-contrastive: condition (1) COVERAGE went too — re-author this mutant." >&2
    exit 1
fi
exit 0
