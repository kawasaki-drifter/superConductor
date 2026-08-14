# REPORT — `24GROUND-P18` / `G0.15` (builder)

**Commit:** `2c6da6f7` (+ this file). **HEAD at start:** `3574a60d` (`REVIEW-r131`).
**Unit:** `gates/D0` `G0.15` — `TestG015_ACertificationClaimResolves`, gated at r131, RED at HEAD on three
comments in `api/grounding/support.go`. **State now: GREEN.**

---

## 1. WHAT I BUILT

Three product comments in `api/grounding/support.go` — condition (5)'s leading-only asymmetry (`:195`),
condition (6)'s coordinator boundary (`:327`), and the absent coordinators in the `frameOperators` table
(`:533`) — justified their decisions by citing `gates/grounding-support-per-clause`'s *"accepted,
mutant-certified"* control. **That unit is none of those things**, and the gate's own failure text rules out
the cheap fix by name: *"Deleting the unit's NAME to dodge this check leaves the decision standing with no
stated warrant at all, which is strictly worse."*

So the work was not to stop the regex matching. It was to find out **whether the decisions have a true
warrant**, and to say what it is.

### What I measured before editing anything (2026-08-15, at `3574a60d`)

| question | measurement |
|---|---|
| does `gates/grounding-support-per-clause` have mutants? | **NO `mutants/` directory at all** |
| is it green? | **RED** — `6 recombination(s) admitted as backed, 0 genuinely-stated clause(s) refused` |
| its finding `24GROUND-P10`? | **SUPERSEDED** (`OPEN-FINDINGS:309`) — it will never be built |
| `gates/grounding-frame-class` | **7 mutants**, `ok` — ACCEPTED 7/7 RED (`REVIEW-r127`) |
| `gates/grounding-frame-position` | **6 mutants**, `ok` — ACCEPTED 6/6 RED (`REVIEW-r128`) |
| `gates/grounding-frame-punctuation` | **6 mutants**, `ok` — ACCEPTED 6/6 RED (`REVIEW-r129`) |

**The row the three comments depend on** — `Valve A will open but valve B will not open.` ⊢ `Valve B will not
open.`, required ADMITTED — **is carried by all three ACCEPTED units, each on its own decision**:

| unit | arm | row | source |
|---|---|---|---|
| `gates/grounding-frame-class` | `G-FRC-e` (content floor) | `e2` | `g_frc_…_test.go:146` |
| `gates/grounding-frame-position` | `G-FPS-e` (content floor) | `e6_ctl_coordinator` | `g_fps_…_test.go:240` |
| `gates/grounding-frame-punctuation` | `G-FPP-e` (content floor) | `e6` | `g_fpp_…_test.go:159` |

and the veto comment's **own** contrastive example (*"The pump delivers 300 l/min, but the sensor was
faulty."* ⊢ the delivery) is pinned ADMITTED as `G-FRC`'s residual `r1` (`CONTRACT.md:179`).

**Each of those three units already re-measures the row for itself rather than borrowing it** — r131 corrected
their prose to say exactly that. So the correction cost the product nothing: the decision was always sound and
only its stated ground was false.

### ⭐ THE REPLACEMENT WARRANT IS MEASURED, WHICH THE OLD ONE COULD NEVER HAVE BEEN

`gfrc-r-close-the-contrastive` is a **recorded RED mutant** that performs precisely the edit these comments
argue against: `"but": true` into `frameOperators`. So *"a fix that reds an accepted control is not a fix"* is
now backed by a mutant instead of by a sentence about a unit that has never certified anything.

**I did not take that from the mutant's header — a report is not evidence, including a mutant's own.** I
applied it and ran the whole unit:

```
$ sh gates/grounding-frame-class/mutants/gfrc-r-close-the-contrastive.sh   # applied
$ go test -tags gate -count=1 -run TestGroundingFrameClass ./gates/grounding-frame-class/
  --- FAIL: TestGroundingFrameClass/GFRCe_a_stripped_CONTENT_span_is_still_backed
  --- FAIL: TestGroundingFrameClass/GFRCr_the_recorded_residual_is_still_the_residual
$ git checkout -- api/grounding/support.go        # reverted; `git status --porcelain` empty
```

**Exactly two arms, and they are the two the header predicts.** Two arms red for one edit is what the
collision looks like when it is real — and that sentence is now in the product with its measurement.

### ⭐ THE NEW WARRANT IS ITSELF UNDER THE GATE, AND THAT IS WHY IT IS WRITTEN THE WAY IT IS

`G0.15` attributes an epithet only within 60 normalised bytes of the unit name (`REVIEW-r131` hole 3). I
therefore named each unit **adjacent** to `accepted, mutant-certified` rather than a sentence away. That is not
a stylistic choice — it is the difference between a warrant the tree checks and unguarded prose. **Proved by
probe, not by reading the regex:**

```
$ mv gates/grounding-frame-class/mutants /tmp/frc-mutants-probe
$ go test -tags gate -count=1 -run TestG015_ACertificationClaimResolves ./gates/D0/
  G0.15 FAILED: 3 certification claim(s) name a unit that is certified by NOTHING:
    api/grounding/support.go: `gates/grounding-frame-class` is called "accepted" …   (x3)
$ mv /tmp/frc-mutants-probe gates/grounding-frame-class/mutants   # git status of gates/: clean
```

If any unit I now lean on loses its certification, these three comments red. The old warrant had no such
property at any point in the three rounds it propagated.

---

## 2. THE GATES' STATE

| target | result |
|---|---|
| `go test -tags gate -count=1 -run TestG015_ACertificationClaimResolves ./gates/D0/` | **`ok`** (was FAIL, 3 claims) |
| its anti-vacuity floors (≥20 claims over ≥8 units) | **hold** — the gate `Fatalf`s below them and did not |
| `go build ./...` · `gofmt -l api/grounding/` | clean |
| `just mutants` tree-wide | **0 ROTTED** — unchanged from r131. `EXIT=1` from 21 pre-existing `MISSING` lines |
| `just tripwire` (run alone — not concurrency-safe, `hdiutil`) | **EXIT 0** |
| `sh scripts/mutants.sh --exam-residue` | **EXIT 0**, worktree clean |

### The regression that mattered: 27 recorded mutants patch this file, and an anchor can live in a COMMENT

`REVIEW-r131` §6.1 is exactly this failure, one round old: a `-force` guard defeated by a doc comment quoting
the expression it counted. So I ran **`--apply-all`, never `--verify-applies`** (r127: a mutant can keep
applying and stop redding) over every unit owning a mutant that touches `api/grounding/support.go`:

```
gates/grounding-frame-class        7/7 RED    gates/grounding-projection        5/5 RED
gates/grounding-frame-position     6/6 RED    gates/grounding-support           2/2 RED
gates/grounding-frame-punctuation  6/6 RED    gates/grounding-support-per-fact  1/1 RED
```

**MUTANT PASS on all six, each GREEN before its mutation.** 27/27. No anchor of any mutant lay in the prose I
rewrote, and — because every one was still GREEN before its mutation — **no verdict of the shipped veto moved**.

### And I proved the green bites before trusting it

My own standing rule. I restored the old wording at **one** of the three sites and re-ran:

```
G0.15 FAILED: 1 certification claim(s) name a unit that is certified by NOTHING:
  api/grounding/support.go: `gates/grounding-support-per-clause` is called "accepted" …
      claim: …`gates/grounding-support-per-clause`, whose accepted…
```

One site, one claim. The gate is not green because it stopped reading.

---

## 3. EXACT COMMANDS

```sh
ls gates/grounding-support-per-clause/                       # no mutants/
go test -tags gate -count=1 ./gates/grounding-support-per-clause/            # RED, 6 admitted
go test -tags gate -count=1 ./gates/grounding-frame-{class,position,punctuation}/   # ok, ok, ok
go build ./... && gofmt -l api/grounding/
go test -tags gate -count=1 -run TestG015_ACertificationClaimResolves ./gates/D0/
sh scripts/mutants.sh --apply-all gates/grounding-frame-class                # and the other five
sh scripts/mutants.sh --exam-residue
just mutants   ;  just tripwire
```

---

## 4. WHAT I DID NOT TOUCH, AND WHY

- **No `gates/` file, of any kind.** The reviewer corrected its own nine sites at r131; the three product
  comments were the whole of my share.
- **I did not retire or delete `gates/grounding-support-per-clause`.** `REVIEW-r131` hole 6 states the
  disposition question is open and is not the builder's, and removing a gate unit is gate-writing whatever its
  status. My correction now *states* what that unit is, in the product, instead of resting on it.
- **I did not widen `G0.15`.** Its residuals are the reviewer's recorded holes, not defects I may fix.

---

## 5. `## HOLES`

**1. ⭐⭐ `G0.15` FORBIDS A FALSE WARRANT; IT DOES NOT REQUIRE A STATED ONE — and the gate's own text says that
is the worse state.** Delete my three correction paragraphs outright and `G0.15` is **GREEN**: no `gates/`
token, no epithet, no claim. The failure message calls exactly this outcome *"strictly worse than the state
being complained about"*, and the gate cannot tell it from a fix. A future round that finds these paragraphs
long has a silent, green way to produce the thing this finding was filed about. I am not proposing the fix
(a gate that requires a decision to CARRY a warrant is a much larger property than one that checks the
warrants present), but the asymmetry should be recorded rather than discovered.

**2. ⭐⭐ `G0.15` RESOLVES THE UNIT AND NOT THE ARM, AND I HAVE JUST ADDED SIX ARM REFERENTS UNDER NO CENSUS.**
The comments now cite `G-FRC-e` (`e2`), `G-FPS-e` (`e6`), `G-FPP-e` (`e6`) and `G-FRC`'s `r1`. `G0.15` checks
that `gates/grounding-frame-class` exists and has a mutant; **nothing checks that `G-FRC-e` exists, that `e2`
is in it, or that `e2` is the row I say it is.** That is r129's law verbatim — *a claim can be true and its
referent wrong* — and it is the same species as `24GROUND-P18` itself, one granularity finer. I verified all
six by run and by source at authoring (`census(t, "G-FPS-e", …, contentFloorCases)` with
`e6_ctl_coordinator` in that slice; `census(t, "G-FPP-e", …, contentFloorCases)` with `e6` in that slice;
`G-FRC-e` §3/§4 rows `e2` and `r1`), so they are true **today**. Nothing keeps them true. **This is the
highest-value line in this report.**

**3. Site 2 names one unit by path and the other two by arm only.** Condition (6)'s comment says
*"`gates/grounding-frame-class`'s accepted, mutant-certified `G-FRC-e` and its `G-FPS-e` / `G-FPP-e`
counterparts, cited in full at condition (5)"*. Only the first is under `G0.15` **at that line**. Sites 1 and 3
name all three by path, so the tree still reds if any of them loses its certification — but not there. I judged
naming three full paths a third time worse prose for no new coverage; recorded so the judgement is visible
rather than assumed.

**4. `gates/grounding-support-per-clause` is still a permanently-red package**, and `TODO-A04-runsh.md:22`
already measured what the first one cost (`A04`/`A05` regressed silently for nine commits behind
`gates/antipattern`'s standing red). My correction makes the product honest about it; it does not reduce the
second-order cost. Reviewer's hole 6, restated because it is now the *only* thing left of this finding.

**5. THE UNIT IS ENTIRELY COMMENT WORK, AND `docs/04` #5 SAYS COMMENTS ARE NOT EVIDENCE.** I want that tension
named rather than glossed. The defence is that these comments are **warrants** — a downstream decision (a
lexicon asymmetry in a shipped veto) rests on them — and the repair moves each one from *unverifiable prose*
to *a claim the tree resolves* (§1) plus *a claim a recorded mutant measures* (`gfrc-r`). But the general
lesson stands and cuts at my own work: **a warrant is worth what its census is worth**, which is why holes 1
and 2 are where I would look next.

**6. `G0.15` has no mutants** (reviewer's hole 1, owed at its acceptance). I record one prediction, as a
hypothesis and not a claim, because it is the arm my repair depends on and r125's law is that two of four such
predictions were wrong: **deleting the `g15Negator` check must red**, because every one of my three corrections
is a DENIAL sitting inside the window, and without the negator all three read as fresh warrants.

**7. `-p 1` is still mandatory and ungated — eighth consecutive round.** Not mine to gate, and `24GATE-P1` now
measures that `-p 1` serialised the scheduler and not the resource that contends, so the mitigation this hole
asks for is itself measured insufficient. Restated only so the count keeps climbing where someone can see it.

---

## 6. ANYTHING IN `GATES.md` / `CONTRACT.md` I THINK IS WRONG

**Nothing in the assertions.** One structural observation, which is r131's own hole 2 confirmed from the other
side: `gates/D0/GATES.md` has no row for `G0.15` (nor for `G0.3u`), and I could not have discovered that from
any target — **no mechanism reads `GATES.md`**. I checked it while doing gap analysis, which is the only reason
I know. An index nothing reads is `24TRIP-P6`'s shape at a second index, and the reviewer is right that it
should be decided as one thing rather than bolted on; recorded here so both sides of the round have said it.
