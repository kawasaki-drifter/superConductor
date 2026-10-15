#!/usr/bin/env sh
# MUTANT (G-FRC-a) — the CONDITION class shrinks back to the operators `G-PRJ`'s fix already carried, so a
# claim that strips `Pending certification,` / `Barring a fault,` / `Where redundancy is fitted,` is certified
# as "the chunk states this" again. CONTRACT §7 item 1. This is `24GROUND-P15` (a) itself, restored.
#
# CONTRACT §7's HYPOTHESIS WAS WRONG AND THIS IS THE CORRECTION (recorded in the change log and in
# REVIEW-r127 §3). §7 predicted that narrowing the LEXICON alone reds `G-FRC-a`. It does not, and cannot:
# every row of `G-FRC-a` is a comma-fronted adjunct, so the landed fix refuses it TWICE — once by condition
# (4)'s lexicon and once by condition (5)'s syntax — and removing either one leaves the other holding. The
# mutant that reds the arm must therefore undo BOTH halves of the P15 condition-class fix, which is exactly
# what "`24GROUND-P15` (a) restored" means and is one coherent revert rather than two unrelated edits.
#
# THAT DOUBLE COVER IS ITSELF THE UNIT'S MOST IMPORTANT MEASUREMENT and it is why
# `../ceiling/gfrc-x-delete-condition-five.sh` exists: condition (5), the half sold as closing a CLASS rather
# than a LIST, is INVISIBLE to every arm of this unit on its own. See that file.
#
# THE STORY, AND IT IS THE ORDINARY ONE. A reviewer looks at a word list, sees `pending`, `barring`, `where`
# sitting next to `if`, `unless`, `once`, and asks why the second three earn their place. A round later a
# refactor drops the syntactic guard as "redundant with the lexicon" — it demonstrably is, for every row in
# this unit's tables. Both edits are defensible in isolation. Together they are the finding.
#
# WHAT SURVIVES, ASSERTED AFTER THE MUTATION, so a RED attributes to the CONDITION class and not to "the veto
# stopped working": the MULTI-WORD operators (`G-FRC-b` stays green), the IRREALIS class (`G-FRC-c` stays
# green), conditions (1)-(3), and the frame-parity loop itself.
#
# Verified against CODE, never comments: the anchors are the P15 (a) lexicon row and the condition-(5) guard
# statement; the post-conditions assert both are gone and that the three named survivors are not.
set -eu
s=api/grounding/support.go

# RE-AUTHORED 2026-10-13 (REVIEW-r285): 24GROUND-P41's frame/adjunct hoist and 24GROUND-P56's FCB-3
# carve-out each added a SECOND copy of lexicon text this script only ever verifies SURVIVED (never a
# mutation target here) — conditionClassOperators duplicates the "pending"/"subject to" rows, and the
# inline parity loop's own call was renamed frameOperatorsIn(chunkText) -> frameOperatorsScoped(chunkText,
# claim). Survive-checks widened to "at least one"; `|| true` added throughout so a renamed anchor fails
# LOUD (the `if` below) instead of dying silently under `set -eu` at the grep itself (the exact trap
# REVIEW-r138 named).
nrow="$(grep -c '^	"pending": true, "barring": true, "where": true, "wherever": true,$' "${s}" || true)"
nadj="$(grep -c '^	if dropsFrontedAdjunct(chunkText, claimToks) {$' "${s}" || true)"
nphrase="$(grep -c '"subject to": true' "${s}" || true)"
nirr="$(grep -c '"projected": true' "${s}" || true)"
nparity="$(grep -c 'for op := range frameOperatorsScoped(chunkText, claim) {' "${s}" || true)"
if [ "${nrow}" -lt 1 ] || [ "${nadj}" -ne 1 ] || [ "${nphrase}" -lt 1 ] || [ "${nirr}" -lt 1 ] || [ "${nparity}" -lt 1 ]; then
    echo "gfrc-a-readmit-the-condition-class: expected exactly one P15(a) lexicon row, one condition-(5)" >&2
    echo "        guard, one 'subject to' entry, one 'projected' entry and one frame-parity loop in" >&2
    echo "        ${s}; found ${nrow}, ${nadj}, ${nphrase}, ${nirr}, ${nparity}. The veto has been" >&2
    echo "        reshaped — re-author this mutant." >&2
    exit 1
fi

# (i) the CONDITION-class words P15 (a) added, back out of the LEXICON — `frameOperators` specifically,
#    never `conditionClassOperators` (24GROUND-P56/FCB-3's later carve-out, a DIFFERENT table that
#    happens to duplicate this same row — scoped out via the same block-bounded lazy match
#    `butInLexicon`-style helpers elsewhere in this unit already use, so the mutation cannot land in the
#    wrong table merely because its text occurs earlier in the file).
perl -0pi -e 's/(var frameOperators = map\[string\]bool\{(?:(?!\n\}\n).)*?)\t"pending": true, "barring": true, "where": true, "wherever": true,\n/${1}/s' "${s}"
# (ii) the syntactic half, back out of the veto — BOTH call sites. Deleting only the INLINE call (as
#      this mutant originally did) is now VACUOUS: 24GROUND-P41's hoisted `adjunctGuard` ALSO calls
#      `dropsFrontedAdjunct(sentence, claimToks)`, upstream of `sentenceBacksClaim`, so it still refused
#      this witness regardless of what happened to the inline copy — measured, not assumed, the same
#      vacuity `gates/grounding-projection/mutants/gprj-a-readmit-the-projection.sh` found and fixed the
#      same way this round. Neutralising the SHARED function itself (return false unconditionally) hits
#      both layers with one mutation; the inline call site is deleted too, so a RED cannot be mistaken
#      for a compile error either way.
perl -0pi -e 's/\tif dropsFrontedAdjunct\(chunkText, claimToks\) \{\n\t\treturn false\n\t\}\n\n//' "${s}"
perl -pi -e 's/^func dropsFrontedAdjunct\(sentence string, claimToks \[\]string\) bool \{$/func dropsFrontedAdjunct(sentence string, claimToks []string) bool {\n\treturn false \/\/ MUTANT gfrc-a: a fronted adjunct is never dropped/' "${s}"

if [ "$(grep -c '^	"pending": true, "barring": true, "where": true, "wherever": true,$' "${s}" || true)" -ge "${nrow}" ]; then
    echo "gfrc-a-readmit-the-condition-class: the P15(a) lexicon row still occurs ${nrow}+ times (was" >&2
    echo "        ${nrow}) — the frameOperators copy did not get removed. Mutation did not apply." >&2
    exit 1
fi
if ! grep -q '"pending": true' "${s}"; then
    echo "gfrc-a-readmit-the-condition-class: conditionClassOperators' OWN copy of this row vanished too" >&2
    echo "        — this mutant must touch frameOperators only, or the RED cannot attribute to the" >&2
    echo "        CONDITION class alone." >&2
    exit 1
fi
if grep -q 'if dropsFrontedAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gfrc-a-readmit-the-condition-class: the condition-(5) guard survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q 'return false // MUTANT gfrc-a' "${s}"; then
    echo "gfrc-a-readmit-the-condition-class: dropsFrontedAdjunct's hoisted call site (adjunctGuard) was" >&2
    echo "        not neutralised — mutation did not apply, so the RED could not attribute to the" >&2
    echo "        CONDITION class alone (adjunctGuard would still refuse upstream)." >&2
    exit 1
fi
if ! grep -q '^func dropsFrontedAdjunct(' "${s}"; then
    echo "gfrc-a-readmit-the-condition-class: dropsFrontedAdjunct's own declaration was deleted. It must" >&2
    echo "        SURVIVE, so the RED is the veto's behaviour and not a compile error." >&2
    exit 1
fi
if ! grep -q '"subject to": true' "${s}"; then
    echo "gfrc-a-readmit-the-condition-class: the MULTI-WORD operators went too — G-FRC-b must stay GREEN" >&2
    echo "        under this mutant or the RED cannot attribute to the CONDITION class." >&2
    exit 1
fi
if ! grep -q '"projected": true' "${s}"; then
    echo "gfrc-a-readmit-the-condition-class: the IRREALIS class went too — see above, G-FRC-c." >&2
    exit 1
fi
if ! grep -q 'for op := range frameOperatorsScoped(chunkText, claim) {' "${s}"; then
    echo "gfrc-a-readmit-the-condition-class: the frame-parity loop went too. This mutant narrows the" >&2
    echo "        class the rule COVERS; deleting the rule is gprj-a's job." >&2
    exit 1
fi
if ! grep -q 'if !chunkSet\[t\] {' "${s}"; then
    echo "gfrc-a-readmit-the-condition-class: condition (1) COVERAGE was removed too — re-author." >&2
    exit 1
fi
exit 0
