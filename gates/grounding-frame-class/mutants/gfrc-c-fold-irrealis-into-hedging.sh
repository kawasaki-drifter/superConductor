#!/usr/bin/env sh
# MUTANT (G-FRC-c) — the IRREALIS class stops being a class: `planned`, `proposed`, `target`, `projected`
# and their siblings become ordinary content, so *"The projected cost is 12000 dollars."* backs *"The cost is
# 12000 dollars."* again. CONTRACT §7 item 3, and `FRC-2` deleted.
#
# THE STORY, AND IT IS A REVIEW COMMENT. IRREALIS sits in the lexicon directly below HEDGING and reads like
# more of it — `probably`, `typically`, `roughly`, then `planned`, `proposed`, `projected`. Someone tidying
# the table folds the two blocks together, and later someone trims HEDGING because it over-refuses ordinary
# specification prose. Nothing in the file's structure says the second block is a different KIND of operator;
# `FRC-2` says it, in a gate contract, which is a file the tidier is not reading.
#
# WHY IT IS NOT MORE HEDGING, WHICH IS THE WHOLE OF `FRC-2`. A hedge says a fact is held with less than full
# confidence — it happened, probably. IRREALIS says THE FACT HAS NOT HAPPENED. *"The target throughput is 900
# requests per second"* ⊢ *"The throughput is 900 requests per second."* served `measured` with a corpus
# footnote is `docs/00`:47's violation in its purest form: there is no state of the world the citation could
# be reporting. `24GROUND-P14`'s six-class enumeration does not contain it and `24GROUND-P15` (c) named the
# omission.
#
# EVERY OTHER CLASS SURVIVES and is asserted, so a RED attributes to IRREALIS and not to a lexicon that got
# smaller: CONDITION (`G-FRC-a`), the MULTI-WORD operators (`G-FRC-b`), HEDGING, and condition (5).
#
# NOTE ON WHY THIS ONE REDS AT ALL, unlike `gfrc-a`'s lexicon half: every `G-FRC-c` row is comma-LESS
# (*"The planned rollout completes in March."*), so condition (5) never fires on them and the lexicon is the
# ONLY guard. That is `24GROUND-P15` (d)'s measured composition — for a LEADING-EDGE modifier the lexicon is
# carrying the class alone — reproduced here as a mutation.
#
# Verified against CODE, never comments: the anchor is the five-row IRREALIS block; the post-conditions
# assert it is gone and that the named survivors are not.
set -eu
s=api/grounding/support.go

# RE-AUTHORED 2026-10-13 (REVIEW-r285): 24GROUND-P56's FCB-3 carve-out (conditionClassOperators)
# duplicates the "pending" row this script only ever verifies SURVIVED — widened to "at least one".
nirr="$(grep -c '^	"planned": true, "plans": true, "proposed": true, "projected": true, "target": true,$' "${s}" || true)"
nhedge="$(grep -c '"probably": true' "${s}" || true)"
ncond="$(grep -c '"pending": true' "${s}" || true)"
nadj="$(grep -c '^	if dropsFrontedAdjunct(chunkText, claimToks) {$' "${s}" || true)"
if [ "${nirr}" -ne 1 ] || [ "${nhedge}" -lt 1 ] || [ "${ncond}" -lt 1 ] || [ "${nadj}" -ne 1 ]; then
    echo "gfrc-c-fold-irrealis-into-hedging: expected exactly one IRREALIS block head, one 'probably'" >&2
    echo "        entry, one 'pending' entry and one condition-(5) guard in ${s}; found ${nirr}," >&2
    echo "        ${nhedge}, ${ncond}, ${nadj}. The lexicon has been reshaped — re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/^\t"planned": true, "plans": true, "proposed": true, "projected": true, "target": true,\n\t"targeted": true, "forecast": true, "forecasted": true, "anticipated": true, "expected": true,\n\t"intended": true, "scheduled": true, "prospective": true, "upcoming": true, "envisaged": true,\n\t"hypothetical": true, "notional": true, "theoretical": true, "tentative": true,\n\t"provisional": true, "preliminary": true, "draft": true, "future": true,\n//m' "${s}"

for tok in planned proposed projected target; do
    if grep -q "\"${tok}\": true" "${s}"; then
        echo "gfrc-c-fold-irrealis-into-hedging: the IRREALIS row \"${tok}\" survived — mutation did not" >&2
        echo "        apply (all four of G-FRC-c's operators must go, or the arm reds for the wrong row)." >&2
        exit 1
    fi
done
if ! grep -q '"probably": true' "${s}"; then
    echo "gfrc-c-fold-irrealis-into-hedging: HEDGING went too. It must SURVIVE, or the RED cannot" >&2
    echo "        attribute to IRREALIS being its own class (FRC-2)." >&2
    exit 1
fi
if ! grep -q '"pending": true' "${s}"; then
    echo "gfrc-c-fold-irrealis-into-hedging: the CONDITION class went too — G-FRC-a must stay GREEN." >&2
    exit 1
fi
if ! grep -q '"subject to": true' "${s}"; then
    echo "gfrc-c-fold-irrealis-into-hedging: the MULTI-WORD operators went too — G-FRC-b must stay GREEN." >&2
    exit 1
fi
if ! grep -q '^	if dropsFrontedAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gfrc-c-fold-irrealis-into-hedging: condition (5) was disturbed — re-author this mutant." >&2
    exit 1
fi
exit 0
