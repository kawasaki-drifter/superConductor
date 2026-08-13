#!/usr/bin/env sh
# CEILING PROBE (not a certification) — condition (5), THE DROPPED FRONTED ADJUNCT, is deleted outright. The
# lexicon and conditions (1)-(4) are left exactly as they are.
#
# PREDICTED AND MEASURED AT ACCEPTANCE: THIS REDS NOTHING IN `G-FRC`. See ../ceiling/README.md.
#
# WHY IT EXISTS. `24GROUND-P15` (2) required the gate to *"observe an operator NOT in the fixture's own
# sentence … or it cannot distinguish the two readings however badly the lexicon behaves"*, and this unit's
# §4 tables do that — ten rows, three classes, none of them `once`. What the tables do NOT do is separate the
# two mechanisms the builder shipped in answer to the finding. Condition (4) is a lexicon; condition (5) is
# syntax, and it is the half sold as *"closed over a class rather than over a list"* — the file's own comment
# says it *"cannot be defeated by choosing a different word"*.
#
# EVERY ROW IN §4 THAT CONDITION (5) REFUSES IS ALSO REFUSED BY THE LEXICON. `a1`/`a2`/`a3` carry `pending`,
# `barring`, `where`; `b1`/`b2` carry `subject to`, `as long as`; and every row that is NOT comma-fronted
# (`b3`, `c1`-`c4`) is out of condition (5)'s reach entirely. So the syntactic half is DOUBLE-COVERED where
# it fires and ABSENT where it does not, and no arm of this unit changes its verdict when it is deleted.
#
# WHAT THAT MEANS, STATED AGAINST THIS UNIT. `G-FRC` certifies the LEXICON half of the `24GROUND-P15` fix. It
# does not certify the syntactic half at all — not weakly, not partially. The contract's §3 table reads as
# though the arms grade the frame CLASS; what they grade is membership plus a second mechanism they cannot
# see. That is `24GROUND-P15`'s own complaint about `G-PRJ`, reproduced one unit later BY THE UNIT FILED TO
# ANSWER IT, and it is recorded in `REVIEW-r127` §3 as the reviewer's, not the builder's.
#
# IT IS ALSO WHY `gfrc-a-readmit-the-condition-class` HAS TO REMOVE BOTH HALVES to red `G-FRC-a`, and why
# CONTRACT §7's item-1 hypothesis was wrong.
#
# THE STANDING GATE FOR THE SYNTACTIC HALF IS `gates/grounding-frame-position` (`G-FPS`, `24GROUND-P16`),
# authored in this same pass: its `G-FPS-c` arm holds the lexicon FIXED and varies the SITE, so it is the
# first arm anywhere that can observe condition (5) doing anything. This probe is the measurement that made
# writing it non-optional.
#
# Verified against CODE, never comments.
set -eu
s=api/grounding/support.go

nadj="$(grep -c '^	if dropsFrontedAdjunct(chunkText, claimToks) {$' "${s}")"
nfunc="$(grep -c '^func dropsFrontedAdjunct(' "${s}")"
nlex="$(grep -c '"subject to": true' "${s}")"
if [ "${nadj}" -ne 1 ] || [ "${nfunc}" -ne 1 ] || [ "${nlex}" -ne 1 ]; then
    echo "gfrc-x-delete-condition-five: expected exactly one condition-(5) guard, one dropsFrontedAdjunct" >&2
    echo "        definition and one 'subject to' entry in ${s}; found ${nadj}, ${nfunc}, ${nlex}. The" >&2
    echo "        veto has been reshaped — re-author this probe." >&2
    exit 1
fi

perl -0pi -e 's/\tif dropsFrontedAdjunct\(chunkText, claimToks\) \{\n\t\treturn false\n\t\}\n\n//' "${s}"

if grep -q 'if dropsFrontedAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gfrc-x-delete-condition-five: the guard survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q '^func dropsFrontedAdjunct(' "${s}"; then
    echo "gfrc-x-delete-condition-five: the function was deleted as well. It must SURVIVE unused, so a" >&2
    echo "        GREEN is the gate's blindness and not a compile failure that reds everything." >&2
    exit 1
fi
if ! grep -q '"subject to": true' "${s}"; then
    echo "gfrc-x-delete-condition-five: the lexicon was disturbed. This probe must delete the SYNTACTIC" >&2
    echo "        half only — the whole question is what the lexicon is carrying on its own." >&2
    exit 1
fi
if ! grep -q 'for op := range frameOperatorsIn(chunkText) {' "${s}"; then
    echo "gfrc-x-delete-condition-five: condition (4) went too — see above." >&2
    exit 1
fi
exit 0
