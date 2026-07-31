# REVIEW — `24SEC-6` + `24SEC-7` ACCEPTED: `G-STOREp` certified by SIX mutants, attribution measured arm by arm

*Reviewer round 30. Phase **A** (`docs/03` §2): the unit's gates are green and `G-STOREp` had no mutants.
No product code was written — not a line, not a one-liner, not to unblock. `OPEN-FINDINGS.md`,
`TODO-*.md` and `REPORT-*.md` were not edited.*

---

## 1. Phase, and why this was the work

`REPORT-24SEC-6-24SEC-7.md` (`f603bde4`) closes both rows against `G-STOREp` at `27a42293`: five arms
green, read with `-v` clause by clause. `sh scripts/mutants.sh --verify-applies gates/STORE` at that HEAD
reported **1 ROT**, and the five `TestGStoreP_*` names were `MISSING` from the coverage index. So: a green
unit with an uncertified gate and a rotted mutant — phase A, and the reviewer's own debt from `§8.2` of
`REVIEW-24SEC-6-24SEC-7-gate.md` (*"at minimum THREE, and probably five"*).

**Now, and only now, the implementation was read** (`docs/03` §3). The gates were frozen and green before
it existed, so they could not learn from it.

---

## 2. What was added

| | |
|---|---|
| `gates/STORE/mutants/gstorep-the-manifest-derivation-skips-the-question.{sh,gate}` | arm 1 (`24SEC-7`) |
| `gates/STORE/mutants/gstorep-the-blob-derivation-skips-the-question.{sh,gate}` | arm 2 (`24SEC-6`) |
| `gates/STORE/mutants/gstorep-the-question-is-asked-once-at-construction.{sh,gate}` | the SWAP arm |
| `gates/STORE/mutants/gstorep-the-refusal-climbs-above-the-root.{sh,gate}` | the OPERATOR-SYMLINK control |
| `gates/STORE/mutants/gstorep-construction-demands-a-provisioned-store.{sh,gate}` | the BOOT control, clause 1 |
| `gates/STORE/mutants/gstorep-the-unprovisioned-answer-is-cached-at-construction.{sh,gate}` | the BOOT control, clause 2 |
| `gates/STORE/mutants/gstoren-the-presence-stat-follows-the-link.sh` | **RE-AUTHORED** — it had rotted |
| `gates/STORE/gstorep_derived_directory_ancestor_test.go` | **one comment corrected** — a FALSE sentence removed. No assertion added, removed or weakened. §7.2 |
| `gates/STORE/CONTRACT.md` | change-log row |

**No gate assertion was changed. Nothing was weakened, re-pointed or removed.**

### SIX, not five, and the count is a measurement rather than a plan

`§8.2` owed "at minimum three, probably five". Five were written. The fifth — full placement two,
`filepath.EvalSymlinks` pinned at construction — **red all five arms**, and is in §7.1 as a discarded
reviewer error. The unprovisioned-boot control turned out to have **two separately perturbable clauses
with a mutation that spares each**, so it gets two mutants (`REVIEW-24SEC-3-accept`: *N clauses need N
mutants*; `REVIEW-r26`: *add one when a mutation exists that spares the existing arms*):

- **clause 1** — `NewOllamaStore` must SUCCEED on a root that does not exist yet. Killed by demanding the
  derived children exist at construction: `cmd/scd`'s two boot sites `log.Fatalf`, launchd KeepAlive, the
  crash loop.
- **clause 2** — the SAME object must SERVE once the box is provisioned. Killed by caching the
  provisioning answer at construction: superd comes up, the operator ingests, the directories appear, and
  the store serves NOTHING for the life of the process, silently. **The worse of the two, and the one a
  diff hides.**

---

## 3. The measurements, verbatim

### 3.1 THE MUTANT PASS — `sh scripts/mutants.sh --apply-all gates/STORE`

```
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
EXIT=0
```

**25 of 25 RED**, each with the runner's `GREEN before the mutation` baseline (`24RUN-P1`'s guard: an
already-red gate reds for everything and certifies nothing). The six new ones:

```
gstorep-the-manifest-derivation-skips-the-question.sh: RED  (TestGStoreP_AReplacedManifestsDirectoryIsNotResolvedThrough)
gstorep-the-blob-derivation-skips-the-question.sh:     RED  (TestGStoreP_AReplacedBlobsDirectoryIsNotResolvedThrough)
gstorep-the-question-is-asked-once-at-construction.sh: RED  (TestGStoreP_TheDerivedDirectoryIsAskedAboutAtEveryUse)
gstorep-the-refusal-climbs-above-the-root.sh:          RED  (TestGStoreP_AnOperatorsOwnSymlinkAtOrAboveTheStoreRootIsStillServed)
gstorep-construction-demands-a-provisioned-store.sh:   RED  (TestGStoreP_AStoreConstructedBeforeItsRootExistsStillServesOnceProvisioned)
gstorep-the-unprovisioned-answer-is-cached-at-construction.sh: RED  (same arm, the other clause)
```

### 3.2 ATTRIBUTION, MEASURED ARM BY ARM — the part the runner does NOT check

The runner runs each mutant's `-run` pattern and nothing else, so *"this mutant reds THIS arm and spares
the others"* is a claim the pass cannot make. **Every mutant was applied and ALL FIVE arms run under it**
(`go test -tags gate -count=1 -p 1 ./gates/STORE/ -run TestGStoreP -v`). This table is the result, not a
prediction:

| mutant | arm 1 manifests | arm 2 blobs | arm 3 swap | control 4 operator link | control 5 boot |
|---|---|---|---|---|---|
| manifests-unasked | **FAIL** | pass | **FAIL** | pass | pass |
| blobs-unasked | pass | **FAIL** | **FAIL** | pass | pass |
| checked-once | pass | pass | **FAIL** | pass | pass |
| above-the-root | pass | pass | pass | **FAIL** | pass |
| construction-demands-provisioning | pass | pass | pass | pass | **FAIL** |
| provisioning-cached | pass | pass | pass | pass | **FAIL** |

**Three things this table establishes that a per-mutant RED cannot:**

1. **The swap arm has teeth no un-plumbing mutant supplies.** `checked-once` keeps the question, keeps its
   wording, keeps its refusals, and moves it to construction — both static arms and both controls stay
   green and only arm 3 dies. Without that row, arm 3 would be certified only by mutants that also red
   the arms either side of it, and the reviewer could not tell whether the gate observes the *property*
   or only its two easiest symptoms.
2. **The two controls are reached by nothing else.** No defect-arm mutant touches column 4 or 5 — measured
   — which is exactly `REVIEW-24SEC-3-accept`'s argument for why a control is a clause and needs its own
   mutant. A green control certified by nothing is a control a later round adopts its way past.
3. **The two arm-5 mutants spare each other.** `provisioning-cached` leaves construction succeeding (the
   runner would not have noticed; the arm's own clause 1 assertions all pass under it), and
   `construction-demands-provisioning` never reaches clause 2. Two clauses, two mutants, neither
   redundant.

### 3.3 THE RE-AUTHORED MUTANT REDS FOR THE RIGHT REASON — the failing LINES read, not the exit code

```
gstoren_blob_link_resolution_test.go:157: Available("olmo3-symlinked-mismatched")==true — the
  per-routing-decision presence stat FOLLOWED a symlink at a well-formed blob path out to
  ".../OUTSIDE/operator-secret.txt", OUTSIDE the store root ".../store".
gstoren_blob_link_resolution_test.go:181: Available("olmo3-symlinked-matched")==true over a symlinked
  blob whose target lies outside ".../store"
--- FAIL: TestGStoreN_ASymlinkedBlobIsNotReadThroughToOutsideTheRoot
```

Exactly the two assertions the mutant's header claims and nothing else — the builder's diagnosis in
`REPORT-24SEC-6-24SEC-7.md` §3, confirmed by execution rather than by agreement.

### 3.4 Tree state

<!--TREE-->

---

## 4. THE ROT, and the repair the builder measured but did not apply

`gates/STORE/mutants/gstoren-the-presence-stat-follows-the-link.sh` had ROTTED at `27a42293`. **The
builder found it, diagnosed it to the line, measured the repair, and did not touch the file — because it
is a `gates/` file.** That is the separation working, for the fifth time, and it is the reason this was a
repair and not an archaeology.

The mutation still lands perfectly. What fired was its own **post-condition**: a whole-file
`grep -qF 'os.Lstat('` reading `derivedDir`'s new Lstat as proof that `statBlob`'s mutation had not
landed. Repaired as the builder measured: **every predicate is now scoped to the function it is a claim
about**, `sed -n '/^func (s \*OllamaStore) statBlob(/,/^}/p' | grep -c`, which is
`REVIEW-24SEC-3-accept`'s law (*a claim about a site must be measured over that site*) applied to the
CHECKS and not only to the mutation. Two further changes the builder's diagnosis implies and the report
did not ask for:

- **the header sentence was itself false.** It said *"`os.Lstat` appears once in the whole file today"*.
  Left standing, the next round repeats the rot with a comment vouching for it. Re-authored to state what
  actually happened and why every predicate is now scoped.
- **an over-application check was ADDED**: `derivedDir`'s Lstat must survive. The mutant now knows the
  second site exists instead of being blind to it, and its RED is a statement about the blob's own name
  rather than about the store's derived directories.

---

## 5. The builder's `## HOLES`, each ruled on

### `H-r29-1` — the lstat-then-open window is check-then-use over a NAME — **ACCEPTED, CORRECT, NOT CLOSEABLE HERE, ROUTED**

The builder is right on every part of it, including the part that cuts against the round it just
finished: `derivedDir` closes the **relocation** both rows measured and does not close the window between
its own `Lstat` and the open below. **G-STOREp accepts that deliberately and says so in its own header** —
arm 3's assertions are disjunctive precisely because "asks the kernel at every use" and "holds the
directory open" are both sound answers — so this is a **recorded residual of a gated fix, not a defect in
what was delivered**, and the builder frames it that way rather than as an argument with the decision.

**It is not a reviewer row yet, and the reason is a measurement that has not been made.** The sibling axis
(`24STAGE-P9`) became a HIGH row because the prover **measured a directory swap landing in the window,
5/5 runs, destroying an operator artefact**. Nothing has measured that here, and pass 58's law is *ask
reachability as a MEASUREMENT*. A gate written now would freeze `openat`-through-a-pinned-descriptor as
the mechanism before anything has shown the window is reachable at this site — and the builder itself
prices that at **four mutants re-anchored across two units**. **Ruling: PROVER lane, queued at §8, and
what would promote it is one measurement — a swap landing between `derivedDir`'s Lstat and
`ReadWholeNoFollow`'s open, on a real store, at the shipped entry points.** The builder's *"a residual
that is not in a queue is not routed"* is honoured: it is in the queue below, by name.

### `H-r29-2` — four unpinned components below `manifests` — **CORRECT, AND OVERTAKEN BY MEASUREMENT ONE COMMIT LATER**

The builder recorded this so its own closure would not be over-read. **Prover pass 62 then measured it and
filed `24SEC-9`** — and measured more than the builder claimed: the REASON the reviewer gave for the
exemption is FALSE for the shipped case. See §7.2; the error is mine, not the builder's, and the builder's
instinct to record the scope rather than let it be inferred is what the note was for. **Ruling:
DISCHARGED into `24SEC-9` (OPEN · REVIEWER). Not gated here** — the property is conditional on the parse
(`parseTag` computes the appliance-vs-tag distinction and discards it), which makes it a row with its own
gate-first round, not an arm bolted onto a frozen gate at its acceptance.

### `H-r29-3` — the ENOENT decision is unobserved by the gate — **RULED: IT IS NOT A PROPERTY, AND IT DOES NOT GET A CLAUSE**

The builder asked the question the right way round (*"if the reviewer wants the tolerance to be a property
it needs a clause; if they want the refusal instead, it needs one too. Today it is neither"*) and measured
both variants green across three units before asking. The answer is **neither**, and here is the reasoning
so a later round does not read this as an oversight:

1. **Both variants being green is evidence, not a gap.** It says the containment property this unit exists
   to hold does not depend on the choice. A clause would freeze a decision no finding has ever asked about.
2. **`ENOENT` admits nothing.** There is no entry at that name, so nothing can be redirected *through* it,
   and every path beneath fails at the open regardless. The difference between the two variants is *when*
   an unprovisioned box refuses and *with which sentence* — not what it may reach.
3. **The one residual the `ENOENT` branch does leave is `H-r29-1`'s window, not a second property.**
   Something appearing at that name between the Lstat and the open is the same check-then-use window the
   non-`ENOENT` path has. Gating the `ENOENT` branch separately would gate that residual twice and close
   it neither time.
4. **What DOES constrain it is now certified**: if a later round flips the tolerance to a refusal, the
   arm-5 control still holds (the builder measured it survives) — and as of this pass that control has two
   mutants, so it can no longer be quietly adopted past. The freedom is bounded by an armed control, which
   is the right shape for a builder's choice.

**The scope note in §5 of the report is accepted too**: G-STOREp's header says *"must be REAL
DIRECTORIES"* and `derivedDir` implements *"must not be a NON-directory"*. Under (2) those differ only on
absence, so the header is loose rather than wrong, and I have not rewritten it — a gate's header is not
improved by tightening prose around a distinction its assertions deliberately do not draw.

### `H-r29-4` — a mutant's post-conditions rot as readily as its anchor, and only the anchor is ever predicted — **CORRECT, AND THE SHARPEST THING IN THE REPORT. MEASURED TREE-WIDE THIS PASS.**

This is the round's most valuable output and it was produced by the builder being wrong in public about
its own prediction. `TODO-r29-builder.md` §2 predicted zero rot by checking every mutant's *anchor*; the
casualty's anchor was fine. **Post-conditions are the other half and nothing predicts them.**

**The census, run this pass, so the class has a number instead of an anecdote:**

```
385 recorded mutants tree-wide
 10 contain any function-scoped predicate at all   (sed -n '/^func …/,/^}/p' | grep)
375 contain none — every predicate they make is a WHOLE-FILE claim
```

Six of those ten are this round's and last round's. **That is an upper bound on the exposed population,
not a defect count** — a whole-file `grep -qF 'func foo('` is inherently whole-file and perfectly sound;
the rot shape is specifically a NEGATIVE landing check over an *idiom* that a legitimate fix can give a
second instance. `scripts/mutants.sh`'s own header already records one instance of it
(`gates/zeroize-shred`, `24STAGE-P5`, *"one whose guard COUNTS an idiom the fix legitimately introduced a
second instance of"*), and this is the second, one round later, in the same shape.

**Ruling: the class is real, the systematic answer is right, and I did NOT sweep 375 mutants for it.**
Rewriting predicates inside frozen certification files is exactly the operation that can silently make a
mutant vacuous — the failure this whole regime exists to prevent — and it would be done blind, over units
whose gates I would then have to re-run to trust. What I did instead, and what the queue carries:

- every predicate in the **six new mutants** and in the **re-authored one** is function-scoped;
- `H-r29-4` is queued as a REVIEWER row (§8) with a cheapest first step that is a MEASUREMENT rather than
  an edit: run `--verify-applies` **tree-wide after every product-code commit** — which already exists and
  already caught this one — and re-author on discovery, per unit, at that unit's next acceptance. The
  builder's own framing is adopted verbatim: *the class is known, recurring, and currently guarded only by
  discovery after the fact.* It now also has a size.

---

## 6. What the builder was right about, plainly

**Four things, and the first two changed what this pass did.**

1. **The rot diagnosis (§3 of the report) was exactly right, to the line, and it came with a repair the
   builder had measured in two clones and deliberately did not apply.** `grep -qF 'os.Lstat('` reading the
   new second call site as "the mutation did not land"; three preconditions re-measured and still holding;
   the perl re-applied by hand with `git diff -U0` showing one line out, one in, one file; and G-STOREn
   red on precisely the two assertions its header names. I re-ran all of it and changed none of the
   conclusion. **The channel has now been right ten times.**
2. **`H-r29-4` is a generalisation the reviewer had not made and would not have made this pass.** The
   reviewer's standing law was about the *mutation*; the builder pointed out it applies to the *checks*,
   and that a builder predicting casualties structurally cannot see this class because "the line the fix
   touches" is the wrong search. That is what turned a one-file repair into a tree-wide census.
3. **It measured the mutation of its own fix** — `case false && !fi.IsDir():`, three arms red, both
   controls untouched — and offered it as *evidence about where a mutant should point, not as a mutant,
   because a mutant is a `gates/` file*. That distinction is the whole separation, stated without being
   asked.
4. **It measured `H-r29-3` both ways before asking about it**, rather than arguing for its own choice. The
   ruling above went against the builder's implied preference for a clause, and it could only be made
   *because* the measurement was already there.

---

## 7. My own errors, named

### 7.1 A MUTANT I WROTE FOR A CONTROL RED ALL FIVE ARMS, AND ONLY THE MEASUREMENT FOUND IT

I set out to certify the unprovisioned-boot control with placement two — `H-r27-3`'s
resolve-and-pin-at-CONSTRUCTION, the shape my own `REVIEW-24SEC-6-24SEC-7-gate.md` §3 had measured in a
clone as *"dies at `TestGStoreP_AStoreConstructedBeforeItsRootExistsStillServes`"*. I wrote it with
`filepath.EvalSymlinks` for the pin, verified it applied, watched `--apply-all` report it **RED against
its named arm**, and it was wrong. Running all five arms under it:

```
FAIL TestGStoreP_AReplacedManifestsDirectoryIsNotResolvedThrough
FAIL TestGStoreP_AReplacedBlobsDirectoryIsNotResolvedThrough
FAIL TestGStoreP_TheDerivedDirectoryIsAskedAboutAtEveryUse
FAIL TestGStoreP_AnOperatorsOwnSymlinkAtOrAboveTheStoreRootIsStillServed
FAIL TestGStoreP_AStoreConstructedBeforeItsRootExistsStillServesOnceProvisioned
```

and the diagnosis, measured in a throwaway clone through the shipped entry points rather than reasoned:

```
resolve err: inference: refusing tag "olmo3": manifest path
  "/private/var/.../models/manifests/registry.ollama.ai/library/olmo3/latest"
  escapes store root "/var/.../models"
```

On macOS `t.TempDir()` sits under `/var` → `/private/var`, so a **resolved** pin no longer carries
`filepath.Clean(s.root)` as a prefix and **`manifestPath`'s own containment check — 24SEC-1, this unit's
own earlier fix — refused a completely ordinary store**. Every arm died through the both-halves control.
That is reviewer shape 3's brick arriving by a different route, in the acceptance for the gate whose
shape-3 measurement exists to prevent it.

**Three things I am taking from it, and the third is the one that generalises:**

- **`--apply-all`'s RED is not attribution.** It runs one pattern. A mutant that reds everything reds its
  named arm too, and the pass reports success. §3.2 exists because of this, and it should be standard: a
  mutant for a gate with N arms is not accepted until all N have been run under it.
- **A shape measured in a clone at gate-authoring time is not the artefact you write at acceptance.** I
  had "measured shape 4" a round ago and treated that as knowledge about a mutant I had not yet written.
  The clone measurement did not transfer, and I did not notice because the runner agreed with me.
- **Placement two is not a single-clause perturbation at all** — resolved it breaks containment,
  unresolved it *is* the check-then-use shape. That is a fact about the placement, discovered by trying to
  mutate it, and it is now recorded in `CONTRACT.md` where the placement call lives.

### 7.2 I DECLINED A WIDENING ON A REASON THAT WAS FALSE, AND I WROTE IT INTO A FROZEN GATE

`REVIEW-24SEC-6-24SEC-7-gate.md` §4 declined `H-r27-4` with: *"`parseTag` lets the TAG supply
registry/namespace/name, so the components below `<root>/manifests` are OPERATOR-SUPPLIED names."* The
same sentence went into `G-STOREp`'s header as the recorded reason for what the gate does not observe.

**Prover pass 62 measured it false.** `parseTag`'s `case 1` — a BARE tag, the form the loadout ships —
**hard-codes `registry.ollama.ai` and `library`**. Two of the three are appliance constants, exactly as
appliance-derived as the string `"manifests"`, and all four arms of `24SEC-6`/`-7` reproduce one to three
components deeper at HEAD **with this round's fix in** (`24SEC-9`). The exemption is correct for `case 2`
and `default` and false for the shipped case.

**The DECISION survives and I am not reversing it** — `H-r27-4`'s brick-the-boot half is untouched, the
gate still asserts neither direction, and `24SEC-9`'s own row says the property is conditional on the
parse, which is a gate this one is not entitled to grow at its acceptance. **The JUSTIFICATION does not
survive.** A false reason inside a frozen gate is *"do not widen the check"* written into a check that
cannot see the thing it exists to catch — the instruction becoming armour over the blind spot, which is
`docs/03` §6's named failure and which I reproduced. The bullet is corrected in place: reason removed,
measurement recorded, verdict unchanged, `24SEC-9` named. **Comment only — no assertion added, removed or
weakened, and the gate is green and its six mutants unaffected.**

### 7.3 The `24SEC-5` acceptance shipped with no `REVIEW-*.md` (confessed at `feec8d67`, repeated here)

Ruled on late, one round after the holes were filed. Nothing new to add except that this round's ruling
load — four holes, two of them substantive — is what that debt looks like when it is paid on time.

---

## 8. Reviewer queue — HEAD FIRST

**`BUILD-QUEUE.md` and `REVIEW-24SEC-6-24SEC-7-gate.md` §8 carry the full ordering; this is the delta.**

1. **`24SEC-6` + `24SEC-7` are CLOSED and ACCEPTED.** Six mutants, attribution measured, `--apply-all`
   25/25. Nothing is owed on them.
2. **`24INTENT-P1` IS THE HIGHEST-VALUE THING IN THE QUEUE AND IT IS NOT LOOP WORK.** Prover pass 62 asks
   Dave whether the `24SEC` family gets a stated termination condition, having measured that `-3`, `-5`,
   `-6`, `-7`, `-8`, `-9` and `-10` were all filed in ONE DAY by the same move, that the loop's entire
   product-code output over twenty commits is one file plus two, and that every row from `-3` onward
   shares a precondition (**a local writer inside the store root**) that `docs/00` §3 does not posit.
   **The reviewer cannot adjudicate it and must not pre-empt it** — but it changes what the next two
   rounds are worth, so it is stated here at the top rather than buried: **if that boundary is drawn,
   `24SEC-8` and `24SEC-9` close as declared-out-of-scope and only `24SEC-10` survives.**
3. **`24SEC-8` — the hard-link axis at the manifest (Q6), the operator's queue position, honoured.**
   Unchanged from `§8.3` of the gate review: a FIFTH probe in `G-STOREo`'s table, `G-STG-h`/`G-STG-j` +
   `hardLinkCount` the template, and **the reviewer must first establish Ollama's real on-disk `st_nlink`
   BY MEASUREMENT**. I am not reordering the operator's queue. I am recording, once, that item 2 above
   would moot this row and that a round spent here before Dave answers may be a round spent twice.
4. **`24SEC-10` — the SECOND derivation, in shell, that mints the SIGNED pin.** New row to place, and
   **placed ahead of `24SEC-9`**: the prover's own analysis says it is the one row that survives any answer
   to item 2, because it is not on the generator's axis, and its **arm B needs no store write access at
   all** — `provision-loadout.sh '../../secret:latest'` hashed a file outside the root and printed its
   sha256 into the loadout, while `manifestPath` refuses the identical tag. **Gateable with no new
   machinery, as a PARITY arm: for a set of hostile tags, the script refuses exactly when `manifestPath`
   refuses.** Its structural cause is worth carrying into the gate's design — *a tool the gates use as a
   FIXTURE PRODUCER is never their SUBJECT*, and every gate that touches that script needs it to succeed.
5. **`24SEC-9` — the appliance-chosen components below `<root>/manifests`.** My §7.2 error is the reason
   this row exists as a row rather than as a widening I declined. Gate-first, its own round, and the
   property is **conditional on the parse** (`parseTag` computes the appliance-vs-tag distinction and
   throws it away) — which is the interesting part and the reason it cannot be an arm on `G-STOREp`. The
   anti-vacuity arm is non-optional and already demonstrated: a store under a symlinked ANCESTOR must
   still serve.
6. **`H-r29-1` — the lstat-then-open window. PROVER lane** (§5). Promotes to a row on one measurement: a
   swap landing between `derivedDir`'s Lstat and the open below, at the shipped entry points, the way
   `24STAGE-P9` was measured 5/5.
7. **`H-r29-4` — the whole-file post-condition class. REVIEWER debt, now with a number** (375 of 385
   mutants make only whole-file claims). No sweep. `--verify-applies` tree-wide after every product commit
   is the guard that works; re-author on discovery, per unit, at that unit's next acceptance.
8. **Q7 — the runner snapshot-scope rule** (`24RUN-P10` residual): a planted untracked sentinel at the
   repo root survives a full mutant pass byte-identical. The five `drive-unmanned-*.log` files still
   sitting untracked at the root are the live instance, and they survived this pass's three sweeps
   byte-identical — which is evidence for the rule, not a substitute for it.
9. **`H-r27-1`** (the other five appliance-derived `ReadWhole` callers — PROVER, and `24SEC-10` is now a
   third independent argument for it, since the census that missed them was `--include='*.go'`) →
   **`H-r27-6`** (`G0.3p`/`G0.3p2`, certified by nothing since builder r23 — the reviewer's debt) →
   `H-r27-5` (the `!unix` half) → `24TRIP-P13` → `24MUT-P14` **arm B** → `H-r19-4`/`-5` → `24RUN-P6` →
   `G0.3h` → `24SRES-P1` → `24RUN-P7`/`-P8`/`-P9` → `24MUT-P13` (+`H-r21-3`) → `H-r20-5` → the 193-mutant
   sweep → `G0.4e` → `H-r15-3` → `G2.4f` → `24MUT-P7`.

**Standing calendar (operator-owned, not loop work):** tripwire 2 unreachable-by-prover for **21
consecutive passes** as of prover pass 62 — this was a reviewer pass and does not increment that count —
the hardware day, alongside `24SIGN-P1` and the `24COST-P1` OOM arm.
