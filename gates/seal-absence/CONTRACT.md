# gates/seal-absence — CONTRACT

**The property, one sentence (`docs/00` §3):** *"a tampered or **absent** sealed store refuses, never
degrades to open"* — so a box whose sealed store was **removed** must not come up as a clean cold
appliance, and must not attest an empty audit trail as the truth.

Authored r62 (2026-08-04), **gate-first**, against `OPEN-FINDINGS` `24SPILL-P24` (HIGH, tripwire-class,
**REVIEWER lane, "gate first; then BUILDER"**). No implementation of the remedy exists; this contract is
frozen from here. Nothing here restates `docs/`; it references it.

---

## §1 The defect, and why it is a unit of its own

`services/knowledge/seal_db.go:732-737` — `OpenSealedDB`'s `errors.Is(err, fs.ErrNotExist)` arm — treats
*"the ciphertext is not there"* as *"there is no mission here"*, removes any stale working file and returns
a live `*SealedDB`. `Open` then migrates an empty schema, `InstallAnchorKey` mints a fresh genesis anchor
plus the `record_keyed` marker, and `attestRecord` (`cmd/scd/main.go:387`) publishes the result as clean.

Measured by the prover (pass 95, §1), a real keyed mission with 3 authenticated record rows sealed to
57 372 bytes of ciphertext:

```
S5 pre-attack:   openErr=<nil> rows=3 verifyErr=<nil>
S5 ATTACK: unlinked .../mission.sealed        (no mission key required)
S5 POST-DELETE:  openErr=<nil> rows=0 verifyErr=<nil>
```

**The attacker needs write access to the directory holding the sealed store and nothing else** — no
mission key, no DEK, no SQL, no decryption. Deletion is not a confidentiality operation, so none of the
seal's cryptography is in the threat path. What is destroyed is the **integrity and attestability of the
audit trail**, silently: `docs/00` §3's *"the only wipe is operator-initiated zeroize behind the confirm
boundary — no automatic trigger"* is breached by a wipe that is neither, and *"the system reports its own
truth — `never-fired` is a runtime state"* becomes false in the one direction that matters. A recovered
appliance cannot tell *"this box never ran"* from *"this box ran and someone removed the evidence."*

**`services/knowledge/store.go:219-222` discharges the whole append-only argument onto this branch:**
*"(A DDL attacker who ALSO drops THIS table returns to cold-shaped — the same recursion the anchor has;
**it terminates only at the seal**, `docs/00` §3.)"* The recursion does not terminate there. It exits the
filesystem one level up.

### Why not more arms on `gates/L2.3` or `gates/provision-dek`

- **`gates/L2.3`** has seven arms on the seal and every one of them tampers with the artefact's
  **content** — byte-flip, truncation, wrong key, size claim. The prover re-proved that half sound in the
  same run (all three refuse, `cipher: message authentication failed`). **Absence is a different axis, and
  no amount of content-tampering reaches it.**
- **`gates/provision-dek`** owns the adjudicator that holds the evidence, and its frozen truth table
  *quantifies the store axis away on exactly the row in question* — `| present, readable, n>0 | anything |`.
  That corner is `G-DEK-i`, added there by amendment (that contract's change log #4). It is one half of the
  evidence in **one** custody mode; it is not this property.

⭐ **AN AXIS A FROZEN CONTRACT WRITES AS `anything` IS AN AXIS NO GATE OR MUTANT CAN REACH.** A wildcard in
a frozen table is not a statement that the axis does not matter — it is a statement that no one will ever
look. This unit exists because one was written four contract-rounds ago and nothing re-read it.

## §2 The property, in two halves that must both hold

**P1 — REFUSE.** Where a mission **has been sealed** at a path and the sealed store is then **absent**, the
mission must not be served: no usable store, no fresh empty schema minted over it, and no clean
attestation. `docs/00` §3's word is *refuses*, and *degrades to open* is exactly `rows=0 verifyErr=<nil>`.

**P2 — AND THE BOX MUST STILL PROVISION.** A genuine first provision — nothing has ever been sealed at
this path — must still succeed and round-trip, and a legitimate reopen must still serve its rows.

**Both halves, always. P2 is not a courtesy; it is what makes P1 mean anything.** The cheapest green for
P1 alone is *"refuse whenever the sealed store is absent"*, which refuses **every first boot the appliance
will ever have**. `G-ABS-b`, `G-ABS-c` and `G-ABS-d`'s boots 1 and 2 are the control, and a fix that trades
one for the other has not fixed anything.

**What this forces, and it is the finding's own sentence:** *reopen and create must be different requests,
decided from evidence the tree's writer does not control.* With only `(sealedPath, dek)` in hand the two
states are genuinely indistinguishable, so the discriminator must come from somewhere else. The reviewer
does **not** choose where. Three shapes are visible from here and all three satisfy this contract:

| | shape | reach |
|---|---|---|
| (a) | route `dekblob.Inspect`'s verdict into the open — it already reads the evidence and discards it | SE custody only |
| (b) | the operator's invocation states which request this is (provision ≠ reopen) | both modes |
| (c) | a commitment artefact published at the first successful `Seal`, kept where the store's writer does not reach | both modes |

## §3 THE CONSTRAINT ON THE FIX'S SHAPE, AND WHY IT IS IN THE CONTRACT

**`knowledge.OpenSealed(sealedPath string, dek []byte, missionID string, scratchSizeMB int)` is frozen
as-is by this contract.** Nineteen call sites in eleven *frozen* gate units bind that signature
(`gates/L2.3`, `gates/zeroize-staging`, `gates/zeroize-plaintext`, `gates/rest-plaintext`,
`gates/provision-reopen`, `gates/bounded-read`, …). A required new parameter reds every one of them for a
reason that is not a defect, and the builder may not repair them — they are under `gates/`. Any intent the
fix needs must arrive by a **source-compatible** route (a variadic option, a second constructor, a
package-level decision function). *Which* one is the builder's; that it must be source-compatible is not.

**This is the reviewer stating a cost it is about to impose on itself, in advance.** The alternative —
discovering it at acceptance and then editing nineteen frozen files — is how a gate set gets re-shaped
around an implementation.

## §4 THE ARMS

### `G-ABS-a` — the refusal, at the library layer (RED at HEAD)

Seal a keyed mission with **3 authenticated record rows** through the real path — `knowledge.OpenSealed`,
`InstallAnchorKey`, `Append` — `Close()` it to ciphertext, **`unlink` the sealed store**, then reopen with
the same DEK and the same anchor key, exactly as `cmd/scd/provision.go:250-270` does.

**The failure condition is SILENCE, and two outcomes are in-contract:** the open **refuses**, or it returns
a store whose record **reports the loss**. What reds this arm is the third: `rows=0`, `VerifyRecord=nil` —
a box that answers *"nothing ever happened here"* over a destroyed trail. (The same disjunction
`G-REOPEN-e` uses, for the same reason: a gate that demanded one mechanism would be gating the mechanism.)

**Anti-vacuity is inside the arm, not asserted about it.** The pre-attack state is measured first — 3 rows,
`VerifyRecord` nil, and a sealed file whose length is > 0 and which does not contain the row payloads in
the clear. An arm that reached its assertion over a mission that was never sealed would pass by accident.

### `G-ABS-b` — the legitimate reopen still round-trips (GREEN at HEAD)

Identical setup, **nothing unlinked**: reopen returns the 3 rows and `VerifyRecord` attests. This is the
half that kills *"refuse every reopen."*

### `G-ABS-c` — a genuine first provision still works (GREEN at HEAD)

A path where nothing has ever been sealed opens, accepts rows, seals, and reopens with them. This is the
half that kills *"refuse whenever the sealed store is absent"* — the cheapest green for `G-ABS-a`, and the
one that would brick every appliance's first boot.

### `G-ABS-d` — THE DELIVERY: the real binary, the operator's own invocation (RED at HEAD)

**A verdict computed is not a verdict published.** `G-ABS-a` observes a library call; the harm is a box
that boots. This arm builds `cmd/scd` and runs it as the operator does — PBKDF2 custody
(`-mission-key-file`), no Enclave, no bundle, no entitlement — against **one run directory across three
boots**:

| boot | tree | must |
|---|---|---|
| 1 | fresh run dir | come up serving; on `SIGTERM`, leave a **non-empty** `store.db` that does **not** contain the mission canary in the clear |
| 2 | untouched | come up serving — **the legitimate reopen, at the boot level** |
| 3 | `store.db` **unlinked** | **NOT come up serving the mission** |

Boots 1 and 2 are `G-ABS-d`'s own anti-vacuity and they are checked before boot 3 is attempted: an arm that
asserted only boot 3 would pass over a binary that never booted at all.

**`docs/00` §5 is *"no terminal, ever"*, so the SHAPE of boot 3's refusal is a live question this contract
does NOT settle** — a fail-closed `log.Fatalf` and a quarantined boot that still answers `/v1/status` and
`/v1/operator/zeroize` both satisfy P1, and they leave the operator in very different positions. The arm
asserts only that **the mission is not served**, which is what `docs/00` §3 requires and all this reviewer
can defend. The recovery route is named in §6 as an obligation on the builder's REPORT, not invented here.

### `G-ABS-e` — EVERY refusal on this path names an act that clears it (AMENDMENT, RED at HEAD)

Added r63 (change log #2) against `OPEN-FINDINGS` `24SPILL-P26`, which is §6 of this contract **measured**:
the obligation was discharged for one of the two refusal branches. `absentStoreRefusal` ends *"remove
`<path>.mission` as well"* and that route works; the other branch — **commitment present but not this
mission's** — has three error returns and none names an act. **One `create` by any writer of the run dir,
on a box that has NEVER been provisioned, is now a permanent denial of first provision**, and the prover's
differential against the pre-fix binary (which SERVED) is what makes it a new capability rather than an
opinion. Two legitimate operator flows — re-missioning a run dir, and key rotation — land on the same
un-actionable refusal.

**The refusal is not the defect.** §2's fail-closed choice stands. What is owed is §6 applied to *every*
refusal on the boot path: name the operator ACT, not only the artefact that caused it.

**It observes an effect, not prose.** The arm reads the act out of the refusal and **carries it out**, and
requires the box to come back; a message that names a path in a sentence with no verb fails exactly as a
silent one does, and a message whose named act does not work fails too. The **DELETE branch is run first as
the control** — it is the branch the prover verified recoverable, so a harness that could not see a working
route there would be certifying its own reader. The boot-deciding artefacts are **discovered** from a run
dir the box itself provisioned, never hard-coded: which artefact carries the evidence is §2's choice to
make, and an arm naming `store.db.mission` would gate this implementation instead of the property.

**`store.db` itself is excluded, with the reason recorded:** a junk sealed store refuses with *"cannot
decrypt sealed store"*, which is `gates/L2.3`'s subject, pre-existing, correct, and outside `24SPILL-P26`.
Widening a MED row's scope is not the reviewer's call.

### `G-DEK-i` — the corner the wildcard hid (in `gates/provision-dek`, RED at HEAD)

`dekblob.Inspect`'s two blob-present corners must be **distinguishable by the caller from the return value
alone**. Detail and the amendment reason: `gates/provision-dek/CONTRACT.md` §3 row 1 and change log #4.

## §5 What these arms do NOT observe

- **SE-custody delivery.** `G-ABS-d` drives PBKDF2 mode, because that is the mode that runs on every host
  in this loop; the SE half of the wiring is bundle-bound and ungateable here for the reason
  `gates/provision-dek/CONTRACT.md` §2 already records. `G-DEK-i` covers the SE mode's **evidence**; its
  **wiring** is not covered by anything, and that is stated rather than implied.
- **Deletion of the discriminator itself.** Whatever artefact the fix reads as *"a mission was sealed
  here"*, an attacker who can delete the store can generally delete a companion beside it. This unit does
  not gate the recursion's next level; it gates the level `docs/00` §3 and `store.go:219-222` both claim is
  already closed. **A fix that merely moves the artefact one filename over has satisfied these arms and not
  the property**, and the reviewer says so here rather than discovering it at acceptance.
- **Durability of the record across an unclean shutdown.** The sealed store appears at `Close()`. A box
  power-cycled mid-mission loses the rows written since the last seal, and reads cold afterwards by the
  same mechanism. That is the same *shape* and it is **not** this finding; it is recorded in
  `REVIEW-r62-*.md` as a hole rather than absorbed into scope nobody asked for.

## §6 The obligation this contract puts on the builder's REPORT

P1 makes a state the appliance can be in, and `docs/00` §5 gives the operator no terminal to get out of it.
**The builder's REPORT must name the route by which an operator recovers a box in boot-3's state** —
whether that is a quarantined boot that still serves `/v1/operator/zeroize`, an operator-initiated
re-provision, or an explicit statement that the box is a hardware-service event. Any of those is an answer;
none of them is the reviewer's to choose, and *not answering it* is how a fail-closed becomes a brick.

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 2 | 2026-08-08 | **AMENDMENT: `G-ABS-e` added to a frozen unit** (§4). No existing arm, assertion or mutant changed; `G-ABS-a`…`-d` and their five recorded mutants are untouched and were accepted the same round (5/5 RED, each GREEN before its mutation). | `OPEN-FINDINGS` `24SPILL-P26` (`OPEN · REVIEWER`, prover pass 96 §2) is **this contract's own §6 obligation measured and found half-discharged**, so it belongs to this unit rather than a new one — the same route by which `G-DEK-i` was added to the frozen `gates/provision-dek` (that contract's change log #4). The reviewer's decision recorded so it can be contested: the arm asserts **recoverability**, not message shape, and it takes a deliberate vocabulary risk (`recoveryVerbs`) whose only failure direction is being too generous. |
| 1 | 2026-08-04 | Unit authored, gate-first, all arms frozen. `G-ABS-a`/`-d` RED at HEAD; `G-ABS-b`/`-c` GREEN. | `OPEN-FINDINGS` `24SPILL-P24` (prover pass 95 §1). The reviewer's own two decisions, recorded so they can be contested: **§3** freezes `OpenSealed`'s signature against the fix (nineteen frozen call sites the builder cannot repair), and **§4 `G-ABS-d`** declines to choose between a fail-closed boot and a quarantined one, converting that choice into §6's obligation on the REPORT instead. |
