#!/usr/bin/env sh
# MUTANT (G-PRJ-w) — the answer path adopts the REPORT path's disposition: a claim the product cannot vouch
# for is replaced by the literal `UNKNOWN` instead of being served with its text intact. The frame-strip is
# refused, correctly; the operator is never told what the model said.
#
# NOT IN CONTRACT §6. Authored at acceptance because the acceptance measured that `G-PRJ-w` — the arm that
# carries the anti-refusal floor — had no certifying mutant: `a`, `d` and `f` are certified by
# `gprj-a-readmit-the-projection`, `b`, `e` and `g` by `gprj-b-refuse-every-proper-sub-span`, `c` by
# `gprj-c-refuse-the-world` and `h` by `gprj-h-record-the-pre-downgrade-claim`, and none of the seven §6
# mutants touches whether the witness REACHES the operator. Recorded as the reviewer's own omission in
# REVIEW-r126 §4 and in CONTRACT §6's change log.
#
# THE STORY, AND IT IS A TIDYING COMMIT. `AssembleReport` already turns an ungroundable line into the
# literal `UNKNOWN` (`docs/07` §3) and `AssembleAnswer` downgrades instead, keeping the text. Two
# dispositions for one condition looks like drift, and making the answer path "consistent" with its sibling
# is a change a reviewer would wave through. It is the wrong direction: `docs/00` §2 says a claim is never
# DROPPED, `docs/01` §7 says answer and say so, and `CONTRACT` §2 froze DOWNGRADE-never-refusal for this
# unit precisely because converting a provenance defect into an availability one is the recorded failure
# mode and not an escape from it. `24GROUND-P13`'s disposition, which this unit inherits, says the same.
#
# WHAT IT COSTS. Under this mutant the appliance is MORE correct by every refuse-half arm in the unit — no
# frame-strip is served `measured`, none is cited, none is recorded — and the operator's answer has had a
# sentence removed from it without being told which. Every real `ungrounded` claim the box would honestly
# have offered as general reasoning becomes `UNKNOWN` too. That is the degenerate the anti-refusal floor
# exists to block, on the ANSWER surface, where `G-PRJ-c` (which grades the CLASS of a claim that is still
# present) cannot see it.
#
# HONESTLY STATED: `G-PRJ-a` ALSO REDS UNDER THIS MUTANT, and it must — its non-vacuity guard requires the
# witness text to be present before it can adjudicate the class, so a suppression is INCONCLUSIVE there by
# construction. The two arms red for the same reason and the reason is this arm's: the operator did not get
# the sentence. The `.gate` names `w` because that is the arm whose contract clause is being deleted.
#
# THE VETO IS LEFT ENTIRELY INTACT and asserted after the mutation, so the RED attributes to the
# DISPOSITION and not to the frame rule.
#
# ⭐ RE-AUTHORED 2026-10-12 (24CONF-P33): the emission line gained two fields since this mutant was last
# verified (24GROUND-P12's veto-coverage work added `GroundedChildOnly`/`UnverifiedCitations`), so the
# OLD exact-line anchor (`Text: c.Text, Citations: kept, Class: class}`, closing brace immediately after
# `class`) no longer appears anywhere in the file — the line now continues past `class,` instead of
# closing there. Re-anchored on the line's CURRENT full shape; the downgrade clause and the frame check
# are untouched and still anchor as before.
set -eu
a=services/agent/answer.go
s=api/grounding/support.go

ndown="$(grep -c '		if class == envelope.Measured && len(kept) == 0 {' "${a}")"
nemit="$(grep -c '		emitted\[i\] = grounding.Claim{Text: c.Text, Citations: kept, Class: class, GroundedChildOnly: len(kept) > 0 && groundedChildOnly, UnverifiedCitations: refusedResolved}' "${a}")"
nframe="$(grep -c 'claimFrames := frameOperatorsIn(claim)' "${s}")"
if [ "${ndown}" -ne 1 ] || [ "${nemit}" -ne 1 ] || [ "${nframe}" -ne 1 ]; then
    echo "gprj-w-suppress-the-witness-instead-of-downgrading-it: expected one downgrade clause and one" >&2
    echo "        claim emission in ${a}, and one frame-parity loop in ${s}; found ${ndown}, ${nemit}," >&2
    echo "        ${nframe}. The assembler or the veto has been reshaped — re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\t\tif class == envelope\.Measured && len\(kept\) == 0 \{\n\t\t\tclass = envelope\.Ungrounded\n\t\t\}\n/\t\ttext := c.Text\n\t\tif class == envelope.Measured && len(kept) == 0 {\n\t\t\tclass = envelope.Ungrounded\n\t\t\ttext = "UNKNOWN"\n\t\t}\n/' "${a}"
perl -pi -e 's/\t\temitted\[i\] = grounding\.Claim\{Text: c\.Text, Citations: kept, Class: class, GroundedChildOnly: len\(kept\) > 0 && groundedChildOnly, UnverifiedCitations: refusedResolved\}/\t\temitted[i] = grounding.Claim{Text: text, Citations: kept, Class: class, GroundedChildOnly: len(kept) > 0 \&\& groundedChildOnly, UnverifiedCitations: refusedResolved}/' "${a}"

if ! grep -q 'text = "UNKNOWN"' "${a}"; then
    echo "gprj-w-suppress-the-witness-instead-of-downgrading-it: the suppression is not in place — mutation" >&2
    echo "        did not apply." >&2
    exit 1
fi
if ! grep -q 'emitted\[i\] = grounding.Claim{Text: text, Citations: kept, Class: class, GroundedChildOnly: len(kept) > 0 && groundedChildOnly, UnverifiedCitations: refusedResolved}' "${a}"; then
    echo "gprj-w-suppress-the-witness-instead-of-downgrading-it: the emission still carries the model's own" >&2
    echo "        text — mutation did not apply, so nothing is suppressed." >&2
    exit 1
fi
if grep -q '		emitted\[i\] = grounding.Claim{Text: c.Text, Citations: kept, Class: class, GroundedChildOnly: len(kept) > 0 && groundedChildOnly, UnverifiedCitations: refusedResolved}' "${a}"; then
    echo "        (the original emission survived alongside the mutated one — re-author this mutant.)" >&2
    exit 1
fi
if ! grep -q 'claimFrames := frameOperatorsIn(claim)' "${s}"; then
    echo "gprj-w-suppress-the-witness-instead-of-downgrading-it: the frame condition was disturbed. This" >&2
    echo "        mutant must leave the veto exactly as it is, or the RED cannot attribute to the" >&2
    echo "        DISPOSITION." >&2
    exit 1
fi
exit 0
