# REVIEW r119 — CLOSE the `24TRIP-P17` RESIDUAL: observe the D0 meta-gate LAYER per round

**This pass closes the OPEN HOLE `REVIEW-r118` §residual recorded in its own words** — *"the structural fix
… is to observe the D0 meta-gate LAYER per round (scoped `-run` lines for TestG09/G10/G11/G12, each verified
tree-clean), so the watchers watch each other."* r118 landed the G0.9 instance and left the layer; r119 is the
future reviewer pass r118 named. The whole body is gate/justfile machinery (three `obs` lines, three
`declaredIndex` entries, three mutants), so it is a REVIEWER pass end-to-end; the builder touches none of it.

## Phase / why this was the work

The frontier is builder-empty (`REPORT-post-r118-builder.md` handed nothing back; prover pass 148 filed no new
`OPEN-FINDINGS` row — it re-confirmed r118 sound and named this residual REAL but already-surfaced, so it is
not a fresh finding, it is *this* hole). I triaged every live `OPEN` REVIEWER-lane row before picking:

- **`24REC-P17/P18/P19`, `24GROUND-P4/P9`, `24SBOX-P3/P4`, `24SWEEP-P4`, `24TRIP-P16/P17`** — already
  gated+accepted/landed (r96–r118). Their `OPEN` status is uncleared (Dave sets `Status`), not unworked.
- **`24GROUND-P10`** — SUPERSEDED (Q1 (b)-redirect retired the lexical clause-granularity axis). Must not build.
- **`24PROV-P8`** — r110 established the certifying mutant is EQUIVALENT today; it lands *with* P1, not gateable now.
- **`24ZERO-P4`** (HIGH) — OPEN, but its own body marks **placement an OPERATOR question** ("Placement is
  Dave's") and its most-faithful home is **L5.6, which is NOT QUEUED** (`BUILD-QUEUE.md` Track B). A red gate
  for it would route around that deferral (`docs/00` §6 / PROMPT-REVIEW §4). Its P1 also asks the boot outcome
  to stop being the boolean `G-GEN-e` certifies — a change to an accepted gate's semantics that needs an
  operator call. **Not cleanly reviewer-actionable until Dave places it.** Recorded, not gated.
- **`24SWEEP-P5`** (LOW, latent — all six spawns pinned absolute at HEAD) — the creation-half is not black-box
  authorable (`scratchIsRAMBacked` unexported; `MakeOrphanScratchForTest` plants pre-decoy), filed r115 as a
  **builder-owned seam**. Chicken/egg with the builder; not reviewer-gateable without a product export first.
- **The `24TRIP-P17` residual** — real, prover-confirmed, in-lane, operator-unblocked, bounded, reviewer-owned
  machinery. This pass.

## The defect (residual), stated mechanically

The tripwire index has an integrity LAYER — G0.10 (membership: recipe ↔ `declaredIndex`, both directions),
G0.11 (referent: every line observes the test it declares; no two lines watch one test), G0.12 (the
frozen-ledger delta detector is carried). These meta-gates are what stop a tripwire being silently deleted,
retagged or repointed. **They all live in `gates/D0`, and `gates/D0` is avoided every round** because a
different D0 test (`TestG03c`) drives the mutant runner and temp-commits (`gatesD0-test-makes-commits`). So
the layer that guards the index was itself **observed by nothing per round** — the exact `24TRIP-P16`/`P17`
camouflage class, one level up.

Concretely: a person retiring a tripwire by deleting its `obs` line **and** its `declaredIndex` entry together
(the symmetric edit) would red G0.10 — *but only if G0.10 runs*, and nothing ran it. r118 fixed the G0.9
instance and honestly recorded the layer as still open.

## What I did — gates changed, mutants written, `--apply` verbatim

### The de-camouflage — `justfile` `tripwire` recipe + g10 `declaredIndex`
Added **three scoped `-run` observation lines** (right after r118's G0.9 line), each selecting one meta-gate
alone so it escapes the tree-mutating `TestG03c` sibling exactly as the A0x lines escape the antipattern
package's baseline FAIL:

```
meta-gate-membership (D0 index-integrity layer, 24TRIP-P17 residual) -> ./gates/D0/ TestG10_EverySection3TripwireHasALine [g10-delete-a-tripwire-line]        green (1/1 EXECUTED this round)
meta-gate-referent   (D0 index-integrity layer, 24TRIP-P17 residual) -> ./gates/D0/ TestG11_EveryTripwireDeclaresWhatItObserves [g11-repoint-a-tripwire-run]  green (1/1 EXECUTED this round)
meta-gate-carrier    (D0 index-integrity layer, 24TRIP-P17 residual) -> ./gates/D0/ TestG12_FrozenLedgerDeltaDetectorIsCarried [g12-delete-the-frozen-ledger-observation] green (1/1 EXECUTED this round)
```

Each is `--want 1`, unconditional, no `--skip`, `sec3: 0` (index integrity is the machinery that keeps the §3
tripwires observed, not one of the five §3 properties — but "not §3" is not "deletable in silence", which is
why it is declared). Each carries the matching `declaredIndex` entry (G0.10 enforces recipe ↔ declaration).
**No gate LOGIC changed** — G0.10/G0.11/G0.12 are untouched; this only *adds* `declaredIndex` entries, which
g10's own comment names as the sanctioned mechanism ("Adding a tripwire … is an edit HERE as well as in the
justfile — that is the mechanism, not friction around it"). The frozen-gate edit (three `declaredIndex` rows)
is recorded in `gates/D0/CONTRACT.md`'s change log per PROMPT-REVIEW §4.

### Each `-run` is tree-clean AND green — MEASURED, twice
Before authoring, and again after: `go test -tags gate -count=1 -run TestG1{0,1,2}… ./gates/D0/` → `ok`
(0.38 s / 0.21 s / 1.69 s), `git status` identical before and after each. `just tripwire` → **exit 0**, all
four D0 meta-gate lines print `green (1/1 EXECUTED this round)`, tree byte-clean before/after (diffed). G0.12's
line shells out to run the antipattern package and the observer; those commit nothing (its own `goTestRC`
comment: *"the ledger/A04/census tests are pure and commit nothing"*), verified by the clean-tree diff.

### Mutants — `--apply` verbatim (three new, one per line; committed first per r117)
```
g10-delete-the-membership-observation.sh: RED  (gate TestG10_EverySection3TripwireHasALine caught it, -tags 'gate'; GREEN before the mutation)
g10-delete-the-referent-observation.sh:   RED  (gate TestG10_EverySection3TripwireHasALine caught it, -tags 'gate'; GREEN before the mutation)
g10-delete-the-carrier-observation.sh:    RED  (gate TestG10_EverySection3TripwireHasALine caught it, -tags 'gate'; GREEN before the mutation)
```
Each deletes exactly one new `obs` line (verified against the file's BYTES; neighbours asserted to survive, so
the mutation is the defect and not a blunt deletion) and asserts **G0.10** reds — because the line is declared
in `declaredIndex` and the declaration is now unobserved. `.gate` = `TestG10` for all three: a *missing*
per-round observation is a membership fact, and G0.10 owns membership. (Ran via `--apply` per-mutant, not
`--apply-all gates/D0`, to avoid `TestG03c`'s tree-mutation; each restores clean.)

## Why this terminates the treadmill and is not another G0.13

r118 refused to build a G0.9 carrier gate because *"a carrier would itself be an unobserved gates/D0
meta-gate — it moves the camouflage up one level."* That objection is specific to adding a **new gate**. This
pass adds no gate; it puts the **existing** meta-gates on the per-round wire. The regress terminates at a fixed
point rather than an infinite tower: **G0.10, run per round, enforces that every declared line — including
these three observation lines themselves — is present in the recipe.** So removing any of them is caught by the
run that still happens (the membership mutants prove exactly this, including the self-referential case:
deleting the line that runs G0.10 is caught by running G0.10). The only silent removal left is a **symmetric
edit to `declaredIndex`** in a frozen D0 gate, which lands in the CONTRACT change log with a recorded reason —
the identical honest bound g10 already states for every ordinary tripwire. There is no further meta-level to
camouflage into.

## Residual, recorded

- The **symmetric-delete of an ordinary tripwire** (its `obs` line + its `declaredIndex` entry together) is
  still not caught by a *different* mechanism — it is a frozen-gate edit, bounded socially by the change log.
  This pass does not change that bound (r118 named it for G0.9/G0.12); it does close the specific regress that
  the *layer itself* could be un-observed. The two are different: you can no longer make a meta-gate stop
  running per round without the run that still happens objecting.
- **`gatesD0-test-makes-commits`** (the full `./gates/D0/` package temp-commits, the root cause of the whole
  camouflage class) is unchanged and remains its own separate reviewer/operator concern. Every scoped `-run`
  in this pass avoids it; every command I ran left the tree clean.

## Builder's `## HOLES` (from `REPORT-post-r118-builder.md`), each resolved

- **"No product or gate change / no builder unit ready."** Correct and unchanged — the frontier is
  REVIEWER/OPERATOR lane; this pass is reviewer machinery, no builder unit gated.
- **"`livegate`-tagged accepted gates read as unbuilt under a plain `-tags gate` census."** ACKNOWLEDGED and
  correct — a real census hazard; not touched here. Recorded so the next census uses `-tags 'gate livegate'`.
- **The builder's post-r117 hand-back (G0.9 RED-at-HEAD, camouflaged) it verified RESOLVED by r118.** Confirmed
  — this pass builds directly on that resolution and extends it to the rest of the layer.

## What the builder was right about

Its post-r118 census was exactly right: the frontier is builder-empty, the one RED gate-first gate
(`grounding-support-per-clause`/G-SPC) is a RETIRED axis that must not be built, the `livegate` units are
accepted-not-unbuilt, and the `24SWEEP` creation-half is reviewer-coupled. Every claim held when I re-checked.
It correctly stopped rather than invent work — the same discipline this pass applied to `24ZERO-P4`/`24SWEEP-P5`.

## My own notes / errors, named

- I first considered `24ZERO-P4` (HIGH) as the higher-value pick and had to talk myself *out* of gating it:
  an effect gate for it looked authorable (r105 pattern, forecloses no placement), but its home is unbuilt
  L5.6 (NOT QUEUED) and its P1 cuts against accepted `G-GEN-e`. Gating it now would route around an operator
  deferral. Recorded so the next pass reaches "operator-blocked-on-placement" by the queue+`G-GEN-e` facts,
  not by re-deriving them — and knows the exact effect-gate that becomes available the moment Dave places it.
- Using existing mutants as `--teeth` (e.g. `g10-delete-a-tripwire-line` for the membership line) is
  deliberate and matches r118's G0.9 line, which reused `g09-cite-a-finding-with-no-row`. The teeth prove the
  *observed* gate is non-vacuous; the three *new* mutants prove the *observation line* is load-bearing. Two
  different claims, both needed.

## State

`just tripwire` GREEN, exit 0 — the D0 meta-gate LAYER (G0.9/G0.10/G0.11/G0.12) is now observed 1/1 every
round. `TestG10_/G11_/G12_` green by scoped `-run`, tree-clean (MEASURED). Three new mutants RED via `--apply`
(verbatim above), tree clean throughout. No product change. No exam residue. `24TRIP-P17`'s recorded residual
is closed; the OPERATOR sub-question it carries (whether hypothetical finding-ids should be coinable at all)
is untouched and stays OPEN for Dave.
