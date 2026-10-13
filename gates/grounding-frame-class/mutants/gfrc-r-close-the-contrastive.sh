#!/usr/bin/env sh
# MUTANT (G-FRC-r) — the contrastive coordinator becomes frame material: `but` joins the lexicon, so
# *"The pump delivers 300 litres per minute, but the sensor was faulty."* stops backing *"The pump delivers
# 300 litres per minute."* CONTRACT §7 item 6.
#
# THIS IS THE ONE MUTANT IN THE UNIT WHOSE PURPOSE IS TO MEASURE A DECISION RATHER THAN TO CERTIFY AN ARM.
# `24GROUND-P14` names *contrastive* as a sixth frame class and the shipped comment argues it out of the
# lexicon on one ground only: the control `gates/grounding-support-per-clause` ASSERTS — and is NOT authority
# for (`24GROUND-P18`, corrected r131: that unit is RED at HEAD, has no `mutants/`, and its finding is
# SUPERSEDED) — requires *"Valve B will not open."* to be ADMITTED from *"Valve A will open but valve B will
# not open."*; THIS unit requires the same thing as `e2`, on its own decision, and a fix that reds an arm this
# unit requires is not a fix. CONTRACT §4 pins `r1` ADMITTED on that argument.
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
# ⭐ RE-AUTHORED 2026-08-14 (REVIEW-r128 §4) AFTER THIS MUTANT ROTTED AT `0d4c292b`, AND THE CAUSE IS ONE LINE
# BELOW THE COMMENT THAT ANTICIPATED IT. The pre-check asserted `grep -c '"but": true'` over the WHOLE FILE was
# ZERO, meaning "the contrastive is not on the frame lexicon". `24GROUND-P16` added `clauseCoordinators`, a
# SECOND table, whose row reads `"and": true, "but": true, "or": true, "nor": true, "yet": true,` — so the
# count became 1 and the script reported that the contrastive class had "ALREADY been closed". **It has not.
# The word simply appears somewhere else in the file.** The two lines below it already knew this failure mode
# — they say `and` and `or` cannot be counted bare "because they already occur in structuralStopwords" — and
# the fix applied there (capture the baseline, assert the DELTA) was not applied to `but`, because on the day
# it was written `but` happened to occur zero times. **A count is a fact about the file; the question is about
# a TABLE.** Both are now scoped to the `frameOperators` block itself. `gprj-c` rotted in the same commit for
# the same species of reason (`REVIEW-r128` §4).
set -eu
s=api/grounding/support.go

# butInLexicon: is `but` an entry of the frameOperators table — as opposed to appearing anywhere in the file?
# The tempered dot `(?:(?!\n\}\n).)*` cannot leave the table's own braces, so a third and fourth table
# elsewhere in the file are invisible to it, which is the whole point of re-authoring this.
butInLexicon() {
    perl -0ne 'exit(/var frameOperators = map\[string\]bool\{(?:(?!\n\}\n).)*"but": true(?:(?!\n\}\n).)*\n\}/s ? 0 : 1)' "${s}"
}

# RE-AUTHORED 2026-10-13 (REVIEW-r285): 24GROUND-P56's FCB-3 carve-out (conditionClassOperators)
# duplicates the exact CONDITION-block-head row this mutation used to anchor on with a PLAIN, per-line
# `-pi` substitution (no `/g`, but `-p` still visits every line, so a second occurrence of the same
# line gets the SAME edit applied independently — this would have added "but" to BOTH tables). Moved to
# a `-0pi` slurp substitution scoped to the `frameOperators` block via the same lazy
# `(?:(?!\n\}\n).)*?` idiom `butInLexicon` already uses, so only the table this unit actually reads is
# touched. `nrow` is now a bare existence check (the real scoping lives in the substitution itself and
# in `butInLexicon`'s own post-check).
nrow="$(grep -c '^	"if": true, "unless": true, "once": true, "provided": true, "providing": true,$' "${s}" || true)"
nadj="$(grep -c '^	if dropsFrontedAdjunct(chunkText, claimToks) {$' "${s}" || true)"
# `and` and `or` already occur elsewhere in the file — a bare grep for them would be a post-condition that can
# never hold. The counts are captured here and asserted UNCHANGED below, which is the check that was actually
# meant: no coordinator joined the frame lexicon alongside `but`. (`|| true` guards the zero case against
# `set -e`, which aborts silently on `grep -c`'s exit 1 — measured on this very script, REVIEW-r127 §4.)
nand="$(grep -c '"and": true' "${s}" || true)"
nor="$(grep -c '"or": true' "${s}" || true)"
if [ "${nrow}" -lt 1 ] || [ "${nadj}" -ne 1 ]; then
    echo "gfrc-r-close-the-contrastive: expected at least one CONDITION block head and exactly one" >&2
    echo "        condition-(5) guard in ${s}; found ${nrow} and ${nadj}. The lexicon has been" >&2
    echo "        reshaped — re-author this mutant." >&2
    exit 1
fi
if butInLexicon; then
    echo "gfrc-r-close-the-contrastive: 'but' is ALREADY an entry of the frame lexicon, so the contrastive" >&2
    echo "        class has been closed. This mutant is then OBSOLETE and CONTRACT §4's r1 needs" >&2
    echo "        RE-RECORDING — a reviewer's act — not this script patching." >&2
    exit 1
fi

perl -0pi -e 's/(var frameOperators = map\[string\]bool\{(?:(?!\n\}\n).)*?)\t"if": true, "unless": true, "once": true, "provided": true, "providing": true,\n/${1}\t"but": true,\n\t"if": true, "unless": true, "once": true, "provided": true, "providing": true,\n/s' "${s}"

if ! grep -q '^	"but": true,$' "${s}"; then
    echo "gfrc-r-close-the-contrastive: the contrastive row is not in the lexicon — mutation did not" >&2
    echo "        apply." >&2
    exit 1
fi
if ! butInLexicon; then
    echo "gfrc-r-close-the-contrastive: 'but' is present in the file but NOT as an entry of the frame" >&2
    echo "        lexicon — the anchor matched somewhere else and the mutation did not do what it says." >&2
    exit 1
fi
if [ "$(grep -c '^	"but": true,$' "${s}" || true)" -ne 1 ]; then
    echo "gfrc-r-close-the-contrastive: the contrastive row was added more than once — the anchor matched" >&2
    echo "        in two places. Re-author this mutant." >&2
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
