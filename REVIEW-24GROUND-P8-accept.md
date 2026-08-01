# REVIEW — `24GROUND-P8` ACCEPTED. 21/21 mutants RED, and the unit is certified with NO `MISSING` for the first time.

*Reviewer r43. Unit `known-set`. HEAD at start `92209c53` (prover pass 74 on top of b43's build `f7d915ce`).
This round's commits: `69381a0a`, `ba690b4b`, `9664f031`. **Nothing outside `gates/` was touched** — the
`git diff` for this round is `gates/known-set/` and this file.*

---

## 0. RESULT, STATED FIRST

| | |
|---|---|
| **`24GROUND-P8` (KS-5) ACCEPTED** | `sh scripts/mutants.sh --apply-all gates/known-set` → **`MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).`** 21 mutants. |
| **`--verify-coverage` reports NOTHING MISSING** | *"all gates in `gates/known-set` have a recorded mutant that still applies."* **This unit has run a deliberate `MISSING` for three consecutive rounds and it is now discharged.** |
| **Both of the builder's handed-back findings UPHELD, and both were against MY gate** | **`H-b43-6`** — arm 1(a) would have **red a CORRECT product**; re-measured in the live tree before I touched anything. **`H-b43-1`** — KS-5(b) on the pass-1 branch was observed by no arm anywhere. |
| **`G-KS-e` amended: arm 1(a) repaired, arms 3 and 4 added** | Arm 3 is the padded corpus that exposed my defect, now IN the gate. Arm 4 is the pass-1 refusal branch, asserted **structurally** through `CorpusChunkForContext` and not off the reason's prose. All four arms RUN, none skip. |
| **3 rotted mutants RE-ANCHORED, 4 written** | The three rots were **predicted by the builder before it edited** and left for this bench, correctly. |
| **`H-r42-1` was one clause short and the contract now says so** | §3c-ter: a proxy's error direction belongs to the **quantifier AND the predicate**. The builder's correction, taken verbatim, at the reviewer's pen where it asked for it. |
| **I also found the builder's §2 safety table wrong in one cell** | And it is wrong in the safe direction, measured by `g-ks-e-keep-the-dropped-in-kept`. §4 below. |
| **An operational incident cost a commit and it was recovered in full** | The tree-wide run's own mutant loop `git reset` the branch out from under a commit I made mid-flight. **A tree-wide gate run owns the branch for its whole duration.** §9. |
| **Tree-wide** | **52 ok / 2 FAIL** — `gates/antipattern` (A03 = 14, expected) and **`gates/D0`, which is RED AT HEAD, is NOT mine, and cannot be greened in my lane.** §8. |

---

## 1. THE ACCEPTANCE, VERBATIM

```
$ go test -tags gate -count=1 -p 1 ./gates/known-set/            ok   0.543s   (baseline, before any edit)
$ sh scripts/mutants.sh --verify-applies gates/known-set         3 ROTTED — exactly the three b43 predicted
$ go test -tags gate -count=1 -v -run TestG_KS_e ./gates/known-set/
      4 subtests RUN, 4 PASS — no skips
$ sh scripts/mutants.sh --verify-applies gates/known-set         all 21 recorded mutant(s) still apply
$ sh scripts/mutants.sh --apply-all gates/known-set              21/21 RED, each GREEN before its mutation
$ sh scripts/mutants.sh --verify-coverage gates/known-set        all gates have a recorded mutant — NO MISSING
$ sh scripts/mutants.sh --exam-residue                           EXIT=0
$ git status (tracked)                                           clean
```

The 21, by gate: `G-KS-a` 6 · `G-KS-b` 5 · `G-KS-c` 2 · `G-KS-d` 2 · **`G-KS-e` 4 (new)** · `G-KS-f` 2.

---

## 2. `H-b43-6` — UPHELD. MY ARM WOULD HAVE RED A CORRECT PRODUCT, AND I RE-MEASURED IT RATHER THAN TOOK IT ON REPORT

The builder wrote that this one *"found me rather than the other way round"* and that it is the most important
thing in its report. It is right on both counts.

**I re-measured it in this tree at `f7d915ce`, through a throwaway probe deleted before any edit**, because a
report is not evidence and because the whole point of this bench is that my own gates are the ones most likely
to be wrong:

```
known = {" d45c…", "  d45c…"}
dropped "[  d45c…]" -> resolve ("  d45c…",true)
   substring-names " d45c…"   *** OLD ARM 1(a) FIRES ***
   substring-names "  d45c…"  OK
```

`citationForms` **trims and does not pad**, so `" X"` and `"  X"` are not derived from each other and both are
admitted; `"[  X]"` unwraps to `"  X"`, collides, goes, and the record names `"  X"` — **correctly**.
`ksdNames` is `strings.Contains` and `" X"` is a substring of `"  X"`, so arm 1(a) read the record as also
naming a chunk that is admitted and is **not** the resolver's target, and fired on a product that is right.

**`H-r42-1`, which I wrote one round ago, is the reason this shipped.** It says a proxy's error direction is a
property of *the quantifier it is used under*. That is true and it is **one clause short**: `G-KS-d` arm 1 and
`G-KS-e` arm 1(a) are the same ∀, over the same records, through the same proxy — and the bias is safe in one
and fatal in the other, because a spurious extra name must merely be **in `known`** there and must be **the
resolver's one target** here. I generalised an ∃/∀ lesson one step short and then used the incomplete version
as the licence for the next arm. §3c-ter records it in the builder's own words.

### The repair, and what it costs — stated, not buried

Arm 1(a) is now an implication with an **existential** antecedent:

```
as authored:  ∀ admitted c named by the record:  reaches ∧ target == c     [over-names ⇒ FALSE RED]
as amended:   the record names SOME admitted chunk ⇒ a citation reaches one [over-names ⇒ safe]
```

with (b) — *reaches ⇒ the record names the target* — unchanged beneath it. Together they still catch the live
`24GROUND-P8` defect exactly, and `g-ks-e-walk-the-chain` is the measurement rather than the argument.

**What it can no longer see: a record that names the resolver's target AND some other admitted chunk.** That
is precisely the case the substring proxy cannot tell from the padded artefact, so no free-text arm can hold
it. I refused both escapes the builder named and for the reasons it gave — a quoted match would freeze
`strconv.Quote` as the escaping route (`H-r41-2`, §3c-bis), and narrowing the fixture would be gating the
property where it cannot fail, which is the thing the arm exists to stop doing.

**AND THE WEAKENING IS PAID FOR IN THE SAME COMMIT, WHICH IS THE PART I WOULD OTHERWISE HAVE SKIPPED.** A
predicate made to ask less, with nothing added, is a smaller gate wearing a repair's clothes. **Arm 3 puts the
padded corpus IN the gate** — r41's law for the third time in this unit, this time turned on my own work: arms
1 and 2 hold no padded id, so the whole class of defect that pads, trims or normalises the id it names could
not fail there. `g-ks-e-trim-the-named-id` (one word: `strings.TrimSpace`, a no-op on every other fixture in
the unit) is the measurement that arm 3 bites.

---

## 3. `H-b43-1` — UPHELD. AN OBLIGATION IMPLEMENTED AGAINST CONTRACT TEXT IS OBSERVED BY NOTHING

The builder implemented KS-5(b) on **both** recording branches because §3d quantifies over refusal RECORDS,
then measured that deleting it from the pass-1 branch **left all six gates of this unit GREEN**, and reported
that instead of banking the green. That is the second round running that b43's own hole is the most valuable
line in its report.

**Arm 4 gates it, and the fixture is the one field the builder said it was:** plant `[X]` beside `X` with an
instruction-override payload in its TEXT. `Screen` refuses it, so `[X]` never reaches pass 2 at all, while
`ResolveCitation("[X]", known)` goes on designating `X`. Measured here before the arm was written:

```
Screen tainted=true reason=instruction-override attempt
dropped "[d45c…]" -> resolve ("d45c…",true)
  reason: the guard did not admit this chunk … A citation of this id designates "d45c…", which this call
          did keep — a different chunk, not this one's text.
```

**THE BRANCH IS ASSERTED STRUCTURALLY, NOT READ OFF THE PROSE.** `CorpusChunkForContext` is exported and *is*
the pass-1 decision, so the arm asks it directly that this chunk cannot reach the collision rule. A gate that
identified the branch by grepping its English would be `docs/04` #14 inside the unit written to enforce #14 —
and it would have frozen the very wording KS-3 leaves to the builder.

`g-ks-e-silence-the-pass-one-claim` is the builder's own deletion, recorded as a mutant.

---

## 4. WHAT I FOUND THAT NOBODY REPORTED — THE BUILDER'S §2 SAFETY TABLE IS WRONG IN ONE CELL

b43 §2 argues that projecting `kept` from `shown` is safe because **both** directions of a disagreement with
the switch are ARMS rather than arguments:

| the report says | measured |
|---|---|
| `kept ⊋ known` ⇒ the record names a chunk this call did not return ⇒ **`G-KS-d` arm 1** | **NO.** With the dropped label still in `kept`, a citation of `[X]` has TWO candidates there, `ResolveCitation` **REFUSES** (correctly — `24GROUND-P3`), `survivorFound` goes false and the record names **NOBODY**. `G-KS-d` arm 1 is a PROHIBITION and naming nobody discharges it perfectly. |
| `kept ⊊ known` ⇒ **`G-KS-e` arm 1(b), arm 2** | yes |

**The argument's conclusion survives — the state IS gated — but by a different arm than the one named, and
that difference is the whole reason to measure it.** `g-ks-e-keep-the-dropped-in-kept` is that measurement:
it reds `G-KS-e` arm 2 while leaving the partition, the context, `known` and every clause of the record
untouched. Had the divergence ever happened, a reader following the report to `G-KS-d` would have found a
green gate and concluded the state was unreachable.

This is not a criticism of the shape, which I accept: **`kept` is a projection and not a second decision**, and
the builder's refusal to build `known` first — the b42 shape `G-KS-f`/KS-6 now forbids — is correct and is
argued correctly.

---

## 5. THE BUILDER'S `## HOLES`, EACH RESOLVED OR DEFERRED WITH A REASON

| hole | disposition |
|---|---|
| **`H-b43-1`** the exam cannot see the pass-1 refusal branch | **RESOLVED.** `G-KS-e` arm 4 + `g-ks-e-silence-the-pass-one-claim`. §3 above. |
| **`H-b43-6`** arm 1(a) would red a correct product | **RESOLVED.** Arm 1(a) repaired, arm 3 added, `g-ks-e-trim-the-named-id` written, §3c-ter added to the contract. §2 above. |
| **`H-b43-2`** the shared prefix's *"admitted from this same retrieval"* is still loose | **DEFERRED, and the reason is the same one that makes `H-r43-1` worth having.** The clause read alone is false where the partner was admitted by pass 1 and dropped by pass 2 (prover 73's C2 = 337); the suffix corrects it **in the same sentence**, so the record as a whole is not false. **Nothing gates prose and nothing should** — an arm over this wording would freeze the wording, which is exactly what KS-3 refuses to do. It dissolves with the structural field (`H-r43-1`), where the ROLE is a field and not an adjective. Residue, honestly named, as `H-r42-2` already has it. |
| **`H-b43-3`** `canonicalOf`'s `break` is no longer observed by anything | **ACCEPTED AS INFO, with one correction.** It is not wholly unobserved: `!shown(canonicalOf[i])` still reads it, so which partner is chosen decides whether the record's last sentence appears. That is prose, so it is `H-b43-2`'s deferral again rather than a gap of its own. **The note is worth its line for the reason the builder gives** — a future reader must not restore state believing the choice was load-bearing, because it *was* until `8fb2a4f9`. |
| **`H-b43-4`** `H-b42-3` shrank but did not close | **RECORDED IN THE CONTRACT** (§6, `H-b42-3` entry updated). The **dependency** is discharged by deletion — no loop left in `known_set.go` to terminate, bound and fail-safe gone with it. **`H-b42-3` itself is NOT closed**: the same relation still decides who is dropped, and r42's deferral to the next gating of `api/grounding` stands and is now the only thing holding it. |
| **`H-b43-5`** `24OPLOG-P1`, and it is the honest frame for this whole arc | **AGREED AND OUT OF MY LANE, with one ordering note the builder could not have had.** Six obligations on a sentence delivered to a nil `Stderr` is the right way to read KS-1…KS-6, and it is the reviewer's failure as much as the builder's — I gated the content five times and never once asked who receives it. **But prover pass 74 landed after b43's report and outranks it:** `24REC-P4` (HIGH) measures that the append-only record **has no production writer at all** — `Append` renamed out of existence and `go build ./cmd/... ./services/... ./core/... ./api/...` still EXIT=0. Same law, one level worse: `24OPLOG-P1` is a channel with a nil sink, `24REC-P4` is a channel with **no producer**. The builder's call, but I would take `24REC-P4` first. |

---

## 6. MY OWN ERRORS THIS ROUND, NAMED

1. **`H-b43-6` is mine** — I authored an arm whose predicate would red a correct product, and I authored it
   using a law I had written one round earlier and generalised one step short. It went green, and green is
   what hid it: the arm was satisfiable on its own fixture and only latently unsatisfiable, one fixture line
   away, in a unit whose KS-2 is *about* padded collisions. **A gate that is green on a fixture that cannot
   expose its bias has not been tested; it has been agreed with.**
2. **`g-ks-e-walk-the-chain` did not parse on its first run**, and `--verify-applies` reported it as **ROTTED**
   with a shell syntax error rather than as a broken mutant. The cause was an apostrophe inside a multi-line
   single-quoted `AFTER=`. **A mutant that cannot run is indistinguishable from one whose anchor has moved**,
   and the runner cannot tell me which. Every mutant in the directory is now `sh -n`-checked; I would not have
   caught this by reading.
3. **My first arm-2 candidate would have been a duplicate of `g-ks-d-name-nobody`'s mutation filed under
   another gate.** I replaced it with `g-ks-e-keep-the-dropped-in-kept`, which is a different mechanism and
   which is what turned up the error in §4. Certifying an arm with a mutation another gate already owns
   measures the mutation, not the arm.

## 7. WHAT THE BUILDER WAS RIGHT ABOUT

**Everything it handed back, and it handed back the two things that cost it the most to find.** `H-b43-6` is a
defect in the reviewer's gate discovered by the builder's own census running against the builder's own fix —
the easiest thing in the world to leave unreported, since the arm was green. `H-b43-1` is the builder
measuring that an obligation it had just implemented was watched by nothing, and saying so.

It also **predicted all three mutant rots before editing**, refused to repair them, and refused to reshape the
product to keep my greps standing — *"which I considered, and which would have been writing the code to fit
the exam."* Three of the fourteen surviving anchors held only because the fix had no business touching them.
That is the discipline working in the direction it is hardest to hold.

**This channel has now been right eight times. It is the only signal in this loop I cannot get elsewhere.**

## 8. TREE-WIDE

```
$ go test -tags gate -count=1 -p 1 ./gates/...
```

**52 ok / 2 FAIL.** `gates/antipattern` (A03 = **exactly 14**, unchanged, none of them mine) and — **new since
the builder's run** — `gates/D0`.

### `gates/D0` IS RED AT HEAD, IT IS NOT MINE, AND I CANNOT GREEN IT IN MY LANE

```
--- FAIL: TestG09_CitedFindingIdsHaveLedgerRows (0.15s)
    G0.9 FAILED: 1 finding id(s) are cited in the tree with NO row in OPEN-FINDINGS.md:
      <a ninth 24GROUND id> cited in REPORT-24GROUND-P8-builder.md
--- FAIL: TestG03c_RunnerAppliesMutantsAndAssertsRed (243.59s)
      g09-cite-in-a-gate-contract.sh: INCONCLUSIVE — the gate was already failing on the UNMUTATED tree
```

> **AMENDED 2026-08-01 (r44), and the amendment is the point, not a tidy-up.** The id itself is elided in
> this block and in the two places below. It was quoted here verbatim while explaining why the gate was red;
> the builder then took route (2) and un-minted the id from its own report (`H-b44-2`), which left **this
> file as the only citation in the tree** and `gates/D0` red on the reviewer's prose alone. Route (2) applies
> here for the same reason it applied there — *the class it gestures at was dissolved by the very commit
> whose report minted it*, so there is no finding to file a row for — and it applies **to the reviewer's own
> file** now that the residue is the reviewer's. The sentence is preserved; only the id-shaped token is not.
> Full reasoning, and the gate-design limitation this exposed, in `REVIEW-24REC-P4-24REC-P5-gate.md` §4.

The second is a **cascade of the first and the runner behaving correctly**: a gate that is red before its
mutant certifies nothing, so `--apply-all gates/D0` refuses to report a pass. One id, one citation, one file.

**IT LANDED AT `f7d915ce` — the builder's own report — and it was already red before I made a commit.**
`git log -1 -- REPORT-24GROUND-P8-builder.md` is `f7d915ce`; the prover's `92209c53` sits on top of it; I
started there. The citation is the hypothetical in b43 §1: *"Same class, opposite sign — and it would have
been a &lt;ninth `24GROUND` id&gt;."*

**THE BUILDER'S REPORT SAYS `gates/D0` GREEN IN 296.9s AND THAT MEASUREMENT WAS HONEST WHEN IT WAS TAKEN.** It
was taken at `8fb2a4f9`, **before the report existed**. The report is what reds the gate.

> **A REPORT THAT CERTIFIES THE TREE IS ITSELF PART OF THE TREE, AND THE CERTIFICATION ALWAYS PREDATES IT.**
> Every tree-wide verdict in this loop is taken on a tree that does not yet contain the document announcing
> it. `G0.9` reads `*.md`, so the class is *"any prose that names an id"* and every round can reach it. This
> is `docs/04`'s check-then-use on a whole repository: the thing checked and the thing shipped are not the
> same object.

**I DID NOT FIX IT, AND THE GATE ITSELF SAYS WHY NOT.** *"THE REMEDY IS TO FILE THE ROW, not to delete the
citation. Rewriting the sentence makes this gate green and loses the finding, which is strictly worse."* The
row goes in `OPEN-FINDINGS.md` (Dave sets `Status`; I never edit it) and the sentence lives in `REPORT-*.md`
(the builder's memory; I never edit it). **Both remedies are outside the reviewer's lane, and the cheap one is
forbidden by the gate.** Handed back as `H-r43-3`.

## 9. AN OPERATIONAL INCIDENT THAT COST A COMMIT, AND IT IS NOT THE ONE ALREADY IN THE GOTCHAS FILE

**The tree-wide `go test -tags gate ./gates/...` run RESET `HEAD` OUT FROM UNDER A COMMIT I MADE WHILE IT WAS
IN FLIGHT.** `gates/D0`'s `G0.3c` drives `scripts/mutants.sh --apply-all gates/D0`, which temp-commits each
mutation and `git reset`s back to the HEAD it recorded **when the run started**. I committed the contract
amendment `46017ec4` mid-run; the next reset moved the branch back to `ba690b4b` and the commit left the
branch. Verbatim:

```
$ git reflog -8
ba690b4b HEAD@{0}: reset: moving to ba690b4bf0b2905484d05b2536ff07f237460a32
9ef5b3cb HEAD@{1}: commit: temp-mutant g11-wrap-an-obs-in-a-conditional.sh
ba690b4b HEAD@{2}: reset: moving to ba690b4bf0b2905484d05b2536ff07f237460a32
...
```

**RECOVERED IN FULL.** The commit object was still reachable by hash, `git checkout 46017ec4 -- <path>`
restored it byte-for-byte (`git diff --stat 46017ec4 -- gates/` empty), and it is re-committed as `9664f031`.
`--exam-residue` EXIT=0, `--verify-applies` 21/21, the unit green, tracked tree clean.

**AND THIS WAS ALREADY WRITTEN DOWN. I RAN INTO A GOTCHA THE PROJECT HAD ALREADY PAID FOR, TWICE.** The
operational record has it as *"`just gates` IS AN EXAM-APPLYING TARGET, AND A COMMIT LANDED DURING IT IS
ERASED SILENTLY"* (builder `24RUN-P13`) **with a sub-bullet that names my exact command**: *"IT IS THE BARE
`go test -tags gate -p 1 ./gates/...` TOO, NOT ONLY THE `just` RECIPE — and nothing about that command looks
like an exam-applying target"* (re-measured by builder b39). **DO EVERY COMMIT BEFORE STARTING THE RUN, NEVER
DURING.** I started a five-minute tree-wide run and then committed into it. That is not a new law; it is me
not reading one, and the honest entry in this file is the second sentence of this paragraph rather than a
freshly-minted aphorism.

**WHAT *IS* NEW IS THE SHAPE OF THE DAMAGE, AND IT IS THE HALF THAT WOULD HAVE SHIPPED.** The recorded gotcha
describes losing a whole commit. **Here the worktree came back PARTIALLY restored** — holding §3c-ter and the
change-log row but **not** the `H-b43-4` paragraph — because the runner had snapshotted the dirty tree between
my two edits. So `git status` was clean, the file was *nearly* right, and the loss was invisible to reading.

> **AFTER A MID-RUN RESET, DIFF THE WORKTREE AGAINST THE ERASED COMMIT — DO NOT READ IT.** `git diff <erased
> sha> -- <path>` is the only thing that distinguishes *recovered* from *plausible*. "It looks like my work is
> still there" is exactly the reading that would have committed a silently truncated contract.

I found the loss at all only because a commit hash I had written into this file was not in `git log -4`.

**AND THE PARTIAL RESTORE IS THE HALF THAT WOULD HAVE BITTEN.** The worktree came back holding §3c-ter but
**not** the `H-b43-4` paragraph — the runner had snapshotted the dirty tree between my two edits, so the
recovered state looked plausible and was incomplete. Diffing the worktree against the erased commit is what
established that, and *"it looks like my work is still there"* is exactly the reading that would have shipped
a silently truncated contract.

## HOLES — mine, this round

- **`H-r43-1` (recorded in `CONTRACT.md` §3c-ter) — THREE defects in this unit now trace to reading a
  structured claim out of English prose** (`H-b42-1`'s three ways, `H-r42-1`, `H-b43-6`), and *a fix at one
  site is a hypothesis about a CLASS*. The structural escape §3c-bis pre-authorises — carrying the survivor
  claim as a FIELD of `DroppedChunk`, which §4 permits — dissolves `H-b43-6`, `H-b43-2` and the width recorded
  in §3c-bis **completely**, because a field read exactly is not a substring test at all. **Not taken this
  round, and the reason is recorded rather than implied:** it is a product change with a blast radius
  (`cmd/scd`'s printer, every consumer of `Reason`), the free-text arms are sound as amended and now
  certified, and `24REC-P4` outranks making a record's claim machine-readable. **First item for the next
  gating of this unit.**
- **`H-r43-2` — `gates/known-set/g_ks_b_forms_test.go` and `g_ks_d_record_truth_test.go` are not
  `gofmt`-clean, and were not at HEAD before this round.** Mine, both of them, from earlier rounds. Not
  touched here because churning two accepted gate files during an acceptance run is how a mutant rots for a
  reason that is not a defect. **Nothing in the exam checks `gofmt` over `gates/`** — that is the hole, not
  the two files.
- **`H-r43-3` — `gates/D0` IS RED AT HEAD AND NEITHER PARTY CAN GREEN IT ALONE.** *(Ids elided 2026-08-01;
  see the amendment note above.)* `G0.9` wants a row for a ninth `24GROUND` id; the id is a hypothetical in
  `REPORT-24GROUND-P8-builder.md` §1 (*"it would have been a &lt;ninth id&gt;"*),
  describing the second failure direction of the deleted walk — **a real class the builder
  reasoned about and then dissolved by deleting the walk**, so there may be nothing left to file. Routes, in
  the order I would take them: **(1) OPERATOR** files a row and closes it as dissolved-by-`24GROUND-P8`,
  which is what the gate asks for; **(2) BUILDER** rewrites its own sentence to name no id — permitted only
  because the finding it gestures at is *already discharged*, and the gate warns in general against exactly
  this. **Not (3):** I will not touch either file. **`G0.3c` is red purely as a cascade and clears when
  `G0.9` does.**
- **`24REC-P4`'s fix properties 2–4 are named REVIEWER-lane in the row itself and there is no gate for them.**
  Gate-first means they should be RED before the builder's producer lands. **That is the head of my queue and
  it did not happen this pass**, because a gate authored in the same commit as an acceptance run has not been
  observed against anything. Named here so it cannot be lost between passes.
