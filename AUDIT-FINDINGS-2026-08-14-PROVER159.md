# PROVER PASS 159 — out-of-loop falsifier

**HEAD audited:** `1d2c8d05` · **previous pass:** 158 at `2beb3f0f` · **date:** 2026-08-14 · go1.26.4 darwin/arm64

**Delta swept:** `31bcc39a` (pass 158's landing) · `3d1e905f` (the two `G0.3u` certifying mutants, stranded
round-5 reviewer work) · `a388e64d` (**reviewer r130** — `G-RH-g`'s declarations re-derived, six rotted mutants
re-authored, *"UNRUN AT THIS COMMIT"*) · `1d2c8d05` (`gvsub-b`'s anchor narrowed, certified RED).

**Disposable clones:** `/tmp/scprove159` (tree-wide gate run, isolation re-runs, tripwire) and `/tmp/scprove159b`
(`--apply-all`, the rot census, one hand-ported mutation). Both restored to clean; the hand-ported probe was
reverted and `gates/L3/l33` re-confirmed `ok` after. The live tree carries only this file, three
`OPEN-FINDINGS` rows and one `AUDIT-LOG` entry.

**The delta contained no product code.** It is entirely gate-corpus work, and it is *correct* work — I
certified all six re-authored mutants myself (§3). The findings below are not about what r130 built. They are
about the two mechanisms that were supposed to tell anyone whether it was right, and did not run.

---

## §0 — WHAT r130 FOUND BY ACCIDENT IS THE THING I WAS ABLE TO MEASURE

`a388e64d`'s message contains the whole pass in one clause:

> `G-RH-g` … has been RED AT HEAD for 110 commits. … **Nothing in a round runs this gate:** `just tripwire` is a
> deterministic subset that does not name it, and **`just gates` is run by no role.**

The reviewer found that while bisecting something else. The question it raises is not *is `G-RH-g` fixed* (it
is — §3) but **what else is in that set, and what is the tree-wide signal actually worth?** So I ran the target
no role runs. That is §1. Then I asked what the round's own claim of a discharged rot debt was worth. That is
§2.

---

## §1 — FINDING `24GATE-P1` (MED) — THE ONLY TREE-WIDE "EVERY GATE IS GREEN" SIGNAL PRODUCES THREE FALSE REDS AND THREE INTENDED ONES, SO A TRUE RED IS INDISTINGUISHABLE FROM NOISE — WHICH IS *WHY* ONE HID FOR 110 COMMITS

### Where

- `justfile:37-38` — `gates: go test -tags gate -count=1 -p 1 ./gates/...`
- `justfile:~30-36` — the recorded law for exactly this class, from 2026-07-29:
  *"a target whose verdict depends on scheduling cannot be the thing a round is judged by."*
- `gates/grounding-support-per-clause/CONTRACT.md:1-7` — *"This gate is **RED at authoring** on the shipped
  binary … That is the builder's specification."*
- `gates/grounding-support-within-sentence/g_sws_within_sentence_test.go:77` — *"the 24GROUND-Q1 (b)-redirect
  to a meaning-aware veto is what greens this."*
- `gates/antipattern` — `TestA03_NoTestOnlyExports`, the committed-RED governance ledger.

### The property claimed

That `just gates` is the tree-wide statement *every gate in this repository is GREEN at HEAD*. Every unit's
acceptance rests on its gate being green, and this is the only target that asks the question of all 102
packages at once.

### The effect measured

`go test -tags gate -count=1 -p 1 ./gates/...` at `1d2c8d05`, one clone, nothing else running:

```
ok:   97      FAIL: 5      EXIT=1
FAIL	superconductor/gates/L2.3                               53.253s
FAIL	superconductor/gates/antipattern                         0.326s
FAIL	superconductor/gates/corpus-address                     136.168s
FAIL	superconductor/gates/grounding-support-per-clause        0.279s
FAIL	superconductor/gates/grounding-support-within-sentence   0.285s
```

**Three are DECLARED-INTENT RED**, each declared in prose, in a different place, in a different form:
`grounding-support-per-clause` (gate-first, RED at authoring, "the builder's specification"),
`grounding-support-within-sentence` (awaiting the `24GROUND-Q1` (b)-redirect), `antipattern` (the A03 ledger —
`14 exported symbol(s) with no production caller`).

**Three are FALSE.** Each passes on its own, at the same HEAD, in the same clone:

| test | in the tree-wide run | run alone |
|---|---|---|
| `gates/L2.3` `TestG_L23v_SweepLeavesALiveMissionScratchAlone` | FAIL (9.63s) | **ok 5.262s** |
| `gates/corpus-address` `TestGAdrB_ANameIsAddressedNeverExecuted` | FAIL (2.64s) | **ok 13.463s** |
| `gates/corpus-address` `TestGAdrE_…OverASetNotAPair` (6 subtests) | FAIL (85.80s) | **ok 101.314s** |

All three fail on the same shared exclusive OS resource:

```
g_l23v_live_scratch_test.go:97: … hdiutil detach -force /dev/disk7: exit status 1:
      hdiutil: detach failed - No such file or directory
g_l23v_live_scratch_test.go:99: G-L23v: could not attach a second RAM scratch — the anti-vacuity
      half cannot be built, and without it a fix that sweeps NOTHING would pass.
g_adr_address_test.go:713: … the free space on the mission's working volume could not be read …
      and the scratch "/Volumes/sc-adr-b-ae1bdd78" could not be detached either:
      hdiutil detach -force /dev/disk4: exit status 1
```

`hdiutil info` on the box after the run: **one leaked, unmounted RAM disk** (`ram://98304`, `/dev/disk5`).

**So the signal at HEAD is: 0 true positives, 3 false positives, 3 intended. Its exit code is 1, and it was 1
before r130's fix and 1 after.** Nothing about `EXIT=1` moved when a genuinely broken gate was repaired.

### Why the gate and its mutant both missed it

This is not a defect a mutant can catch, because it is a defect *of the target that would run the mutants* —
`docs/06` §0's outermost case. But there is a sharper structural reason, and it is recorded in the repo already.

`justfile:~30` diagnosed this exact class on 2026-07-29 — a `gates/D0` that was *"RED … clean scoped and clean
on the next full run"*, from concurrent execution — and drew the right law: **a target whose verdict depends on
scheduling cannot be the thing a round is judged by.** The mitigation was `-p 1`.

**`-p 1` serializes the `go test` package scheduler. It does not serialize the resource that actually
contends.** The RAM disks and device nodes are a box-wide exclusive resource shared *across* packages and
*with* whatever else touches `hdiutil` — and pass 157 already recorded that `just tripwire` is not
concurrency-safe for the same reason. So the defect class survived its own fix, in a different resource, and
the target kept the property the 2026-07-29 note says disqualifies it.

And the two halves compose into the actual harm. A signal whose reds are *all* either noise or intent trains
its reader to stop reading it — so no role runs it, so the one red that was neither sat at HEAD for **110
commits** (`6eb321ed` → r130). **The 110 commits are not a separate accident. They are what this signal-to-noise
ratio buys.**

### Reachability / blast radius

No product-invariant breach. The blast radius is the certification apparatus itself: for 110 commits the seam
census `G-RH-g` — the gate that asserts *every seam a shipped command spawns is inside the census*, i.e. the
outbound-perimeter roster — was red and unread, and any *other* silent regression would have been equally
invisible. It is presently 0, but that is a fact about this HEAD, not about the mechanism.

### The shape of the fix — a property, not code

Two properties, and the first is the load-bearing one:

1. **The tree-wide run must be able to compute its own residue.** Every gate that is deliberately RED at HEAD
   must declare it in a *machine-readable* form carrying the discharge condition — "RED at HEAD, discharges on
   `<unit>`". The A03 ledger is already exactly this, for one gate, in prose. Generalised, `just gates` reports
   `expected N red, found N red, residue 0` — and a residue of 1 is a number a role can act on, which
   `EXIT=1` is not.
2. **A gate that binds a box-wide exclusive resource must hold it exclusively or be out of the tree-wide
   verdict.** The verdict must not be able to say RED about a gate that passes alone. Note the honest ordering:
   fixing (2) without (1) still leaves a target whose exit code means "3 gates are intentionally red", i.e.
   still unreadable.

---

## §2 — FINDING `24GATE-P2` (MED) — ONE CODE MOVEMENT ROTTED FIVE MUTANTS ACROSS THREE UNITS; THE ROUND RE-AUTHORED THE ONE ITS REPORT NAMED AND DECLARED THE DEBT DISCHARGED

### Where

- `services/agent/backing.go:126` — `id, ok := grounding.ResolveCitation(cite, known)`, inside `keptCitations`.
- `services/agent/answer.go:75` and `services/agent/report.go:76` — where that call **used to be**; both still
  carry comments describing it.
- The five mutants anchored on the old form `if id, ok := grounding.ResolveCitation(cite, known); ok {`:
  `gates/verbs-substance/mutants/gvsub-b-membership-removed.sh`,
  `gates/L3/l33/mutants/g-l33a-emit-dangling-citations.sh`,
  `gates/L3/l33/mutants/g-l33e-membership-is-sufficient.sh`,
  `gates/L3/l33/mutants/g-l33g-drop-the-resolver.sh`,
  `gates/L3/l34/mutants/g-l34b-emit-dangling-citation.sh`.
- The movement: `24GROUND-P12` / `G-VCV`, landed `b3d81302`.

### The property claimed

`a388e64d` enumerates the rot it repaired and closes the round on it; `docs/03-METHOD.md` §3 — *a gate with no
recorded RED mutant is not done*, and `justfile:~64` — *a rot IS a failure here, not a warning: a gate certified
by a mutant that no longer applies is a gate certified by nothing.*

### The effect measured

`just mutants` (tree-wide `--verify-applies`) in a clean clone at `1d2c8d05`:

```
  g-l23v-the-decline-is-silent.sh:    ROTTED — the mutation no longer applies to the source it targets.
  g-l23v-the-sweep-forces-again.sh:   ROTTED — the mutation no longer applies to the source it targets.
ROT in gates/L2.3
  g-l33a-emit-dangling-citations.sh:  ROTTED — …
  g-l33e-membership-is-sufficient.sh: ROTTED — …
  g-l33g-drop-the-resolver.sh:        ROTTED — …
ROT in gates/L3/l33
  g-l34b-emit-dangling-citation.sh:   ROTTED — …
ROT in gates/L3/l34
```

**Six rotted mutants, three units, at HEAD, immediately after a round whose stated work was discharging the rot
debt.** And the cause is not six separate accidents. Four of the six, plus the one r130 *did* fix, were keyed
on one expression that one commit moved:

```
$ grep -n "ResolveCitation" services/agent/answer.go services/agent/report.go
answer.go:75:  // AND IT IS grounding.ResolveCitation, NOT grounding.Citable, BECAUSE THE PRODUCT MUST ACCEPT
report.go:76:  // AND IT IS grounding.ResolveCitation FOR THE SAME REASON ANSWER'S IS (24GROUND-P2): the corpus
$ grep -rn "ResolveCitation(cite, known)" services/ --include="*.go" | grep -v _test
services/agent/backing.go:126:    id, ok := grounding.ResolveCitation(cite, known)
```

The call is **gone** from both old sites — only prose describing it remains — and lives at `backing.go:126`.
`a388e64d` names this movement precisely, for one mutant: *"gvsub-b…: the citation-survival loop left answer.go
for keptCitations (backing.go) at 24GROUND-P12."* **The same sentence is true of `g-l33a`, `g-l33e`, `g-l33g`
and `g-l34b`, and none of them was touched.**

### The bound — measured, and it matters

I did not stop at "uncertified". I hand-ported the equivalent mutation to the relocated site — replacing the
resolve-and-skip with `id := cite`, so every proposed citation survives verbatim, dangling ids included (the
defect `g-l33a`/`g-l34b` exist to catch) — and ran the affected units:

```
gates/L3/l33            FAIL      gates/L3/l34            FAIL      gates/verbs-substance   ok
--- FAIL: TestGL33a_DanglingCitationNeverEmitted
--- FAIL: TestGL33e_ACitationMustBeAnIdentifier          (3 subtests)
--- FAIL: TestGL33f_ResolutionIsInjectiveOrItRefuses     (2 subtests)
--- FAIL: TestGL33g_TheProductAcceptsTheFormItRenders    (1 subtest)
--- FAIL: TestGL34b_DanglingCitationNeverEmitted
```

**Every gate whose mutant rotted still catches the defect at the new site.** So this is a *certification* debt,
not blindness: the four dangling-citation gates on `docs/00:47` still observe their property; what is missing is
the recorded proof that they do. `verbs-substance` staying green is correct — `GVSUBb` is the anti-vacuity
"grounded survives" direction, which more-surviving-citations cannot red. I record the bound because the
opposite claim would have been the more dramatic finding and it is not the one the box supports.

### Why the gate and its mutant both missed it

`just mutants` **does** report all six — this is not hidden, it is unread, which is §1's finding wearing
different clothes. The structural reason the *round* missed them is r128's law in its purest form: the reviewer
re-authored the mutants **its incident report enumerated**, not the mutants **anchored on the expression that
moved**. The first is a list someone wrote; the second is a query the tree can answer. `grep -rln
'ResolveCitation(cite, known)' gates/*/mutants` is the census that would have returned all five, and it was
never the question asked.

### Reachability / blast radius

Four gates on the dangling-citation / provenance-laundering property (`docs/00:47` — *no input yields a
measured, cited fabrication*) are certified by nothing at HEAD, and two more on the crypto-shred boot sweep
(`G-L23v`). Bounded by the measurement above: all four citation gates demonstrably still bite. `G-L23v`'s two
rotted mutants I did **not** port — its gate is one of §1's flaky RAM-disk gates and I would not have been able
to tell a real verdict from noise, which is itself §1.

### The shape of the fix — a property, not code

**When a movement rots a mutant, the unit of repair is the EXPRESSION THAT MOVED, not the report that named
it.** A rot repair should be gated on a census: for the anchor being re-authored, no other mutant in the tree
may still be keyed on the departed form. That is mechanically decidable at acceptance from the anchor string
itself, and it converts "six mutants I was told about" into "every mutant that was pointing at this line".

---

## §3 — FINDING `24GATE-P3` (LOW) — THE ROUND SHIPPED "UNRUN AT THIS COMMIT — CERTIFICATIONS FOLLOW IN THE REVIEW COMMIT", THE REVIEW COMMIT NEVER CAME, AND A SHIPPED SOURCE COMMENT CITES A DOCUMENT THAT DOES NOT EXIST

`a388e64d` states plainly: *"UNRUN AT THIS COMMIT. The certifications follow in the review commit."* The only
commit after it is `1d2c8d05`, which certifies `gvsub-b` alone. **`REVIEW-r130*.md` does not exist** — rounds
r120 through r129 each have one — while `gates/remote-host/g_rh_seam_census_test.go:183` ships:

> *"THE FIVE ENTRIES BELOW WERE RE-DERIVED AT r130, NOT RE-POINTED — **see REVIEW-r130 for the recorded reason**
> and for what the re-derivation found."*

A load-bearing comment in a gate's declaration table pointing at a document that was never written (r129's law:
a claim can be true and its referent wrong).

**So I certified the round's work myself, by execution.** All of it holds:

```
gates/remote-host      MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
                       incl. grh-g-b-pinning-the-path-of-ps… RED  (TestGRHg_… caught it)
                       — and TestGRHg baselines GREEN, so G-RH-g is repaired at HEAD.
gates/L2.1             MUTANT PASS (8/8) — incl. g21d-class-optional RED, g21e-open-class RED
gates/verbs-substance  MUTANT PASS (9/9) — incl. gvsub-b-membership-removed RED
gates/L2.3             g-l23q RED, g-l23r RED, g-l23s RED   (unit FAILS overall — §2's two rots)
```

**All six re-authored mutants red; `G-RH-g` green at HEAD. The work is right.** The finding is that nothing in
the system would have said so if it were not — and per r127, the only mechanism that could (`--apply-all`) is
the one §1 measures as run by no role.

---

## §4 — CLEARED (probes that failed to break anything — recorded so the next pass does not re-run them blind)

- **C1 — the mutant runner DOES baseline.** I went looking for the classic: a gate RED at HEAD certifying 100%
  of its mutants because the verdict is one post-mutation run. `scripts/mutants.sh:1871` establishes GREEN
  before mutating, distinguishes GREEN / RED (rc 6, INCONCLUSIVE, fails the pass) / NORUN (rc 4) / UNREACHABLE
  (rc 7), and every line of my `--apply-all` output carries *"; GREEN before the mutation"*. Closed by
  construction, and 24RUN-P1 got there first. **Note the irony this creates:** `--apply-all` is precisely the
  mechanism that would have caught `G-RH-g`'s 110-commit red on day one, and it is the one no role runs.
- **C2 — the re-derived census keys are stable under the change that would falsify them, and it is defended
  elsewhere.** r130 moved the census keys from string literals (`ramscratch_darwin.go:"hdiutil"`) to identifiers
  (`:hdiutilBinary`). The old key moved when the program moved; the new one does not — so a change to
  `const hdiutilBinary` would leave the key, and the declaration's *"PINNED ABSOLUTE … SIP-protected"* premise,
  silently false. I did not raise it: the premise is defended in the **product** by fail-closed preflights
  (`scratch_sweep_darwin.go:145`, `ramscratch_darwin.go:31` — `os.Stat` on the pinned path, refuse) and by the
  LIVE effect gates `G-KOT`/`G-SWT`, which bind a decoy on `PATH` and measure the real behaviour. The reviewer
  also names the axis explicitly in the census comment (*"KEY DRIFT AND TRUTH DRIFT ARE DIFFERENT AXES"*) and
  records it in CONTRACT §7 rather than gating it, with a reason I agree with. No finding.
- **C3 — `G-RH-g` is genuinely repaired**, not merely quieter: 22/22 remote-host mutants RED with GREEN
  baselines, including the re-derived `grh-g-b`.
- **C4 — the three "unexplained" tree-wide reds are not regressions.** Each passes alone (§1 table). I state
  this as a clearing, not a finding, because the tempting write-up — "three gates are RED at HEAD" — is false.

---

## §5 — TRIPWIRES (§3 of PROMPT-PROVE.md), checked this pass

`just tripwire` in a clean clone at `1d2c8d05`: **deterministic subset GREEN, every line printed its own
OBSERVED count, EXIT 0.** Executed, not read.

| tripwire | this pass |
|---|---|
| The record is append-only | **PROVEN** (deterministic; teeth `g22a-add-delete-method`, `g22g-drop-triggers`) |
| No unauthenticated file read on the loopback API | **PROVEN** (deterministic; teeth `gstorei-revert-traversal-guard`) |
| Provenance never launders | **PROVEN on the deterministic half** (`g12g-launder-measured`); the **tier** half `L1.3/TestG13e_MlxLabelledSwapStillRefused` is **unreachable-by-prover** (LIVE) |
| The seal fails closed | **PROVEN on the deterministic half** (zeroize canary + orphan-scratch sweep); the RUNTIME trigger `operator-runtime/TestGOprtA` is **unreachable-by-prover** (LIVE — hdiutil seal) |
| The sandbox denies network | **UNREACHABLE-BY-PROVER** — `L1.2/TestG12a_NetworkDeniedByEnforcement` needs real `sandbox-exec` enforcement |

🚨 **`sandbox-denies-network` has now been unreachable-by-prover for a seventh consecutive pass.** Per §3 that
is itself a finding, and it is not new — it is re-stated here because the count is the point: this is a
load-bearing product property (`docs/00` — the box denies the network) that **no automated pass has ever
proven**, only its profile text. It needs a hardware day in front of Dave, not another pass noting it.

Also standing, from pass 158 and unchanged: **`24GROUND-P19`'s `Status` is still empty** (operator lane).

---

## §6 — PROBE CLASSES RUN THIS PASS

Logged per §2 of PROMPT-PROVE.md, so a future drop in coverage is visible rather than silent.

1. **Run the target no role runs** — tree-wide `go test -tags gate ./gates/...`, 102 packages. *(new this pass)*
2. **Isolation re-run to separate flake from regression** — every red re-run alone at the same HEAD. *(new)*
3. **Certification-by-execution audit** — `--apply-all` on all four units the round touched.
4. **Tree-wide rot census** — `just mutants`.
5. **Anchor-movement census** — who else was keyed on the expression that moved. *(new this pass)*
6. **Hand-ported mutation at a relocated site** — does the gate still SEE it, or is it merely uncertified?
   *(new — this is the probe that turned §2 from a claim into a bound)*
7. **Referent check** — does the cited document exist (`REVIEW-r130`)?
8. **Key-sensitivity analysis** — what change would leave a re-derived declaration's key still and its claim
   false (C2).
9. **Tripwire execution.**

**Not run this pass: §4b, the intent pass.** Deliberate and declared: the delta contains **no product code** —
it is gate-corpus repair — so there is no new unit whose justification could be traced to `docs/00`. It is due
on the next pass that lands product behaviour, and it should be run from the file, not from memory.
