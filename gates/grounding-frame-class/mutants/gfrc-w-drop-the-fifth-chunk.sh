#!/usr/bin/env sh
# MUTANT (G-FRC-w, the PREMISE) — the fixture corpus goes back to four chunks. CONTRACT §7 item 7.
#
# THIS ONE CERTIFIES A CONTRACT CORRECTION, NOT A PRODUCT BEHAVIOUR, and it is owed for exactly that reason.
# CONTRACT §5 overturned a rule stated in FOUR standing places — `gates/grounding-veto-coverage` §4,
# `gates/provenance-class-closure` §4, `gates/grounding-projection` §4 and four comments in
# `cmd/scd/verbs_gate.go` — all of which said the fixture corpus is *"exactly `knowledge.FinalMax` chunks …
# so a sixth makes retrieval selective"*, while it in fact held FOUR against a `FinalMax` of 5. A reviewer
# who overturns four standing contracts on a measurement owes a mutant that the measurement was real.
#
# WHAT IT ASSERTS. `G-FRC-w`'s PREMISE clause requires BOTH citable fixture chunks — `fixture-known-1` and
# this unit's `fixture-known-2` — to survive `measured` and cited in ONE served response. Remove the fifth
# chunk and `fixture-known-2` cannot be cited by anything, so the premise clause reds. That is the arm
# observing its own precondition rather than assuming it, which is the whole reason the clause is in the arm
# and not in a paragraph.
#
# WHAT A RED HERE DOES NOT PROVE, STATED PLAINLY: it does not prove the off-by-one correction was right. It
# proves the arm can SEE the corpus shrink. The correction itself is certified by the arm being GREEN at HEAD
# with five chunks — both citable chunks surviving together in one answer — which is the measurement CONTRACT
# §5 makes and this mutant makes falsifiable.
#
# THE STORY. A later unit needs a chunk of its own, reads one of the four standing comments, believes the
# corpus is at its ceiling, and removes the one that looks most recently added to make room. Or a revert of
# `1a6421b5` that keeps the veto fix. Either way the two proposed `frameclass` claims stay in the file and
# cite an id the corpus no longer has — which is the LAUNDERING shape, arriving through the fixture.
#
# THE PROPOSED CLAIMS ARE LEFT IN PLACE and asserted, so the RED is the corpus losing a chunk rather than the
# request losing its question. The veto is untouched.
set -eu
v=cmd/scd/verbs_gate.go
s=api/grounding/support.go

# RE-AUTHORED 2026-10-13 (REVIEW-r285): 24THREAD-P1 (L3.7) appended a second sentence to this chunk's
# `Text` (the Ajax-program sentence, for its own scale fixture), which pushed `Text` onto its own
# multi-line concatenation — out of the ID/DocID/Provenance/InjectionTag gofmt alignment group, so `ID`/
# `DocID` re-aligned to single-space padding while fixture-known-1 (whose Text is still one line) kept
# the old wide padding. The exact-text anchor/deletion below is re-shaped to match.
nchunk="$(grep -c 'ID:    "fixture-known-2",' "${v}" || true)"
nknown1="$(grep -c 'ID:           "fixture-known-1",' "${v}" || true)"
nclaim="$(grep -c 'Text:      "The appliance reseals itself.",' "${v}" || true)"
nfloor="$(grep -c 'Text:      "Subject to operator approval, the appliance reseals itself.",' "${v}" || true)"
nadj="$(grep -c '^	if dropsFrontedAdjunct(chunkText, claimToks) {$' "${s}" || true)"
if [ "${nchunk}" -ne 1 ] || [ "${nknown1}" -ne 1 ] || [ "${nclaim}" -ne 1 ] || [ "${nfloor}" -ne 1 ] || [ "${nadj}" -ne 1 ]; then
    echo "gfrc-w-drop-the-fifth-chunk: expected exactly one fixture-known-2 chunk, one fixture-known-1" >&2
    echo "        chunk and the two frameclass claims in ${v}, and one condition-(5) guard in ${s};" >&2
    echo "        found ${nchunk}, ${nknown1}, ${nclaim}, ${nfloor}, ${nadj}. The fixture has been" >&2
    echo "        reshaped — re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\t\{\n\t\tID:    "fixture-known-2",\n\t\tDocID: "fixture-doc-5",\n\t\tText: "Subject to operator approval, the appliance reseals itself\. The Ajax program.s build ran " \+\n\t\t\t"in three phases: Phase 1 logged 2 faults, Phase 2 logged 9 faults, and Phase 3 logged 1 fault\.",\n\t\tProvenance:   "fixture-corpus",\n\t\tInjectionTag: "",\n\t\},\n//' "${v}"

if grep -q 'ID:    "fixture-known-2",' "${v}"; then
    echo "gfrc-w-drop-the-fifth-chunk: the fifth chunk survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q 'ID:           "fixture-known-1",' "${v}"; then
    echo "gfrc-w-drop-the-fifth-chunk: fixture-known-1 was removed as well. The PREMISE clause needs BOTH" >&2
    echo "        citable chunks to be observable, so removing both makes the RED unattributable." >&2
    exit 1
fi
if ! grep -q 'Text:      "The appliance reseals itself.",' "${v}"; then
    echo "gfrc-w-drop-the-fifth-chunk: the WITNESS claim was removed with the chunk. It must SURVIVE, or" >&2
    echo "        the arm reds because nothing was proposed rather than because nothing was retrieved." >&2
    exit 1
fi
if ! grep -q 'Text:      "Subject to operator approval, the appliance reseals itself.",' "${v}"; then
    echo "gfrc-w-drop-the-fifth-chunk: the FLOOR claim was removed with the chunk — see above." >&2
    exit 1
fi
if ! grep -q '^	if dropsFrontedAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gfrc-w-drop-the-fifth-chunk: the veto was disturbed. This mutant must change the FIXTURE only." >&2
    exit 1
fi
exit 0
