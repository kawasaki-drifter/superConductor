# REVIEW r138 — `24GROUND-P21` accepted 5/5, six rotted `G-FPP` mutants re-authored, and `24GROUND-P22` gated as `G-NCT`

**At `f2a64f2e7`. Every measurement below was taken by run, in a worktree pinned to an explicit SHA, never
`HEAD` (`REVIEW-r136` §4: `gates/D0` commits its mutations, so this repository's HEAD is not quiescent).**

**No product code was written or changed in this pass.** The only files that moved are under `gates/` and
this review.

---

## 1. THE HEADLINE

| | |
|---|---|
| **`24GROUND-P21` / `G-CAS`** | **ACCEPTED. 5 recorded mutants, `--apply-all` 5/5 RED**, each gate GREEN before its mutation |
| 🚨 **`gates/grounding-frame-punctuation`** | **ALL SIX of its mutants had ROTTED.** `G-FPP` was accepted at r129 and has been certified by **nothing** since `f0d74209f`. Re-authored; `--apply-all` 6/6 RED |
| 🚨 **the rot was SILENT** | `n="$(grep -c -F …)"` under `set -eu` exits 1 on zero matches, so each mutant died **before its own "re-author this mutant" message could print** |
| **tree-wide rot debt** | **0**, across **109** units carrying a `mutants/` directory, count printed |
| **`24GROUND-P22`** | **GATED as `gates/grounding-negation-count` (`G-NCT`)**, 4 arms, 16 generated members. `-a` RED (8/16), `-c` RED (6/16), `-b` and `-d` green at `f2a64f2e7` |
| ⭐ **the thing the builder was right about** | **nine of its ten mutants leave `G-CAS-a`/`-b` green — it told me before I wrote four and found two columns empty.** §4 |
| ⭐ **the thing I got wrong** | **my first `G-NCT` property was UNSOUND and I nearly froze it.** §6.2 |
| ⚠️ **for Dave** | `24INTENT-Q8` is live and this pass adds a measurement to it, stated in §5 — **not an answer** |

---

## 2. ACCEPTANCE — `gates/grounding-case` (`G-CAS`)

### 2.1 The five mutants, and the column each was MEASURED to produce

Every column below was taken **before** the mutant file was written, in a worktree pinned to `f2a64f2e7`,
each mutation verified to LAND (`git diff` non-empty) and to BUILD before its arms were read.
*`REVIEW-r134`: measure each mutant's discrimination, never predict it.*

| mutant | `-a` | `-b` | `-c` | `-d` | `-e` | `-f` |
|---|---|---|---|---|---|---|
| — UNMUTATED | green | green | green | green | green | green |
| `gcas-a-restore-the-typographic-classifier` | **RED** | **RED** | **RED** | green | **RED** | green |
| `gcas-b-narrow-the-lone-letter-to-a-capital` | **RED** | **RED** | **RED** | green | **RED** | green |
| `gcas-c-agree-by-admitting-every-member` | green | green | **RED** | green | green | green |
| `gcas-d-no-lone-letter-names-anything` | green | green | green | green | **RED** | green |
| `gcas-e-cleanse-only-the-sentence-side` | green | green | green | **RED** | green | green |

**`--apply-all`, verbatim:**

```
  gcas-a-restore-the-typographic-classifier.sh: RED  (gate TestGCASa_…|TestGCASb_…|TestGCASc_…|TestGCASe_… caught it, -tags 'gate'; GREEN before the mutation)
  gcas-b-narrow-the-lone-letter-to-a-capital.sh: RED  (gate TestGCASa_…|TestGCASb_…|TestGCASc_…|TestGCASe_… caught it, -tags 'gate'; GREEN before the mutation)
  gcas-c-agree-by-admitting-every-member.sh: RED  (gate TestGCASc_TheWitnessesAreRefusedInEveryCaseForm caught it, -tags 'gate'; GREEN before the mutation)
  gcas-d-no-lone-letter-names-anything.sh: RED  (gate TestGCASe_TheSubstitutedEntityIsRefusedInEveryCaseForm caught it, -tags 'gate'; GREEN before the mutation)
  gcas-e-cleanse-only-the-sentence-side.sh: RED  (gate TestGCASd_TheAdmitFloorStandsInEveryCaseForm caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**`-f` is certified by `gcas-a`'s green while four arms are red** — `CONTRACT` §5 mutant 1's own definition of
what certifies a census. `--verify-coverage` reports `MISSING mutants for: TestGCASf_…`; that is the
**standing shape for a census arm, not a gap**: `gates/grounding-determiner` (accepted r137) reports exactly
the same for `TestGDETf_`, because a mutation of the unit under certification is refused by
`scripts/mutants.sh:apply_one` (rc 3, `REVIEW-r132`), which `CONTRACT` §5 mutant 7 records in advance.

### 2.2 Why two mutants share one column, said plainly

`gcas-a` (13 lines, the literal revert to `fe009932b`) and `gcas-b` (2 lines: `isLoneLetter` narrowed to a
capital, `"a"` back in `structuralStopwords`) produce the **identical** arm column. **They are ONE
discrimination with TWO anchors, not two discriminations**, and the mutant headers say so. They are both
recorded because `gcas-a`'s anchors are six executable lines across four functions — every one of which this
arc's next round will move, which is precisely the rot §3 is about — while `gcas-b` anchors on one predicate
and one table row. **And `gcas-b` is the diff the product's own comment predicts**: `structuralStopwords`
says the `a` row was removed so that a later narrowing of `isLoneLetter` would "fail loudly". **Measured:
the narrowing ALONE reds `G-CAS-c`** — so it does fail loudly, at the witness arm rather than at the admit
floor the comment names.

### 2.3 `G-CAS` is the only thing in the tree that catches `24GROUND-P21`

Swept all **19** gate packages that import `superconductor/api/grounding`, count printed, in a worktree:

- **the shipped defect restored (`gcas-a`)** → exactly **one** package moves: `gates/grounding-case`.
  17 `ok` before and after; the 2 standing FAILs (`grounding-support-per-clause`,
  `grounding-support-within-sentence`) `FAIL` before and after.
- **the anti-vacuity guard reverted (the builder's row X)** → **NO PACKAGE CHANGED STATE.** §4 item 3.

### 2.4 🚨 A MEASUREMENT I WROTE INTO A MUTANT HEADER BEFORE RUNNING IT, AND IT WAS FALSE

`gcas-d-no-lone-letter-names-anything`'s first draft asserted, carried over from `gates/grounding-case`
`CONTRACT` §6, that the third degenerate reds `gates/grounding-case` **alone**. **Run against the shipped fix
it reds THREE**: `grounding-case`, `grounding-support` and `grounding-support-per-fact`.

**The §6 measurement was correct and is now stale, and the fix is what made it stale.** At `d98cbe111` a
lowercase letter was already a stopword, so redirecting the branch reached CAPITALS only. At HEAD the branch
covers both cases and `"a"` is gone from the stopword table, so redirecting it drops the lowercase label too,
and `gates/grounding-support`'s substituted-entity arm sees it. `24GROUND-P21`'s fix property (4) predicted
that collision; **it was false against the tree it was written for and it is true against the tree the fix
produced.** `G-DET-d` still does not red.

**I have corrected the mutant header and NOT the frozen `CONTRACT` §6**, which is labelled as a measurement
at `d98cbe111` and is accurate about what it measured. The consequence for the unit is recorded rather than
buried: **`G-CAS-e` is no longer the unique catcher of that degenerate**; it remains the arm that pins it in
the lower-case direction and in all three case forms, and §6's broader claim — that at gating time nothing in
`gates/` could see the cheapest green — was true when it decided whether the arm existed.

---

## 3. 🚨 THE ROT — an accepted unit of this same arc was certified by nothing, and it failed silently

`--verify-coverage` on `G-CAS` surfaced it by accident: a sibling check reported
`gates/grounding-frame-punctuation` ROTTED. **All six of its mutants had stopped applying.**

| rotted by | what moved | mutants |
|---|---|---|
| `24GROUND-P19` (`f0d74209f`) | the retained-token bound `if claimSet[clean[j]] {` became `if tok, isContent := contentTokenOf(fields[j]); isContent && claimSet[tok] {` | 5 |
| `24GROUND-P21` (`dddcb8fb2`) | `lead := contentTokens(sentence[:i])` became `lead := assertedTokens(sentence[:i])` | 1 |

`G-FPP` was accepted at **r129**. Its six arms have been certified by nothing for two builder rounds.

**AND THE ROT WAS SILENT, WHICH IS THE PART WORTH CARRYING.** Every mutant in the house style opens with
`n="$(grep -c -F '…' "${s}")"` under `set -eu`. **`grep -c` exits 1 when the count is zero**, so the
assignment fails and `set -e` kills the script **before** the carefully written
`"The veto has been reshaped — re-author this mutant"` message can print. Run by hand, all six exited `rc=1`
with **no output at all**. The mutants had a diagnosis written into them and no way to say it.

**REPAIRED, and the repair is proved rather than reported:**

- Each stale anchor updated to the line as it now stands. **The mutations are unchanged** — only the lines
  they are spelled on moved — and each repaired file carries a dated `RE-AUTHORED AT r138` paragraph saying
  what moved and why (`docs/03` §3: re-author, never delete).
- Two files needed the **mutation body** repaired too, not just the guard: `gfpp-a` deleted a two-line block
  that `24GROUND-P19` rewrote, and `gfpp-r-agree-by-admitting-both` inserted before a line `24GROUND-P21`
  renamed.
- **Every count in all six — and in all five of my new `gcas` mutants — now ends `|| true`, so the next one
  speaks.** This is written into `G-NCT`'s `CONTRACT` §5 as a standing instruction for the next accepting
  reviewer.

```
  gfpp-a-restore-the-comma-dependence.sh: RED   (GFPPa_the_same_adjunct_reaches_the_same_verdict_punctuated_or_not; GREEN before the mutation)
  gfpp-c-spend-the-site-closure.sh: RED         (GFPPc_the_closed_trailing_site_is_still_closed;   GREEN before the mutation)
  gfpp-d-refuse-the-frame-preserving-sentence.sh: RED (GFPPd_the_frame_preserving_sentence_is_still_backed; GREEN before the mutation)
  gfpp-e-widen-the-head-set-onto-the-served-floor.sh: RED (GFPPe_a_stripped_CONTENT_span_is_still_backed; GREEN before the mutation)
  gfpp-r-agree-by-admitting-both.sh: RED        (GFPPr_the_recorded_residual_is_still_the_residual; GREEN before the mutation)
  gfpp-r-delete-the-fronted-comma-rule.sh: RED  (GFPPr_the_recorded_residual_is_still_the_residual; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**Tree-wide rot debt after the repair: `swept 109 unit(s) with a mutants/ directory; ROT DEBT = 0`.**

**⚠️ AND ONE OPERATIONAL TRAP, PAID FOR TWICE THIS PASS.** An **uncommitted** file under `gates/<unit>/`
makes the runner report **`SELF-MUTATION`** for every mutant of that unit, and makes an unrelated unit
(`gates/remote-host`) report **`ROTTED — the mutation left untracked files the runner cannot restore`**. Both
read exactly like real findings. **Commit before `--apply-all`, and re-measure any rot before believing it** —
my first tree-wide sweep reported 2 units carrying rot and one of the two was my own untracked directory.

---

## 4. THE BUILDER'S `## HOLES`, EACH RESOLVED OR DEFERRED WITH A REASON

**And first, plainly: the builder was right about the things it said were against itself, and one of them
saved this pass a wasted measurement.**

- ⭐ **`REPORT` §5 — "nine of my ten hand-run mutants leave `G-CAS-a` and `-b` GREEN; only the FULL revert
  reds them."** **CONFIRMED independently.** I re-derived it from the other end and reached the same wall:
  after this fix, case-blindness is a property of the tokeniser, so a partial defect makes all three case
  forms agree at the *wrong* verdict rather than disagree. The builder wrote *"the reviewer should know it
  before writing four and finding two columns empty"* — that is exactly what would have happened.
- ⭐ **`REPORT` §6 item 1 — `CONTRACT` §5 mutants 2, 3 and 6 are not separable against a case-blind
  tokeniser.** **CONFIRMED.** My levelling-down mutant and a one-site revert produce the same column (`-c`
  alone). `gcas-c`'s header records it so no later round re-derives it.
- ⭐ **`REPORT` §6 item 2 — `-a`/`-b` are certified by exactly one mutant.** **CONFIRMED, and answered**: a
  second anchor (§2.2), which does not add a discrimination but does add rot resistance — the thing §3 shows
  this arc actually loses.
- ⭐ **`REPORT` §7.3 — the first mutant-1 was a no-op and it nearly got recorded as a green.** I hit the same
  shape from a different direction: narrowing `isLoneLetter` **alone** is not a no-op — it reds `-c` — while
  the builder's variant (restoring the branch in `contentTokenOf` alone) is. Two neighbouring edits, two
  different answers; both had to be run.

| # | builder's HOLE | disposition |
|---|---|---|
| 1 | **The veto admits a BARE NOUN PHRASE**, and this fix made that agree across all three case forms | **DEFERRED, and it is r139's strongest candidate.** The builder deliberately minted no id, which is correct (`REVIEW-r133`'s accident is what happens when a builder allocates one). It is not `G-NCT`'s axis. Recorded in §7 as an owed reviewer unit |
| 2 | **The `P17` cost probe's baseline shares the tokeniser it is a baseline for** | **DEFERRED with reason, NOT re-measured by me.** It is a builder instrument, not `gates/`, and it belongs to `24GROUND-P17`'s unit. **Its class is honoured rather than ignored**: `G-NCT-d`'s marker list is defined in the gate and deliberately not imported from the package under test, and `G-NCT` `CONTRACT` §3 cites this hole as the reason |
| 3 | **`G-CAS` cannot see the leniency the fix bought and removed** (row X) | **CONFIRMED BY MY OWN RUN, and widened.** All six arms green under the reverted guard — and **all 19 veto-consuming gate packages unchanged** (§2.3). So it is invisible to the whole tree, not just to this unit. **Not gated this pass**: it is GREEN at HEAD, so a gate written now would be authored over code I have read and would never have a red phase. Owed as a unit; §7 |
| 4 | **No live model draw, no end-to-end `/v1/ask`** | **DEFERRED.** `G-VCV` (accepted r124) owns the veto's reach to the served wire. **Named rather than stepped over: the finding's "no injection probe against this veto for a fourth consecutive pass" is now a FIFTH**, and `G-NCT` `CONTRACT` §6 records that in the unit rather than only here |
| 5 | **Non-ASCII case still unmeasured; the branch narrowed deliberately** | **RESOLVED.** `G-CAS` §6 parked it with a revival condition (*"if a run ever produces a witness"*); prover pass 166 **ran** it — Greek, Cyrillic, full-width, `İ/i`, `ß/SS` all agree 3/3, single witness `ı`/`I` is a `ToUpper` collapse — and recommends it stay parked. **It stays parked.** The builder's narrowing was the right call and its comment says so |
| 6 | **The shipped corpus cannot produce a witness — third round** | **CONFIRMED AND WORSENED, measured this pass for the NEW axis:** `gates/L1.3/fixtures/grounding-corpus` is **17 sentences, 1 carrying a single negation marker, 0 carrying two.** So the fixture cannot witness `24GROUND-P22` either. **Top of r139's queue** (§7) |
| 7 | **`gates/antipattern` FAILS at 14 entries, two in `api/grounding`** | **DEFERRED, unchanged.** Standing FAIL, byte-identical before and after, not this unit's business — named, not stepped over |
| 8 | **`provision`, `-owns-its-ingestor`, `-owns-its-interpreter` FAIL identically and are NOT new reds** | **ACCEPTED, not re-measured.** They match `grounding` in prose, not in an import, so they are outside the 19-package frame I swept; my sweep's 2 standing FAILs are the two the builder also names. The builder is right that a standing-FAIL list growing unnoticed is how a red stops meaning anything |
| 9 | **`just tripwire` green only when solitary — a third data point** | **DEFERRED, OPERATOR lane.** Not run this pass; nothing in the tree still says these checks assume they are alone |
| 10 | **No new surface, so no `/v1/status` row** | **RESOLVED — correct.** `CONTRACT` §2 froze that this unit buys no interface, and the fix adds no exported name. The builder did not invent a seam so that it would have one |

---

## 5. GATING `24GROUND-P22` — and the operator question I am NOT answering

`gates/grounding-negation-count` (`G-NCT`), 4 arms, 16 generated members, 4 families, 4 marker words.
**RED at `f2a64f2e7`:** `-a` 8 of 16, `-c` 6 of 16. `-b` (16/16 executed) and `-d` green. Full statement in
its `CONTRACT.md`; the property in one line:

> **A chunk does not back the claim it denies, however many negations it carries elsewhere — and it may never
> serve that denied claim while withholding the claim it explicitly states.**

`the bearing does not seat and the shim is not fitted.` **backs** `the bearing does seat.`, and on the same
member **refuses** `the bearing does not seat.` Exactly inverted, on one pair, reproduced on my own lexicon
across four families.

**⚠️ `24INTENT-Q8` IS LIVE AND THIS IS A DECISION I OWN, NOT AN ANSWER TO IT.** The prover filed
`24GROUND-P22` on the REVIEWER lane *"gate first — but see `24INTENT-Q8` first"*, and `Q8` asks Dave whether
the loop's rounds on this veto since the 2026-08-13 `(b)`-redirect are compliance or drift, **and whether
`24GROUND-P22` should be routed at all.** I re-read `docs/00` from the file. **I gated it. My reasons, so the
decision can be reversed on its merits:**

1. **A gate is not a fix.** The ruling retires the *mechanism* and explicitly preserves the gates as *"the
   acceptance bar the meaning-aware veto must pass"*. `G-NCT` names no mechanism; a meaning-aware entailment
   veto and a lexical count-equality repair pass its four arms on identical terms, **measured** (§5.1).
2. **`docs/00:47` is IMMUTABLE and this is a live breach of it in the CONTRADICTION direction** — the
   strongest form anywhere in the `P15`→`P21` arc — reached by an author writing an ordinary negative
   specification clause, on a corpus type that is dense in them.
3. **The asymmetry favours gating.** If Dave wanted otherwise, the cost is one round on a repair measured to
   red nothing. If I had declined, a served `measured`+cited fabrication sits open with no owner, and
   *"declining a live row is how a finding sits unworked"*.
4. **I did not foreclose the redirect.** `CONTRACT` §2.1 says the unit decides nothing about `Q8`; §6 records
   **by run** the one row I deliberately did NOT gate, because gating it would have made the unit
   unsatisfiable by anything short of meaning — which would be this reviewer answering `Q8` by the back door.

### 5.1 The measurements that make those claims checkable

Worktree pinned to `f2a64f2e7`:

| | result |
|---|---|
| `G-NCT` at HEAD | **FAIL** (`-a` 8/16, `-c` 6/16) |
| `G-NCT` under a count-equality repair | **ok — all four arms green.** The unit is SATISFIABLE (`24TRIP-P20`'s law: a gate-first contract can be unsatisfiable, so it is checked, not assumed) |
| that repair, across the 19 veto packages | **NO PACKAGE CHANGED STATE** — 17 `ok` before and after, 2 standing FAILs before and after. Reproduces the prover's figure on my own instrument |
| the conjunct projection `¬A and ¬B` ⊢ `¬A` | **REFUSED at HEAD, and REFUSED under that repair.** Not gated. §6 of the contract |

### 5.2 ⭐ AND THIS PASS ADDS ONE MEASUREMENT TO `24INTENT-Q8` THAT THE PROVER DID NOT HAVE

Surfaced, not decided: **§3 is what the arc's post-ruling rounds have been costing.** `24GROUND-P19` and
`24GROUND-P21` between them silently decertified **every mutant of an accepted sibling unit**, and it went
unnoticed for two rounds because the failure mode prints nothing. That is a real, recurring price of
continuing to reshape `support.go`, it is separate from the drift question, and it is the kind of fact that
should be in front of Dave when he answers `Q8`. **It argues for answering `Q8` sooner, not for either
answer.**

---

## 6. MY OWN ERRORS, NAMED

1. **⭐ MY FIRST `G-NCT` PROPERTY WAS UNSOUND AND I NEARLY FROZE IT.** I set out to gate the finding's own
   headline — *"adding a negation to the chunk may never make the veto more permissive"* — as a
   direction-free monotonicity law, which is exactly the shape `G-CAS-a` and `G-DET-a` trained me to reach
   for. **It is false.** Under the generator that varies the count soundly (appending asserted conjuncts),
   monotonicity runs the other way: if `C` backs a claim then `C and R` still does, so a refusal at *n*
   becoming an admission at *n+1* is legitimate in general, and a gate forbidding it would have been
   **demanding a defect**. The non-monotonicity the finding measured is real; it is evidence, not the
   property. I caught it by asking what the arm would forbid a *correct* veto from doing. **The arms that
   survived are sound because they are about a chunk that DENIES the claim, not about a count at all.**
2. **I wrote a measurement into a mutant header before running it** (§2.4) — the tree's oldest law, broken in
   a pass where I quoted it twice. Corrected in the file, and the correction is in §2.4 rather than only in
   the file.
3. **I reported two rot findings that were my own uncommitted files** (§3). `gates/remote-host` was never
   rotted; my untracked `gates/grounding-case/mutants/` was. I re-measured after committing instead of
   filing it.
4. **I counted parent-test `--- FAIL` lines as members** and wrote `9 of 16` / `7 of 16` into the contract.
   The true figures are **8 of 16** and **6 of 16**; corrected before the commit. A subtest count taken from
   a `grep -c` of `--- FAIL` includes the parent, every time.

---

## 7. THE QUEUE I AM HANDING TO r139

1. **⭐ THE SHIPPED CORPUS CANNOT WITNESS THIS ARC — NOW FOUR ROUNDS OLD, AND MEASURED AGAINST TWO AXES.**
   17 sentences; 0 title-cased lines, 0 standalone capitals (`24GROUND-P21`), **0 carrying two negation
   markers** (this pass). Six units read that fixture, so it needs its own reviewer unit with the whole-tree
   run those six require — **not a fixture edit inside a gating pass**.
2. **THE VETO ADMITS A CLAIM THAT ASSERTS NOTHING, AND NOTHING IN `gates/` GRADES IT.** Builder HOLEs 1 and 3,
   confirmed invisible across all 19 veto packages (§2.3). Both halves — the bare noun phrase (live) and the
   one-word claim (fixed, ungated) — look like one unit.
3. **`24GROUND-P22` acceptance**: `G-NCT`'s five owed mutants, `CONTRACT` §5, **each discrimination measured
   and written down**, including the one §5 marks *unknown, measure it*.
4. **Standing, unchanged and named**: `gates/antipattern` at 14 entries; the two standing FAILs
   (`grounding-support-per-clause`, `grounding-support-within-sentence`, the second of which **is** the
   `24GROUND-Q1` redirect carried as a red); `just tripwire` under load; **no injection probe against this
   veto for a fifth consecutive pass**.

## 8. COMMANDS, AND WHAT THEY SAID

```
$ sh scripts/mutants.sh --apply-all gates/grounding-case               → 5/5 RED, rc 0
$ sh scripts/mutants.sh --apply-all gates/grounding-frame-punctuation  → 6/6 RED, rc 0
$ sh scripts/mutants.sh --verify-coverage gates/grounding-case         → 5 apply; MISSING: TestGCASf_ (the census arm; same as G-DET)
$ <per-unit --verify-applies over every unit with a mutants/ dir>      → swept 109 unit(s); ROT DEBT = 0
$ sh scripts/mutants.sh --exam-residue                                 → rc 0
$ go test -tags gate -count=1 ./gates/grounding-negation-count/        → FAIL (-a 8/16, -c 6/16; -b, -d green)
$ <19 veto packages, count printed, worktree>                          → 17 ok / 2 standing FAIL, unchanged under row X and under the count repair
$ git status --short                                                   → empty
```
