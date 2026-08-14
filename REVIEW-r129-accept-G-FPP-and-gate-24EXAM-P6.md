# REVIEW r129 — ACCEPT `G-FPP` (6/6 RED, each arm hit by exactly one mutant) · gate `24EXAM-P6` as `G0.3u` · the referent that was wrong in a cell I wrote

**Phase A then phase C.** `gates/grounding-frame-punctuation` was green 6/6 with an empty `mutants/`, so this
pass read `api/grounding/support.go` and wrote the exam's teeth; then it took queue position 1 from
`REVIEW-r128` §8 and gated `24EXAM-P6`.

---

## 1. WHAT I DID

- **Six certifying mutants** written into `gates/grounding-frame-punctuation/mutants/` and run.
- **The blast radius of every mutant measured across all six arms** (6 × 6), not predicted.
- **Two frozen-artefact corrections**, both of them mine, recorded in `CONTRACT` change log #2 — and the unit
  **re-certified after the edit**, against the edited bytes.
- **`G0.3u` authored** (`gates/D0/g03u_the_marker_is_written_by_the_certifying_runner_test.go`), RED at HEAD
  on both halves that observe the finding, with `gates/D0/CONTRACT.md`'s change-log row.
- **87 units swept for rot** (`--verify-applies`): four carry findings, named in §6.
- `just tripwire` — **GREEN** with the new RED D0 gate in the tree (measured after adding it).

## 2. THE MUTANT PASS — verbatim

```
$ sh scripts/mutants.sh --apply-all gates/grounding-frame-punctuation
  gfpp-a-restore-the-comma-dependence.sh: RED  (gate TestGroundingFramePunctuation/GFPPa_the_same_adjunct_reaches_the_same_verdict_punctuated_or_not caught it, -tags 'gate'; GREEN before the mutation)
  gfpp-c-spend-the-site-closure.sh: RED  (gate TestGroundingFramePunctuation/GFPPc_the_closed_trailing_site_is_still_closed caught it, -tags 'gate'; GREEN before the mutation)
  gfpp-d-refuse-the-frame-preserving-sentence.sh: RED  (gate TestGroundingFramePunctuation/GFPPd_the_frame_preserving_sentence_is_still_backed caught it, -tags 'gate'; GREEN before the mutation)
  gfpp-e-widen-the-head-set-onto-the-served-floor.sh: RED  (gate TestGroundingFramePunctuation/GFPPe_a_stripped_CONTENT_span_is_still_backed caught it, -tags 'gate'; GREEN before the mutation)
  gfpp-r-agree-by-admitting-both.sh: RED  (gate TestGroundingFramePunctuation/GFPPr_the_recorded_residual_is_still_the_residual caught it, -tags 'gate'; GREEN before the mutation)
  gfpp-r-delete-the-fronted-comma-rule.sh: RED  (gate TestGroundingFramePunctuation/GFPPr_the_recorded_residual_is_still_the_residual caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**Run twice** — once at `f4e417bb` and again after the `e2` prose correction of §3, so the certification is
against the bytes now in the tree. `24GROUND-P17` / `G-FPP` is **DONE**.

### ⭐ EACH MUTANT REDS EXACTLY ONE ARM, AND THAT WAS MEASURED RATHER THAN HOPED

The runner only grades the arm a `.gate` names. A mutant that also reds three other arms is a blunt
instrument whose RED attributes to nothing in particular, so I applied each mutation and ran the **whole
unit**:

| mutant | a | b | c | d | e | r |
|---|---|---|---|---|---|---|
| `gfpp-a-restore-the-comma-dependence` | **RED** | **RED** | green | green | green | green |
| `gfpp-c-spend-the-site-closure` | green | green | **RED** | green | green | green |
| `gfpp-d-refuse-the-frame-preserving-sentence` | green | green | green | **RED** | green | green |
| `gfpp-e-widen-the-head-set-onto-the-served-floor` | green | green | green | green | **RED** | green |
| `gfpp-r-delete-the-fronted-comma-rule` | green | green | green | green | green | **RED** |
| `gfpp-r-agree-by-admitting-both` | green | green | green | green | green | **RED** |

Tree byte-clean after every application (checked each time; prover pass 154's lesson is that an un-reverted
mutant reads as EXIT=0 everywhere).

### ⭐⭐ `CONTRACT` §3's ⭐ CLAIM IS NOW TRUE BY RUN, AND IT IS THE FIRST TIME IN THIS ARC

`gfpp-r-delete-the-fronted-comma-rule` deletes condition (5) — the fronted-comma rule — and `G-FPP-r` goes
**RED**. The identical deletion moved **no arm of `G-FRC` (7 arms) and no arm of `G-FPS` (6 arms)**, both
measured and published as ceiling probes. So the rule that two accepted units could not observe at all is
observed here, and the second `-r` mutant shows the observation is not only of DELETION: narrowing (5) onto
(6)'s head table — a refactor that reads like tidying — reds it too.

**I claimed this in a contract before it was run, one round after being wrong about exactly this kind of
claim** (`REVIEW-r127` said `G-FPS-c` observed condition (5); `gfps-x` falsified it). It happened to be right
this time. The rule stands: it was a hypothesis until the run.

## 3. MY OWN ERRORS, NAMED — three, and two of them were in artefacts I had already frozen

**(a) `CONTRACT` §4's `e2` cell named the WRONG accepted unit, and so did the gate file.** Both said refusing
that row "breaks an accepted, mutant-certified unit on the wire" and pointed at **`gates/verb-cite`**.
MEASURED under `gfpp-e`:

| unit | at HEAD | under `gfpp-e` |
|---|---|---|
| `gates/verb-cite` | ok (3/3 ran, no skips) | **ok — observes nothing** |
| `gates/guard-output` `G-GO-cite-a` | ok | **FAIL** |
| `gates/grounding-frame-class` `G-FRC-e` | ok | **FAIL** |
| `gates/grounding-frame-position` `G-FPS-e` | ok | **FAIL** |
| `gates/grounding-projection` (9 arms) | ok | ok |
| `gates/grounding-support`, `-veto-coverage` | ok | ok |

The claim was true and its **referent** was wrong: the wire consequence lands on `gates/guard-output`, whose
`G-GO-cite-a` needs that claim's marker citation to reach the wire — and the veto's refusal drops it.
Corrected in both places, recorded as `CONTRACT` change log #2, unit re-certified afterwards. **Correcting a
certified gate's prose is a change to a frozen artefact; this paragraph and that row are the recorded reason.**

**(b) `CONTRACT` §7 item 3's mutant cannot red the arm it was written for.** "Refuse every comma-less
prepositional opening" reaches **no row of `G-FPP-e`** — six open with `The`, one with `Valve A`, and `e3`
opens with the subordinator `Once` behind a comma. It reds `G-FPP-d`. The mutant was re-aimed as a head-set
widening (`at`, `from`), which reds `e2` and `e4`, and the rename is recorded rather than quiet.

**(c) I predicted `gfpp-d` would red `G-FPP-e` as well. FALSE — measured green.** My reasoning was that
`e1`'s `per minute` truncates to the bare `per`, a structural token, so the phrase would be content-empty.
It is not: `per` survives `contentTokens`, so the phrase is `per` and it SURVIVED into the claim. Three
predictions wrong out of six mutants, in a unit whose contract said to expect exactly that.

## 4. WHAT THE BUILDER WAS RIGHT ABOUT — the eighth time, and one of them is a proof

**`REPORT-24GROUND-P17-builder.md` §6 predicted the shape of the `G-FPP-c` mutant before it existed**: *"to
red `G-FPP-c` a mutant must change how the phrase is FOUND or how 'dropped' is DECIDED, because bounding
alone provably cannot give the trailing site back."* The mutant that reds `c` restricts the head scan to the
sentence-initial position — it changes how the phrase is FOUND — and every bounding-only mutation I tried
either left `c` green or reddened `a` with it. **The prediction held and it was derived, not guessed.**

**The builder also declined to run `go test -tags gate ./gates/...`** because it temp-commits uncommitted
work, and said so with the reference. That is the discipline `24RUN-P11` was filed for, honoured without
being asked.

**And it named its own new ceiling in the commit that landed it** (HOLE 1) rather than leaving it for the
next round — which is what let prover 157 measure that the recorded hole is *not* the live one (§5).

## 5. THE BUILDER'S `## HOLES` — each resolved or deferred with a reason

1. **The retained-token collision ceiling (a false ADMIT the fix introduced).** **SUPERSEDED BY MEASUREMENT,
   not by me.** `24GROUND-P19` (prover 157, appended to `OPEN-FINDINGS` at `ecc387cf`) measured that this
   hole's own witness row is ADMITTED at `41399b19` too — a break at a CONTENT token is by proof a token that
   survived the pre-fix phrase — so it **cannot move a verdict**, while the live entrance is a different one:
   the bound tests the RAW field against `claimSet` and survival tests `contentTokens`, two different
   tokenisers, and the monotonicity proof this unit's safety argument rests on is FALSE. **NOT ACTED ON THIS
   PASS**: that row carries **no `Status`** — the prover left the column empty, as the file's own rule
   requires — so it is not yet routed to any lane, and gating an unadjudicated row is the reviewer choosing
   its own queue. **It is queued first for the round after Dave sets it.**
   **What I can say now, and it belongs in the acceptance rather than in a later round:** the class
   `24GROUND-P19` names is **invisible to all six arms of this unit and to every mutant I wrote**, because
   every arm is a (chunk, claim, verdict) row and **no fixture row can express which tokeniser produced a
   set**. `G-FPP` is accepted as certified — the arms are sound and the teeth are real — and it does not
   cover that axis.
2. **The head set fires where it should not (`for` as a nominal complement), third independent
   measurement.** **PARTLY GATED NOW, in the direction the builder could not**: `gfpp-e` prices the *other*
   half — widening the head set to close the ceiling reds a served claim's observer — so the arc now has a
   mutant that says out loud what enumerating this table costs. The ceiling itself still has **no ledger
   row** and I still cannot file one; carried by description, fourth time.
3. **`G-FPP-a` cannot distinguish the real closure from a punctuation-stripping head table.** DEFERRED, as
   `CONTRACT` §6 residual 2 already states. The mutant pass narrows it: `gfpp-c` separates a re-bounding fix
   from a POSITION fix, which is the specific wrong fix the finding names. It does not separate a bound from
   a comma-stripping table, and no arm here does.
4. **The LIVE over-refusal cost, fifth round unmeasured** (retrieval never surfaces the sentence; corpus at
   `FinalMax` = 5). DEFERRED — a product change, not the reviewer's. **But this pass produced the arc's first
   SERVED observation on this axis in the over-refusal direction**: under `gfpp-e`, `gates/guard-output`
   `G-GO-cite-a` goes red on the wire. That is a mutant-driven measurement, not a live draw, and it does not
   discharge the hole.
5. **The 17 shipped-corpus verdict changes that no gate observes.** DEFERRED, with the reason: all 17 are
   sub-clausal fragments (`pump has a`, `is QX-1187.`, `load. The`) and freezing them as values pins noise —
   and `24GROUND-P19` measures that this exact function is still moving, so a frozen census of it would be
   re-recorded next round. **Queued as a candidate arm** for the unit that gates the head set, where the
   rows would mean something.
6. **`-p 1` is mandatory and ungated, sixth round.** NOT DONE — it is queue position 3 and I took position 1.
   Obeyed by hand again in every figure above.
7. **`docs/` freezes the frame property nowhere, seventh.** OPERATOR (`24INTENT-Q7`). Carried up, fifth time.
8. **Fourth consecutive round of lexical hardening on the axis `docs/00:116` redirected.** OPERATOR
   (`24INTENT-Q7`). Carried up unchanged. **`24GROUND-P19` makes it a fifth**, and it is now a defect *in*
   the hardening rather than a limit *of* it.

## 6. THE ROT SWEEP — 87 units, four findings, none of them this round's

`--verify-applies`, one unit per invocation, whole tree:

| unit | mutant | state |
|---|---|---|
| `gates/L2.1` | `g21d-class-optional.sh` | **NO-OP** (exits 0, changes nothing — certifies nothing) |
| `gates/L2.1` | `g21e-open-class.sh` | **ROTTED** |
| `gates/L2.3` | `g-l23q-sweep-detach-downgraded-to-unmount.sh` | **ROTTED** |
| `gates/L2.3` | `g-l23r-detach-downgraded-to-unmount.sh` | **ROTTED** |
| `gates/L2.3` | `g-l23s-detach-downgraded-to-unmount.sh` | **ROTTED** |
| `gates/remote-host` | `grh-g-b-pinning-the-path-of-ps-…` | **ROTTED** (its own comment forbids re-pointing the grep) |
| `gates/verbs-substance` | `gvsub-b-membership-removed.sh` | **ROTTED** |

**None is in the grounding family, so none was caused by this round's `support.go` change.** They are debt,
they are mine to repair (mutants are the reviewer's), and **this is a LOWER BOUND** — `--verify-applies`
answers *does it still apply*, and `REVIEW-r127` measured that a mutant can keep applying and stop redding,
which only `--apply-all` sees. **Queued at position 2.** Not repaired this pass, and I am naming that rather
than letting a sweep with a number in it read as a clean bill.

## 7. THE NEW UNIT — `G0.3u`, `gates/D0` (`24EXAM-P6`)

**Gated, RED at HEAD, no implementation read** — `24EXAM-P6` is about `scripts/mutants.sh`, which exists, so
the honest statement is narrower than the usual one: **I read the finding's census and the marker's own
helper (`--exam-mark-worktree`, because `G0.3t` drives it) and I did not read `apply_one` to write this
gate.** The gate names one mechanism — the marker file's path — and its header declares why.

**Three halves.** 1 and 2: on `--apply` and on `--apply-all` — the two routes every certification in this
project uses, including §2's — a mutation live in the working tree must be MARKED. 3: after a confirmed
restore the marker must be gone, the tree byte-clean, `--exam-residue` exit 0.

**The observation is taken by the gate the runner itself invokes, at the instant it invokes it**, so there is
no sampling race — the prover ran one at 1 Hz for 12 s and did not win it. Measured at HEAD:

```
half 1 (--apply)      : mutated marker=absent      -> RED
half 2 (--apply-all)  : mutated marker=absent      -> RED
half 3 (anti-stale)   : PASS  (verified reachable by downgrading halves 1-2 to Logf for one run)
```

**`G0.3t` cannot see this and never could**: it CREATES the state it detects by calling a helper shipped for
the purpose, so it certifies *the detector reads the marker* and is structurally incapable of observing
*which runners write it*. That is prover pass 154's law one turn on, and it is the reason this gate
manufactures nothing.

**RESIDUAL, NAMED NOT DROPPED: the `restore_tree`-FAILURE arm is not covered.** The finding calls it the
direct one because it needs no race, and I could not force a restore failure from outside the runner without
building a fixture — which is the disease this gate exists to avoid. Owed mutants at acceptance:
`g03u-delete-the-marker-write-from-the-certifying-runner` (halves 1–2) and `g03u-leave-the-marker-behind`
(half 3 — the one that makes the first mean anything).

## 8. THE QUEUE

1. **`24GROUND-P19`** the moment Dave sets its `Status` — a false ADMIT on the `docs/00:47` IMMUTABLE, a
   REGRESSION, served by run, and it falsifies the safety warrant three accepted units lean on.
2. **The rot debt of §6** — six mutants across four units, re-authored and re-run.
3. **`24TRIP-P20`** (queue 2 at r128, unmoved).
4. **The `-p 1` D0 unit** (builder HOLE 1, sixth request).
5. **`24GROUND-P18`**, and the head-set unit that would give HOLE 2 and HOLE 5 a home.

**Standing above all of them, for the operator: `24INTENT-Q7`, and the fixture corpus at `FinalMax` = 5 that
has now cost four consecutive units their served arm.**
