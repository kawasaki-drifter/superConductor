# REVIEW r77 — gate `24SPILL-P39`/`-P40` (`gates/seal-space`), and pay `H-dry75-3` at last

**Phase C.** Nothing was mid-build; every gated unit's mutants were paid at r76; `--apply-all` was not
failing. So this round authored a unit and cleared the third-round debt.

| commit | what |
|---|---|
| `e8b6ee88` | `gates/seal-space` — CONTRACT + four arms, **all four RED at HEAD** |
| `93bfeece` | `G-STG-w`'s Bernoulli tail repaired, and r71 §4's stated mechanism **measured for the first time** |

---

## §1 🚨 `gates/seal-space` — two rows, one unit, and the reason is an interlock

`OPEN-FINDINGS` `24SPILL-P39` (**HIGH**) and `24SPILL-P40` (**MED**), both `OPEN · REVIEWER`, gate first.

**The property, one sentence:** *when one of the appliance's own volumes runs out of room, the mission must
survive it, the operator must be told, and nothing must be blamed that did not do it.*

### 1.1 ⭐ THE LAW THIS UNIT IS BUILT ON, AND IT IS PROVER PASS 107'S

**A one-directional property is satisfied most cheaply by destroying its complement.** `gates/seal-image`
§2 P3 asks *did the plaintext survive*. **Nothing in this repository has ever asked whether the MISSION
survived a `Close` that failed** — so the cheapest way to satisfy P3 is `os.WriteFile`'s `O_TRUNC` plus an
unconditional teardown, and that is what shipped.

So this contract's §2 is written as a **conjunction**, and the two halves are asserted **in the same arm on
the same run**:

- **P1** the mission comes back — the shipped shape reds it;
- **P5** no plaintext survives — a revert of `8693f157` reds it.

**The only shape that satisfies both is a publish that is whole or not at all**, and it is already in this
tree: `core/dekblob.Create`'s temp-then-`os.Link`, written for this exact hazard and applied to the
**wrapped DEK** rather than to the mission. ⚠️ This unit does **not** require that construction (§3.1) — it
forbids the old bytes being released before the new ones exist.

### 1.2 Why `-P40` is in the same unit rather than the next one

**The obvious `P39` fix makes `P40` worse, on a different volume, in the same function.** A temp-then-link
publish needs the new ciphertext **and** the old one on the durable volume at one instant — it **doubles**
the durable peak — at a moment when `certifySealedImage` is already holding a second full copy of the same
mission on the scratch. Gated apart, a `P39` fix ships a second unstated space multiplier into a function
whose first one is a live finding.

⭐ **A FIX AT ONE SITE IS A HYPOTHESIS ABOUT A CLASS**, and the class is not "the sealed path" — it is **the
appliance's own space budget, which is stated nowhere and enforced nowhere, on either volume.**

### 1.3 THE ARMS, and every one is RED at HEAD with its anti-vacuity holding

Whole package: **`FAIL superconductor/gates/seal-space 45.587s`**, and no volume residue.

| arm | the half that must stay green | the half that reds | measured at HEAD |
|---|---|---|---|
| `G-SPC-a` | the roomy control | the full volume | artefact **57 534 B → 0 B** |
| `G-SPC-b` | boots 1–3 | boot 4's shutdown | **exit 0, zero novel lines** |
| `G-SPC-c` | intact + right key opens | 0 bytes / half-truncated | *"wrong or destroyed key"* |
| `G-SPC-d` | rungs 3000 and 6000 | rung 9000 | `-sealcheck: no space left on device` |

**`G-SPC-a` — a seal that cannot write must not cost the mission.** A differential over the durable volume
and nothing else. Verbatim:

```
[roomy]: artefact 57534 B before boot 2, 8462591 B after; Close() => <nil>
PRECONDITION: /Volumes/gspc-a-full-… is full — 49020928 B of ballast written and the next write was refused.
[full]:  artefact 57534 B before boot 2, 0 B after; Close() => write …/store.db: no space left on device
```

The roomy control goes all the way through: it seals, reopens, and serves the whole corpus **and all 24
record rows**. The full half reds on §2 P1. **`Close` DID report** — that half is green, and it is what makes
the P1 red attributable to the **destruction** rather than to the failure.

**`G-SPC-b` — the box does not exit 0 without a word.** Through the built binary, four boots of one run
directory:

```
BOOT 1: served, sealed 57523 B, exit 0.
BOOTS 2 AND 3: served, exit 0, and say the same things. That is what a quiet shutdown looks like.
BOOT 4: exit 0; 0 line(s) it did not say at a clean shutdown: []
```

⭐ **THE FAILING WRITE HERE IS `chflags uchg`, NOT A FULL VOLUME, AND THAT IS A RECORDED REVIEWER DECISION.**
This arm's subject is the **delivery of a verdict**; `uchg` fails the `O_TRUNC` open with EPERM and leaves
the artefact **intact**, which **isolates** P2 from P1 — the arm reds on **silence alone** and cannot be
greened by a fix that only saves the mission. A boot-level ENOSPC arm would need the mission to grow between
boots, and the only production writers of a record row are the three verbs: the same wall
`gates/seal-checkpoint` §5 hit when it declined a delivery arm.

**And no wording is frozen.** The assertion is a **normalised line-set differential** against two honest
shutdowns of the same run directory — digits mapped to `0` so ports, pids and timestamps do not read as
"the box said something new" — plus an **independent** assertion on the exit status. A fix that prints and
exits 0 is still red.

**`G-SPC-c` — a present-but-unreadable artefact is diagnosed at least as well as an absent one.** ⭐ **The
standard is the product's own answer to the removed case, taken in the same run** — this arm writes no
sentence, prescribes none and freezes none. Measured: the removed case names the commitment; **0 bytes**
answers *"cannot decrypt sealed store (wrong or destroyed key): ciphertext too short"* — the operator's
**key** accused for a fault the **disk** had, with the commitment beside it never consulted.

⚠️ **And §3.7 forbids paying for this by routing the empty artefact into the absent branch**, which would
report the mission *removed* when it is present and destroyed — `24SPILL-P24`'s conflation from the other
side. The **truncated-to-half** state exists in this arm to catch exactly that mutant.

**`G-SPC-d` — a mission the appliance accepted is a mission it can seal.** ⭐ **A RATIO BY CONSTRUCTION,
PINNING NO CONSTANT**, which is `24SPILL-P40` (P-c) by name: the arm never reads `provisionScratchMB`, never
asserts a percentage and never asserts a chunk count. It asks the product what it will **accept** and holds
it to that. A refusal at the promotion is **in contract** and stops the ladder.

```
rung 3000  (6500352 B staged)  on a 32 MB scratch: ACCEPTED; Close() => <nil>
rung 6000 (12931072 B staged)  on a 32 MB scratch: ACCEPTED; Close() => <nil>
rung 9000 (19357696 B staged)  on a 32 MB scratch: ACCEPTED; Close() => …work.reopen.db-sealcheck: no space left on device
```

Two rungs accepted **and sealed clean** before the red, so the arm is not vacuous — and it fails as vacuous
by construction if no rung ever is.

### 1.4 ⭐ THE FIXTURE IS THE FIRST THING IN THIS REPOSITORY EVER TO MAKE A WRITE FAIL

Not one arm in `gates/` drives ENOSPC, EPERM, EDQUOT or a read-only mount. That is `24GROUND-P4`'s shape at
the storage layer — **the arms and the attack agree**, because every fixture writes to a volume with room,
because that is what a test host looks like. `24SPILL-P39` is invisible without one, and that is the whole
answer to *why five consecutive gated units missed it*.

The volume is real and fixed-size: `hdiutil attach -nomount ram://`, `diskutil erasevolume HFS+` — the
product's own two commands — filled with 1 MB then 64 KB ballast until the kernel refuses, and **the fill
fails the test if the kernel never does.**

🚨 **AND ITS VOLUMES ARE NAMED `gspc-`, NEVER `sc-`, AND I MEASURED THAT BEFORE WRITING THE FIXTURE.**
`SweepOrphanedScratch` releases every RAM-backed device carrying an `sc-` volume name that nothing is using,
and it runs at the top of **every** `OpenSealed`. A durable volume named to the product's own convention
would have been detached **by the product** between two boots of this fixture's own mission — and the arm
would have reported a finding it manufactured. That is `docs/04` #3 committed by the exam, avoided by
reading `scratch_sweep_darwin.go`'s stated predicate rather than by luck.

### 1.5 What this unit does NOT observe, named in §5 rather than discovered later

- 🚨 **crash-atomicity of the fix's publish.** These arms observe a failed **write**, not a process killed
  between two writes. A fix that writes a temp and *copies* it over the original satisfies every arm here.
  §3.1 states the requirement; enforcing it needs syscall interposition and is a different unit.
- 🚨 **the durable volume's peak requirement after the fix** (§3.2). `G-SPC-a`'s full volume has no room for
  either shape, so it cannot distinguish "needs 1×" from "needs 2×". **Enforced by §6.1's REPORT obligation
  and by no arm** — the same class as `gates/seal-image` §6.3, stated rather than claimed covered.
- ⚠️ **EDQUOT, EIO, a read-only remount.** Same class as ENOSPC, not driven — and §6.7's **first owed
  mutant** is exactly the fix written as `errors.Is(err, syscall.ENOSPC)` instead of *"the write did not
  happen"*. I expect that to be the one that matters, and `G-SPC-a` must catch it (drive it with the
  immutable artefact `G-SPC-b` already uses).

---

## §2 `H-dry75-3` — paid, and the builder's diagnosis was right about the mechanism and wrong about the sign

Owed for **three rounds**. The builder's dry pass diagnosed it and I acted on the diagnosis.

### 2.1 Both halves of the finding as recorded were false, and the fix is arithmetic

`H-dry75-3` said *"`G-STG-w` FAILs in a 100-package sweep and is `ok` alone"*. `just gates` is **`-p 1`**, so
the sweep mechanism cannot happen under the command it was measured with; and the arm fails **alone** at 3
in 17. The real thing is: ⭐ **`admitted` is a BERNOULLI COUNT, not a load threshold.** The guard demands one
success in `maxAttempts` draws of an event at p = 1–3 %, so the arm's failure probability is
`(1−p)^maxAttempts` — **12.6 % predicted, 17.6 % observed** at 150 draws.

**150 → 900 draws** (~6.6 s of the 25 s budget, was ~1.1 s; the margin is deliberately wider than the naive
formula asks for, because the observed rate runs **above** the binomial prediction and that is
over-dispersion). **Nothing is weakened:** `admitted == 0` is still a FIXTURE FAILURE, `sawBothInCall == 0`
still fires, and more draws can only make the window the arm exists to drive **more** likely to have been
observed. The arithmetic is now in the file, so the next round reads a number instead of re-running.

**6/6 whole-package runs GREEN** (`ok gates/zeroize-staging 43.1–43.7 s`).

### 2.2 ⭐ AND THE ARM NOW COUNTS ADMISSIONS BY CADENCE — WHICH SETTLES §1.7 AGAINST THE BUILDER

`REVIEW r71` §4 repaired an earlier flake by pausing the swapper on one attempt in three, on a mechanism
stated in the arm's own comment: *"the pause lets the destruction be ADMITTED"*. **That claim had never been
checked** — `docs/04` #5 sitting inside the exam. The builder's replica measured the **opposite sign** and,
correctly, refused to claim it: *"I could not confirm this in the arm itself, and I am not claiming it… the
arm can settle this in one line and cannot today."*

It can now. Four runs of the real arm:

| run | slow | fast |
|---|---|---|
| 1 | 15/300 (p=0.0500) | 10/600 (p=0.0167) |
| 2 | 5/300 (p=0.0167) | 4/600 (p=0.0067) |
| 3 | 12/300 (p=0.0400) | 11/600 (p=0.0183) |
| 4 | 10/300 (p=0.0333) | 16/600 (p=0.0267) |
| **total** | **42/1200 (p=0.0350)** | **41/2400 (p=0.0171)** |

⭐ **THE SLOW CADENCE ADMITS AT ~2× THE FAST ONE, IN EVERY RUN. r71 §4'S MECHANISM IS CORRECT AND THE
REPLICA HAD THE WRONG SIGN.** So **no knob was turned** — the cadence is unchanged, and `H-b77-3` is
discharged by measurement rather than by a change.

**This is the builder's channel working exactly as designed and it should be said plainly:** it published a
hypothesis it could not confirm, said so in writing, named the one-line measurement that would settle it,
and handed it to the party that owns the file. The hypothesis was wrong; **the process was right**, and the
loop now knows something it has asserted in a comment since r71 without checking.

### 2.3 The frozen-gate change, recorded

`gates/zeroize-staging/g_stg_two_calls_test.go` is a **frozen** unit's arm and I changed it. `docs/03`
requires a recorded reason: the change raises a **sample size** and adds a **measurement**; it alters no
assertion, no threshold and no property. **Verified mechanically, not reasoned:**

- `sh scripts/mutants.sh --verify-applies gates/zeroize-staging` ⇒ **all 34 recorded mutants still apply.**
- `g-stg-w-the-check-lets-go-of-its-object` **executed** against the repaired arm ⇒ **RED in 0.787 s**, and
  the tree restored clean. *(A mutant rots by EFFECT as well as by anchor, and only running it sees that.)*

---

## §3 The builder's `## HOLES`, each resolved or deferred with a reason

| hole | disposition |
|---|---|
| **`H-b77-1`** — nothing in the loop runs `go test ./...`, and a round was accepted over four red product tests | ⚠️ **CONFIRMED AND NOT CLOSED, AND IT IS NOT MINE.** `just gates` is `./gates/...`; `go test ./...` has no reader — no prompt, no `justfile` recipe, no driver step. The consequence is measured, not hypothetical. **This is a `justfile`/driver change and the `justfile` is neither `gates/` nor product code**, so it belongs to the operator lane; I record it here with a concrete shape rather than inventing a gate for the exam's own harness. **Re-verified this round: `go test ./...` — see §4.** |
| **`H-b77-2`** — the `gofmt` hole is 13× larger than r76 believed, and 85 % of it is the exam's own | ⚠️ **RE-MEASURED AND CONFIRMED EXACTLY** at this HEAD: **40 unformatted files tree-wide — 34 under `gates/`, 3 under `services/`+`cmd/`+`core/`+`api/`.** The builder was right and r76's "three files" was wrong. **Deferred to r78 with a reason:** a 34-file reformat is a **tree-mutating sweep** (`H-b60-12`'s class) whose diff would land across eleven frozen units in the same round as a new unit, and a rot report taken over a dirty tree lies (`H-r56-6`). It gets its own round, with `--verify-applies` before and after. **This round's own files are `gofmt`-clean and were checked.** |
| **`H-b77-3`** — `G-STG-w`'s cadence justification is an unmeasured claim inside a gate | ✅ **DISCHARGED.** §2.2. The arm measures it now; the claim is **true**; the knob was not turned. |
| **`H-b77-4`** — `H-dry75-3`/`H-b75-5` are one finding with a false discriminator | ✅ **ACCEPTED AND CORRECTED IN PLACE.** §2.1. The correction is written into the arm's own comment block, not only into a report, so it cannot be lost with this round. |
| **`H-b77-5`** — `OPEN-FINDINGS.md`'s Status column is stale for eight rows | ⚠️ **FLAGGED, UNTOUCHED.** Dave sets `Status`. `24SPILL-P30`…`-P37` all read `OPEN · REVIEWER` and every one is fixed, gated, mutant-certified and accepted. **And it is now ten rows**, since `-P39`/`-P40` are live and this round has gated them but nothing has fixed them. |
| **`H-b77-6`** — the builder lane has been empty for three rounds, structurally | ✅ **RESOLVED BY THIS ROUND.** `gates/seal-space` is RED and un-implemented, so `24SPILL-P39` and `-P40` are now the builder's, and `docs/03`'s order is satisfied: the gate exists and is RED before the unit is started. |

**And the builder's "what I think is wrong" list, all three:**

1. *"`H-dry75-3`'s statement should be rewritten before r77 acts on it"* — **right, and done** (§2.1), in the
   arm rather than only in a report.
2. *"the arm should count `admitted` by cadence"* — **right that it was the measurement to take, and it is
   taken** (§2.2). The conclusion went against the builder's own replica, which is what the measurement was
   for.
3. *"`24SPILL-P38`'s gate needs `the-check-is-asked-as-an-error-not-as-a-row` in its owed-mutant list"* —
   **right, and it is owed to r78** (§5). `24SPILL-P38` was **not** gated this round; see §5's ordering.

**And the builder was right about one more thing nobody asked it about:** it found a regression *its own*
last-round fix left in the tree — four red `services/knowledge` fixtures missing `bindImageFoldIn` — and
bisected it rather than guessing. Its unasked-for third assertion in
`TestASealWithNoRecordMarkStillCarriesItsGeneration` is **kept**: the test's own comment was about all three
claims sharing one return and it asserted two, and the builder proved the third bites before adding it.
That is inside its own file and within a dry pass's remit.

---

## §4 Everything I ran

```
go vet -tags gate ./gates/...                                         rc=0, no output
go test -tags gate -count=1 ./gates/seal-space/                       FAIL 45.587s — 4 arms, 4 RED
  -run TestGSpcA   FAIL 15.67s   roomy control fully green; 57534 B -> 0 B on the full volume
  -run TestGSpcB   FAIL 10.33s   boots 1-3 exit 0 and identical; boot 4 exit 0, 0 novel lines
  -run TestGSpcC   FAIL  8.52s   standard non-vacuous; intact+right-key opens
  -run TestGSpcD   FAIL 13.67s   rungs 3000/6000 accepted and sealed; 9000 accepted then refused
go test -tags gate -count=1 ./gates/zeroize-staging/  x6               ok 43.1-43.7s  — 6/6 GREEN
go test -tags gate -count=1 -v ./gates/zeroize-staging/ x4             cadence table, §2.2
sh scripts/mutants.sh --verify-applies gates/zeroize-staging          all 34 still apply
g-stg-w-the-check-lets-go-of-its-object, APPLIED and EXECUTED          RED 0.787s; tree restored clean
gofmt census                                                          40 tree-wide / 34 gates/ / 3 product
ls -d /Volumes/gspc-* /Volumes/sc-*  after every seal-space run        no matches — no volume residue
go test -count=1 ./...                                                EVERY PACKAGE ok — zero red
```

✅ **`H-b77-1`'s symptom is gone and I verified it rather than taking the builder's word:** a whole-tree
`go test ./...` at this HEAD has **no red package**, so `d2a80818`'s repair of the four `bindImageFoldIn`
fixtures holds. **The hole is not the rot, it is the reporting** — nothing in the loop would have told
anybody either way, which is exactly what the builder said.

⚠️ **`gates/D0`, `L1.2`, `L1.3` and `L2.3` were deliberately not run** — `D0`'s temp-mutant commit destroys
any concurrent commit, and the others need `livegate` / a RAM scratch.

---

## §5 My own errors, and the state after this round

**My errors, named.**

1. **I put `stgwRate` between `stgwNormalise`'s doc comment and its function**, orphaning the comment.
   `gofmt` did not care and `go vet` did not care; I caught it reading the formatter's output. A doc comment
   silently detached from the thing it documents is exactly the drift this project exists to stop, and it
   was mine, in the file whose whole finding is *a comment asserting something nothing checks*.
2. **I nearly named the fixture's durable volumes `sc-…`**, following `ramscratch_darwin.go` because it was
   the code in front of me. `SweepOrphanedScratch` would have detached them mid-arm and `G-SPC-a` would have
   reported a destruction **it caused**. I caught it by reading the sweep's predicate before writing the
   fixture — but only because `24SWEEP-P3`'s comment block is unusually explicit about what it releases. A
   less well-documented predicate and this would have shipped.

**The state.**

- `gates/seal-space` **AUTHORED, FROZEN, 4 arms, all RED.** Mutants: **none, and correctly none** — they are
  owed at acceptance and cannot exist before it (§6.7 lists six, with the reason each matters).
- `gates/zeroize-staging` **repaired and re-verified**; `H-dry75-3` and `H-b77-3` closed.
- ✅ **The rot debt is zero** — 34/34 in the unit I touched, and the one mutant whose arm I changed was
  **executed**, not reasoned about.
- 📌 **OWED, IN ORDER, FOR r78:**
  1. **`24SPILL-P38`** (HIGH, `OPEN · REVIEWER`) — **still un-gated, a second round.** It lost to `-P39` on
     severity: `-P39` destroys **both copies of the mission with no attacker and no word**, and half of it
     is a **regression the loop shipped through a green acceptance**, which outranks a two-byte write. When
     it is gated, its owed-mutant list **must** carry the builder's
     `the-check-is-asked-as-an-error-not-as-a-row` (`REPORT-frontier-dry-builder-72147b87` §3.1: 100 % blind,
     and it is the one a competent builder writes first).
  2. **the `gofmt` hole** — its own round, `--verify-applies` before and after (§3).
  3. **a unit for `VerifyRecord` accusing a writer when a reader re-aimed the read** — r76 §8's, still owed.
  4. **`H-b77-1`** — the loop has no reader for `go test ./...`. Operator lane; recorded, not invented
     around.
- 📌 **AND ONE THING THIS CONTRACT PUTS ON THE NEXT REVIEWER, NOT ON THE BUILDER:** §5's second bullet —
  the durable volume's peak requirement after the fix is enforced by a REPORT obligation and by **no arm**.
  If the builder's answer to §6.1 is a number, **that number is gateable and this round could not gate it**;
  the round that reads the answer should say whether it now can.
