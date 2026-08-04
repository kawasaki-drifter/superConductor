# gates/rest-plaintext — CONTRACT

**The property, one sentence (docs/00 §1/§3):** every mission-derived byte on the durable volume is either
INSIDE the seal or is never durably written — and a completed zeroize reaches everything that is.

Authored during SESSION-TRACKB-SEAL Session 1, Step 3, as the session's explicitly authorised gate. It is
the **anti-snapshot half** of that session: the census in `CENSUS-TRACKB-SEAL-S1.md` fixes the writers that
exist *today*, and this unit is what makes writer N+1 visible the day it appears.

---

## §1 Why this unit exists when `gates/L2.3` G-L23e already claims it

G-L23e's own comment says: *"write a canary, zeroize, scan the WHOLE volume (DB, journal, WAL, temp,
scratch) — ZERO hits. Don't reason about where plaintext might be; search for it."* That sentence is the
right property and **it is not what that gate does.** It walks a `t.TempDir()` containing a
`seal.NewSealedStore` — a constructor with **no production caller at all** (it is one of the entries in
`gates/antipattern`'s A03 zero-caller ledger). So it observes a store the appliance does not use, in a
directory the appliance does not write to.

The consequence is not theoretical. Every member of the `24SPILL`/`24STAGE` family was durable mission
plaintext on the real volume, and **G-L23e was structurally incapable of seeing any of them**: the promoted
staging corpus (`24STAGE-P1`), the ingest pipeline's output on the operator log (`24SPILL-P1`), the guard's
second logger (`24SPILL-P6`), and the compute working root (`CENSUS-TRACKB-SEAL-S1 §4`). The gap is already
ledgered as `24CANARY-P1`. **This unit does not fix G-L23e** — `gates/` is the reviewer's and that row is
theirs. It stands beside it and observes the appliance instead of a fixture.

⭐ **A GATE THAT OBSERVES A FIXTURE OBSERVES THE FIXTURE'S PROPERTIES.** The claim in a gate's prose is not
what it measures; the object it is pointed at is.

## §2 The mechanism: EFFECT, not source

This unit does not enumerate writers. It plants a marker, runs the appliance's own destruction, and then
**searches the appliance's durable footprint for the marker's bytes.** That is the one thing a source census
structurally cannot do: it catches a writer regardless of which package, which build tag, or which
*language* wrote it — the reason the family kept escaping sweeps that were each complete for what they
looked at.

The marker is OPORD-shaped and high-entropy. It is searched for in every at-rest encoding the product may
apply (raw, three base64 variants, hex), for `24L23-F1`'s reason: **a scan that misses an encoded form
reports a false pass**, and a scan that reports a false pass is worse than no scan.

## §3 The two arms, and why neither alone is sufficient

**G-REST-a (deterministic, `-tags gate`) — runs every exam round.** It drives the REAL product mechanisms
(`knowledge.OpenSealed`, the real record append, the real staging tree) over a REAL run directory, composes
the zeroize halves, and sweeps.

> **CORRECTION, r59 (`24REST-P2`).** This sentence used to end *"…the real staging tree, **the real
> `services/sandbox` runner**"*. **It was false, and measured false:** `grep -c sandbox
> gates/rest-plaintext/*.go` → `0, 0, 0`. No arm imported, constructed or invoked that package. What
> G-REST-a does is `os.WriteFile` a file named `job.py` into a directory named `l12run-1` — a hand-drawn
> likeness of the artefact, placed where a **crashed** run would have left one.
>
> **And the false sentence was the one that would have caught `24SPILL-P18`.** Had the arm really driven
> the runner, `l12run-*` would have been ABSENT from the tree at sweep time and the plant would have failed
> — or the author would have had to confront why. `r40`'s law (*a gate's prose is load-bearing*) with the
> prose describing an arm that does not exist. The claim is now made honestly here **and** made true in
> §7: `G-REST-d` drives the real runner.

Its declared limitation, stated here rather than discovered later: **the half list is assembled BY THIS
GATE.** A half that `cmd/scd/main.go` forgets to compose is therefore invisible to this arm — which is
precisely the `24STAGE-P1` defect shape (*a destruction enumerated per-exit is short by whichever exit is
added next*), and precisely `r56`'s law that **a hermetic fixture cannot express the defect its own absence
creates.** §4's census arm and §5's live arm exist to close exactly that hole. This limitation is why this
unit is not one test.

**G-REST-b (the half census, `-tags gate`).** Reads `cmd/scd/main.go` as SOURCE and asserts that the set of
zeroize halves the product composes is the same set this gate composes. It is a source check inside an
effect unit, deliberately: it is the only thing standing between G-REST-a's green and a `main()` whose
composition has drifted from it. If they disagree, one of the two is wrong and the gate says which.

**G-REST-c (live, `-tags 'gate livegate'`) — the arm with no fixture in it.** Boots the REAL `scd` binary
with a sealed mission and an operator key, plants mission plaintext where the appliance's own writers put
it, fires a REAL signed zeroize through `POST /v1/operator/zeroize`, and sweeps the run directory. It
observes `main()`'s ACTUAL half composition by effect, so it does not inherit G-REST-a's limitation at all.

It needs macOS `hdiutil` (the RAM scratch) and nothing else — deliberately **no Ollama**: it never provisions
a corpus through the model, it plants the artefacts the ingest path promotes. A gate that needs a resident
model runs on hardware days; this property must be observable more often than that.

## §4 The sweep's perimeter, stated by its SAFE side

The sweep covers the **appliance's durable footprint**: the run directory and everything beneath it
(including `target.log`, the compute root and the provisioning staging tree) and the sealed store's
directory.

It is NOT the whole 926 GB volume, and this contract does not claim it is — that is the sentence G-L23e got
wrong. What is claimed is: *every directory this appliance is known to write to is swept in full.* A writer
that puts mission plaintext OUTSIDE this perimeter is not caught by this unit, and the honest consequence is
that **the perimeter is itself a maintained artefact**: when the census in `CENSUS-TRACKB-SEAL-S1.md` gains
a durable root, `footprintRoots` gains it too, or this gate silently narrows.

⭐ **A PERIMETER STATED AS A CLAIM ABOUT EVERYTHING IS A CLAIM NOBODY CAN CHECK.** Stated as a list, it can
be compared against the census.

## §5 Anti-vacuity — the obligation this unit owes itself

A sweep that finds nothing because nothing was ever there is a green that means nothing. Every arm therefore
asserts the marker **IS FOUND** in the footprint BEFORE the destruction runs, and fails as INCONCLUSIVE
rather than PASS if it is not. This is `G-L23f`'s discipline and it is not optional: the scan's own
precondition is the first thing a refactor breaks.

`target.log` is swept but deliberately **NOT planted**. Nothing in the product may write mission-derived
text to the durable diagnostic channel (`24SPILL-P1`, `24SPILL-P6`), so the correct state of that file is
clean — planting a marker there would be planting the defect and asserting the appliance tolerates it. If a
future logger leaks to it, this sweep reds, which is the whole point.

## §6 What must go RED (the recorded mutants)

| Mutant | Defect | Arms that must red |
|---|---|---|
| `g-rest-a-main-drops-the-compute-half` | `cmd/scd/main.go` stops composing `knowledge.ComputeHalf` | G-REST-b (census) and G-REST-c (live effect) |
| `g-rest-b-the-compute-half-destroys-nothing` | `knowledge.ComputeHalf`'s `Destroy` returns nil without destroying | G-REST-a and G-REST-c |
| `g-rest-d-the-half-unlinks-instead-of-shredding` | `knowledge.ComputeHalf`'s `Destroy` reduced to a bare `os.RemoveAll(dir)` — `24STAGE-P2` in one character | **G-REST-d only** (through its CONTROL branch) |
| `g-rest-d-the-jail-unlinks-under-the-callers-base` | `services/sandbox`'s `Run` removes its work dir even under a caller-supplied base — the `24SPILL-P18` fix reverted | **G-REST-d only** (through its MAIN assertion) |
| `g-rest-e-the-handler-does-not-rebase-the-jail` | `cmd/scd`'s compute handler stops rebasing the jail onto the tree it destroys (`24SPILL-P21`'s M2 — **it compiles**) | **G-REST-e only** — and NOT `G-REST-a`/`-b`/`-c`/`-d`, which is §9's entire finding |

**AMENDMENT 2 (r60): the fourth row is new, and §7.1 said it could not exist.** §7.1 argued that *"there is
no wrong line for a mutant to express — the defect is the ORDER of two correct ones"*, and that was true of
the tree it was written against. **The fix made it false.** `24SPILL-P18`'s remedy is a single conditional in
`services/sandbox`, and deleting it restores the finding exactly — MEASURED, both by the builder (`§2.2` of
its report) and here (§6.1). The builder argued for this mutant in its HOLE `H-P18-1` and did not write it,
because `gates/` is not the builder's; it was right, and it is adopted on its merits.

⭐ **A FIX CAN CONVERT AN UNEXPRESSIBLE DEFECT INTO AN EXPRESSIBLE ONE — RE-ASK *"CAN A MUTANT EXPRESS
THIS?"* AFTER THE FIX, NOT ONLY BEFORE IT.** A gate authored against a defect nothing can mutate is accepted
with an empty mutant set by necessity; the moment the defect acquires a line, the mutant set stops being
complete and nothing in the loop re-asks.

The two `G-REST-d` mutants are **not redundant, and the split is the point**: one mutates
`services/knowledge` and asks *does the destroyer OVERWRITE*; the other mutates `services/sandbox` and asks
*does anything UNLINK before the destroyer arrives*. They are the two clauses of §7's property, and each
reds through a **different branch** of this arm — the first through the adjacent control's
unlink-discrimination, the second through the main assertion. A mutant on `ComputeHalf` alone cannot see the
`24SPILL-P18` fix regress.

⚠️ **The second one's self-check is where this could have gone wrong, and it is worth reading before writing
another mutant on that file.** `defer os.RemoveAll(work)` appears **three times** in `sandbox.go` — once as
live code and twice inside comments that quote it — so the natural `grep -qF 'defer os.RemoveAll(work)'`
self-check **passes before the mutation runs**. That is reviewer mutant #3 (`docs/04` #3, a name pointing at
nothing) and `gvsub-e`'s r59 repair, verbatim. Every check in that script is anchored at its own
indentation, where a comment line cannot satisfy it, and the counts were measured on the unmutated tree
before the script was trusted: one-tab exact `0`, two-tab exact `1`, naive substring **`3`**.

### §6.1 The mutant pass, verbatim (r60 acceptance of `24SPILL-P18`)

```
$ sh scripts/mutants.sh --apply-all gates/rest-plaintext
```

*(result recorded in `REVIEW-r60-…`; all four RED, each GREEN before its mutation.)*

Both are EFFECT mutants on the product, not edits to this unit. `docs/03` §3: a gate is not accepted until a
recorded mutant makes it fail, and — the harder half — **a mutant reds by EFFECT, so it is EXECUTED, never
trusted from a prior round.**

**⚠️ AND BOTH ASK WHETHER THE HALF *RUNS*, WHICH IS THE UNIT'S OWN VOCABULARY AND NOT THE FAMILY'S
(`24REST-P1`).** Neither asks whether it OVERWRITES, because until §7 that was not a question this unit's
harness could ask. ⭐ **MUTATE A NEW DETECTOR TOWARD ITS FAMILY'S OWN HISTORICAL DEFECT, VERBATIM — NOT
TOWARD A DEFECT INVENTED FOR IT.** `G-REST-d`'s owed mutant is that mutation: `ComputeHalf`'s `Destroy`
reduced to a bare `os.RemoveAll(dir)`, which is `24STAGE-P2` in one character.

**MEASURED r59, both directions, on the real product** (the mutation applied, both arms executed, product
restored):

```
ComputeHalf.Destroy → os.RemoveAll(dir)
  G-REST-a + G-REST-b   ok  2.558s   ← GREEN over 24STAGE-P2, verbatim
  G-REST-d              FAIL         ← "THE DESTRUCTION IS AN UNLINK, NOT A DESTRUCTION"
```

## §7 `G-REST-d` — the destruction, not the disappearance (AMENDMENT 1, r59)

**The property, one sentence:** *the last writer to touch mission-derived bytes must be a destroyer that
OVERWRITES them* — no best-effort unlink may run inside a region whose destruction another component has
taken responsibility for.

**Why the unit needed a fourth arm.** §2 states the mechanism as *plant, destroy, search the footprint* —
and §§3–5 lean on it as the anti-snapshot half that makes writer N+1 visible. `24REST-P1` measured the
limit of that mechanism: `sweepFootprint` is a `filepath.Walk` + `os.ReadFile`, and **a `filepath.Walk`
cannot observe an inode with no name.** So all three existing arms grade every half on EXISTENCE, and none
can distinguish *a half that removed the NAME* from *a half that destroyed the BYTES* — which is the entire
content of `24STAGE-P2`, the entire reason `ShredStagingDir` exists rather than `os.RemoveAll`, and the
entire reason `ComputeHalf.Destroy` is not simply `os.RemoveAll` today. This is **not** the declared
limitation of §3: that one is about *which halves* are composed, and it is answered by G-REST-b and
G-REST-c. This blindness is shared by all three arms, so nothing in the unit covers it.

⭐ **A DESTRUCTION GATE MUST OBSERVE THE DESTRUCTION, NOT THE DISAPPEARANCE.**

**The mechanism.** Hold an OPEN DESCRIPTOR on the file across the destruction and read the bytes back
through it afterwards. An unlinked inode with a live descriptor is still readable; an overwritten one is not
the same bytes. No raw device, no root. **Not a hardlink** — a second name raises `st_nlink` and
`ShredStagingDir` correctly refuses to overwrite a multi-linked file, so a hardlink instrument would
manufacture the failure it was looking for.

**It drives the REAL runner, on a run that SUCCEEDS**, which is what makes §3's corrected sentence true
somewhere in the unit: `sandbox.NewRunner` → `sandbox.WithWorkBase(runRoot)` → a real Seatbelt run of code
carrying the marker → `knowledge.ComputeHalf(computeRoot).Destroy()`, the appliance's own fifth zeroize
half, the last-resort destruction.

**Both halves of the anti-vacuity obligation (§5), and a third this arm owes on its own.**

1. the marker IS readable through both descriptors BEFORE the destruction — else INCONCLUSIVE;
2. **the ADJACENT CONTROL** — a file in the same tree reached by the same call in the same second — must
   come back OVERWRITTEN, or this instrument cannot observe an overwrite at all and says so;
3. and the control's two failure modes are **kept apart by its path**: bytes survive + path gone = the half
   is an UNLINK, a PRODUCT failure (`24REST-P1`'s mutation); bytes survive + path present = the destruction
   never ran, a broken precondition. *A gate whose product failure and whose broken-instrument state print
   the same sentence invites the instrument to be fixed and the finding to be lost.*

### §7.1 `G-REST-d` is RED at HEAD, and what it is red about

**`24SPILL-P18` (HIGH, tripwire-class), reproduced independently by this arm** — not read off the row:

```
G-REST-d: a REAL Seatbelt run completed "ok"; generated code at …/compute/run-1/l12run-2376922542/job.py
G-REST-d: compute working plaintext — Destroy() err=<nil> · Gone()=true (err=<nil>)
G-REST-d CONTROL OK: …/run-1/scratch/result.txt was OVERWRITTEN in place
G-REST-d FAILED: THE MODEL-GENERATED CODE'S BYTES SURVIVED THE APPLIANCE'S OWN DESTRUCTION.
```

`services/sandbox`'s `defer os.RemoveAll(work)` fires when `Run` returns — **before** the caller's
destroyer walks the tree — so every mechanism `cmd/scd/compute.go:317-318` and `sandbox.go:215-218` name
walks a tree the work dir has already left. Both sentences are individually true and the composition is
false. On the **crashed** path the work dir is still there and the destruction works, which is the single
input class G-REST-a plants for.

⭐ **WHEN A FIX HANDS THE DESTRUCTION OF A TREE TO A CALLER, ASK WHAT THE CALLEE'S OWN TEARDOWN DOES TO THE
SAME BYTES IN THE MEANTIME.** The jail's unlink was correct when `work` was in `$TMPDIR` and nobody else was
coming; it became a DISARMING action the moment `WithWorkBase` put it inside a tree with a hardened
destroyer. Structurally there is **no wrong line for a mutant to express** — the defect is the ORDER of two
correct ones — which is why this had to arrive as a gate and not as a mutation.

**No mutant is recorded for `G-REST-d` in this round, deliberately.** A mutant cannot be written against a
RED gate (`H-r38-4`): a red that goes redder certifies nothing. It is **OWED at the acceptance that follows
the fix**, and it is named above in §6 rather than left to be re-derived — `ComputeHalf.Destroy` → bare
`os.RemoveAll`, the family's own historical defect, verbatim.

> **DISCHARGED, r60.** The named mutant is written, executed and RED. **And the paragraph above it is now
> false**: *"structurally there is no wrong line for a mutant to express"* was a property of the BROKEN
> tree, not of the property — the fix gave the defect a line, and §6's fourth row is that line. The
> sentences are struck rather than deleted because the reasoning was correct when it was written and the
> lesson is in the transition, not in either endpoint.

**What this arm does NOT cover, stated so it is not discovered later.** `24REST-P1`'s reach is all five
halves; this arm calibrates its instrument on the compute root only. `ShredHalf` and `StagingHalf` are still
graded on existence alone by every arm here, so either could be reduced to an unlink with this unit green.
Extending the descriptor instrument to them is a smaller job than authoring it was, and it is not done.

## §9 `G-REST-e` — an arm that observes a composition must not compose it (AMENDMENT 3, r60)

**The property, one sentence:** *the runner whose destruction-reach this unit grades must be the one the
PRODUCT rebased onto the tree the PRODUCT destroys.*

**`24SPILL-P21` (MED, REVIEWER lane) is a finding about this unit.** §7.1's own text — carried into
`cmd/scd/compute.go:326-330` — says *"TWO LINES IN TWO PACKAGES ARE WHAT MAKE THE SENTENCE ABOVE TRUE;
removing either one restores the finding, and only the gate holding a descriptor across this call can
tell."* **First half true, second half false, and the asymmetry is total:**

| | mutation | measured |
|---|---|---|
| **M1** | the jail's half → unconditional `defer os.RemoveAll(work)` | `--- FAIL: TestGRestD` — load-bearing exactly as recorded; §6's fourth mutant |
| **M2** | the handler's half → `runner := e.runner` (**it compiles**) | **65 packages, 64 `ok`.** `rest-plaintext ok`, `compute ok`, `zeroize-plaintext ok`. The only movement in the entire exam was the permanently-RED `A03` ledger, 14 → 15. |

Under M2 the generated code goes to the **process temp dir** — `inside the appliance's compute root? false`,
`/dev/disk3s5 /System/Volumes/Data` — and is **unlinked, not overwritten**: `CENSUS-TRACKB-SEAL-S1 §4` and
`24SPILL-P18` restored simultaneously, exam green.

**Why `G-REST-d` is blind to it, and it is not an oversight in the assertion.** `G-REST-d` calls
`sandbox.NewRunner()` at `:60` and `sandbox.WithWorkBase(runner, runRoot)` at `:81`. **It composes the
rebase**, so it observes the jail's half and is structurally incapable of observing the handler's. No mutant
could be owed for M2, because it would have to be written against a line this unit cannot observe.

⭐ **AN ARM THAT OBSERVES A COMPOSITION MUST NOT COMPOSE IT.**

**What `G-REST-e` is, stated without flattery.** A **source** check inside an effect unit — the same trade
`G-REST-b` makes, for the reason §3 already gives. `cmd/scd` is `package main` and cannot be imported;
`gates/compute` is livegate-only; and `G-REST-c`, the one fixture-free arm, plants into a `run-crashed/` tree
rather than driving a live compute request, so it never reaches `compute.go:167` either.

It is **not a regex**. It parses the file and asserts a three-link **data flow by AST identity**, not by
spelling: the runner passed to `.Run(…)` is the value returned by `sandbox.WithWorkBase(…)`, whose base
argument is the same identifier produced by the statement that also produced the func value the handler
`defer`s. Rename every identifier in `streamComputation` and it still passes; sever any one link and it
fails, at a named link.

**What it does NOT cover, so it is not discovered later.** It observes that the composition is WRITTEN, never
that it is REACHED at run time — *a refusal present is not a refusal reached*, which is one of this
project's own sixteen laws being knowingly traded here. **The EFFECT observation of this composition is OWED
and UNBUILT**: it belongs to `G-REST-c`, extended to drive a real compute request end to end, and lands on
the hardware day. Until then this arm is the only thing standing between the effect arms' green and a
`cmd/scd` whose composition has drifted from them.

**And `24SPILL-P21`'s second remedy is discharged elsewhere.** *A permanently-RED ledger cannot carry a
signal* — `gates/antipattern/g_a03_ledger_test.go` (r60) freezes A03's membership so a movement reds with the
entries and the direction named. A03's own red is untouched and must stay red.

## §8 Change log (`docs/06` §3)

| date | change | reason |
|---|---|---|
| 2026-08-02 (S1) | created — G-REST-a, G-REST-b, G-REST-c; two mutants | the anti-snapshot half of SESSION-TRACKB-SEAL Session 1 |
| 2026-08-04 (r62) | **NOTE ONLY — no arm, no assertion and no mutant changed.** The `cmd/scd/compute.go` sentence quoted at §7.1/§9 was CORRECTED IN THE PRODUCT at `65185af5`: it now names an arm per line (`G-REST-d` for the jail's teardown, `G-REST-e` for the handler's rebase) and states §9's bound. **This document quotes the ORIGINAL deliberately** — it is the subject of `24SPILL-P21`, and a quotation of a defect that silently updates itself to the fixed text erases the finding's evidence. Reading it as a live claim about HEAD is the misreading this row exists to prevent. | The builder's own observation in `REPORT-r61-residuals-builder.md` ("*a reviewer may still want to note in the change log that the quoted original has since been corrected*"). It was right, and it was right to leave it to this lane rather than edit `gates/`. |
| 2026-08-03 (r60) | **AMENDMENT 3: `G-REST-e` added (§9), with one recorded mutant (`24SPILL-P21`'s own M2), GREEN at HEAD and RED under it.** §6 gains its fifth row. No existing arm changed. | `24SPILL-P21` (MED, REVIEWER lane): one of the two lines `24SPILL-P18`'s fix names is observed by NOTHING, and the whole exam is green without it. |
| 2026-08-03 (r60) | **AMENDMENT 2: §6 gains two `G-REST-d` mutants and the paragraph explaining why the second one is now writable; §7.1's "no mutant is recorded" note is discharged and its "no wrong line" claim struck.** No arm's assertion changed; no arm's code changed. | The acceptance of `24SPILL-P18`. The first mutant was named in advance by AMENDMENT 1 and is simply owed. The second exists because the fix changed what is expressible — argued by the builder in `H-P18-1`, adopted here. |
| 2026-08-02 (r59) | **AMENDMENT 1: `G-REST-d` added (§7); §3's description of G-REST-a corrected; §6 records the owed mutant and the measured blindness.** No existing arm's assertion changed. | `24SPILL-P18` (HIGH), `24REST-P1` (MED), `24REST-P2` (LOW) — one defect at one seam, filed as three rows because their remediations differ. The unit's own detector could not see the class the family is made of, and its contract claimed a coverage it did not have. |
