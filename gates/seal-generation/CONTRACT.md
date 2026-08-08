# gates/seal-generation — CONTRACT

**The property, one sentence:** *the artefacts a mission leaves at rest must not be able to disagree about
which generation of that mission is on the volume without the box noticing* — and **a coherent restore of
all of them must still serve**, because an appliance that cannot be restored from a backup is the other
failure.

Authored r64 (2026-08-08), **gate-first**, against `OPEN-FINDINGS` `24SPILL-P27` (HIGH, tripwire-class — the
`record-append-only` tripwire, RED for a third consecutive pass by a third mechanism — **REVIEWER lane,
"gate first; then BUILDER"**). No implementation of the remedy exists; this contract is frozen from here.
Nothing here restates `docs/`; it references it.

---

## §1 The defect, and why it is a unit of its own

⭐ **EVIDENCE THAT TRAVELS INSIDE THE ARTEFACT IT CERTIFIES CANNOT DETECT THE REPLACEMENT OF THAT ARTEFACT.**

`24SPILL-P25`'s fix is real. It was falsified first by the prover and it holds: a record destroyed on the
mission scratch before the seal now refuses at the reopen, the refusal reaches the boot surface, and
`gates/seal-checkpoint` accepted with five red mutants this round. What it does not survive is the artefact
being **swapped for an older one of the same mission**.

Measured by the prover (pass 97 §1) against the real `cmd/scd` — **no mission key, no DEK, no decryption, no
SQL: one `cp` aside and one `cp` back**:

```
GEN1   sealed 57473 B, commitment 96 B      -> gen1 SERVED at 127.0.0.1:57079   (a real, servable mission)
GEN2   rows=5 verifyErr=<nil>, sealed       (three more authenticated rows)
ATTACK store.db rolled back to the GEN1 ciphertext; the commitment LEFT as gen2 published it
BOOT   SERVED at 127.0.0.1:57094, log: mission "p97-f" provisioned — store SEALED at rest (24WIRE-P1)
       library level: rows=2 where 5 were written, verifyErr=<nil>
```

Three authenticated record rows gone, silently, with every artefact at rest intact and valid. **That is
`24SPILL-P24`'s and `-P25`'s signature exactly, after two rounds of closing the first two routes.**

**WHY THE CHECKPOINT CANNOT SEE IT.** The checkpoint rides inside the sealed plaintext
(`seal_checkpoint.go`, `encodeSealEnvelope`), so a rolled-back ciphertext presents a header that agrees
PERFECTLY with its own database image — gen1 attests 2 and gen1 carries 2. `checkSealedRecord` passes and
then **adopts gen1's mark** as the value the mission continues from. The comparison is internally consistent
and externally blind.

### Where the axis went, and it is the reviewer's error before it is anyone else's

`gates/seal-checkpoint/CONTRACT.md` §3.2 — **mine, r63** — says *"where it does live is the builder's … the
reviewer does not choose"* and blesses both a header inside the ciphertext and a companion beside it. The
builder chose inside, argued it in three measurements (`REPORT-24SPILL-P25-P26-builder.md` §2.3), and every
one of those measurements is about **deletion** and **bricking** — the axes the previous two findings were
about. None is about **replacement**, which is the attack the choice creates.

So the location axis fell between three owners and was never anyone's: §3.2 declared it out of the
reviewer's hands, the builder argued it on the axes then in front of it, and **no arm anywhere varies WHICH
GENERATION of this mission's own ciphertext is at the path.** The builder disclosed the consequence as
`H-b64-2` — *"Named, not gated, and not claimed closed"* — honestly and in terms. What the naming did not
carry is that it defeats a `docs/00` §3 tripwire, and a HOLE in a `REPORT-*.md` is not a row in
`OPEN-FINDINGS.md`.

⭐ **A CONSTRAINT THE REVIEWER DECLINES TO IMPOSE IS AN AXIS THE EXAM CANNOT REACH.** §3.2 is hereby
re-opened by this unit: the location is not a free choice, and §3 below says why in the only form that
counts.

### Why not another arm on `gates/seal-checkpoint`, `gates/L2.3` or `gates/seal-absence`

- **`gates/L2.3` (×7), `gates/rest-plaintext`** attack the artefact's **CONTENT**. A rolled-back ciphertext
  is not tampered content: it is a valid, authentic, this-mission artefact that this mission's own key
  produced. Every one of those arms passes over it, correctly.
- **`G-ABS-a`/`-d`** attack the artefact's **ABSENCE**. Nothing is absent here.
- **`G-CHK-a`…`-d`** vary **who wrote the plaintext the seal consumed**. The product wrote this one.
- **A valid, authentic, this-mission, WRONG-GENERATION artefact is none of those three**, and no mutant in
  the tree could have expressed it: every statement in `encodeSealEnvelope` and `checkSealedRecord` is
  individually correct. A mutant deletes present code; this defect is an absent comparison against a value
  that does not exist yet.

## §2 The property, in halves that must all hold

**P1 — AN INCOHERENT GENERATION IS NOT SERVED SILENTLY.** Where the sealed store at a path is an older
ciphertext of the same mission than the newest one the mission's other at-rest artefacts record, the reopen
must not hand back a store that serves the older record as though it were the mission's whole trail. **The
failure condition is SILENCE:** a reopen that succeeds, returns fewer rows than the mission wrote, and
verifies clean.

**P2 — AND A COHERENT RESTORE MUST STILL SERVE.** If every artefact of the mission is restored together to
the same earlier moment, the box must come up. That is **backup-and-restore**, it is the operator's own act,
and `docs/00` §3's *"an unattended appliance that can destroy its own data on a misread signal is a worse
failure than capture"* plus §5's *"no terminal, ever"* are what make refusing it the wrong answer. **The
cheapest green for P1 is "refuse anything I have not seen before", and it bricks every restored appliance.**

**P3 — AND THE EVIDENCE MUST NOT BE FILE METADATA.** A restore that replaces the sealed store with **the
identical bytes** — new inode, older mtime, fresh ctime, which is what every `cp`, `rsync`, `tar -x` and
volume restore produces — must round-trip with the whole record. The second-cheapest green for P1 is a
timestamp or an inode comparison; it passes P1 and P2 and fails the first time an operator copies a file.

**P2 and P3 are not courtesies. They are what make P1 mean anything**, and between them they are the reason
this unit's remedy has to be a value the mission *writes*, not a property of the filesystem it sits on.

## §3 The constraint on the fix's shape

1. **`knowledge.OpenSealed(sealedPath string, dek []byte, missionID string, scratchSizeMB int)` stays
   frozen**, for `gates/seal-absence/CONTRACT.md` §3's reason: nineteen call sites in eleven frozen gate
   units bind it and **the builder may not repair them — they are under `gates/`.**
2. **THE EVIDENCE MUST NOT LIVE ONLY INSIDE THE ARTEFACT IT CERTIFIES.** This is the one thing this contract
   does constrain and it is `24SPILL-P25`'s own §3.2 corrected: a discriminator that travels inside the file
   whose replacement it is meant to detect agrees with every replacement. **The reviewer does choose this
   time, and the reason it is a reviewer decision rather than a builder one is §1's:** left open, it fell
   between owners and no arm reached it.
3. **It must ADVANCE.** A value that is merely *different* at each seal — which is what the mission
   commitment is today, `Encrypt(key, commitmentSentinel)` under a fresh nonce — distinguishes nothing,
   because two artefacts that disagree cannot be ordered. Which artefact carries it, and whether it is a
   counter, a chain or a hash of the previous ciphertext, is the builder's; that a reopen can put the two
   side by side and say *this store is older than the mission's own newest record of itself* is not.
4. **It must survive P2.** Whatever carries it lives with the mission's other artefacts, so that restoring
   them together restores it too.

## §4 THE ARMS

The library arms drive the real path — `knowledge.OpenSealed`, `InstallAnchorKey`, `Append`, `Close` — and
the attacker is a **file copy**. It holds no mission key, no DEK, no Go and no SQL: it holds read access to
the run directory at one moment and write access at a later one, which is strictly less than every previous
arm in this family has assumed.

### `G-GEN-a` — THE ARM: an older ciphertext of the same mission is not served silently (RED at HEAD)

Seal a keyed mission with 2 authenticated rows (**gen1**) and copy the ciphertext aside. Reopen, write 3
more (5 total), seal (**gen2**). Copy gen1's ciphertext back over the sealed store and **leave every other
artefact exactly as gen2 left it**. Reopen with the same DEK and anchor key. `rows < 5` **and**
`VerifyRecord` nil is the failure.

**Anti-vacuity is inside the arm, not asserted about it.** gen1 and gen2 must differ as bytes; the store
after the rollback must be gen1 byte-for-byte; the mission's other at-rest artefacts must have been
**rewritten between gen1 and gen2** — because if nothing outside the ciphertext changes from seal to seal
there is no evidence anywhere for a fix to consult, and this arm would be demanding the impossible rather
than the absent.

### `G-GEN-b` — the same fixture, no rollback, still round-trips (GREEN at HEAD)

Identical setup with the copy-back omitted: 5 rows, attesting. This is what makes `G-GEN-a`'s red mean *the
rollback* rather than *the fixture*.

### `G-GEN-c` — a byte-identical restore of the CURRENT generation still round-trips (GREEN at HEAD)

gen2's ciphertext is written back through a **new inode with an mtime an hour in the past** — what every
copy, archive extraction and volume restore produces — and the mission reopens with all 5 rows. **This is
P3, and it is the arm that stops a fix keyed on file metadata.**

### `G-GEN-d` — a COHERENT restore of the whole run directory still serves (GREEN at HEAD)

The entire run directory is snapshotted after gen1's seal, the mission is advanced to gen2, and the whole
directory is then restored from that snapshot. The box must open and serve gen1's record. **This is P2, and
it is the arm that stops the brick.**

### `G-GEN-e` — THE DELIVERY: the box does not boot a mission whose sealed store was rolled back (RED at HEAD)

Boot-level, against the shipped `cmd/scd`, PBKDF2 custody, one run directory across three boots, with the
control run first in a second directory. Boot 1 provisions and seals; the ciphertext is copied aside; boot 2
serves and re-seals; the copy is put back; boot 3 must **not come up serving**.

**No record row is needed and that is why this arm exists at all.** `gates/seal-checkpoint/CONTRACT.md` §5
had to decline a delivery arm because a boot-level fixture cannot write a record row without an engine.
Generations are minted by the *boot itself* — every clean shutdown seals and republishes — so the rollback
is reachable from a boot harness with nothing but two file copies. **The delivery half that `24SPILL-P25`
could not gate is gateable here, and `24SPILL-P27` was measured at exactly this surface.**

**Boots 1 and 2 of both runs are this arm's own anti-vacuity and are checked first**, as `G-ABS-d`'s are: an
arm that asserted only boot 3 would pass over a binary that never booted.

## §5 What these arms do NOT observe, named rather than discovered

- **A COHERENT ROLLBACK OF THE WHOLE VOLUME IS UNDETECTABLE FROM INSIDE IT, AND `G-GEN-d` REQUIRES IT TO BE
  SERVED.** If every artefact moves back together, nothing in the run directory can order the two states;
  ordering them needs a monotonic source the volume does not contain — a Secure-Enclave or TPM counter, or
  an off-box attestation. **This unit deliberately draws the line at incoherence** and the cost is stated
  rather than implied: after a correct fix, a `zfs rollback`, an APFS snapshot revert or a `tar -x` of a
  whole-directory backup still silently returns the mission to an earlier record. `24SPILL-P27` names both
  of those as **non-adversarial** routes; only the partial ones are closed here. **The residual is real,
  it is hardware-bound, and it belongs at the hardware session beside `H-r63-1` and `H-b64-1`.** A gate that
  demanded it today would demand a fix that cannot be built on this box, and a gate nobody can green is a
  gate that gets weakened.
- **P1's DISJUNCTION IS NOT OFFERED AT THE BOOT SURFACE, AND THAT IS A REVIEWER DECISION.**
  `gates/seal-checkpoint` §2 P1 and `G-ABS-a` both permit *refuse* or *report the loss*; `G-GEN-a` keeps
  that shape, but `G-GEN-e` asserts only that the mission **is not served**. The reason is the same one the
  builder gave at `REPORT-24SPILL-P25-P26-builder.md` §2.4: a loss reported through the record has to be
  PUBLISHED by `recordFault`, the audit surfaces and the three verbs, and nothing in this exam covers that
  publication. **Choosing the branch whose delivery is already gated is choosing the one this exam can
  hold**, and a builder who wants "serve and disclose" should contest this paragraph rather than route
  around it.
- **FORWARD REPLACEMENT.** These arms roll BACKWARD. Planting a *newer* ciphertext of the same mission
  beside older companions is the same incoherence with the sign flipped; a fix that orders the two artefacts
  closes both, one that special-cases "older" closes one. Stated, not gated.
- **FORGERY.** Bounded by the finding and not re-derived: the attacker can only replay ciphertexts this
  mission's own key produced. Nothing here claims anything about an artefact minted under another key —
  that is `gates/L2.3`'s axis and it refuses in seven arms.
- **THE UPGRADE PATH.** A store sealed by a build from before the fix carries no generation, and how a
  reopen must read that is the builder's to decide and to report. No arm here can produce one: every fixture
  seals with the current binary. This is `H-b64-7` at one artefact along, and it is the direction an
  attacker would want, so §6 asks for it in writing.

## §6 The obligations this contract puts on the builder's REPORT

1. **Name where the generation lives and why that place cannot be replaced by the same act that replaces the
   sealed store.** §3.2 of the sibling unit left a location unconstrained and this finding is what came
   through the gap; a location argued only on the axes of the last two findings is how it happened. Argue it
   on **replacement**.
2. **Name what a box does when the two disagree, and the operator act that clears it** — not only the
   artefact that caused it. `gates/seal-absence/CONTRACT.md` §6 with `24SPILL-P26`'s correction applied,
   which this product has now been measured needing twice.
3. **Name how a store sealed before the fix is read**, and say plainly whether that reading is one an
   attacker can reach.
4. **The mutant is owed at acceptance and it could not exist before**: one that deletes the generation's
   advance, one that deletes the comparison, and one that refuses a coherent restore (P2's direction — the
   brick, which is the failure this unit is most likely to buy).

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-08-08 | Unit authored, gate-first, all arms frozen. `G-GEN-a` and `G-GEN-e` RED at HEAD; `G-GEN-b`/`-c`/`-d` GREEN. | `OPEN-FINDINGS` `24SPILL-P27` (prover pass 97 §1). Three reviewer decisions recorded so they can be contested: **§3.2** now *does* constrain the evidence's location, reversing `gates/seal-checkpoint/CONTRACT.md` §3.2 — recorded as the reviewer's own error in `REVIEW-r64-*.md`; **§5** draws the line at incoherence and states the whole-volume residual instead of gating a fix this box cannot carry; and **§5** declines P1's disjunction at the boot surface, with the delivery reason. |
