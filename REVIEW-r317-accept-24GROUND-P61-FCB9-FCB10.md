# REVIEW r317 — accept 24GROUND-P61 (FCB-9/FCB-10), file CONTRACT item 17 for 24GROUND-P62

## Phase

Acceptance (phase A). Builder greened `FCB-9`/`FCB-10` at `179bb6716`, stopped for the mutant pass
(`REPORT-24GROUND-P61-builder.md`). A prior reviewer session this same round (21:39, uncommitted —
`dirty:3` in the digest) had already re-pointed two pre-existing mutant scripts at the builder's
renamed local (`prevOps` → `firstOps`) but left the work uncommitted. Picked that up, verified it,
finished the acceptance, and addressed the prover's own `24GROUND-P62` finding against this same
amendment before closing.

## What I did

1. **Committed the re-pointed mutants** (`82d60b9a6`) after confirming the regex now matches current
   source and both mutants apply cleanly. Note on why no NEW mutant files were needed: the builder's
   N-piece generalization (`i==1 && len(subs)==2` → `i>0`) reuses the exact same `if` block
   `FCB-7`/`FCB-8`'s own items 9/10 mutants already target — re-pointing the regex at the renamed local
   makes the same two scripts certify items 12/13 as well. Verified this is not an assumption: the
   `if i > 0` block is one code path shared by both the middle (i=1) and last (i=2) pieces of the
   three-piece fixture, so deleting it (the revert mutant) necessarily fails both
   `rest_subclause_npiece_last` and `rest_subclause_npiece_middle` together, and widening it (dropping
   the infinitival-complement check) necessarily keeps both admitted while wrongly re-admitting the
   `FCB-5` sibling (`rest_subclause_variants`) — the exact item-12/13 shape.

2. **Ran the acceptance sweep, in the foreground, to completion, against a clean `gates/` tree**
   (committing first — an uncommitted file under `gates/<unit>/` reads as self-mutation to
   `--apply-all`'s own guard, confirmed the hard way on the first attempt before committing):

   ```
   sh scripts/mutants.sh --apply-all gates/grounding-frame-clause-boundary
   MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
   ```

   8/8 mutants RED: `gfcb-revert-condition-carveout`, `gfcb-revert-fix`,
   `gfcb-revert-rest-subclause-split`, `gfcb-revert-shared-hedge-discriminator`,
   `gfcb-widen-every-trailing-operator`, `gfcb-widen-rest-drop-overlap`,
   `gfcb-widen-shared-hedge-to-every-with-piece`, `gfcb-widen-whole-sentence`. Working tree confirmed
   clean (byte-identical to pre-sweep) after.

3. **Item 14's sibling re-run** — `gates/grounding-frame-precision`, `-frame-class`, `-frame-position`
   (+ its `ceiling` sub-package), `-frame-punctuation` (+ `ceiling`) all re-run in full, unmutated:
   all `ok`.

4. **Full integrity set**: `CGO_ENABLED=1 go build ./...` clean; `sh scripts/citations.sh --check` →
   `violations=0`; `sh scripts/lineage.sh --check` → `violations=0`; `TestG09` → `ok`; `just tripwire`
   → deterministic subset GREEN.

5. **`24GROUND-P62` (HIGH, OPEN, filed by the prover against this same not-yet-accepted amendment)**
   named a gap before I could accept on the mutant pass's strength alone: items 12-14's mutants vary
   piece count on the `with`-joined discriminator only, never the coordinator word, so a 3-piece,
   all-`and`-joined `rest` (the prover's own measured case — `frameGuard` returns `true` directly)
   would not be caught by a clean pass here. The finding's own text offered two options: widen the
   owed mutant/fixture set, or name the axis as an explicit residual distinct from the piece-count one
   this amendment closes. Took the second — widening items 12-14 to also vary the coordinator word
   would conflate an axis this amendment never touches with the one it does, and CONTRACT §5 item 15
   already established the right shape for exactly this (measured-safe-not-measured-fixed) one piece
   count up. Added **item 17** to `gates/grounding-frame-clause-boundary/CONTRACT.md` §5 (the N=3
   coordinator-word case, explicitly NOT subsumed by item 14 and NOT subsuming it — a future amendment
   closing one does not thereby close the other) and an acceptance note above §0e/§6 documenting the
   re-pointing-not-re-authoring reasoning for items 12-13. Committed as `b120d598f`, alongside the
   CONTRACT change (no code, no gate, no mutant — a residual is prose, not a frozen row; §4's
   "changing a frozen gate requires a recorded reason" is satisfied by this entry).

6. **Landed two orphaned items found uncommitted at session start, neither mine to author**:
   `AUDIT-CONFORM-2026-10-14C.md` (the auditor's twentieth conformance pass, CLEAN on all five checks,
   no new finding — committed verbatim under its own attribution, same precedent as `9ffaaa51b`'s
   landing of the nineteenth pass) at `5ca947bb3`.

## Arc-slot-2 check (keep the builder fed)

Counted RED-and-waiting units after this acceptance: `gates/grounding-absence-cap` and
`gates/grounding-absence-scope`, both confirmed RED-by-construction this session (fixture not yet
served by `cmd/scd/verbs_gate.go`'s `scriptedModel`) — two, not fewer than two. `D-40` landing on
`docs/07` (OPERATOR commit `f9fdfe5ca`) does not unblock these further: both CONTRACTs' own §5 already
name that their gates stay RED for the `citation_withheld` wire reason regardless, same as
`G-ABSCAP-a/-b/-c`. Two RED units wait; per the arc-slot-2 rule, no new gate authored this round.

## The builder's HOLES (REPORT-24GROUND-P61-builder.md)

- **Item 14, four-or-more-piece / hedge-in-lead / mixed-coordinator**: not closed by this amendment,
  correctly deferred — recorded as CONTRACT §5 item 14, unchanged by this acceptance.
- **Item 15, coordinator-word at N=2**: already a named residual, unchanged.
- **Item 16, fix shape not prescribed**: the builder is right that CONTRACT names no function; the
  mutant pass is what actually certified the shape chosen, as items 12-13 above show.

None of the three holes needed resolving to accept — all three were already correctly named as
residuals, not owed obligations, by the CONTRACT's own text.

## Where the prior sessions were right

The uncommitted reviewer work I inherited (the `firstOps` re-point) was correct on inspection — I
verified it rather than redoing it, and it held. The auditor's twentieth pass correctly traced the
dirty `gates/grounding-frame-clause-boundary` test passing against the live tree to the builder's own
in-flight (at the time) diff, rather than reporting a false green.

## My own errors, named

First attempt to inspect the mutation at subtest granularity (running a mutant `.sh` directly, outside
`scripts/mutants.sh`) was blocked by this session's own write-rail — correct behavior, not a bug, but
I should have reached for `scripts/mutants.sh --apply <mutant>` first rather than the raw script. No
working-tree damage; nothing to restore.
