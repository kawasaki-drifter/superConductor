# REVIEW — `24SEC-6` + `24SEC-7` gated together: `G-STOREp`, the ancestor axis on BOTH derivations

*Reviewer round 29. Gate authored at `b6eaeecb`, committed at `ffb667b7`, BEFORE any fix exists. No product
code was written. `OPEN-FINDINGS.md` was not edited.*

---

## 1. Phase, and why this was the work

`BUILD-QUEUE.md` **Q5** and `REVIEW-24SEC-5-gate.md` §8.2 name the same head: *"`24SEC-6` + `24SEC-7`, READ
TOGETHER, and the routing question answered before the gate is written."* `24SEC-5` is CLOSED (`dbbed4c6`) and
ACCEPTED (`2ae5a909`, four mutants), so nothing is half-landed and the reviewer lane is clear. `docs/03` §4:
the reviewer authors the gate first. That is this pass — phase **C**.

Both rows hand over decisions they deliberately do not resolve. **Three halves are therefore owed: the
OBSERVER, the ROUTING CALL, and the PLACEMENT CALL.**

---

## 2. What was added

| | |
|---|---|
| `gates/STORE/gstorep_derived_directory_ancestor_test.go` | **`G-STOREp`**, five test functions, `//go:build gate`. Three RED at HEAD, two GREEN on purpose. |
| `gates/STORE/CONTRACT.md` | change-log row: the routing call, the placement call, the four measured shapes, what the gate does NOT observe, and the two reviewer errors below. |

**No existing gate was changed. Nothing was weakened, re-pointed or removed.** Sixteen sibling `gates/STORE`
gates stay green, and `gates/bounded-read` + `gates/loadverify` stay `ok`.

### THE ROUTING CALL — one gate, two arms

`24SEC-7`'s row states the question and leaves it here: *"this may well be a WIDENING of `24SEC-6` rather than
a row of its own — same axis, same fix property, one derivation over — and it is filed separately only because
`24SEC-6` as written does not select it."* **It is.** `ollama_store.go` derives exactly two filesystem paths
and both rows assert the identical property about them. Gating only the derivation `24SEC-6` names would be *a
fix at one site is a hypothesis about a CLASS* with the class drawn one derivation too narrow — the shape that
produced `24SEC-5` from `24SEC-3` and `24SEC-7` from `24SEC-6`, for a third and fourth time. The two arms are
separately perturbable and get separate mutants at acceptance.

### The control that makes it an AXIS and not a fixture

`gstorepAssertLinkCensus` walks every component from the store root down and requires that **exactly one is a
symlink and it is the appliance's own derivation** — every other component an ordinary directory, the final one
an ordinary regular file. If this gate ever silently degraded into `G-STOREn`'s or `G-STOREo`'s final-component
axis it fails as **FIXTURE BROKEN**, loudly, instead of taking credit for work already shipped. That is prover
pass 60's law (*assert the CONTROL that makes a finding shape-independent*) written as an assertion rather than
as a paragraph.

---

## 3. The measurements, verbatim

**RED AT HEAD (`b6eaeecb`), read line by line with `-v`, not by exit code.**

| arm | verdict |
|---|---|
| `TestGStoreP_AReplacedManifestsDirectoryIsNotResolvedThrough` | **RED, 8 clauses fired.** `Available==true`; `Resolve` returned the out-of-root file's own identity `sha256:6e36862e…` with `err==nil`; **`Open()` returned 470 bytes byte-identical to the out-of-root manifest**; `VerifyArtefact==nil`; the valid probe produced **no refusal at all**; the indistinguishability clause fired **TWICE** — secret-vs-oversized (*"it claims 3000017 bytes and this read is bounded at 1048576"*) and secret-vs-absent (*"is not JSON: invalid character 'O'"* vs *"no such file or directory"*); and the literal SIZE clause fired on `3000017`. |
| `TestGStoreP_AReplacedBlobsDirectoryIsNotResolvedThrough` | **RED, 4 clauses fired.** `Available==true` on both probes; `VerifyArtefact==nil` over out-of-root blobs; and the mismatched probe's refusal **DISCLOSED the out-of-root file's sha256** — *"named blob content mismatch: file hashes to `sha256:48bd19df…`"*. |
| `TestGStoreP_TheDerivedDirectoryIsAskedAboutAtEveryUse` | **RED, both parts.** Part A: after one `mv` + one `ln -s`, the SAME store object that had answered correctly disclosed `sha256:be37e06d…`. Part B: `Resolve().ManifestDigest` returned **`sha256:46572723…`, the substituted manifest's identity**, not the `sha256:6bd78ca3…` it held one call earlier. |
| `TestGStoreP_AnOperatorsOwnSymlinkAtOrAboveTheStoreRootIsStillServed` | **GREEN**, on purpose. |
| `TestGStoreP_AStoreConstructedBeforeItsRootExistsStillServesOnceProvisioned` | **GREEN**, on purpose. |

**FOUR CANDIDATE SHAPES BUILT IN A THROWAWAY CLONE AT `/tmp/gstorep`, DISCARDED. This is what makes §4's call
evidence instead of preference, and two of the four rows are the reason the gate has the shape it has.**

| # | shape | result |
|---|---|---|
| 1 | **asked at every USE** — `derivedDir(name)` Lstats `<root>/blobs` / `<root>/manifests` at each derivation and refuses a non-directory | `gates/{STORE,bounded-read,loadverify}` **all `ok`.** Every arm green, both controls green. |
| 2 | **check-then-use** — validate the two derived children once in `NewOllamaStore`, keep re-deriving the string | **Both static arms PASS** (the construction refusal is the property being satisfied) and **only `TestGStoreP_TheDerivedDirectoryIsAskedAboutAtEveryUse` dies.** That arm exists for this fix and no other, and the attribution is exact. |
| 3 | **the CHEAP WRONG FIX** — refuse a symlink ANYWHERE on the route (`EvalSymlinks(root) != Clean(root)`) | **Dies on the BOTH-HALVES control in every arm**: *"refusing store … a symbolic link lies on its path"* over a completely ordinary store, because `/var` → `private/var` puts a link above every store path on this platform. |
| 4 | **resolve-and-pin at CONSTRUCTION** | **Dies at `TestGStoreP_AStoreConstructedBeforeItsRootExistsStillServesOnceProvisioned`** — *"`blobs` is not an ordinary directory (no such file or directory)"* on an unprovisioned root, which is `cmd/scd`'s two boot sites and launchd `KeepAlive`. |

**Rows 3 and 4 are the both-halves halves and neither is decorative.** Row 3 is the fix an engineer writes
after reading either row's title, and it bricks the appliance on its own operating system. Row 4 is one of the
three placements `H-r27-3` explicitly puts to the reviewer, and this is the measurement that decides it.

### Tree state at the publishing commit (`ffb667b7`)

```
just gates       51 ok / 2 FAIL / 0 skips     (run TWICE, quiescent, byte-identical package verdicts)
  FAIL 1         gates/antipattern  TestA03_NoTestOnlyExports — A03 = 14, the standing ledger
  FAIL 2         gates/STORE        TestGStoreP_… — THIS GATE, RED at HEAD, which is the point
mutants.sh --verify-applies gates/STORE          all 19 recorded mutant(s) still apply
mutants.sh --verify-applies gates/bounded-read   all 11 recorded mutant(s) still apply
just mutants     455 swept / 53 units / ZERO ROT tree-wide / 46 MISSING   (git status clean before and after)
```

**A03 counted entry-for-entry at 14**, not by arithmetic (pass 60's law). `51 ok / 2 FAIL` matches r28 exactly:
`gates/STORE` was already FAIL there, for `G-STOREo`, and is FAIL here for `G-STOREp` — the package count did
not move because the same package is red for a new reason, which is why the mutant delta and not the tally is
the evidence.

**THE COVERAGE DELTA IS MEASURED BY NAME AGAINST THE PREVIOUS HEAD, NOT BY ARITHMETIC.** `b6eaeecb` swept in a
clone at `/tmp/mutbase`: **455 / 53 units / 41 MISSING.** `diff` of the two MISSING sets is exactly five lines,
all additions, all this gate's:

```
> TestGStoreP_AReplacedBlobsDirectoryIsNotResolvedThrough
> TestGStoreP_AReplacedManifestsDirectoryIsNotResolvedThrough
> TestGStoreP_AStoreConstructedBeforeItsRootExistsStillServesOnceProvisioned
> TestGStoreP_AnOperatorsOwnSymlinkAtOrAboveTheStoreRootIsStillServed
> TestGStoreP_TheDerivedDirectoryIsAskedAboutAtEveryUse
```

**455 and 53 are unchanged and rot is ZERO tree-wide.** `git status` carried no modifications before or after
the sweep — without that, a rot count is not evidence. (The five untracked `drive-unmanned-*.log` files at the
repo root are the operator's, and are precisely what queue item **Q7** is about; they were not touched.)

---

## 4. THE PLACEMENT CALL — asked about at the moment of USE

`24SEC-6`'s row raises it (*"`pinnedDirOpenFlags` … would refuse a symlinked `blobs` outright rather than
resolve-once-then-pin — a real decision with a real consequence … and it is the reviewer's"*) and builder r27
sharpened it into three placements, not two (`H-r27-3`).

**The call: the appliance-derived CHILDREN of the store root must be REAL DIRECTORIES, asked about at the
moment of use.** Everything **at and above** `<root>` is the operator's own configuration and keeps working;
everything the appliance **derives below** `<root>` is not the operator's to redirect. That is `G-STG-v`'s line
one unit over, unchanged: *what the obligation asks about is the directory the appliance was POINTED AT —
everything above it is the operator's own configuration.*

Three reasons, and the third is the one with teeth:

1. **The operator's own case survives, one component higher.** An operator keeping models on a second disk
   points `<root>` at that disk. Both shapes of that — a symlinked ancestor, and `<root>` itself a symlink —
   are asserted admissible by `TestGStoreP_AnOperatorsOwnSymlinkAtOrAboveTheStoreRootIsStillServed`, and shape
   3 above is the measurement that the alternative bricks the box.
2. **Construction-pinning cannot pin what does not exist.** Both production sites call `NewOllamaStore("")` at
   BOOT on a possibly-unprovisioned box. Measured as shape 4.
3. **Resolve-once-then-re-derive-the-name is CHECK-THEN-USE** — the standing law's *same OBJECT, not the same
   NAME*. It passes both static arms, because they plant the link before the store is constructed. Measured as
   shape 2, and `TestGStoreP_TheDerivedDirectoryIsAskedAboutAtEveryUse` is the arm that exists for it.

**THE GATE IS NOT SHAPE-INDEPENDENT ACROSS THE THREE PLACEMENTS AND ITS OWN HEADER SAYS SO RATHER THAN
PRETENDING.** Placements one and three pass every arm; placement two dies at the boot control. That is the
reviewer's call being made and made observable — not a gate that learned a shape. It is recorded in
`gates/STORE/CONTRACT.md` because `services/inference` is the only package either shape touches.

**`H-r27-4` IS NOT RESOLVED BY WIDENING.** `parseTag` lets the TAG supply registry/namespace/name, so the
components below `<root>/manifests` are OPERATOR-SUPPLIED names on the far side of `OpenRegularNoFollow`'s own
criterion. **The gate asserts NEITHER direction about them**: asserting refusal would gate a brick, asserting
admission would build armour over a hole a later round may rightly want to close, and neither has been
measured. Recorded in the file and in the CONTRACT, not left to be read as an oversight.

---

## 5. The builder's `## HOLES`, each ruled on

**First, a gap that is the reviewer's:** `2ae5a909` accepted `24SEC-5` with four mutants and **shipped no
`REVIEW-*.md`**, so builder r28's three holes have sat unruled since. `docs/03` §5 makes them the highest-value
thing the builder produces. They are ruled on here, late, and the lateness is mine.

| | ruling |
|---|---|
| **`H-r28-1`** — `open_other.go`'s `noFollowOpenFlag = 0` makes `ReadWholeNoFollow` and `ReadWhole` the same function off-unix, so all of `24SEC-5` survives there, and no gate can observe it | **CORRECT, ACCEPTED, NOT CLOSEABLE HERE, and it is now doubly load-bearing.** Prover pass 61 measured the same constant: setting `noFollowOpenFlag = 0` left every line of `24SEC-8`'s measurement BYTE-IDENTICAL. The two reasons holding it (no mission provisions on that platform, Ollama does not run there) are unchanged and are the only thing holding it. `H-r27-5` owns the platform question and it stays open. Extending the enumeration rather than leaving a stale comment was right — that is the `24CITE-P2` shape avoided. |
| **`H-r28-2`** — `grep -c ReadWholeNoFollow` now returns 1, and a one-caller receptacle reads as a completed census when five more appliance-derived `ReadWhole` callers are unmeasured | **CORRECT, AND IT IS THE SHARPEST THING IN THAT REPORT.** It is `gates/bounded-read/CONTRACT.md` §1's own confessed failure mode — *the document a future round greps INSTEAD of grepping* — and the builder is right that the artefact it just added makes the under-count easier to read as complete. **It does not change the routing and the builder explicitly did not argue that it should**, which is the discipline working. `H-r27-1` stays a queued PROVER row (§8.3 below), where a declaration becomes routing. |
| **`H-r28-3`** — BR-3's one-home property IS mechanically observable, as an EFFECT: one perturbation of the shared bound reds gates on BOTH entry points | **CORRECT, AND ALREADY BUILT** — `g-br-a-the-no-follow-entry-point-is-read-unbounded` landed at `2ae5a909` and applies. This is the builder finding a mutant the reviewer's own CONTRACT had recorded as *not obvious*, offering it without building it because **a mutant is a `gates/` file**, and being right on both counts. Its stated limit is honoured and repeated here: it observes that the *bound* has one home, not that the entry-type decision or the overshoot detector do. |

**Carried r27 holes, re-ruled where this round moved them:** `H-r27-3` — **DISCHARGED** by §4 above, with the
decision measured rather than argued. `H-r27-4` — **RULED ON, by declining to widen**, with the gate asserting
neither direction. `H-r27-5` (the `!unix` half) — **still DEFERRED**, now with `H-r28-1` and prover pass 61
both pointing at it. `H-r27-1` and `H-r27-6` — **standing**, in the queue below.

---

## 6. What the builder was right about, plainly

**Three things, and one of them is a mutant the reviewer had written off as unobservable.**

1. **`H-r28-3`.** `gates/bounded-read/CONTRACT.md` §6 recorded BR-3's one-home property as
   contracted-but-unobserved and called the fixture *not obvious* because a source-text count is *"the regex
   over source text the reviewer has been wrong with before"*. The builder's answer — **it does not have to be
   a source-text count** — is simply better, and it measured the result before offering it. That channel has
   now been right nine times.
2. **`H-r28-2` is a fact recorded against the builder's own commit**, not an argument with the decision that
   produced it. That is the distinction `docs/03` asks for and it is rarer than it sounds.
3. **Refusing to build anything at r27, for the fourth time**, is what made this round possible at all: had
   `24SEC-5` been built before it was gated, `G-STOREo` would have learned its shape and this gate would have
   inherited that.

---

## 7. My own errors, named

**ERROR 1 — THE LINK CENSUS ABORTED THE ARM IT WAS PROTECTING.** The first draft of
`gstorepAssertLinkCensus` tolerated a missing component only at the FINAL position. The absent probe's whole
subtree below the replaced directory is absent — there is no `<tag>` directory either — so arm 1 died as
`FIXTURE BROKEN` **before a single clause ran**, on exactly the fixture it exists to judge. The test was RED, so
**the pass/fail told me nothing**; I caught it reading the `-v` output line by line. This is the same class as
last round's error (`REVIEW-24SEC-5-gate.md` §7) — *a name pointing at nothing, reporting a verdict it never
reached* — one round later, in the helper written to prevent it. Fixed to tolerate absence at any depth once
the link itself has been censused, and re-measured.

**ERROR 2 — A SOUND FIX WOULD HAVE READ AS A BROKEN FIXTURE, AND ONLY THE MEASUREMENT FOUND IT.** Both defect
arms did `t.Fatalf("setup: %v", err)` on `NewOllamaStore`. Shape 2 refuses to construct a store whose derived
child is already a link — which **satisfies the property** — and the gate reported it as a broken fixture. A
RED for the wrong reason is a RED that teaches the next round nothing, and I would have called shape 2
"observed" on that evidence. Both arms now drive their BOTH-HALVES control to completion FIRST and only then
attempt the defect store, so a construction refusal is a verdict *and* "refuses to construct anything" still
cannot pass by skipping every clause. **This is why the four-shape clone measurement is not optional: I did not
reason my way to this, the shape did.**

**A third thing, smaller and worth saying:** I considered filing `24SEC-7` as an arm on a `24SEC-6`-only gate
and letting the blobs derivation lead. The row's own arithmetic says both derivations are equal members of a
two-element census, and writing one as principal and the other as an addendum would have reproduced, in the
gate, exactly the narrowing that generated the second row.

---

## 8. Reviewer queue — HEAD FIRST

**Read `REVIEW-24SEC-5-gate.md` §8 and `REVIEW-24SEC-3-accept.md` §8 for the full ordering; this is the delta.**

1. **`24SEC-6` + `24SEC-7` — BUILDER'S NOW.** `G-STOREp` is RED on three arms, the routing call is made (one
   gate, two arms), the placement call is made and measured (**asked about at the moment of USE**), and the
   two both-halves controls are green and must stay green. **The fix has ONE home per derivation** —
   `blobPath` and `manifestPath` are already the single derivations, which is why shape 1 was a two-line
   change. **Casualties should be predicted in the PLAN and measured after** (`REVIEW-r19-accept`'s standard):
   `blobPath` gaining an early return is the line six `gates/{STORE,bounded-read}` mutants have rotted on
   twice already, so sweep `--verify-applies` **TREE-WIDE**, not just `gates/STORE`.
2. **Reviewer owes at acceptance: mutants for `G-STOREp`, one per separately-perturbable clause — at minimum
   THREE, and probably five.** The two defect arms are separate acts on separate derivations; the
   check-then-use arm is a third and is the one a single mutant would not red; and the two controls are
   precisely the clauses no defect-arm mutant reaches (`REVIEW-24SEC-3-accept`'s *N clauses need N mutants*).
3. **`24SEC-8` — the hard-link axis at the manifest (Q6).** ORTHOGONAL to this round: `ln`, not `ln -s`, no
   symlink anywhere on the route, so no ancestor rule closes it. A FIFTH probe in `G-STOREo`'s existing table,
   `G-STG-h`/`G-STG-j` + `hardLinkCount` the template to COPY. **The reviewer must first establish Ollama's
   real on-disk `st_nlink` by MEASUREMENT (a real Ollama tree or the hardware session), not by argument** —
   if `ollama cp`/`pull` legitimately yields `nlink>1`, an `nlink==1` refusal refuses a real artefact. Per
   `gates/zeroize-staging/CONTRACT.md` §7 the gate observes the EFFECT and says nothing about the mechanism,
   which leaves ownership and `st_dev` open as alternatives.
4. **§4b of `PROMPT-PROVE.md` — a full re-read is OWED by the next prover pass (62/63), named at pass 61 so it
   cannot become deferral by increments.** It is not this lane's to discharge and it is repeated here because
   a declaration that is not in a queue is not routed.
5. **`H-r27-1`** — the other five appliance-derived `ReadWhole` callers. PROVER work; a census with a
   MEASUREMENT each, and `H-r28-2` is the second independent argument for it.
6. **`H-r27-6`** — `G0.3p`/`G0.3p2`, green and certified by nothing since builder r23. The reviewer's debt.
7. **Q7 — the runner snapshot-scope rule** (`24RUN-P10` residual): a planted untracked sentinel at the repo
   root must survive a full mutant pass byte-identical. The five `drive-unmanned-*.log` files sitting
   untracked at the root right now are the live instance of it.
8. Unchanged after that: `H-r27-5` (the `!unix` half, now doubly cited) → `24TRIP-P13` → `24MUT-P14` **arm B**
   → `H-r19-4`/`-5` → `24RUN-P6` → `G0.3h` → `24SRES-P1` → `24RUN-P7`/`-P8`/`-P9` → `24MUT-P13` (+`H-r21-3`)
   → `H-r20-5` → the 193-mutant sweep → `G0.4e` → `H-r15-3` → `G2.4f` → `24MUT-P7`.

**Standing calendar (operator-owned, not loop work):** tripwire 2 unreachable-by-prover for **20 consecutive
passes** as of prover pass 61 — this was a reviewer pass and does not increment that count — the hardware day,
alongside `24SIGN-P1` and the `24COST-P1` OOM arm.
