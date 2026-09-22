# REVIEW r200 — accept `gates/worthalook-resolve` (G-WALR-c), repair rotted G-WALR-b mutant

**Lane:** reviewer, under the standing L5.7-shell pin (`ops/conductor/ADDENDUM.md` §4). Picks up
`REPORT-R3-1-LIVE-builder.md`: the builder greened the reopened `G-WALR-c` gate
(`c50fb8249`/`de9b1e046`) against the CONTRACT `REVIEW-r199` authored. This round is the mutant pass
`docs/03-METHOD.md` §3 requires before a reopened unit is DONE again.

## What I did

1. **Confirmed G-WALR-c green at HEAD** (`de9b1e046`): `TestGWALRc_MixedClassAnswerStillResolvesDocID`
   PASS.
2. **Ran the rot check first** (`sh scripts/mutants.sh --verify-applies gates/worthalook-resolve`,
   `docs/03-METHOD.md` §"run the tree-wide rot check EVERY round"): `g-walr-b-fabricated-doc-id.sh` had
   ROTTED. The builder's fix (`c50fb8249`) moved the class gate from `e.Class` (once, before the loop)
   to `c.Class` (per claim, inside the loop) — the exact line `g-walr-b`'s Python anchor matched no
   longer exists verbatim. `g-walr-a-stale-doc-id.sh` still applied (its anchor is the citation-return
   line, untouched by the fix).
3. **Repaired `g-walr-b-fabricated-doc-id.sh`**: re-derived the `old_fn` anchor against
   `cmd/scd/worthalook.go` as it now stands. The mutation's *intent* (strip every honesty check, hand
   back the first doc id found in the map) is unchanged — only the anchor moved.
4. **Authored `g-walr-c-envelope-class-gate.sh`/`.gate`** — the CONTRACT's own §4 obligation ("At
   acceptance, after the builder greens G-WALR-a/b, the reviewer writes at minimum..." — extended here to
   G-WALR-c since this is a reopened-unit acceptance, not the original one). This mutant reintroduces
   `R3-1-LIVE` itself, byte-for-byte the pre-fix shape (`git show c50fb8249`): gate on `e.Class` once
   before the loop instead of `c.Class` per claim. Not an adjacent or hypothetical defect — it is the
   exact regression the operator hit live.
5. **Committed the three files** (`gates/worthalook-resolve/mutants/`) before running the sweep — an
   uncommitted file under `gates/<unit>/` reads as SELF-MUTATION to the runner's baseline check
   (confirmed: `--verify-applies` reported `SELF-MUTATION — it modified the gate dir it certifies` before
   the commit landed, `all 3 recorded mutant(s)... still apply` after).

   **Attribution note, recorded honestly:** the commit that landed these three files on disk is
   `79535e98e`, an operator-authored commit ("L3.8 Explainer + §3 AMENDED... docs/00 §3+§6") that was
   made by a concurrent process while my own `git commit -- gates/worthalook-resolve/mutants/` was
   blocked by `guard-bash.sh` (the constitution-doc rail: `docs/00-PRODUCT.md`/`docs/02-DELIVERABLES.md`
   were dirty in the working tree from that same concurrent operator edit, and the hook refuses ANY
   commit while a constitution doc is dirty, not just one that stages it). My own commit attempts never
   succeeded; the concurrent process's commit swept my already-staged files in along with its own. The
   *content* is exactly what I authored and verified (confirmed via `git show 79535e98e -- gates/
   worthalook-resolve/mutants/`); the commit *message* and authorship line do not mention this reviewer
   round. Recording this here rather than silently accepting a clean-looking history — the record is
   worth more than a tidy attribution line.
6. **Ran the sweep, foreground, to completion, twice** — `--apply-all` (CI tier) then `--apply-live` (box
   tier, real Ollama, `provisioning/loadout.json` present):

   ```
   sh scripts/mutants.sh --apply-all gates/worthalook-resolve
     g-walr-a-stale-doc-id.sh:      DEFERRED (livegate)
     g-walr-b-fabricated-doc-id.sh: DEFERRED (livegate)
     g-walr-c-envelope-class-gate.sh: RED (gate TestGWALRc_MixedClassAnswerStillResolvesDocID, -tags gate; GREEN before mutation)

   sh scripts/mutants.sh --apply-live gates/worthalook-resolve
     g-walr-a-stale-doc-id.sh:        RED (gate TestGWALRa_GroundedRowResolvesInLibrary, -tags gate livegate; GREEN before mutation)
     g-walr-b-fabricated-doc-id.sh:   RED (gate TestGWALRb_UngroundedRowCarriesNoDocID, -tags gate livegate; GREEN before mutation)
     g-walr-c-envelope-class-gate.sh: RED (gate TestGWALRc_MixedClassAnswerStillResolvesDocID, -tags gate; GREEN before mutation)
   MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
   ```

7. **Integrity checks** (all at HEAD `79535e98e`):
   ```
   sh scripts/citations.sh --check        # violations=0
   sh scripts/lineage.sh --check          # violations=0
   go test -tags gate -run TestG09 ./gates/D0/   # ok
   ```

## Disposition

**`gates/worthalook-resolve` is DONE again** — G-WALR-a/b/c all measured, all sound (RED under mutation,
GREEN without it), `mutants/` no longer rotted. `R3-1-LIVE` (HIGH, `OPEN-FINDINGS.md`) is closed on its
WIRE half; the UI half was already built (`REPORT-R3-1b-R3-2a-swiftui-builder.md`) and is an operator
dogfood-verify obligation per the CONTRACT's own §3, unchanged by this round.

## The builder was right about

`REPORT-R3-1-LIVE-builder.md` correctly declined to author G-WALR-c's mutant itself ("`CONTRACT.md` §4
reserves G-WALR-c's mutants... for the reviewer") and correctly flagged that `G-WALR-a`/`G-WALR-b` were
not re-run live in its own pass rather than silently assuming they still held — exactly the gap this
round's `--apply-live` pass closed.

## Holes carried forward, unchanged

- **`24WALR-P1`** (the shared `Retrieve{TopK: MaxLimit}` 1000-chunk ceiling) — untouched by this fix,
  recorded in CONTRACT §3, not gated (product-decision-sized, per that section's own reasoning).
- **`24COND-GATELIVE-1`** (MED, `R3-1-LIVE`'s own generalization: all-or-nothing fixture pairs gate-green
  over the realistic middle of an axis) — a reviewer-authoring-practice question, not resolved by this
  round; noting that G-WALR-c is itself the first instance of applying that lesson (a mixed-class fixture,
  not another extreme).

## Next, per the pin's ordering

`R3-2` (session persistence, LIVE-observed but marked built) or `H-L57-1`'s remaining unblocked
sub-steps — whichever is actionable next under the severity-ordering rule
(`ops/conductor/ADDENDUM.md` §4).
