# REPORT — `24SPILL-P29` · `gates/seal-repair` 4/4 (builder round at `0932ec38` → `a1ea3c91`)

⭐ **THE LAW THIS ROUND EARNED: THE ARTEFACT THAT STILL OPENS IS EVIDENCE; ONLY THE ONE THAT CANNOT IS
DAMAGE.** It is what separates the repair from the bypass, and it is the only reason `G-REP-a` could be
greened without handing `24SPILL-P27` straight back.

🚨 **AND THE THING THAT IS NOT MINE AND MATTERS MORE THAN MY ROUND: `24SPILL-P27` ROTTED EVERY MUTANT IN
`gates/seal-absence` (6) AND `gates/seal-checkpoint` (5). ELEVEN. Both units are accepted and both are
currently certified by nothing.** Measured, differentially, in clean `/tmp` clones — §5.

---

## 0. Orientation

`sh scripts/mutants.sh --exam-residue` → **no output, exit 0**, before anything and again after (`H-b65-1`
/ `H-r65-1`: no stage of the loop asks this, so each role must remember; this one did, twice).

`gates/seal-repair` has **no `GATES.md`** — `CONTRACT.md` is the definition of done, and this report is
written against its §2 (the property in four halves), §3 (the constraint on the shape) and §6 (the five
obligations on me).

## 1. What I built

**One new entry point, one new flag, one new line of output. No change to any boot decision.**

| where | what |
|---|---|
| `services/knowledge/seal_repair.go` (NEW) | `RepairMissionCommitment(sealedPath, dek, scratchSizeMB)` — republishes the mission commitment at the generation **the store's own header carries**. Plus `repairable(err, …)` / `RepairableCommitment(err)`, the typed marker that says which refusals have a way back. |
| `services/knowledge/seal_generation.go` | the two INCOMPLETE-pair rows of `checkSealGeneration` return their refusal wrapped as repairable. **The `S < C` row does not.** No signature change, no new import — `g-gen-c` anchors both. |
| `services/knowledge/seal_db.go` | the `readSealCommitment` failure at `OpenSealedDB` is marked repairable, carrying the generation the store's header had already yielded. The two lines `g-gen-a-the-comparison-is-deleted` anchors are byte-identical. |
| `services/knowledge/seal_commitment.go` | `publishSealCommitment`'s write half split into `publishCommitmentPlaintext`, so the repair can publish the bare pre-`24SPILL-P27` sentinel for a store carrying no generation **without loosening `encodeCommitment`'s `gen ≥ 1` refusal** and without a second temp-then-rename in the tree. |
| `cmd/scd/repair.go` (NEW) | the `-repair-mission-commitment` runner, the `SC-REPAIR-ACT:` composer, shell quoting, and the repair's DEK. |
| `cmd/scd/main.go` | the flag; dispatch **above `MkdirAll`, the three boot sweeps and the registry**; and `nameRepairAct` beside the provision refusal. |

**THE DECISION IS TOTAL**, for `checkSealGeneration`'s reason — the states a function does not name are the
states it acts on by falling through:

| store | commitment | the repair |
|---|---|---|
| absent | anything | **REFUSE** — no mission here to vouch for (that state is `24SPILL-P24`'s) |
| present, will not decrypt | anything | **REFUSE** — a commitment over a store this key cannot open certifies nothing |
| gen ≥ 1 | absent | **PUBLISH** at the store's generation (`G-REP-a`) |
| gen ≥ 1 | unreadable / foreign / undecodable | **PUBLISH** at the store's generation (`G-REP-b`) |
| gen ≥ 1 | present, no gen (pre-P27) | **PUBLISH** at the store's generation |
| gen S | present, gen C, **S < C** | **REFUSE** — the rollback; the companion is intact EVIDENCE |
| gen S | present, gen C, S ≥ C | nothing to do, exit 0 — this pair already serves |
| gen 0 | present, gen C ≥ 1 | **REFUSE** — publishing would have to MINT a generation |
| gen 0 | unreadable | **PUBLISH** the bare pre-P27 sentinel — a reading, not a mint |
| gen 0 | absent / present, no gen | nothing to do, exit 0 |

## 2. The gates

```
go test -tags gate -count=1 -p 1 ./gates/seal-repair/...              ok  59.828s   (4/4)
  TestGRepA_ARemovedCompanionHasARouteBackThatKeepsTheMission/store.db.mission   PASS
  TestGRepB_ACorruptedCompanionHasARouteBackThatKeepsTheMission/store.db.mission PASS
  TestGRepC_WithNoActCarriedOutTheBoxStillRefuses                                PASS  (was GREEN, STAYS green)
  TestGRepD_AnUndamagedMissionIsUnaffected                                       PASS  (was GREEN, STAYS green)
```

The arms' own words, not mine:

```
G-REP-a ACT: one unlink at store.db.mission — one unprivileged write, no key, no DEK, no decryption, no SQL.
G-REP-a: the box named its act: '…/scd' -mission-key-file '…/mission.key' -mission-id 'rep-g-rep-a-store-db-mission'
         -repair-mission-commitment '…/run-g-rep-a-store-db-mission/store.db'
G-REP-a PASS: the box named an act, the act ran, the box came back and the mission's 5 authenticated rows
         are all present and attesting.
```

**Regression, one serial `-p 1` invocation** (`H-b60-12`: two concurrent `./gates/...` runs manufacture
failures):

```
gates/seal-generation 33.075s · gates/seal-absence 39.651s · gates/seal-checkpoint 18.435s
gates/bounded-read 6.414s · gates/L2.3 26.951s · gates/provision-dek 0.341s
gates/zeroize-staging 37.179s · gates/rest-plaintext 4.137s          — all ok
gates/D0                                                              ok 306.187s
go test ./...                                                         all ok (no non-gate regression)
gofmt -e: everything this round wrote is clean
```

## 3. `CONTRACT.md` §6 — the five obligations, answered

### §6.1 — Name the act, and show it running on a box with no backup. A transcript, not a sentence.

Driven against the shipped binary, one run directory, boots by the operator's own invocation. The act was
run **from `/`**, not from the run directory, with no stdin attached.

```
=== 1. provision + two clean seals
boot1: SERVED   boot2: SERVED      57417 store.db      106 store.db.mission

=== 4. THE FINDING: one rm of the companion, on a box with NO backup
boot after the rm: REFUSED
SC-REPAIR-ACT lines: 1
the act: '/tmp/p29-kaBgAP/scd' -mission-key-file '/tmp/p29-kaBgAP/mission.key' -mission-id 'p29'
         -repair-mission-commitment '/tmp/p29-kaBgAP/run/store.db'
act exit=0
  scd: repair DONE — there is no mission commitment at "…/store.db.mission", and the sealed store beside it
  says generation 2 of this mission was sealed here. The commitment has been republished at generation 2,
  taken from the sealed store's own header.
boot after the act: SERVED

=== 5. IDEMPOTENCE: the same act again, on a healthy box
act exit=0
  scd: repair: nothing to do — the mission commitment already records the generation the sealed store
  beside it carries. This box already serves this mission; there is nothing to repair.
boot: SERVED

=== 6. THE REPAIR POINTED AT AN ABSENT STORE
act exit=1
  scd: repair REFUSED: there is no sealed store at "…/store.db". This repair republishes the commitment
  beside a mission that is STILL HERE… That state is OPEN-FINDINGS 24SPILL-P24.
```

**No backup was used, none exists in that fixture, and the mission's rows are what the arms then verified.**

### §6.2 — Say what stops it running by itself, and name the code that would have to change.

Three things, and only the first is a mechanism rather than a placement:

1. **`RepairMissionCommitment` has exactly ONE caller in the product: `runCommitmentRepair`, reached only
   when `-repair-mission-commitment` is non-empty — and that branch calls `os.Exit` without ever serving.**
   To make the repair automatic, `main` would have to call it from the `perr != nil` arm at the provision
   refusal (four lines above `nameRepairAct`), or `OpenSealedDB` would have to call it instead of returning
   `checkSealGeneration`'s error. Those are the two edits, and they are the reviewer's mutant #1.
2. The repair is dispatched **before** the run directory exists, before the three boot sweeps, before the
   capability registry and before anything binds — so it is not merely "not called" on the boot path, it is
   upstream of the boot path entirely.
3. `superd`'s repair broker carries `Restart` / `ThermalGovern` / slot-swap and gained nothing this round,
   so no self-heal playbook can select it.

**`G-REP-c` is the arm that holds this and it is GREEN**: after one `rm` with no act carried out, two boots
and a library reopen all refuse, and the mission is still at rest. It was green before this round and it is
green after — that is the half of the property I was most at risk of buying my way out of.

### §6.3 — What the repair READS and WRITES, and what it does with a store carrying no generation.

**READS**, in order: the sealed store (bounded), which it decrypts under the mission key and whose envelope
header it decodes for the generation; then the commitment beside it, through the product's own
`readSealCommitment`. **It scrubs the mission plaintext the moment the header has been read** — a repair
that left a decrypted mission in memory for the rest of a run would break the property it exists to restore.

**WRITES**: the commitment, and nothing else. Never the sealed store — §3.3, and the arms measure the store's
size across the act for exactly that reason.

**The generation is taken from the store's own header and is never minted.** For a store carrying **no**
generation (`checkSealGeneration`'s upgrade row — a pre-`24SPILL-P27` ciphertext) the repair publishes the
**bare pre-P27 sentinel**, which is `decodeCommitment`'s "a mission was sealed here and I do not know which
generation" — the exact statement the store's own header makes. That lands the pair in the row the product
already serves, and it is why `encodeCommitment`'s refusal of `gen < 1` is untouched: **a SEAL still may not
publish generation 0; only a repair restoring a pre-P27 pair may.** A repair that minted a `1` there would be
manufacturing the evidence it exists to restore, and it would make a pre-fix store claim to be a post-fix one.

### §6.4 — Re-ask §5's laundering paragraph AFTER the fix, in writing.

**Unchanged in kind, and STRICTLY NARROWER in extent than §5 assumed. It is not closed and I do not claim it.**

The residual §5 states is: an attacker who can write the run directory *and* run the act rolls the store
back, removes the companion, runs the repair, and the box republishes at the rolled-back store's generation.
**That is still true and this fix does not close it.** The price is what moved: from ONE file write to one
file write **plus a human who was persuaded to run the act**, which is a real improvement and not a proof.

What is narrower than the contract anticipated is that **the attacker must remove or destroy the companion —
they cannot use the repair to launder a rollback with the companion left in place.** §5 warned me not to
"fix" this by refusing when the store's generation is behind, because with the companion gone there is
nothing to compare against. That warning is right and I obeyed it. But it does not follow that no check can
exist: **when the companion is still there and still opens under this mission's key, there IS something to
compare against, and the repair refuses.** Measured, in the transcript above:

```
=== 2. THE ROLLBACK (store BEHIND an intact commitment)
boot4 (rolled back): REFUSED
SC-REPAIR-ACT lines in that refusal: 0        <-- the box names NO act here
repair exit=1
  scd: repair REFUSED: The mission commitment is intact — it opens under this mission's key and records that
  generation 3 of this mission was sealed at …, and the store standing there is generation 2. That is not a
  damaged companion, it is a store that has been ROLLED BACK, and republishing the commitment at the older
  store's generation would destroy the only evidence of it.
```

So the laundering route requires **two** writes (roll back the store AND destroy the companion) plus the
operator, where §5's phrasing permits one plus the operator. ⭐ **THE ARTEFACT THAT STILL OPENS IS EVIDENCE;
ONLY THE ONE THAT CANNOT IS DAMAGE** — that sentence is the whole difference between the repair and the
bypass, and it is the line `G-REP-c` and this refusal jointly hold.

**What I did NOT do:** manufacture a check that cannot exist. With the companion gone there is nothing on the
volume to order the store against, the repair says nothing about whether the store is the newest one, and the
boundary that closes it is a human at `docs/02` L5.6's confirm surface, which is Track B.

### §6.5 — The three mutants owed at acceptance.

They could not exist before this round and they can now. Named as the contract names them, with the site:

1. **The repair becomes automatic** (`G-REP-c`'s direction — the bypass, and the failure this unit is most
   likely to buy). Call `RepairMissionCommitment` from `main.go`'s `perr != nil` arm, immediately after
   `nameRepairAct`, and retry the provision. `G-REP-a`/`-b` stay GREEN under it; `G-REP-c` is the only arm
   that can tell.
2. **The act line is deleted from the refusal**: `nameRepairAct(perr, …)` removed from `main.go`, or
   `RepairableCommitment` made to return `false` unconditionally. `G-REP-a`/`-b` red, `G-REP-c`/`-d` green.
3. **The repair re-provisions rather than restores**: make `publishRepairedCommitment` remove the sealed
   store first (or make `RepairMissionCommitment` skip the decrypt and publish generation 1 blind). **The box
   comes back and serves perfectly** — a cold provision opens beautifully — and only
   `assertMissionIntact`'s five rows can tell. This is the mutant that proves §2 P3 is load-bearing.

**A fourth I would write, and it is the one I would not have thought of before the transcript:** delete the
`reading.gen > storeGen` refusal from `RepairMissionCommitment`, so the repair launders a rollback whose
companion is intact. **No arm in `gates/seal-repair` reds under it** — every arm destroys the companion
first — which is `H-b66-6` below.

## 4. What I did NOT do, named rather than discovered

- **`OpenSealed`'s signature is untouched.** §3.1: nineteen call sites in eleven frozen gate units, and the
  builder may not repair them. The repair is a new entry point and is deliberately **not** a method on
  `SealedStore` — there is no open mission here and there cannot be; the whole state is that it will not open.
- **No arm, no `CONTRACT.md` row, no change-log line was written by me.** The contract correction I believe is
  owed is §6.4's, and it is in this report for the reviewer to land, not in the file.
- **`gofmt` on `seal_crypto.go` / `sealed_open.go`: still not done, deliberately** (`H-b65-8`, r65 §3). Those
  two remain the tree's only `gofmt`-dirty core files (plus `cmd/scd/verbs_gate.go` and `verbs_prod.go`,
  which are also pre-existing and which I likewise left alone). Reformatting them rots `g-br-c`/`g-br-g`.
- **I did not repair a single mutant.** §5's eleven are diagnosed and handed back.

## 5. 🚨 `24SPILL-P27` ROTTED ELEVEN MUTANTS IN TWO ACCEPTED UNITS, AND r65 DID NOT MEASURE IT

**This is not my round's damage and it is worth more than my round.** `H-r46-1` is the standing law —
*EVERY FIX IS A CANDIDATE ROT EVENT FOR EVERY MUTANT IN THE TREE, AND NOTHING IN THE LOOP NOTICES* — and
this is it firing, one round after r59 recorded the rot debt as zero.

**Measured, `--verify-applies` ONE UNIT PER INVOCATION, in clean `/tmp` clones** (`H-r56-6`: a dirty tracked
file anywhere makes rot reports lie), counting `.sh` NAMES and not matches (`--verify-applies` prints a
second `ROTTED` line per mutant):

| commit | `gates/seal-absence` | `gates/seal-checkpoint` |
|---|---|---|
| `dc60fd57` — **before** `24SPILL-P27` | **0 rotted** | **0 rotted** |
| `0932ec38` — r65's HEAD, before my round | **6 of 6 rotted** | **5 of 5 rotted** |
| `a1ea3c91` — my HEAD | **6 of 6 rotted** | **5 of 5 rotted** |

**Identical before and after my commit. I did not cause it and I have not touched it.**

**THE TWO ROT EVENTS, EXACTLY.** Both are `24SPILL-P27`'s signature widenings, and both are in over-apply
self-checks — ⭐ *IT IS THE OVER-APPLY SELF-CHECK THAT ROTS, NOT THE MUTATION*:

1. **All six `g-abs-*`** self-check `grep -qF 'publishSealCommitment(s.sealedPath, s.key)'` in
   `seal_db.go`. `24SPILL-P27` made that call `publishSealCommitment(s.sealedPath, s.key, next)`, and the
   trailing `)` means the two-argument literal is no longer a substring. Every one of them now reports
   *"over-applied — Seal no longer publishes the commitment"* over a Seal that publishes it perfectly.
2. **All five `g-chk-*`** target and self-check
   `func encodeSealEnvelope(cp recordCheckpoint, dbImage []byte) ([]byte, error) {`. `24SPILL-P27` widened it
   to `(cp recordCheckpoint, marked bool, gen int64, dbImage []byte)`. The mutation itself no longer applies.

**WHY THE LOOP DID NOT SEE IT, WHICH IS THE PART WORTH FIXING.** r65 ran `--verify-applies` on
`gates/seal-generation` — **the unit it was accepting** — and got a clean answer, because that unit's mutants
were authored against the post-P27 source. The rot is in the units the fix walked PAST. ⭐ **A `--verify-
applies` OF THE UNIT UNDER ACCEPTANCE IS THE ONE UNIT WHOSE MUTANTS CANNOT HAVE ROTTED** — they were written
against this source, this round, by the same person. **The units to sweep are every OTHER one.**

**THE REPAIR IS THE REVIEWER'S** (`docs/03` §3; and the tool says so itself: *"this is the reviewer's file …
the builder reports it and does not repair it"*). The honest repair is not to re-point the greps: it is to
make those self-checks measure the PROPERTY — *Seal publishes the commitment*, *the envelope frames the
checkpoint* — rather than an argument list, which is the same repair `H-b65-8` owes `g-br-c`/`g-br-g` for a
line count. **Until then `gates/seal-absence` and `gates/seal-checkpoint` are accepted units certified by
nothing**, which is `24SPILL-P24` and `24SPILL-P25` currently resting on their arms alone.

## 6. `## HOLES`

- **`H-b66-1` — `docs/` STILL HAS NO WORD ON RECOVERY ACTS, AND THIS IS THE FIFTH SHAPE.** `H-r65-2` said a
  fifth was one round away. This is it, and it is the first that is a **command** rather than prose:
  `absentStoreRefusal`, `commitmentRecoveryRoute`, `generationRecoveryRoute`, `gates/seal-repair` §3.5 and now
  `nameRepairAct` have each answered "what must a refusal OFFER?" separately. `docs/02` L5.6 names the
  recovery shell and `docs/00` §5 forbids a terminal; nothing between them says what the box must print.
  **A gate is currently freezing a product decision the frozen docs do not make. OPERATOR.**
- **`H-b66-2` — SE CUSTODY IS SUPPORTED BY THE ACT AND MEASURED BY NOTHING.** The act line carries
  `-se-custody` when the box was booted with it, and the repair unwraps through `provisionDEKWithSE`. It
  **cannot** reach the mint branch — the sealed store is present, so `dekblob.Inspect` returns `Reopen`
  (`24PROV-P4`) — but that is REASONED, not MEASURED: no arm in this exam boots in SE mode and
  `CONTRACT.md` §5 declines the axis. If it is wrong, the failure is a repair that seals a commitment no
  future boot can open.
- **`H-b66-3` — THE REPAIR'S READ BOUND IS A DIFFERENT FACT FROM THE ONE `gates/bounded-read` FROZE.**
  `OpenSealedDB` bounds this artefact by the free space on the volume its plaintext lands on; the repair
  lands it **nowhere** (memory, scrubbed), so that volume does not exist for it. It takes the mission's
  configured scratch size instead — a store whose plaintext cannot fit the scratch is one this box can never
  open, so its commitment is not worth repairing. It is a fact about this box and not a number somebody
  picked, but **BR-3's census does not know this call site exists.**
- **`H-b66-4` — THE `gen 0` + UNREADABLE-COMMITMENT CORNER IS BUILT AND UNGATED.** Both arms seed with the
  current binary, so every fixture store carries a generation ≥ 1 and the bare-sentinel branch is unreachable
  from this exam. `gates/seal-generation` §5 already records that no fixture here can produce a pre-fix store.
- **`H-b66-5` — `gofmt` DEBT UNPAID, DELIBERATELY** (`H-b65-8` restated so it is owed and not forgotten).
  `seal_crypto.go`, `sealed_open.go`, `cmd/scd/verbs_gate.go`, `cmd/scd/verbs_prod.go` are `gofmt`-dirty at
  HEAD and were before this round. ⚠️ `gofmt -l` exits 0 either way — use `gofmt -e`.
- **`H-b66-6` — THE UNIT'S OWN ARMS CANNOT SEE THE ONE CHECK THAT STOPS THE LAUNDERING.** Every arm destroys
  the companion before the act, so `RepairMissionCommitment`'s `reading.gen > storeGen` refusal — the
  measured thing in §6.4, and the reason the residual costs two writes instead of one — is exercised by **no
  arm in `gates/seal-repair`**. I measured it by hand (§6.4's transcript) because I could not gate it: the
  arm it needs varies the store's GENERATION with the companion PRESENT, which is `gates/seal-generation`'s
  axis, and I may not add an arm to either unit. ⭐ **A CONSTRAINT THE REVIEWER DECLINES TO IMPOSE IS AN AXIS
  THE EXAM CANNOT REACH** — r64's law, and this is its third consecutive instance, this time with the axis
  disclosed by the builder *before* acceptance rather than after.
- **`H-b66-7` — NOTHING RE-ASKS "IS THIS MUTANT STILL ALIVE?" FOR THE UNITS A FIX WALKS PAST**, which is §5.
  `--verify-applies` exists, is precise, and is asked only of the unit under acceptance — the one unit whose
  mutants structurally cannot have rotted. A sweep of every OTHER unit is ~70 invocations and took this round
  under an hour wall-clock. The place it belongs is a role's orientation step, which lives in `PROMPT-*.md`.
  **OPERATOR**, beside `H-r65-1`.

## 7. What I think is wrong in `GATES.md` / `CONTRACT.md`, with the argument

**One thing, and it is §5's laundering paragraph — not wrong, but WEAKER THAN WHAT THE FIX DELIVERS, and a
residual overstated in a contract is as costly as one understated.**

§5 says the repair "moves the attack from ONE file write to *one file write plus an operator who was
persuaded to press Repair*". **Measured, it is TWO file writes plus that operator:** the attacker must roll
the store back AND destroy or corrupt the companion, because a companion that still opens under the mission's
key makes the repair refuse (§6.4's transcript, `repair exit=1`). §5's own warning — *"a builder must not
'fix' this by making the repair refuse when the store's generation is behind — there is nothing left to
compare it against"* — is exactly right for the state the arms drive, and I obeyed it there; it does not
extend to the state where the companion IS still there, and that state is reachable (it is
`checkSealGeneration`'s `S < C` row, which `G-GEN-a` drives). **The row I would like landed** is that the
repair refuses where evidence survives, and that the residual therefore costs two writes.

I am flagging it rather than treating it as licence: **the residual is still OPEN**, the two-write attack is
real, and nothing here should be read as closing it.

---

**Stop. The reviewer's mutant pass is what makes green sufficient — and §5's eleven rotted mutants are what
makes two other units' green currently insufficient.**
