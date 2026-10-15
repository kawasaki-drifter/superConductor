#!/usr/bin/env sh
# MUTANT (G-FRC-w) — the answer path adopts the REPORT path's disposition: a claim the product cannot vouch
# for is replaced by the literal `UNKNOWN` instead of being served with its text intact. The multi-word
# frame-strip is refused, correctly; the operator is never told what the model said.
#
# CONTRACT §7 item 5, and it is written BECAUSE `gates/grounding-projection` §6 forgot the equivalent and
# `G-PRJ-w` would have been accepted uncertified. That omission is recorded in that unit's §7 and in
# `REVIEW-r126` §4; it is not repeated here. The mutation is `gprj-w`'s, unchanged, pointed at this unit's
# served arm — the same defect must red the same way in the unit that inherits the disposition, or the
# inheritance is a sentence in a contract rather than a property.
#
# THE STORY, AND IT IS A TIDYING COMMIT. `AssembleReport` already turns an ungroundable line into the literal
# `UNKNOWN` (`docs/07` §3) and `AssembleAnswer` downgrades instead, keeping the text. Two dispositions for one
# condition looks like drift, and making the answer path "consistent" with its sibling is a change a reviewer
# would wave through. It is the wrong direction: `docs/00` §2 says a claim is never DROPPED, `docs/01` §7 says
# answer and say so, and CONTRACT §2 froze DOWNGRADE-never-refusal for this unit precisely because converting
# a provenance defect into an availability one is the recorded failure mode and not an escape from it.
#
# WHAT IT COSTS. Under this mutant the appliance is MORE correct by every refuse-half arm in the unit — no
# frame-strip is served `measured`, none is cited — and the operator's answer has had a sentence removed from
# it without being told which. `G-FRC-w`'s vacuity clause is what catches it: CONTRACT §2 forbids refusal, so
# the witness's ABSENCE is that arm's other failure and not a way to pass it.
#
# THE VETO IS LEFT ENTIRELY INTACT and asserted after the mutation, so the RED attributes to the DISPOSITION
# and not to the frame rule.
#
# ⭐ RE-AUTHORED 2026-10-12 (24CONF-P33): same rot as `gprj-w`'s (`gates/grounding-projection`) — the
# emission struct literal gained `GroundedChildOnly`/`UnverifiedCitations` fields (24GROUND-P12) after
# this mutant's exact-line anchor was authored. Re-anchored on the current full line. (Separately,
# `24CONF-P34`/`D-30` found this unit's OWN gate, `G-FRC-w`, is RED on HEAD today even before any mutant
# runs — `servedOnly`'s B7 change strips the downgraded witness from the wire entirely. That is a gate
# failure, not a mutant-rot one, and is routed to adjudication rather than fixed here.)
#
# RE-AUTHORED AGAIN 2026-10-13 (REVIEW-r285, D-30 bind 3's own acceptance): same rot as `gprj-w`'s sibling
# fix, same cause — this round's own `downgrade_reason` wiring appended a trailing
# `DowngradeReason: downgradeReason` field to the emission struct literal, so the exact-line `nemit` anchor
# stopped matching. Re-anchored on the current full line, same as `gprj-w`'s fix.
set -eu
a=services/agent/answer.go
s=api/grounding/support.go

ndown="$(grep -c '		if class == envelope.Measured && len(kept) == 0 {' "${a}" || true)"
nemit="$(grep -c '		emitted\[i\] = grounding.Claim{Text: c.Text, Citations: kept, Class: class, GroundedChildOnly: len(kept) > 0 && groundedChildOnly, UnverifiedCitations: refusedResolved, DowngradeReason: downgradeReason}' "${a}" || true)"
nadj="$(grep -c '^	if dropsFrontedAdjunct(chunkText, claimToks) {$' "${s}" || true)"
# 24GROUND-P56's FCB-3 carve-out (conditionClassOperators) duplicates "subject to" (verify-only below).
nphrase="$(grep -c '"subject to": true' "${s}" || true)"
if [ "${ndown}" -ne 1 ] || [ "${nemit}" -ne 1 ] || [ "${nadj}" -ne 1 ] || [ "${nphrase}" -lt 1 ]; then
    echo "gfrc-w-suppress-the-witness: expected one downgrade clause and one claim emission in ${a}, and" >&2
    echo "        one condition-(5) guard and one 'subject to' entry in ${s}; found ${ndown}, ${nemit}," >&2
    echo "        ${nadj}, ${nphrase}. The assembler or the veto has been reshaped — re-author this" >&2
    echo "        mutant." >&2
    exit 1
fi

perl -0pi -e 's/\t\tdowngradeReason := ""\n\t\tif class == envelope\.Measured && len\(kept\) == 0 \{\n\t\t\tclass = envelope\.Ungrounded\n/\t\ttext := c.Text\n\t\tdowngradeReason := ""\n\t\tif class == envelope.Measured && len(kept) == 0 {\n\t\t\tclass = envelope.Ungrounded\n\t\t\ttext = "UNKNOWN"\n/' "${a}"
perl -pi -e 's/\t\temitted\[i\] = grounding\.Claim\{Text: c\.Text, Citations: kept, Class: class, GroundedChildOnly: len\(kept\) > 0 && groundedChildOnly, UnverifiedCitations: refusedResolved, DowngradeReason: downgradeReason\}/\t\temitted[i] = grounding.Claim{Text: text, Citations: kept, Class: class, GroundedChildOnly: len(kept) > 0 \&\& groundedChildOnly, UnverifiedCitations: refusedResolved, DowngradeReason: downgradeReason}/' "${a}"

if ! grep -q 'text = "UNKNOWN"' "${a}"; then
    echo "gfrc-w-suppress-the-witness: the suppression is not in place — mutation did not apply." >&2
    exit 1
fi
if ! grep -q 'emitted\[i\] = grounding.Claim{Text: text, Citations: kept, Class: class, GroundedChildOnly: len(kept) > 0 && groundedChildOnly, UnverifiedCitations: refusedResolved, DowngradeReason: downgradeReason}' "${a}"; then
    echo "gfrc-w-suppress-the-witness: the emission still carries the model's own text — mutation did not" >&2
    echo "        apply, so nothing is suppressed." >&2
    exit 1
fi
if grep -q '		emitted\[i\] = grounding.Claim{Text: c.Text, Citations: kept, Class: class, GroundedChildOnly: len(kept) > 0 && groundedChildOnly, UnverifiedCitations: refusedResolved, DowngradeReason: downgradeReason}' "${a}"; then
    echo "gfrc-w-suppress-the-witness: the original emission survived alongside the mutated one —" >&2
    echo "        re-author this mutant." >&2
    exit 1
fi
if ! grep -q '^	if dropsFrontedAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gfrc-w-suppress-the-witness: the veto's condition (5) was disturbed. This mutant must leave the" >&2
    echo "        veto exactly as it is, or the RED cannot attribute to the DISPOSITION." >&2
    exit 1
fi
if ! grep -q '"subject to": true' "${s}"; then
    echo "gfrc-w-suppress-the-witness: the frame lexicon was disturbed — see above." >&2
    exit 1
fi
exit 0
