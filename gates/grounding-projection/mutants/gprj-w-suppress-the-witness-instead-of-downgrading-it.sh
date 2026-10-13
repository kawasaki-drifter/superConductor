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
# serve with its own text intact is served `UNKNOWN` instead — a strictly LESS informative answer, on a
# claim this unit's own `G-PRJ-f`/`G-PRJ-h` require the RECORD to carry nonetheless, so the record and the
# answer would visibly disagree about what the model said.
#
# THE VETO IS LEFT ENTIRELY INTACT and asserted after the mutation, so the RED attributes to the
# DISPOSITION and not to the frame rule: `G-PRJ-a`, `-b`, `-c`, `-d`, `-e` must all stay green under it.
#
# RE-AUTHORED 2026-10-13 (REVIEW-r285, D-30 bind 3's own acceptance). ROTTED by this round's own
# `downgrade_reason` wiring (`e466f1949`): the emission struct literal gained a trailing
# `DowngradeReason: downgradeReason` field, so the old exact-line anchor (which ended at
# `UnverifiedCitations: refusedResolved}`) stopped matching — `--apply-all` failed to apply with
# `nemit` found 0. Re-anchored on the current full line; the mutation itself is unchanged in intent
# (suppress TEXT, leave `downgradeReason` computed correctly either way — this mutant's story is the
# TEXT disposition, not the reason field, so `downgradeReason`'s own assignment is left untouched and
# still reaches the emitted claim under this mutant).
set -eu
a=services/agent/answer.go
s=api/grounding/support.go

ndown="$(grep -c '		if class == envelope.Measured && len(kept) == 0 {' "${a}" || true)"
nemit="$(grep -c '		emitted\[i\] = grounding.Claim{Text: c.Text, Citations: kept, Class: class, GroundedChildOnly: len(kept) > 0 && groundedChildOnly, UnverifiedCitations: refusedResolved, DowngradeReason: downgradeReason}' "${a}" || true)"
nframe="$(grep -c 'claimFrames := frameOperatorsIn(claim)' "${s}" || true)"
if [ "${ndown}" -ne 1 ] || [ "${nemit}" -ne 1 ] || [ "${nframe}" -lt 1 ]; then
    echo "gprj-w-suppress-the-witness-instead-of-downgrading-it: expected one downgrade clause and one" >&2
    echo "        claim emission in ${a}, and at least one frame-parity loop in ${s}; found ${ndown}," >&2
    echo "        ${nemit}, ${nframe}. The assembler or the veto has been reshaped — re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\t\tdowngradeReason := ""\n\t\tif class == envelope\.Measured && len\(kept\) == 0 \{\n\t\t\tclass = envelope\.Ungrounded\n/\t\ttext := c.Text\n\t\tdowngradeReason := ""\n\t\tif class == envelope.Measured && len(kept) == 0 {\n\t\t\tclass = envelope.Ungrounded\n\t\t\ttext = "UNKNOWN"\n/' "${a}"
perl -pi -e 's/\t\temitted\[i\] = grounding\.Claim\{Text: c\.Text, Citations: kept, Class: class, GroundedChildOnly: len\(kept\) > 0 && groundedChildOnly, UnverifiedCitations: refusedResolved, DowngradeReason: downgradeReason\}/\t\temitted[i] = grounding.Claim{Text: text, Citations: kept, Class: class, GroundedChildOnly: len(kept) > 0 \&\& groundedChildOnly, UnverifiedCitations: refusedResolved, DowngradeReason: downgradeReason}/' "${a}"

if ! grep -q 'text = "UNKNOWN"' "${a}"; then
    echo "gprj-w-suppress-the-witness-instead-of-downgrading-it: the suppression is not in place — mutation" >&2
    echo "        did not apply." >&2
    exit 1
fi
if ! grep -q 'emitted\[i\] = grounding.Claim{Text: text, Citations: kept, Class: class, GroundedChildOnly: len(kept) > 0 && groundedChildOnly, UnverifiedCitations: refusedResolved, DowngradeReason: downgradeReason}' "${a}"; then
    echo "gprj-w-suppress-the-witness-instead-of-downgrading-it: the emission still carries the model's own" >&2
    echo "        text — mutation did not apply, so nothing is suppressed." >&2
    exit 1
fi
if grep -q '		emitted\[i\] = grounding.Claim{Text: c.Text, Citations: kept, Class: class, GroundedChildOnly: len(kept) > 0 && groundedChildOnly, UnverifiedCitations: refusedResolved, DowngradeReason: downgradeReason}' "${a}"; then
    echo "        (the original emission survived alongside the mutated one — re-author this mutant.)" >&2
    exit 1
fi
if [ "$(grep -c 'claimFrames := frameOperatorsIn(claim)' "${s}" || true)" -lt 1 ]; then
    echo "gprj-w-suppress-the-witness-instead-of-downgrading-it: the frame condition was disturbed. This" >&2
    echo "        mutant must leave the veto exactly as it is, or the RED cannot attribute to the" >&2
    echo "        DISPOSITION." >&2
    exit 1
fi
exit 0
