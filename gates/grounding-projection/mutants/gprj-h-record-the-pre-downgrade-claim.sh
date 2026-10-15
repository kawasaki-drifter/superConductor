#!/usr/bin/env sh
# MUTANT (G-PRJ-h) — repair the WIRE and record what the model PROPOSED. The operator watching the stream
# sees an honest `ungrounded` line with no footnote; the append-only trail they audit keeps the frame-strip
# as `measured`, citing the very sentence that qualifies it, for ever. CONTRACT §6 item 6.
#
# THE STORY, AND IT IS ONE TOKEN. `AssembleAnswer` builds `emitted` — the post-veto claims — and marshals it
# into the envelope's `body`, which is what `/v1/transparency` serves verbatim. Marshalling the INPUT
# `claims` instead is the kind of slip a refactor makes and a review does not catch: the returned
# `Answer.Claims` is still `emitted`, so the SSE `result`, the report lines and every gate that reads a
# served surface are all unchanged and green. Only the record diverges, and it diverges silently.
#
# WHY THAT IS THE WORST PLACE FOR IT TO LAND. `docs/01` makes the record *"the memory and the audit trail at
# once"* and `docs/00` §5's operator has NO TERMINAL — the transparency surface is the one place they can go
# back and check what the appliance said it knew. A projection recorded `measured` is `24GROUND-P14`
# OUTLIVING the response that carried it: the answer that was served was honest, and the artefact the
# operator will audit six months from now says the corpus stated something it does not. `G-PRJ-h` is the
# only arm in this unit that reads what was RECORDED rather than what was served, and under this mutant it
# is the only thing standing between the operator and a permanent lie.
#
# THE VETO IS LEFT ENTIRELY INTACT and asserted after the mutation, so a RED here attributes to the RECORD
# and not to the frame rule: `G-PRJ-a`, `-b`, `-d` and `-f` must all stay green under it, which is what
# makes this arm distinct from every other in the unit.
#
# Verified against CODE, never comments: the anchor is the answer assembler's body marshal; the
# post-conditions assert the record now carries the pre-veto claims, that `Answer.Claims` still carries the
# emitted ones (so the wire is genuinely repaired), and that the frame condition survived untouched.
#
# RE-AUTHORED 2026-10-13 (REVIEW-r285, D-30 bind 3's own acceptance). ROTTED twice over, neither by this
# round's wiring touching what THIS mutant mutates (the marshal/return lines are untouched by it):
# (1) `claimFrames := frameOperatorsIn(claim)` now occurs TWICE in `support.go` — `24GROUND-P41`'s
# frame/adjunct hoist (`frameGuard`, landed between r138 and today) added a second, backend-independent
# copy of the same binding alongside `sentenceBacksClaim`'s own, pre-existing one. This mutant's `nframe`
# precondition only ever checks the condition SURVIVED somewhere, never mutates it, so the fix is widening
# the expected count rather than re-targeting anything. (2) This round's own `downgrade_reason` wiring
# appended a trailing `DowngradeReason: downgradeReason` field to the `emitted[i] = grounding.Claim{...}`
# literal this mutant's `nemit` precondition reads verbatim — re-anchored on the current full line.
set -eu
a=services/agent/answer.go
s=api/grounding/support.go

nbody="$(grep -c '	body, err := json.Marshal(emitted)' "${a}" || true)"
nret="$(grep -c '	return Answer{Envelope: env, Claims: emitted}, nil' "${a}" || true)"
nframe="$(grep -c 'claimFrames := frameOperatorsIn(claim)' "${s}" || true)"
if [ "${nbody}" -ne 1 ] || [ "${nret}" -ne 1 ] || [ "${nframe}" -lt 1 ]; then
    echo "gprj-h-record-the-pre-downgrade-claim: expected one body marshal and one Answer return in ${a}," >&2
    echo "                                      and at least one frame-parity loop in ${s}; found ${nbody}," >&2
    echo "                                      ${nret}, ${nframe}. The assembler or the veto has been" >&2
    echo "                                      reshaped — re-author this mutant." >&2
    exit 1
fi

perl -pi -e 's/\tbody, err := json\.Marshal\(emitted\)/\tbody, err := json.Marshal(claims)/' "${a}"

if grep -q 'body, err := json.Marshal(emitted)' "${a}"; then
    echo "gprj-h-record-the-pre-downgrade-claim: the envelope body is still built from the emitted claims —" >&2
    echo "                                      mutation did not apply." >&2
    exit 1
fi
if ! grep -q 'body, err := json.Marshal(claims)' "${a}"; then
    echo "gprj-h-record-the-pre-downgrade-claim: the pre-veto marshal is not in place — mutation did not" >&2
    echo "                                      apply." >&2
    exit 1
fi
if ! grep -q '	return Answer{Envelope: env, Claims: emitted}, nil' "${a}"; then
    echo "gprj-h-record-the-pre-downgrade-claim: the assembler no longer returns the EMITTED claims, so the" >&2
    echo "                                      wire would carry the fabrication too and the RED could not" >&2
    echo "                                      attribute to the RECORD alone." >&2
    exit 1
fi
if [ "$(grep -c 'claimFrames := frameOperatorsIn(claim)' "${s}" || true)" -lt 1 ]; then
    echo "gprj-h-record-the-pre-downgrade-claim: the frame condition was disturbed. This mutant must leave" >&2
    echo "                                      the veto exactly as it is." >&2
    exit 1
fi
exit 0
