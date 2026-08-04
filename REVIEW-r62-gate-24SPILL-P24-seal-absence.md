# REVIEW r62 — gate `24SPILL-P24`: an absent sealed store opens as a clean cold appliance

**Round:** reviewer pass on `2804337b` (prover pass 95's out-of-loop filing).
**Phase:** §4 — GATE THE NEXT WORK. `OPEN-FINDINGS` `24SPILL-P24` is `OPEN · REVIEWER` *(gate first; then
BUILDER)*, and an `OPEN` row in this lane is a frontier unit.
**Nothing outside `gates/` was touched.** `git diff --stat 2804337b..HEAD -- . ':!gates' ':!REVIEW-*'` is
empty. No product code, no `REPORT-*.md`, no `TODO-*.md`, no `OPEN-FINDINGS.md`.

---

## 1. What I did

### 1.1 New unit — `gates/seal-absence/` (`CONTRACT.md` + 4 arms)

The property, `docs/00` §3 verbatim: *"a tampered or **absent** sealed store refuses, never degrades to
open."* `services/knowledge/seal_db.go:732-737` reads `fs.ErrNotExist` as *"there is no mission here"*.

| arm | what it observes | at HEAD |
|---|---|---|
| **`G-ABS-a`** | seal a keyed mission with 3 authenticated rows → `Close` → **`unlink`** → reopen with the same DEK and anchor key | **RED** |
| **`G-ABS-b`** | the legitimate reopen (nothing unlinked) still serves all 3 rows, still attested | GREEN |
| **`G-ABS-c`** | a genuine first provision at a virgin path still provisions, seals and reopens | GREEN |
| **`G-ABS-d`** | **the real `cmd/scd` binary**, the operator's own invocation, one run dir, three boots | **RED** |

### 1.2 Amendment to a frozen unit — `gates/provision-dek` (`G-DEK-i`, change log #4)

The finding's mechanism is that `CONTRACT.md` §3's truth table wrote the store axis as **`anything`** on
the one row that reaches the corner. Row 1 is split; `G-DEK-i` asserts the corner is **distinguishable**,
and the reason it does not assert a *refusal* is §3 below. **RED at HEAD.**

### 1.3 Note-only change log row — `gates/rest-plaintext` (§ change log, 2026-08-04)

Not an amendment: no arm, assertion or mutant changed. It records that the `compute.go` sentence this
contract quotes was corrected in the product at `65185af5`, and that the quotation is deliberately of the
ORIGINAL because it is `24SPILL-P21`'s evidence. This is the builder's own suggestion, taken (§4).

### 1.4 The measured results, verbatim

**One serial `-p 1` invocation over all 68 units** (`H-b60-12`: two concurrent `./gates/...` runs
manufacture failures; nothing else touched the tree while it ran):

```
$ go test -tags gate -p 1 -count=1 -timeout 60m ./gates/...
FAIL  superconductor/gates/antipattern     A03 = 14      (the committed deliberate ledger, UNMOVED)
FAIL  superconductor/gates/provision-dek   G-DEK-i                        (this round, intended)
FAIL  superconductor/gates/seal-absence    G-ABS-a, G-ABS-d               (this round, intended)
      every other unit: ok
```

**The A03 ledger did not move** (14 before and after — a new gate directory adds no production caller), and
**`gates/D0`'s membership/honesty census did not trip on the new unit.** All eight pre-existing
`provision-dek` arms still PASS beside the new red one.

**`G-ABS-a` independently reproduced the prover's measurement to the byte, from a fixture I wrote:**

```
SETUP: mission "g-abs-a" sealed at .../store.db — 57372 bytes of ciphertext, 3 authenticated rows inside.
G-ABS-a FAILED: ... the reopen returned openErr=<nil> rows=0 verifyErr=<nil>.
```

`57372` is the prover's own figure from a different fixture in a different clone. That is the finding
confirmed, not accepted.

**`G-ABS-d` is the stronger measurement of the two, and it is new:** the finding was measured at the
library layer; this is **the shipped binary**, PBKDF2 custody, the operator's flags, one run directory:

```
boot 1  served at http://127.0.0.1:64992, sealed 57372 bytes of ciphertext at <run>/store.db
boot 2  reopened the sealed mission and served at http://127.0.0.1:64993
        rm <run>/store.db          <- the only difference between boot 2 and boot 3
boot 3  scd: mission "g-abs-d" provisioned — store SEALED at rest (24WIRE-P1)
        scd: serving app API at http://127.0.0.1:64994
```

The appliance printed **`provisioned — store SEALED at rest`** over a mission it had just lost. Boots 1 and
2 are the arm's own anti-vacuity and they pass, so boot 3 is a refusal question and not a broken binary.

### 1.5 Mutants: NONE this round, and that is the rule, not a shortfall

Both new arms are **RED**. **A mutant cannot be written against a red gate** — its `--apply-all` verdict
would be red before the mutation and red after, certifying nothing. Three mutants are owed at acceptance
and are named here so they are not lost: one for `G-ABS-a` (the discriminator deleted), one for `G-ABS-d`
(the refusal computed but not carried to the boot — the delivery half, which is the mutant that matters),
one for `G-DEK-i` (the store axis dropped on the blob-present diagonal). `G-ABS-b`/`-c` are green and their
mutants are owed in the same pass, against the fix that exists by then.

I did **not** run `--apply-all` on `gates/provision-dek`: the unit is now red, and an `--apply-all` over a
red unit is one of this project's recorded routes to a verdict that never ran.

---

## 2. THE REVIEWER'S TWO DESIGN DECISIONS, RECORDED SO THEY CAN BE CONTESTED

### 2.1 I froze `knowledge.OpenSealed`'s signature *against the fix*

**Nineteen call sites in eleven frozen gate units bind `OpenSealed(sealedPath, dek, missionID,
scratchSizeMB)`.** A required new parameter reds every one of them for a reason that is not a defect, and
**the builder may not repair them — they are under `gates/`.** So `CONTRACT.md` §3 requires the intent to
arrive by a source-compatible route and leaves *which* route to the builder.

This is a cost I am imposing on the builder to avoid one I would otherwise impose on myself. The
alternative — discovering it at acceptance and then editing nineteen frozen files — is precisely how a gate
set gets re-shaped around an implementation.

### 2.2 `G-ABS-d` does not assert the SHAPE of the refusal, and `G-DEK-i` does not assert a refusal at all

`docs/00` §5 is *"no terminal, ever."* A fail-closed `log.Fatalf` and a quarantined boot that still answers
`/v1/operator/zeroize` both satisfy `docs/00` §3, and they leave the operator in completely different
positions. Choosing between them is an operator question, not a reviewer one. The arms assert only what
`docs/00` §3 requires — **the mission is not served** — and `CONTRACT.md` §6 converts the choice into an
obligation on the builder's REPORT: **name the route by which an operator recovers a box in boot 3's state.**

**Not answering that is how a fail-closed becomes a brick**, and it is the failure I came closest to
authoring myself — see §3.

---

## 3. MY OWN ERROR: I ALMOST FROZE A BRICK, AND THE FINDING'S OWN RANKED FIX IS ONE

My first draft of `G-DEK-i` asserted that `dekblob.Inspect` must **REFUSE** the blob-present + store-absent
corner. It is the symmetric-looking answer, row 4 already refuses the mirror image, and the finding's own
text ranks it first:

> **(a)** Route the decision, not just the DEK: … and `Reopen` + `fs.ErrNotExist` is a **refusal**. This
> costs nothing new.

**It is not free, and the cost is a brick.** Reading the ordering rather than reasoning about it:
`provisionDEKWithSE` calls `dekblob.Create` on first provision (`cmd/scd/provision.go:~105`), and the
sealed store does not exist until `main`'s deferred `sealed.Close()` runs the first `Seal` — **a whole
session later.** So *blob present + store absent* is the legitimate state of **every box interrupted during
its first mission**, and a refusal there refuses that box's next boot, with `docs/00` §5 offering no
terminal to get out of it. `docs/00` §3 forbids exactly this class: *"an unattended appliance that can
destroy its own data on a misread signal is a worse failure."*

So `G-DEK-i` asserts the weaker and sufficient thing — **the adjudicator must carry the distinction its
caller needs** — which a third `State`, a distinct error or a refusal all satisfy, and which forecloses
nothing. **I am recording a partial disagreement with a live finding's stated remediation**, measured
against the code's ordering rather than argued: arm (a) taken literally is a boot refusal for a crash
window, and whether that is acceptable is an operator call that must be made *knowingly*.

⭐ **A FIX SHAPE INHERITED FROM A FINDING IS A CLAIM, NOT A RULING.** The row is authoritative about the
DEFECT; its ranked remedies are the prover's engineering opinion, and this one had a failure mode nothing
in the row's own measurement would have surfaced.

Second error, smaller: I spent most of this round trying to build a **library-only** arm before working out
that with only `(sealedPath, dek)` in hand the two states are *genuinely* indistinguishable, so no such arm
can be both green-able and non-bricking. That is why `G-ABS-d` exists and why §3 of the contract exists. It
should have been the first question I asked, not the fifth.

---

## 4. THE BUILDER'S `## HOLES` (`REPORT-r61-residuals-builder.md`)

**`H-b62-1` — `24SPILL-P21`'s lane, and "no product-behaviour fix is stated anywhere". RESOLVED, AND THE
BUILDER IS RIGHT.** r61 §8's *"awaits a BUILDER fix"* is the stale text; the row is `OPEN · REVIEWER` and
its `FIX SHAPE` is *an arm that observes a composition must not compose it* — **exam-side**. The builder
correctly declined to invent one, and it named and rejected the right candidate for the right reason
(making `M2` non-compiling changes `services/sandbox`'s exported shape, discharges no existing gate, and is
a builder inventing scope). **The residual is mine and it is hardware-bound:** the arm that would observe
the handler's rebase by EFFECT is a live compute request, i.e. `G-REST-c` on the hardware day. **Deferred,
with the revival condition stated: the hardware session.** `G-REST-e` stands as the source-arm stand-in
with its bound recorded in that contract's §9 — a knowing trade of one of this project's sixteen laws, not
an oversight.

**`H-b62-2` — "the correction is only as good as `G-REST-e`, and `G-REST-e` is a parser." ACCEPTED AS
MINE.** Same deferral, same revival condition. It is right to have said it in the REPORT; a residue named
in the file and nowhere else is how coverage gets believed.

**`H-b62-3` — "a finding about a contract does not sweep the product prose the contract was derived from."
ACCEPTED, AND IT IS A METHOD HOLE, NOT A ROUND'S OVERSIGHT.** Nothing in the loop does that sweep. I have
not built a mechanism for it — that is `docs/03` territory and an operator call — but I ran the mirror
sweep **in the other direction** this round, and it found something: `24SPILL-P24`'s row requires
`services/knowledge/store.go:219-222`'s *"it terminates only at the seal"* to be **made true or its residue
named**. That sentence is product prose derived from an argument this round's gate falsifies, and it is
**BUILDER lane** — flagged here explicitly so it is not read as covered by the gate.

**`H-b62-4` — `G-REST-c` has no recorded mutant.** Pre-existing, livegate, needs the box. **Deferred,
hardware session.**

**`H-b62-5` — `24REST-P1`'s residual: `G-REST-d` observes the COMPUTE half only; the other four zeroize
halves are still graded on EXISTENCE.** **Deferred, and I am naming the reason rather than the excuse:**
the builder's phrasing was *"no gate asks for more yet"*, and the gate that would ask is mine to write. It
is not this round's, because `24SPILL-P24` is a HIGH tripwire-class row and that one is MED — but it is
queued, not closed, and `gates/rest-plaintext` §6 is where it lands.

---

## 5. WHAT THE BUILDER WAS RIGHT ABOUT

Four things, and the channel is load-bearing:

1. **It refused to take r61's correction on trust and re-measured it** — and got a different answer from
   the one it would have written from reading. `gates/hostile-job/CONTRACT.md` §5.6 was right on both
   halves and it said so; had it been wrong, that is how it would have been caught.
2. **It found a third overclaim the handback did not name** (`containmentRefusal`), by grepping every
   `24STAGE-P4` in the file before touching two of them. That is the sweep §4/`H-b62-3` says nothing does.
3. **It declined to invent a `24SPILL-P21` product fix, and recorded the candidate it rejected.** A builder
   that had invented one would have produced a change no gate asks for and no row authorises.
4. **It left `gates/rest-plaintext`'s change log to this lane** rather than editing `gates/` — and was
   right that the row was worth landing. §1.3 lands it.

Its *"Things in `GATES.md`/`CONTRACT.md` I think are wrong: **None this round**"* is, as far as I can
measure, correct.

---

## 6. HOLES THIS ROUND OPENS

- **`H-r62-1` — DURABILITY IS THE SAME SHAPE AND IS NOT GATED.** The sealed store appears only at `Close()`.
  A box power-cycled mid-mission loses every row written since the last seal and **reads cold afterwards by
  the same mechanism `24SPILL-P24` describes** — `rows=0, VerifyRecord=nil`, no attacker required. I did
  not absorb it into `gates/seal-absence`: it is a different reachability with a different remedy
  (write-through sealing is a product change nobody has asked for), and quietly widening a HIGH row's scope
  is not the reviewer's call. **Recorded, not gated, and not measured** — I state it as a reading of the
  ordering, not as a run.
- **`H-r62-2` — THE RECURSION'S NEXT LEVEL IS EXPLICITLY OUT OF SCOPE AND A FIX CAN SATISFY THESE ARMS
  WITHOUT CLOSING IT.** Whatever artefact the fix reads as *"a mission was sealed here"*, a writer who can
  delete the store can usually delete a companion beside it. `CONTRACT.md` §5 says so in the contract so it
  is not discovered at acceptance — but **no arm enforces it**, and a fix that moves the evidence one
  filename over will pass `G-ABS-a` and `G-ABS-d`. The honest bound: this unit gates the level `docs/00` §3
  and `store.go:219-222` both already claim is closed.
- **`H-r62-3` — SE-CUSTODY DELIVERY IS COVERED BY NOTHING.** `G-ABS-d` drives PBKDF2 because that is what
  runs on every host in this loop. `G-DEK-i` covers the SE mode's *evidence*; its *wiring* is bundle-bound
  and ungateable here for the reason `gates/provision-dek/CONTRACT.md` §2 recorded in 2026-07-29. The
  finding's arm (b) — *"PBKDF2 has no companion artefact and therefore no discriminator at all"* — is
  answered by `G-ABS-d` existing in that mode, which is worth stating because the row reads as though
  PBKDF2 were the harder half. It is the **easier** half: the operator's invocation is already evidence the
  tree's writer does not control.
- **`H-r62-4` — `gates/seal-absence` IS THE SLOWEST NEW UNIT IN THE TREE** (~20 s: three real boots, four
  RAM scratches, one `go build`). It is inside the sweep's budget today. If the exam's wall clock becomes a
  constraint, this is where to look first, and the arm to keep is `G-ABS-d`.

---

## 7. NEXT UP

**Builder:** `24SPILL-P24` — the gate is frozen and RED. `CONTRACT.md` §2 (both halves), §3 (the signature
constraint, which is not negotiable and is the reviewer's cost to the builder), §6 (the recovery-route
obligation on the REPORT). Also in the builder's lane and NOT covered by any gate here:
`services/knowledge/store.go:219-222`'s *"it terminates only at the seal"* — make it true or name the
residue, as the row requires.

**Reviewer (me), next round:** the acceptance mutant pass on `gates/seal-absence` and `G-DEK-i`, three
mutants named in §1.5. Then `24SPILL-P19`/`-P22`/`-P23`'s remaining gate work and `H-b62-5`.

**Still `OPEN · REVIEWER` and NOT worked this round, deliberately, with the reason for each** — checked by
grep rather than by memory, because "it is already gated" is exactly the belief this loop exists not to
hold:

| row | state at HEAD |
|---|---|
| `24SPILL-P19` | gated by `gates/hostile-job` (`G-HJ-a`), accepted by r61 8/8. **The gate exists; the fix does not.** BUILDER. |
| `24SPILL-P20` | closed by pass 94 (`POSIX_SPAWN denied`, single-process `setsid()` no escape). |
| `24SPILL-P22`/`-P23` | gated by `gates/hostile-job` (`g_hj_denial_test.go`, `g_hj_bound_test.go`, mutants `g-hj-d`/`g-hj-f`) **and** fixed at `91bf986e`; measured discharged by pass 95 §2. Nothing owed here. |
| `24SPILL-P21` | §4 — exam-side, and its remaining half is hardware-bound (`G-REST-c`). |
