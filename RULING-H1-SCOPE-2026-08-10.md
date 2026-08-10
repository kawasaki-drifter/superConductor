# RULING — H1-SCOPE (Operator-ruled, Dave, 2026-08-10)

Recorded in `docs/01-ARCHITECTURE.md` §2.3 (the `[DECISION 2026-08-10 (H1-SCOPE)]` block) and §9. This file is
the durable partition of the open `24SPILL` corpus/seal family against that ruling, so the next round does not
re-derive it. Trigger: the falsifier's own §4b self-check, `AUDIT-FINDINGS-2026-08-10-PROVER104.md` §2.

## The ruling in one line

A writer of a mission's **live decrypted RAM scratch** is OUT of scope for confidentiality/integrity (H1: he
can equally patch `scd`, so the defence is near-zero and per-request-costly). IN scope: the **poisoned
provisioning artefact** (front door, no key) and **availability failures reachable with NO adversary** (full
disk, bit rot, partial write, an idle handle across shutdown).

## How each finding was placed

By the finding's OWN stated reach, not a re-reading. Three outcomes: **CLOSE** (only reach is the out-of-scope
scratch adversary), **RE-SCOPE** (has an in-scope artefact half; drop the scratch half), **KEEP** (has a
non-adversarial availability route H1 does not govern).

### CLOSE — out of scope (scratch-adversarial only, no artefact and no non-adversarial route)

| finding | grade filed | its own reach | why it closes |
|---|---|---|---|
| `24SPILL-P33` | HIGH | *"write access to the live mission's RAM scratch … The artefact reach (`G-INV-d`) IS closed; this is the half that is not."* | conf/integrity, scratch-only. H1. |
| `24SPILL-P35` | MED | *"live scratch write, no key. NOT reachable through the provisioning artefact."* | tier-laundering, scratch-only. H1. |
| `24SPILL-P34` | HIGH | *"the 24SPILL-P25 attacker … one ordinary `CREATE INDEX`"*; artefact route explicitly CLEARED. An index needs a writer — no bit-rot/full-disk route. | brick reachable only by the scratch writer. H1. **Its lesson — a boot refusal with no route back is a destruction — folds into the availability spine (P-c there), not lost.** |

### RE-SCOPE — keep the artefact half, drop the scratch half

Both a live-scratch reach (now out) AND a hostile-provisioning-artefact reach (`ReopenCorpus`, no key) that is
squarely `docs/00` §3 (*"a poisoned document is an attack, not a use case"*). Stays OPEN, narrowed to the
artefact reach; gate arms that only drive the scratch are struck.

| finding | grade | the half that STAYS |
|---|---|---|
| `24SPILL-P30` | MED | the poisoned FTS-shadow shipped inside the provisioning artefact |
| `24SPILL-P31` | MED | the substituted index DECLARATION shipped inside the artefact (*"no scratch access, no live box, no mission key"*) |
| `24SPILL-P32` | HIGH | the forged covering index shipped inside the artefact; the forgery bound it breaks is real on the artefact reach — keep HIGH |

### KEEP — the availability spine (H1 does NOT govern; reachable with no adversary)

The real work, and it can converge. Each has a non-adversarial trigger the ruling leaves fully in scope.

| finding | grade | non-adversarial reach (its own words) |
|---|---|---|
| `24SPILL-P36` | HIGH | *"any partial write or bit-flip in the schema page … the class `docs/01` §2.3 says verification exists to catch"* |
| `24SPILL-P37` | HIGH | *"any process holding an sqlite connection to the mission scratch across shutdown"* — no attacker |
| `24SPILL-P39` | HIGH | *"the volume fills — no attacker, no second process, no key, nothing tampered"* |
| `24SPILL-P40` | MED | an honest large mission punished at its own shutdown — no attacker |
| `24SPILL-P41` | MED | launchd's group `SIGKILL` at `ExitTimeOut` leaves publish residue — no attacker |
| `24SPILL-P42` | MED | `EACCES`/`EIO`/a directory at the path; grade does not rest on the tampered-size route |
| `24SPILL-P43` | MED | the operator surface leaks the engine's sentence over the `P38` bit-rot class — truthfulness, non-adversarial |

`24SPILL-P24`…`P29` predate this family and are unaffected (P29 stays HIGH; its fix is the L5.6 confirm
boundary, which the spine feeds).

## The consequence, stated so it is not lost

The ruling **does not** thin the danger — it sharpens it. Everything CLOSED or RE-SCOPED was a defence against
an adversary the box does not survive anyway; what remains is a single missing invariant reachable with no
attacker at all:

> **A mission the appliance seals is one it can reopen WITH ITS ROWS — or the seal refuses, naming a
> recoverable operator act — and losing a mission is never a silent `exit 0`.**

That is P36 (certify the whole image, not its table of contents) + P37 (checkpoint the WAL explicitly) + P39
(publish whole-or-nothing; never exit 0 having lost it) as ONE property, gate-first, one unit. It is also the
availability half of Track B / `docs/02` L5.6 (the recovery shell) that `24SPILL-P29` is blocked on. Point the
loop here next; unlike the scratch-integrity chase it can converge.

## What is NOT done here

This file RECORDS the partition. It does not edit `OPEN-FINDINGS.md` grades or Status — that re-grade is the
reviewer's channel and the explicit next step, applied from this table, so a batch of HIGH rows is never
silently closed as a side effect of recording a ruling.
