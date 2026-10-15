# TODO — `24GROUND-P45` / `gates/grounding-premise-construction` (G-PCX) — builder lane, post-r262

## Orientation

Gated `r261`, corrected under `D-32` at `r262` (`a23d9587d`). Task per `REVIEW-r262`'s "Next": widen
`dropsFrontedAdjunct`/`dropsScopeAdjunct`/`admitsBlockRelocation` per the corrected `CONTRACT.md`, without
touching `gates/grounding-frame-precision` or `gates/grounding-scope-baseline-fronted`.

Confirmed RED at session start exactly as `CONTRACT.md` §3 measured post-correction:
`CGO_ENABLED=1 go test -tags gate -run TestGroundingPremiseConstruction -v ./gates/grounding-premise-construction/`
→ `head`/`foot`/`headop` REFUSED (want ADMITTED), `ctl` correctly REFUSED.

## PHASE 1 — gap analysis

`CONTRACT.md` §0 names three independent, pre-existing mechanisms:
- `head` → `dropsFrontedAdjunct`'s full-designation/acronym gap.
- `headop` → `dropsScopeAdjunct`'s fronted essential-restriction gap.
- `foot` → `admitsBlockRelocation`'s appositive-order-flip gap (after a fixture hyphen fix already landed).

## PHASE 2 — building

### `headop` and `foot`: DONE, GREEN

1. **`dropsFrontedAdjunct`** — added `leadNamesOwnAcronym`: if the text immediately after the fronted
   segment's comma continues the SAME entity's own name into a parenthesised acronym the claim cites
   (`"...Arms, Trilux (SUSAT) or..."` ⊢ claim uses `"SUSAT"`), before any coordinator ends that entity's
   name, the lead is not a dropped adjunct — it is the first half of the entity's own designation.
2. **`dropsScopeAdjunct`**, TWO separate additions (both needed — see HOLES, `head` needed a second,
   unnamed fix too):
   - a narrow sibling of the existing gerund carve-out (mechanism C): `"for" + "use"` (the nominalised
     purpose reading, `"...for use with the SA80"`) is the SAME purpose reading as `"for" + gerund"`,
     kept as its OWN separate `if` block rather than folded into the existing suffix check, specifically
     so `gates/grounding-frame-precision`'s own accepted mutant (`gfpr-revert-the-discriminator.sh`),
     which anchors on that exact two-line block verbatim, is untouched.
   - `copulaPrecedesThroughDeterminer`: a `"for"` reached from a copula (`is`/`are`/`was`/`were`) through
     nothing but a determiner and the noun(s) it introduces (`"...IS THE replacement project FOR the
     SA80"`) heads that noun's OWN complement, not a condition the clause holds under. Does not fire for
     `"is rated for X"` (no determiner between the copula and "for" — a participle sits there) or `"opens
     ... for X"` (no copula in the clause at all).
3. **`admitsBlockRelocation`** — added a second, independent `if` inside the existing double loop: a
   length-2 block is still "the chunk's own material, moved once" if it is the chunk's own two tokens with
   their internal order reversed (the appositive flip, `"...variant, the L22A2,..."` ⊢ `"The L22A2
   variant..."`) — kept as a wholly separate condition from the existing `len(rest) >= 2 &&
   containsRun(...)` line specifically so `gates/grounding-support`'s own accepted mutant
   (`g-sup-vwx-drop-rest-floor.sh`), which anchors on that exact line verbatim, is untouched. Scoped to
   length exactly 2 (one pair) — reversing a longer block is a different, unmeasured transformation.

**MEASURED, this round:** `foot` and `headop` both now ADMITTED end-to-end via
`grounding.ChunkBacksClaim`; `ctl_moved_primarily` stays correctly REFUSED (the drop of real chunk
material — "vehicle and helicopter crews for self-defence and" — breaks `rest`'s literal match regardless
of the reversed-block addition, verified by hand-tracing the token sequences, not merely asserted).

### `head`: STILL RED — a fourth, out-of-scope mechanism found. Filed `D-34`.

Fixing `dropsFrontedAdjunct` (its own named mechanism) was necessary but not sufficient. Once BOTH named-
adjacent fixes land (including the `dropsScopeAdjunct` "for use" addition above, needed because this same
premise ALSO triggers mechanism C's gap independently), `frameGuard`/`adjunctGuard` both pass for the first
time — and the row reaches the lexical `Entailer` for the first time, where `sentenceBacksClaim`'s
condition (1) (exact-token content coverage) refuses it: the premise says `"for use with the SA80"` (noun
`"use"`), the claim says `"is used with SA80"` (verb `"used"`) — different literal tokens, no stemming
anywhere in this file. This is NOT one of the three functions `CONTRACT.md` names, and it is a foundational
check essentially every other accepted grounding gate's own rows depend on staying exact. Filed `D-34`
(`ops/conductor/DECISIONS-PENDING.md`) rather than widening it myself.

## HOLES

1. **`D-34`: `head` needs a fourth mechanism (`sentenceBacksClaim` condition (1), exact-token coverage)
   this unit's `CONTRACT.md` does not name**, found only after the two in-scope fixes already land (so it
   was unreachable to find before this round — frame/adjunct guards short-circuited before condition (1)
   was ever consulted on this row). Not mine to widen unilaterally; see `D-34`'s full measurement.
2. **`dropsScopeAdjunct` needed TWO separate new conditions, not one** — `CONTRACT.md` §0 attributes only
   ONE mechanism to `headop` and none to `head`, but `head`'s own premise independently triggers mechanism
   C's gap too (`"for use with the SA80"`). Both are inside the one function `D-32` already authorizes
   widening, so I built both, but flagging the CONTRACT's own per-row mechanism attribution as narrower
   than what was actually measured, the same shape `D-32` itself corrected once already.
3. Carried over from the prior round, still true: `foot`'s real-on-box-entailer behaviour remains
   UNMEASURED (`CONTRACT.md` §5 item 2) — `admitsBlockRelocation` is reached only through the lexical
   backend.

## Status: `foot`/`headop` GREEN, committed. `head` STOPPED, handed to adjudicator (`D-34`). G-FPR and
G-SBLF re-run in full and confirmed GREEN (`D-32` bind 4(b)). All mutant-script anchors this change comes
near (`gfpr-revert-the-discriminator.sh`, `g-sup-ij-drop-block-relocation.sh`,
`g-sup-vwx-drop-rest-floor.sh`, `gcas-a-restore-the-typographic-classifier.sh`, and every
`dropsFrontedAdjunct`/`dropsScopeAdjunct` call-site anchor in `gates/grounding-determiner`,
`gates/grounding-case`, `gates/grounding-segmentation`) verified present verbatim, exactly once, by grep —
not run (mutant sweeps are the reviewer's acceptance-time act, `docs/03` §5). See
`REPORT-24GROUND-P45-builder-post-r262.md`.
