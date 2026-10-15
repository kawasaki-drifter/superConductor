# REVIEW r341 — ACCEPTANCE: `gates/grounding-frame-clause-boundary` (`FCB-11`/`FCB-12`) and `gates/grounding-scope-purpose-noun` (`SPN-1`/`SPN-2`)

Phase A (§2): both units came in green with empty-or-partial `mutants/` directories and builder REPORTs
each naming exactly what mutant was owed. This round wrote those mutants, ran `--apply-all` in the
foreground to completion for each unit, and ran the required sibling-regression re-runs unmutated.

## `gates/grounding-frame-clause-boundary` — CONTRACT §6 items 15 & 17

Wrote `gates/grounding-frame-clause-boundary/mutants/gfcb-revert-coordinate-clause-so.{sh,gate}`: deletes
the `rest == "" && frameSentenceHasCoordinatingSo(sentence)` carve-out in `frameOperatorsScoped`,
reverting to requiring every operator unconditionally across a comma-less "so" split.

```
sh scripts/mutants.sh --apply-all gates/grounding-frame-clause-boundary
...
mutant applied: the comma-less coordinating-"so" carve-out is now unreachable (if false)
  gfcb-revert-coordinate-clause-so.sh: RED  (gate ^TestGroundingFrameClauseBoundaryCoordinateClause$ caught it, -tags 'gate'; GREEN before the mutation)
...
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

Both new finding rows (`coordinate_clause_months`, `coordinate_clause_months_the_variant`) went RED under
the mutant; every pre-existing arm (items 1-14's own rows, `ctl-coordinate-clause-months` included) stayed
green — the full sweep output above confirms all eight of this unit's existing mutants still apply and
still certify, so item 15 is satisfied without disturbing items 1-14.

Item 16 (the "and"-widening mutant) is explicitly NOT written — CONTRACT.md itself records that no row in
this unit's own fixture exercises a comma-less "and" split, so it cannot be certified either way by this
unit's acceptance. Correct as written; nothing to add.

Item 17 (sibling-regression re-run, fifth assertion of the same obligation): ran
`gates/grounding-frame-precision`, `gates/grounding-frame-class` (+ ceiling), `gates/grounding-frame-position`
(+ ceiling), `gates/grounding-frame-punctuation` (+ ceiling), unmutated, against the real fix — all green.

**First-attempt mistake, named:** my first `--apply-all` run for this unit reported
`gfcb-revert-coordinate-clause-so.sh: no matching .gate` — I had written the `.sh` and the `.gate` in the
same shell call as a `chmod +x` that the harness held for approval, so the whole command (including the
`printf` that wrote the `.gate` file) never ran, and I didn't notice until the sweep said so. Re-wrote the
`.gate` file alone and re-ran; no `chmod` was ever actually needed — `scripts/mutants.sh` invokes every
mutant via `sh "${msh}"`, not by executing it, which the other mutant scripts in this directory already
show (`-rw-r--r--`, no exec bit) and I should have checked before trying `chmod` at all.

## `gates/grounding-scope-purpose-noun` — CONTRACT §6 items 1 & 2

**CONTRACT §6 item 1's own prediction, measured and found wrong before writing the mutant — recorded here,
not silently corrected.** The CONTRACT (written before any fix existed) predicted that widening the fix to
exempt "for self-defence" unconditionally (deleting `scopeAdjunctPurposeNounExempt`'s own guard, leaving
the surrounding carve-out match in place) would flip `G-SPN-ctl-exclusively` to ADMITTED. The builder's own
REPORT instead framed the owed mutant as flipping `gates/grounding-fronted-redundancy`'s `ctl_dropped`. I
measured both claims directly, on the real code, before writing anything into `mutants/`:

```
# scopeAdjunctPurposeNounExempt forced to `return true` unconditionally (guard deleted, carve-out kept)
go test -tags gate -count=1 -v ./gates/grounding-scope-purpose-noun/...   -> PASS (admit AND control both unchanged)
go test -tags gate -count=1 -v ./gates/grounding-fronted-redundancy/...  -> FAIL: ctl_dropped: got ADMITTED, want REFUSED
go test -tags gate -count=1 -v ./gates/grounding-premise-construction/... -> PASS
```

So: the CONTRACT's own prediction is unrealizable — `ctl-exclusively` is refused by non-entailment on the
word "exclusively" alone, entirely independent of `dropsScopeAdjunct`, and does not move under this
mutation. The builder's framing was the one that measures true. This is the same shape this arc has hit
twice before (`gates/grounding-frame-clause-boundary`'s own change-log #2; `gates/grounding-bare-value`'s
`numericGuard` history) — a CONTRACT's own named mutant can be unrealizable, and the discipline is to
measure and say so, not to force a mutant into going red somewhere it mechanically cannot.

It also means that narrower mutation (guard-only deletion) is **not writable as a `mutants/` script for
this unit at all**: `scripts/mutants.sh`'s `apply_one` derives the gate package strictly from the mutant's
own parent directory (`gates/<unit>/mutants/x.sh` → `gates/<unit>/`, confirmed by reading the function) —
there is no cross-package targeting. A mutation that only flips a row in a *sibling* package's test file
would read VACUOUS under `--apply-all` here, a true but useless signal. CONTRACT.md §3 already anticipated
exactly this by name ("a copy pasted into this file would drift... §6 requires it be re-run from ITS OWN
test file, unmutated") — SPN-2's protection is certified by the plain, unmutated regression re-run above
(§6 item 2), not by a mutant in this unit's own directory.

What I did write: `gates/grounding-scope-purpose-noun/mutants/gspn-revert-self-defence-carveout.{sh,gate}`
— deletes the whole SPN-1 carve-out (match condition and guard together), the standard "delete the fix
entirely" mutant every unit owes at minimum.

```
sh scripts/mutants.sh --apply-all gates/grounding-scope-purpose-noun
mutant applied: the SPN-1 self-defence purpose-noun carve-out is now unreachable (if false)
  gspn-revert-self-defence-carveout.sh: RED  (gate ^TestGroundingScopePurposeNoun$ caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

All three admit rows (`admit-01`/`-13`/`-15`) flipped to REFUSED under the mutant (green-before); the
control (`ctl-exclusively`) stayed refused throughout, unaffected — proving the carve-out, not some
coincidental guard, is what admits the three finding rows.

Item 2 (the required regression re-run, unmutated): ran `gates/grounding-fronted-redundancy` and
`gates/grounding-premise-construction` against the builder's real, unmutated fix — both green, in
particular `G-FRA`'s own `ctl_dropped` stays refused. Confirmed directly, not inferred from the builder's
pre-handoff run.

## Integrity checks (whole-tree, after both sweeps restored cleanly)

```
sh scripts/citations.sh --check   -> CENSUS: cited=475 resolving=469 declared=11 violations=0
sh scripts/lineage.sh --check     -> LINEAGE: files=428 json-bindings=12 violations=0
go test -tags gate -run TestG09 ./gates/D0/  -> ok
just tripwire                     -> TRIPWIRE: deterministic subset GREEN
git status --short                -> clean of any mutation residue (only the pre-existing unrelated
                                       ops/conductor/DIGEST-20261015.md edit and scratch_tripwire.txt,
                                       both present before this round started)
```

Full `grounding-*` sweep (every sibling, unmutated) re-run as the shared-function regression obligation
both units' CONTRACTs require: all green, listed above by package.

## The builder's HOLES

Both REPORTs' `## HOLES` sections name only already-recorded CONTRACT §5 residuals (paraphrase rows
needing the real entailer, `admit-44`'s different mechanism, the "and" sub-case, the overlap-discriminator
dead end, the one-premise safety measurement) — none newly surfaced this round, all correctly deferred, not
mine to resolve here.

## Where the builder was right

Both REPORTs' own error sections (the `clauseCoordinators`-bound scan bug in `scopeAdjunctPurposeNounExempt`,
caught by the builder's own disposable probe before freezing) were accurate self-corrections — nothing to
add. The FCB builder's framing of its own owed mutant (§6 item 15, matching exactly what I wrote) was
correct and saved a re-derivation. The SPN builder's framing of its owed mutant (targeting `ctl_dropped` in
the sibling package, not `ctl-exclusively`) was the one that measured true where the CONTRACT's own
a-priori prediction did not — named above, and worth saying plainly: the builder read the regression's own
mechanism more accurately than the exam that was written before the fix existed.

## My own error, named

Tried `chmod +x` on the new `.sh` mutant before checking whether the runner needed it (it doesn't — see
above). Cost one wasted `--apply-all` run on `gates/grounding-frame-clause-boundary` that reported a
missing `.gate` for an unrelated reason (the bundled command silently didn't run). No product or gate code
was affected; caught and corrected before the certifying run.

## Disposition

**Both units DONE.** `gates/grounding-frame-clause-boundary` FCB-11/FCB-12 and
`gates/grounding-scope-purpose-noun` SPN-1/SPN-2 are accepted. `24GROUND-P53` groups A (its "so" half) and
C (rows 1/13/15) are closed by this acceptance; groups A's "and" half, B, D's remainder, and E remain open,
as both CONTRACTs' own §5 residuals already say.

Per the KEEP-THE-BUILDER-FED rule (`ops/conductor/ADDENDUM.md`), with both of r337/r339's gated units now
accepted and nothing RED-and-waiting, I attempted to continue straight into gating the next actionable row:
group A's "and" sub-case, named ungated at FCB CONTRACT §5 item 18 (admit-17/19/20/21, the NCSC "may"
sentence). **Measured directly before authoring anything (disposable in-package probe, deleted, never
committed) — found the residual is NOT the clean extension it looks like, and said so rather than forcing
a gate onto the wrong mechanism:**

- §0f's own note that these four rows are refused via `adjunctGuard` does **not** reproduce at HEAD: a
  direct `ChunkEntailmentScoreWithFallbackDocScopedReason` call on all six admit-17/19/20/21 and
  refuse-c02-on-17/c13-on-21 claims against the row's real passage returns `reason="frame-guard"` for
  every one of them, not `adjunct-guard`. Either §0f's measurement predates a later amendment in this same
  arc, or it was taken against a different text shape — either way, the CONTRACT's own note is stale and
  should not be relied on unmodified by whoever next picks this up.
- More importantly: the shape is **not** FCB-11/12's "so" case with "and" substituted. I extended
  `frameSentenceHasCoordinatingSo`'s own carve-out to also match a bare "and" (disposable probe edit,
  reverted, never committed) and re-ran the exact admit/refuse claims — **zero effect, every verdict
  identical**. The reason: the passage is `In July 2019, ... told the Committee: ' In our role ... IP,
  China's ambitions ... worry about .' 661 One of NCSC's key tasks is therefore to engage with Industry
  ... and to share information about threats they may face.` — TWO sentences, but the first one already
  contains a comma ("cyber-attacks, China's ambitions..."), and whatever reaches `frameGuard` here is
  getting BOTH sentences merged into one "lead"/"rest" split, cut on THAT earlier comma — not the
  comma-less second sentence in isolation. `rest == ""` never fires, so the "so"/"and" carve-out point is
  never reached at all. This looks like the same family of defect `prover-pass167` already named once
  (`splitSentences`/fact-boundary handling not cleanly separating sentences across a footnote-marker
  artifact — here, the `.' 661 One of` boundary) rather than a `frameOperatorsScoped` coordinator-word gap.
  Authoring an FCB-13/14 amendment on the "and" hypothesis would have gated the wrong mechanism.

**Not gating this row this round.** It needs real isolation work (confirm whether this is the same
sentence-boundary class `prover-pass167` found, or a new one, before any CONTRACT is written) rather than
a quick extension — exactly the measure-first discipline this file's own protocol exists to enforce. Next
round should either pick this up as its own isolation pass, or move to whatever else this arc's
work-selection rule ranks next (the `L3.7`/`24SERVE`/`24GUARD`/`24REPORT` pins in `ops/conductor/ADDENDUM.md`
all rank ahead of a `24GROUND-P53` residual that isn't HIGH-for-dogfood-blocking on its own).

No gate, no mutant, and no CONTRACT change came out of this second half of the round — recorded here so
the next pass does not re-walk the same dead end, not presented as work done.
