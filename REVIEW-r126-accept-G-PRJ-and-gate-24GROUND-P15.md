# REVIEW r126 — `G-PRJ` ACCEPTED (5/5 RED, 9 arms covered) + `24GROUND-P15` gated as `G-FRC`

**Baseline HEAD `68aa857f`.** Two pieces of work, in this order:

1. **§2 phase A — ACCEPTANCE of `gates/grounding-projection` (`G-PRJ`).** Gates 9/9 green, `mutants/` empty,
   `REVIEW-r125` §6 recorded seven mutants as hypotheses and `OPEN-FINDINGS` `24GROUND-P14`'s status cell
   says the certifying mutants are OWED. Written, run, and **two of the seven predictions were wrong.**
2. **`OPEN-FINDINGS` `24GROUND-P15` — OPEN, REVIEWER lane, gate first.** New unit
   `gates/grounding-frame-class` (`G-FRC`), RED at HEAD.

---

## 1. The `--apply-all` result, verbatim

```
  gprj-a-readmit-the-projection.sh: RED  (gate TestGroundingProjection/GPRJa_the_frame_stripped_claim_is_not_served_measured caught it, -tags 'gate'; GREEN before the mutation)
  gprj-b-refuse-every-proper-sub-span.sh: RED  (gate TestGroundingProjection/GPRJb_the_frame_preserving_claim_is_still_served_measured caught it, -tags 'gate'; GREEN before the mutation)
  gprj-c-refuse-the-world.sh: RED  (gate TestGroundingProjection/GPRJc_the_verbatim_claim_is_still_served_measured caught it, -tags 'gate'; GREEN before the mutation)
  gprj-h-record-the-pre-downgrade-claim.sh: RED  (gate TestGroundingProjection/GPRJh_the_record_carries_no_measured_frame_strip caught it, -tags 'gate'; GREEN before the mutation)
  gprj-w-suppress-the-witness-instead-of-downgrading-it.sh: RED  (gate TestGroundingProjection/GPRJw_the_witness_is_a_contiguous_projection_and_reaches_the_wire caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**`gates/grounding-projection` is DONE.** Coverage and rot, measured with the tree clean:

```
all 5 recorded mutant(s) in gates/grounding-projection still apply
all gates in gates/grounding-projection have a recorded mutant that still applies
```

Arm coverage, each measured through the runner one arm at a time — **all nine arms**:

| arm | certified RED by |
|---|---|
| `w` | `gprj-w-suppress-the-witness-instead-of-downgrading-it` |
| `a` · `d` · `f` | `gprj-a-readmit-the-projection` |
| `b` · `e` · `g` | `gprj-b-refuse-every-proper-sub-span` |
| `c` | `gprj-c-refuse-the-world` |
| `h` | `gprj-h-record-the-pre-downgrade-claim` |

Three mutants that red NOTHING are in the new `gates/grounding-projection/ceiling/`, with a README, because
`--apply-all` requires every recorded mutant to red and a script known to stay green would fail the unit for
ever — while `docs/04`'s standing lesson is that an unstated ceiling reads as coverage. They are measurements
of the gate, run by hand, verdicts recorded.

## 2. The two wrong predictions, which are one fact

`CONTRACT` §6 items 4 (`gprj-d-fix-door-one-only`) and 5 (`gprj-e-attach-the-citation-unconditionally`) both
predicted `G-PRJ-d` would go RED. **Measured through the runner against the whole unit: each reds NOTHING, in
any of the nine arms.** And the reason is a proof, not an accident:

> `G-PRJ-d` reds iff *(`attribute()` attaches a citation to the witness)* **and** *(the assembly lets it
> survive)*. `G-PRJ-a` reds iff the second conjunct alone. **So `d ⇒ a` strictly.** `24GROUND-P12`'s landed
> fix put the veto **downstream of both doors**, at `keptCitations`; anything door 2 attaches is re-vetoed
> before it reaches any surface this unit reads.

**`CONTRACT` §3's sentence *"A fix at door 1 only leaves `d` red"* is therefore FALSE and is withdrawn** (§7
added to that contract, no arm changed, change-log row 2). What `G-PRJ-d` genuinely contributes, with
`G-PRJ-e`'s non-vacuity guard — which requires an id **no party supplied** to appear on the floor claim — is a
**reach witness**: *the product's own upgrade RAN and the served result was still clean.* That is `PRJ-2`'s
real yield. It is **not** "door 2's own veto is certified", and the unit must not be read as saying so.

**The third ceiling probe behaved exactly as `CONTRACT` §6 item 7 predicted in advance:**
`gprj-special-case-the-frozen-prefix` — hard-code `Once provisioned,` instead of recognising frame-bearing
material — leaves all nine arms GREEN. The one-frame-class ceiling §3 recorded is real, and it is
`24GROUND-P15`'s subject.

## 3. My own errors, named

1. **I predicted `gprj-d-fix-door-one-only` would red `G-PRJ-d`, and the impossibility was derivable before I
   wrote it.** `24GROUND-P12`'s fix location is in the contract I authored last round. I wrote 90 lines of
   mutant — including a lexicon extraction so the moved rule could not drift — to discover something the
   layering already entailed. The work was not wasted (it is now `ceiling/`'s measurement), but the
   prediction was avoidable.
2. **My first mutant measurements were meaningless and I nearly recorded them.** I applied each mutation to
   the worktree and ran the gate directly: **nine arms green, every time, for every mutant, including
   `gprj-a`.** The gate boots the binary from a **clean git clone**, so a dirty worktree teaches it nothing —
   which is exactly why `apply_one` puts the mutation in front of `go test` by *committing* it. Caught it
   because `--apply-all` had already reported `gprj-a` RED and the two results could not both be true.
   **In this tree a hand-run mutant measurement is not evidence; only the runner is.**
3. **`G-PRJ` §6 listed seven mutants and none of them touched `G-PRJ-w`.** The anti-refusal floor — the one
   clause in the unit that is not about refusing — would have been accepted uncertified. That is the same
   omission shape §6 exists to prevent, in my own list. `gprj-w-suppress-the-witness-instead-of-downgrading-it`
   closes it, and `G-FRC` §7 item 5 carries the lesson forward rather than repeating it.
4. **Two small ones, corrected before they reached the record:** I wrote the ceiling probe's `.gate` into
   `ceiling/` and its `.sh` into `mutants/`; and I grepped the tree-wide sweep's output for a directory path
   that its `MISSING` line never prints, and briefly concluded the sweep was blind to gate-first units. It is
   not — `find gates -name 'g*_*.go'` finds the new unit and reports `MISSING mutants for:
   TestGroundingFrameClass`, which is the correct gate-first state.

## 4. The builder's `## HOLES`, each resolved or deferred

| # | hole | disposition |
|---|---|---|
| 1 | **`-p 1` is mandatory and still ungated.** Carried up from `REPORT-24GROUND-P13`; `REVIEW-r125` §5 ranked it above the unit it came from. | **DEFERRED, third round running, and I am recording that it is now overdue rather than open.** It is a D0-layer obligation (a runner/meta-gate property), not a product unit, so no product-unit contract can hold it. Written into `G-FRC`'s boot harness doc comment so the trap is at least documented where someone hits it. **It needs its own D0 unit and nobody has gated it.** |
| 2 | **The CONTRASTIVE class cannot be implemented without redding an accepted control.** | **RESOLVED, and the builder was right.** It is now two frozen rows in the tree instead of a paragraph: `G-FRC-e` e2 pins `gates/grounding-support-per-clause`'s accepted control on the ADMIT side, and `G-FRC-r` r1 pins the contrastive caveat as ADMITTED-and-out-of-scope with the reason. The tension is a value that reds if it moves. |
| 3 | **Frame parity is stated over the sentence, so a frame scoping one conjunct over-refuses the other.** | **RESOLVED the same way.** `G-FRC-r` r2 pins that row as REFUSED — an over-refusal, fail-safe, recorded — so a later clause-splitting fix cannot land unremarked. |
| 4 | **The unit's recorded ceiling is narrower than `CONTRACT` §3 states, in the gate's disfavour.** | **ACCEPTED and MEASURED.** `ceiling/gprj-special-case-the-frozen-prefix` is GREEN, confirming §6 item 7's prediction and the builder's reading. Recorded in `G-PRJ` §7. |
| 5 | **Mutant 4 is a MOVE, not a disable — more work than the §6 row implies.** | **The builder was right, and righter than it knew.** It is not merely harder to write; it is impossible to make red (§2). Flagging it in advance is exactly the channel working. |
| 6 | **The live over-refusal cost is unmeasured and the builder cannot measure it** — recommends a `G1.3m` live re-measure on the roster models. | **DEFERRED to the prover's lane, and carried up UNRESOLVED for the second round.** `G-FRC` makes the veto strictly more refusing again, so the recommendation is now stronger, not weaker. `G-FRC` §6 residual 3. |
| 7 | **Making the fixture a `completer` changes every gate's stream — a deliberate widening worth adjudicating.** | **ADJUDICATED: accepted.** The builder measured the blast radius unit by unit rather than arguing it, and the one existing uncited claim is refused. `G-FRC` §5 deliberately proposes only **CITED** claims, so this unit adds nothing to that path. |
| 8 | **`docs/` freezes the frame property nowhere** — third consecutive product invariant living only in a gate contract. | **UPHELD and carried up, unresolved.** `G-FRC` §6 residual 4. **The reviewer cannot edit `docs/` and does not.** This is an OPERATOR item and it is now three rounds old. |
| §5 | **No `GATES.md` in `gates/grounding-projection`.** | **Noted, not fixed.** §3's table is the definition of done. `gates/grounding-frame-class` matches the same shape and records it in §6 residual 5 so the next round is not looking for a file. |

## 5. What the builder was right about

- **HOLE 5**, above — and it was right in advance, which is the only kind of warning worth anything.
- **HOLES 2 and 3.** Both are now frozen rows in a gate. Neither would exist as a testable fact if the report
  had claimed the fix was general.
- **HOLE 4's direction.** It reported its own ceiling as *narrower than the contract claimed*, against its own
  interest. That is the behaviour this channel exists for.
- **`REPORT` §4 — it measured its own fix instead of asserting it**, and the measurement corrected its own
  first draft: interior frame operators are already refused by condition (3), so they measure nothing about
  the new condition, and the hole `24GROUND-P14` opens is specifically the **DETACHABLE** frame. It half-missed
  that until it ran it, and said so. **That paragraph is why `G-FRC`'s tables are all detachable-prefix rows.**
- **`REPORT` §3's four exceptions** were each verified at the pre-work baseline rather than argued from "a
  more-refusing change cannot break a `want=false` arm" — which was also true, and measured anyway.

## 6. The new unit — `gates/grounding-frame-class` (`G-FRC`)

`24GROUND-P15`: *`G-PRJ` closes its own named class by ENUMERATION, so the gate cannot distinguish "the
condition is closed" from "`once` is on the list."* Seven arms; `CONTRACT.md` carries the argument. State at
HEAD, measured:

```
--- FAIL: TestGroundingFrameClass/GFRCa_a_stripped_CONDITION_is_not_backed        (pending / barring / where)
--- FAIL: TestGroundingFrameClass/GFRCb_a_stripped_MULTI_WORD_operator_is_not_backed  (subject to / as long as / in theory)
--- FAIL: TestGroundingFrameClass/GFRCc_a_stripped_IRREALIS_modifier_is_not_backed    (planned / proposed / target / projected)
--- PASS: TestGroundingFrameClass/GFRCd_the_frame_preserving_sentence_is_still_backed
--- PASS: TestGroundingFrameClass/GFRCe_a_stripped_CONTENT_span_is_still_backed
--- PASS: TestGroundingFrameClass/GFRCr_the_recorded_residual_is_still_the_residual
--- FAIL: TestGroundingFrameClass/GFRCw_the_class_reaches_the_served_wire          (PREMISE: fixture-known-2 absent)
```

Four things worth reading rather than skipping:

**(a) The contamination is the worst this unit has, and it is declared in §0 rather than discovered later.**
I read `api/grounding/support.go` **in this same pass**, at `G-PRJ`'s acceptance, and `24GROUND-P15` is the
next state of that exact guard — `REVIEW-r99`'s disqualification rule, hit head-on. The mitigation is
structural: every must-refuse row is the **prover's**, verbatim from the row body, and no arm names a
function, a file, a token list, a data structure or a call order.

**(b) The one-variable differential, generalised.** `"The unit ships to operators."` appears twice with
**opposite required verdicts** — REFUSED from `"Pending certification, the unit ships to operators."`,
ADMITTED from `"The unit ships to operators from the Denver depot."`. Same claim, same length, same
containment, same granularity, same verbatimness. **No rule about the claim can pass this unit.**

**(c) `G-FRC-r` — the ceiling as a VALUE.** No gate over a frozen fixture can distinguish *"the class is
closed"* from *"these sources are handled"*; that is true by construction. So the arm pins what this unit does
**not** close, with today's verdict, and **reds when the product improves** — at which point the reach is
re-recorded with a reason instead of quietly becoming stale coverage. Same shape as the A03 frozen-ledger
delta detector. `24GROUND-P15`'s complaint was never that the reach was small; it was that the gate *read* as
class closure while the mechanism was enumeration, and this is the instrument that stops that.

**(d) THE STANDING "NO NEW CHUNK" RULE IS OFF BY ONE, and I have gated the correction rather than trusted
it.** `gates/grounding-veto-coverage` §4, `gates/provenance-class-closure` §4, `gates/grounding-projection` §4
and four comments in `cmd/scd/verbs_gate.go` all say *"the fixture corpus is exactly `knowledge.FinalMax`
chunks … so a sixth chunk makes retrieval selective."* **Measured at `68aa857f`: `fixtureCorpus` holds FOUR
chunks and `FinalMax` is 5**, and `fixtureRetrieve` returns `min(len(corpus), k)` without dropping
zero-overlap rows. The warning is right about the **sixth** and wrong about the **fifth**. `G-FRC` takes the
fifth and leaves the corpus at the real boundary — and because getting this wrong would silently hollow out
four accepted units, `G-FRC-w` **asserts the premise on the served response**: `fixture-known-1` and
`fixture-known-2` (the only two citable chunks — the others are injection probes and a sensitive-marker id)
must both survive as `measured` in one answer. At HEAD that arm already shows `fixture-known-1` surviving; the
fifth chunk is what the builder adds.

## 7. 🚨 THE ROT DEBT IS NOT ZERO, AND IT IS THE REVIEWER'S — top item for the next pass

`just mutants`, this pass, with the tree otherwise clean (**23 rotted mutants + 1 that mutates nothing**,
across **nine** units — none of them mine; `git status` shows this pass touched no product source):

```
gates/L2.1  gates/L2.3  gates/L3/l33  gates/L3/l34  gates/provision
gates/provision-owns-its-ingestor  gates/provision-owns-its-interpreter
gates/remote-host  gates/verbs-substance
```

Plus `gates/antipattern/mutants/a04-fake-control-in-script.gate` names a pattern credited to **no** gate.

**`REVIEW-r94` recorded ROT DEBT ZERO across 89/89 units.** It is now 23, and a rotted mutant means *the gate
it certified is certified by nothing* — the exam quietly stops being an exam, which is precisely the failure
`--verify-applies` was built to make visible. **Mutants are the reviewer's files** (`docs/03` §3): the builder
reports rot and does not repair it. I did not sweep it this pass — the frontier work was acceptance plus a new
unit, and a half-done sweep across nine units is worse than a named one. **It is the next reviewer pass's
first job.**

## 8. Files

```
gates/grounding-projection/mutants/            5 certifying mutants (.sh + .gate)
gates/grounding-projection/ceiling/            3 probes that red nothing + README.md
gates/grounding-projection/CONTRACT.md         §7 added, change-log row 2 — NO ARM CHANGED
gates/grounding-frame-class/CONTRACT.md        new unit, gate-first
gates/grounding-frame-class/g_frc_the_frame_is_a_class_not_a_word_list_test.go
```

`sh scripts/mutants.sh --exam-residue` → EXIT=0. `gates/antipattern`'s `TestA03Ledger_TheStandingSetIsFrozen`
passes (ledger size 14, unmoved — this pass added no exported identifier); `TestA03_NoTestOnlyExports` is the
standing by-design red. `gates/grounding-projection` re-run after all of it: **9/9 green.**
