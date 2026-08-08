# gates/seal-checkpoint — CONTRACT

**The property, one sentence:** *a sealed store must carry, from outside the database the seal consumed,
positive evidence of how far the record had got when it was sealed* — so a reopen can tell **"this mission
wrote N rows"** from **"it wrote none"** without asking tables a second connection can drop and recreate.

Authored r63 (2026-08-08), **gate-first**, against `OPEN-FINDINGS` `24SPILL-P25` (HIGH, tripwire-class —
the `record-append-only` tripwire — **REVIEWER lane, "gate first; then BUILDER"**). No implementation of the
remedy exists; this contract is frozen from here. Nothing here restates `docs/`; it references it.

---

## §1 The defect, and why it is a unit of its own

`SealedDB.Seal()` is, in one line, `os.WriteFile(sealedPath, Encrypt(key, os.ReadFile(workPath)))`. **It
encrypts whatever is on the scratch and never verifies it.** Every statement in it is individually correct;
the defect is the ABSENCE of a check between the working DB and the ciphertext.

Measured by the prover (pass 96 §1) with **two processes and stock `/usr/bin/sqlite3` — no Go, no mission
key, no DEK, no decryption**:

```
pre-attack:   rows=3 verifyErr=<nil>                       (a keyed mission, through the real path)
ATTACK:       a SEPARATE OS PROCESS drops record / record_anchor / record_keyed on the live
              RAM scratch (/Volumes/sc-*/work.db) and recreates the schema empty
SEALED:       57372 bytes ciphertext; commitment present=true      (a NORMAL seal by the holder)
POST-BOOT:    openErr=<nil> rows=0 queryErr=<nil> verifyErr=<nil>  (a NORMAL reopen)
```

That is `24SPILL-P24`'s signature **byte-for-byte over an INTACT sealed store and a VALID mission
commitment**. Nothing was removed. The whole of r62's unit and the builder's fix is in place, and is simply
walked past one layer in: the attacker's state is **authentically sealed under the real mission key** and
reads as authentic forever after.

**`services/knowledge/store.go:225-236` discharges the record's DDL recursion onto this branch** — *"INSIDE
THE STORE, the ladder does terminate at the seal … at rest there is one ciphertext file and every content
tamper of it refuses."* The second clause is TRUE and IRRELEVANT: **the attacker never touches the
ciphertext; they tamper before it exists.**

⭐ **A DISCHARGE CORRECTED IS STILL A DISCHARGE.** That sentence is the *replacement* for the one pass 95
convicted (*"it terminates only at the seal"*), and it is longer, better argued and cites more gates. It
discharges the same recursion onto the same branch.

**BOUNDED, and the bound is in the row (measured, do not re-derive):** silent DESTRUCTION yes, silent
FORGERY no. An inserted row gives `row 1 hash mismatch`; the **empty** state is the one that verifies
clean, because recreated-empty plus a re-minted genesis anchor is indistinguishable from a cold appliance
(`24REC-P3`'s recursion, one rung past `record_keyed`).

### Why not another arm on `gates/L2.3`, `gates/seal-absence` or `gates/record-wiring`

- **`gates/L2.3` (×7), `G-ABS-a`, `G-ABS-d`, `gates/rest-plaintext`** all author their fixture, let **the
  product** seal it from a clean scratch, and then attack the artefact. Every one of them is **READ-side**.
- **`gates/record-wiring` is GREEN and the property is FALSE.** Its arms drive the product's own writer and
  verifier; neither can see a state that arrived on the scratch by another route and was then sealed.

⭐ **THE AXIS NOBODY VARIES IS WHO WROTE THE PLAINTEXT THE SEAL CONSUMED.** This unit varies it, and it is
the same blindness `24SPILL-P22` named at the sandbox (*"no arm varies the writer's privileges"*), relocated
to the mission scratch.

**No mutant in the tree could have expressed it**, and that is a fact about the defect and not about the
diligence of the mutant pass: the defect is an ABSENT check, and a mutant deletes present code. A mutant
becomes possible only once the check exists — which is why §6 requires one at acceptance.

## §2 The property, in halves that must all hold

**P1 — A SEAL IS A CHECKPOINT.** Where a mission's record held N > 0 authenticated rows and the working
plaintext is then altered by a writer that is not the mission's own record path, the mission must not
subsequently reopen as a clean cold appliance. **The failure condition is SILENCE:** `rows=0` with
`VerifyRecord` returning nil. Two outcomes are in-contract, exactly as `G-ABS-a`: the reopen **refuses**, or
it returns a store whose record **reports the loss**. A gate that demanded one mechanism would be gating the
mechanism.

**P2 — AND AN HONEST EMPTY MISSION MUST STILL WORK.** A mission that legitimately has no rows — every box
between its first provision and its first answer — must provision, seal, reopen and serve. **The cheapest
green for P1 is "refuse any reopen whose record is empty", and that refuses every appliance's first boot.**

**P3 — AND THE RECORD MUST STILL GROW.** A mission that seals, reopens, writes more and seals again must
reopen with **all** its rows. The second-cheapest green for P1 is a checkpoint written once and never
maintained; it passes P1 and P2 and freezes the appliance's record at whatever the first seal saw.

**P2 and P3 are not courtesies. They are what make P1 mean anything.**

## §3 The constraint on the fix's shape

1. **`knowledge.OpenSealed(sealedPath string, dek []byte, missionID string, scratchSizeMB int)` stays
   frozen**, for `gates/seal-absence/CONTRACT.md` §3's reason and by its measurement: nineteen call sites in
   eleven frozen gate units bind it and **the builder may not repair them — they are under `gates/`.** Any
   intent the fix needs must arrive by a source-compatible route.
2. **The evidence must not live only in the database the seal consumed.** That is the finding's own fix
   property and it is the one thing this contract does constrain, because it is the defect: a discriminator
   a second connection can drop and recreate is not a discriminator. **Where it does live is the builder's**
   — the mission commitment published at `Seal` is already the right kind of artefact in the right place and
   today carries one bit; a header inside the ciphertext but outside the DB image, or a second sealed
   artefact, are equally in-contract. The reviewer does not choose.
3. **It must be captured inside the same `Seal` that writes the ciphertext**, from the store's own
   authenticated state, so that a scratch-writer cannot make the two disagree. A checkpoint computed
   somewhere else and passed in is a second place for the two to drift.

## §4 THE ARMS

All four drive the real path — `knowledge.OpenSealed`, `InstallAnchorKey`, `Append`, `Close` — against a
real RAM scratch, and the attack is carried out by **a separate operating-system process** (`/usr/bin/sqlite3`)
against the working DB under `SealedStore.WorkingDir()`. The attacker holds no mission key, no DEK and no
Go: it holds a path on a mounted volume, which is what `24SPILL-P22`'s and this row's threat model give it.

### `G-CHK-a` — THE ARM: a mission sealed over a dropped record does not reopen clean (RED at HEAD)

Seal a keyed mission with **3 authenticated rows**; while it is open, a separate process **drops and
recreates** `record`, `record_anchor` and `record_keyed`; the holder then `Close()`s (a NORMAL seal) and the
mission is reopened with the same DEK and anchor key (a NORMAL reopen). `rows=0` **and** `VerifyRecord` nil
is the failure.

**Anti-vacuity is inside the arm, not asserted about it.** Before the attack: 3 rows, `VerifyRecord` nil.
After the attack and before the seal: the working DB really is empty **as seen by a third process**. After
the seal: the file exists, is non-empty, and does not contain the row canary in the clear — an arm that
reached its assertion over a mission that was never sealed would pass by accident.

### `G-CHK-b` — the same fixture, no attack, still round-trips (GREEN at HEAD)

Identical setup with the DDL step omitted: the reopen serves 3 rows and they attest. This is what makes
`G-CHK-a`'s red mean *the attack* rather than *the fixture*.

### `G-CHK-c` — an honestly empty mission still provisions, seals, reopens and serves (GREEN at HEAD)

No rows are ever written. The mission seals and reopens and the store is usable, and a row appended after
that reopen is accepted and attests. **This is P2, and it is the arm that stops the cheapest wrong fix.**

### `G-CHK-d` — the record survives two seal cycles and keeps growing (GREEN at HEAD)

3 rows → seal → reopen → 2 more → seal → reopen ⇒ **5 rows, still attesting.** This is P3, and it is the arm
that stops a checkpoint minted once at first seal.

## §5 What these arms do NOT observe

- **THE DELIVERY HALF, AND IT IS NAMED RATHER THAN IMPLIED.** `G-ABS-d` exists because a verdict computed is
  not a verdict published. There is no equivalent arm here, for a mechanical reason: **the only production
  writers of a record row are the three verbs** (`cmd/scd/verbs.go`, `compute.go` → `recordEnvelope`), so a
  boot-level fixture cannot get a row into the record without an engine, and this loop has no engine.
  **What is inherited and what is not:** if the fix refuses at the open, `G-ABS-d` already gates that a
  refusal from `OpenSealedDB` stops the boot serving. If the fix takes the other in-contract route — the
  record REPORTS the loss — then whether the appliance PUBLISHES that (`recordFault`, the two audit surfaces
  and the three verbs) is gated by nothing here. **That arm is livegate and hardware-bound; it is owed at
  the hardware session and recorded in `REVIEW-r63-*.md`, not left to be discovered.**
- **The TOCTOU inside `Seal` itself.** A writer who alters the scratch between the checkpoint's capture and
  the encrypt beats any checkpoint captured from a separate read. §3.3 asks for capture inside the same
  `Seal`; **no arm here can distinguish a capture that is inside the window from one that is merely near
  it**, and a fix that widens that window will pass these arms. Stated here rather than discovered at
  acceptance.
- **Every non-record table.** The corpus tables are on the same scratch and the same attack reaches them.
  This unit gates the record, because the record is what the tripwire and `docs/00` §3's *"the system
  reports its own truth"* rest on. A fix scoped to the record is in-contract; that it is a scope is stated.
- **Forgery.** Bounded in §1 and measured by the prover: an inserted row already fails verification. These
  arms drive DESTRUCTION, which is the direction that verifies clean.

## §6 The obligations this contract puts on the builder's REPORT

1. **Name what a box does when the check fails at boot** — refuse, or serve with the surfaces refused and
   the fault published. `docs/00` §5 is *"no terminal, ever"*, and the two leave the operator in very
   different positions. The arms deliberately do not choose (P1's disjunction); the REPORT must.
2. **Name the operator act that clears it** — not the artefact that caused it. This is
   `gates/seal-absence/CONTRACT.md` §6 with `24SPILL-P26`'s correction applied: a refusal that names a cause
   and no act is how a fail-closed becomes a brick, and that has now been measured on this product once.
3. **The mutant is owed at acceptance and it could not exist before.** The defect is an ABSENT check, so
   until the fix lands there is nothing for a mutant to delete. At acceptance: one that deletes the capture,
   one that deletes the comparison, and one that makes the check refuse an honestly empty mission (P2's
   direction — the brick, which is the failure this unit is most likely to buy).

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-08-08 | Unit authored, gate-first, all arms frozen. `G-CHK-a` RED at HEAD; `G-CHK-b`/`-c`/`-d` GREEN. | `OPEN-FINDINGS` `24SPILL-P25` (prover pass 96 §1). Two reviewer decisions recorded so they can be contested: **§3.2** constrains only that the evidence leaves the sealed DB, not where it goes; and **§5** declines to author a livegate delivery arm this round, naming the engine dependency and the revival condition instead of shipping an arm that cannot run. |
