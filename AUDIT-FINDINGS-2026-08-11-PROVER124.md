# Prover pass 124 — out-of-loop falsification at `adff5eff`

**Date:** 2026-08-11 · **HEAD audited:** `adff5eff` (`REPORT 24REC-P16`) · **Tree:** copy at `/tmp/p124`, live
repo touched only to append this file, the `OPEN-FINDINGS.md` row and the `AUDIT-LOG.md` entry.

**Pass shape: MECHANISM, as pass 123's own closing note demanded.** 123 ended with the prover's warning that
four of its five probe classes were PROSE-AND-QUANTIFIER shaped and had been for three passes — *"the next
pass should open a mechanism-shaped family."* This pass boots the shipped binary, damages the box in three
ways no adversary is needed for, and asks one question by execution: **is the act `docs/00` §3 promises still
reachable?**

---

## 1. THE FINDING — `24ZERO-P4`

> **THE APPLIANCE'S ONE CAPTURE RESPONSE IS REGISTERED AFTER EVERY REFUSAL THAT CAN PREVENT IT, AND THE
> MISSION SURVIVES THOSE REFUSALS INTACT.**

### 1.1 Where

| | |
|---|---|
| `cmd/scd/main.go:812-813` | `mux.HandleFunc("/v1/operator/zeroize", …)` — the confirm-boundary surface |
| `cmd/scd/main.go:843-845` | `net.Listen` — **everything above it is before there is a listener** |
| `cmd/scd/main.go` | **11 `log.Fatalf` sites precede that Listen** (lines 492, 587, 596, 599, 624, 639, 649, 652, 721, 724 + the Listen's own) |
| `cmd/scd/main.go:721,724` | the two that refuse over **the operator pubkey itself** |
| `cmd/scd/repair.go:55-59` | `nameRepairAct` — returns silently unless the refusal is `RepairableCommitment` |

### 1.2 The property claimed

- `docs/00` §3: *"Capture-response is passive … the only wipe is operator-initiated zeroize behind the confirm
  boundary."* It is the **only** wipe. There is no second route: `scd -h` carries no `-zeroize` flag (the only
  out-of-band act is `-repair-commitment`, which repairs and exits).
- `docs/00` §5: *"no terminal, ever. Not in the recovery UI, not in an error message, not as a stack trace
  leaking through a failure path."*
- `docs/00` §6 (2026-07-27 vehicle row) + `docs/02` L5.6: the recovery shell is **"a SEPARATE always-alive
  executable … it stays minimal (Repair · Restart · Zeroize, hold-to-confirm) and talks only to superd + the
  operator-auth endpoints."** The operator-auth endpoints are in `scd`.

### 1.3 The effect MEASURED — three boots, one shipped binary

All three: real `cmd/scd` binary, PBKDF2 mode, real sealed mission, real `-op-pubkey-file`, real ed25519
grants signed over `auth.SigningInput`.

**CONTROL — a healthy box.** The armed route works end to end:

```
scd: operator zeroize trigger ARMED (24ZERO-P1) — /v1/operator/zeroize accepts a signed Zeroize grant
ZEROIZE RESPONSE: 200 {"zeroized":true}
```

**(a) BIT ROT in the sealed store at rest** — one bit flipped at offset 28761/57523, no adversary, no key:

```
STEP3 rebooted: bound=false exit=exit status 1
STEP4 ZEROIZE: THE ROUTE DOES NOT EXIST — nothing bound
```

The refusal itself is **excellent** and is not the finding: it names the state, proves the key is not at
fault by decrypting the commitment beside the store, names generation 1, and gives a recovery paragraph.
The mission here is unrecoverable anyway, so the unreachable zeroize costs little. **This variant is
recorded as the CONTRAST, not the harm.**

**(b) THE RAM SCRATCH CANNOT BE ATTACHED** — `hdiutil` fails with *"no space left on device"*. This is
`RULING-H1-SCOPE` (b) verbatim (availability failure, no adversary), and it is a state this project has
itself measured: the boot sweep once released **374 leaked `ram://` devices**.

```
STEP1 the mission at rest: 57523 bytes, sha256:d10db470ecd1245f… (INTACT)
STEP2 boot with NO attachable RAM scratch: bound=false exit=exit status 1
STEP2 EVERYTHING THE OPERATOR IS TOLD:
  scd: BOOT SWEEP left a RAM-backed mission scratch device attached (24SWEEP-P2 / 24SWEEP-P3) …
       hdiutil info: cannot enumerate attached disk images … exit status 1: hdiutil: attach failed - no space left on device
  scd: provision sealed store (mission "p124e"): open sealed store (fail-closed, no unsealed fallback):
       knowledge: RAM scratch (fail-closed, no durable fallback): hdiutil attach ram disk: exit status 1
STEP3 the mission after the refusal: 57523 bytes, sha256:d10db470ecd1245f… — BYTE-IDENTICAL, fully recoverable
STEP4 /v1/operator/zeroize: THE ROUTE DOES NOT EXIST (nothing bound).
STEP5 same box, scratch available again: bound=true — the mission was recoverable all along
```

**STEP5 is the load-bearing measurement.** The mission is not damaged; it is *waiting*. A captured box in
this state holds a fully recoverable mission and offers its operator no way to destroy it.

And the operator is handed **`hdiutil attach ram disk: exit status 1`** — a subprocess's sentence, naming no
act and nothing that happened to their appliance. That is the class `withheldEngineWords` exists for; that
seam is keyed to sqlite's `engineImageSentences` and the boot path has a **second engine** (`hdiutil` /
`diskutil`) nothing withholds.

**(c) THE OPERATOR PUBKEY IS 31 BYTES** — the sharpest member, because the mission is not merely intact, it
was **successfully sealed one line earlier**:

```
scd: mission "p124c" provisioned — store SEALED at rest (24WIRE-P1)
scd: operator pubkey must be 32 raw bytes, got 31
EXIT=1 · run/address: No such file or directory
```

And the asymmetry, measured as a control on the same box:

| `-op-pubkey-file` | the box | the zeroize |
|---|---|---|
| **absent** (flag omitted) | **SERVES** — `serving app API at http://127.0.0.1:61942` | absent (honest 501) — a *documented, supported* configuration |
| **31 bytes** (damaged) | **DEAD** — exit 1, no listener, no `/v1/status` | absent |
| 32 bytes | SERVES | ARMED → `200 {"zeroized":true}` |

⭐ **THE ARTEFACT THAT ARMS THE CAPTURE RESPONSE, WHEN DAMAGED, DISARMS THE ENTIRE APPLIANCE — INCLUDING THE
ACT IT EXISTS TO ARM.** A damaged 32-byte file that gates **one endpoint** is strictly worse than an absent
one, which is a supported state. ANSWER, REPORT, COMPUTE, `/v1/status` and the confirm boundary all go down
over the key material for a feature the box is happy to run without.

### 1.4 Why the gate and its mutant both miss it (`docs/06` §0)

⭐ **A REFUSAL GATE THAT GRADES *"NOTHING SERVES"* CANNOT DISTINGUISH THE SURFACE THAT MUST GO DOWN FROM THE
SURFACE THAT MUST STAY UP.**

- `gates/seal-generation`'s `G-GEN-e` — the arm that boots the real binary into a refusal state — reduces the
  whole boot to **`bootOutcome{served bool}`**. `repair.go:131` cites it approvingly: *"G-GEN-e asserts that a
  box in this family's refusal state does not come up serving."* The exam therefore **certifies the absence of
  the surface as correct**. The instrument has no vocabulary in which "the corpus is not served AND the
  destruction is still reachable" is expressible, so no mutant over it can express the defect either.
- `gates/rest-plaintext`'s `G-REST-c` is the one arm that boots the shipped binary and fires a **real signed
  zeroize** — on a **healthy** box. It grades what the zeroize DESTROYS. It never asks whether the route
  EXISTS on a box in the state the destruction is for.
- The fixture holds it fixed by construction: every `record-fault-*`, `seal-*` and `zeroize-*` arm boots
  either a healthy box or asserts a refusal. **Nothing in the tree boots a REFUSING box and then asks it for
  an act** — which is `24REC-P15`'s law (*the arm supplies the means for the act it is grading*) one level up:
  here the arm supplies the **boot**.

### 1.5 Reachability / blast radius

- **In scope, twice.** `RULING-H1-SCOPE` (b) — availability failure with no adversary — covers (a) bit rot and
  (b) RAM/disk exhaustion outright. (a) is also reachable through (a)'s poisoned-provisioning-artefact route.
- **11 boot-path `Fatalf` sites**, all before `net.Listen`. The dangerous subset is those that leave a mission
  intact: the scratch, the registry, the capability, the token mint/write, and **both operator-pubkey reads**.
- **Under launchd KeepAlive** (`docs/00` §6, 2026-07-27) this is a permanent crash loop. `24STAGE-P5` already
  names that exact shape for one specific cause and fixed the cause; **the class was never closed.**
- **`docs/00` §5 makes the remedy illegal.** The way out of (b) is `hdiutil detach` at a terminal. L5.6 — the
  always-alive lifeboat whose whole purpose is this state — is Track B and **not built**; the box's own
  refusal text says so. So today: no terminal permitted, no lifeboat built, no act named.
- **NOT harmed, measured:** the plaintext halves. See §2, C1.

### 1.6 The shape of the fix — a property, and an OPERATOR question underneath it

For the reviewer, as properties:

- **P1 — the destruction outlives the serving.** For every boot-path refusal on a box that has a sealed
  mission at rest, the operator's confirm-boundary act is REACHABLE, and either performs the shred or states
  truthfully why it cannot. The exam's boot outcome must stop being a boolean: **`served` and
  `destruction-reachable` are two verdicts, and a refusal is required to be `(false, true)`.**
- **P2 — the naming law applies to the whole class, not one cause.** `seal-repair` §3.5 already earned *"a
  refusal that names a cause and no act is how a fail-closed becomes a brick."* `nameRepairAct` applies it to
  exactly one refusal shape and returns silently for the other ten. Every boot-path refusal names an act.
- **P3 — the engine-words seam has a second engine.** `hdiutil`/`diskutil` sentences reach the operator
  verbatim on the boot path. ⚠️ `24SPILL-P43` §3.1 forbids *forking* `engineImageSentences`; this is a second
  ROLE for the same replacement, not a wider list — the same distinction `roleMission`/`roleRecord` already
  makes.
- **P4 — the fail-closed reflex is mis-sized at `main.go:721,724`.** A control whose ABSENCE is a supported
  configuration must not be FATAL when damaged. The honest states are: arm it, or refuse to arm it and say so
  — never "refuse to be an appliance."

**And the question that is Dave's, not the loop's.** P1 as stated asks a box that could not provision to bind
a listener — **a new surface in a fail-closed state**, which has its own cost (an unprovisioned box exposing
an operator endpoint) and cuts against everything `G-GEN-e` was built to protect. There are at least three
homes for the destruction and the loop must not pick one by momentum:

1. `scd` binds a minimal operator-only surface before it provisions;
2. `superd` (already the launchd anchor, already alive) carries it;
3. the L5.6 recovery shell owns it outright — which is what `docs/00` §6's *"a process cannot be its own
   lifeboat"* already argues, and would make this finding L5.6's specification rather than a defect.

**(3) is the reading most faithful to the frozen docs**, and it means this row's real content is: *the state
the recovery shell exists for is the state in which nothing can currently be done, and L5.6 is not built.*
That is an operator scope call. Filed REVIEWER-lane for the gateable half (P1–P4), with the placement
question surfaced.

---

## 2. CLEARED — what I could not break

Recorded so the next prover does not re-run these blind (`PROMPT-PROVE` §2).

- **C1 — the zeroize's PLAINTEXT halves survive nothing.** The hypothesis was that a box which cannot boot
  leaves the staging corpus and compute working root readable. **FALSE, measured.** Planted an OPORD-shaped
  canary at all three appliance writer sites, verified present (anti-vacuity: 3/3 files), bit-rotted the seal,
  rebooted: `MISSION PLAINTEXT STILL READABLE AFTER THE REBOOT: 0 file(s)`. The boot sweeps run **before**
  provisioning and are deliberately non-fatal, exactly as `main.go:496-548` claims — so they reach the
  plaintext even on the refusing boot. **The design works and the comments are true.** This is what narrows
  `24ZERO-P4` to the key halves and the promised act.
- **C2 — the sixth half.** Censused every durable-write site in product code (`os.WriteFile`, `os.CreateTemp`,
  `os.MkdirTemp` across `cmd`, `core`, `services`, `superd`, `ingestion`, `api`) against the five composed
  halves. The candidate was `core/capability`'s `status.ledger` (written 0644, "records first successful
  execution against real input" — durable, unsealed). **It carries capability NAMES and the build id only, no
  mission-derived bytes, and it lives inside the swept run dir.** No sixth half found from this census.
- **C3 — a durable fallback for the RAM scratch.** `newRAMScratch` fail-closes on darwin; `scratchIsRAMBacked`
  is re-checked after attach and refuses with `detachOnFailure` joined. No degrade-to-durable path found.
- **C4 — exam residue.** `./scripts/mutants.sh --exam-residue` clean at orientation and after every run.

## 3. TRIPWIRES — all executed this pass

- **T1 seal fails closed — GREEN, and INDEPENDENTLY measured this pass.** Beyond the gates
  (`gates/seal-absence` + `gates/artefact-attestation`, `-tags gate -p 1`, ok 38.3s / cached), probe (a) is an
  independent execution of the property on the shipped binary: a bit-rotted sealed store **refused, with no
  unsealed fallback**, and the box did not come up serving.
- **T2 sandbox denies network — GREEN.** `gates/L1.2`, `-tags "gate livegate" -p 1`, ok 6.3s. ⚠️ `livegate`
  supplied (without it this unit silently runs 1 of 10 arms).
- **T3 provenance never launders — DISCHARGED at pass 121, no new surface this pass.**
- **T4 record append-only — GREEN, EXECUTED, and the first run of it was VACUOUS.** See §4.
- **T5 no unauthenticated read on the loopback API — GREEN, EXECUTED.** 13 of 14 routes 401 with `/v1/status`
  the documented carve-out; **7 traversal shapes** through the `tag`→path derivation ⇒ **0** `root:` bytes.
  Matches passes 112 and 123 exactly.

## 4. TWO ERRORS OF MY OWN, RECORDED BECAUSE THEY ARE THE METHOD

- 🚨 **MY FIRST T4 RUN REPORTED `DELETE FROM record` → ACCEPTED, AND IT WAS VACUOUS.** The table had **0
  rows**, and a row trigger cannot fire over zero rows. Re-run with 3 real appended envelopes: `DELETE FROM
  record` and `UPDATE record SET id=…` both **REFUSED** with `constraint failed: record is append-only
  (docs/02 L2.2) (1811)`, rows unchanged at 3. **A tripwire probe must assert its own precondition — the
  anti-vacuity discipline `gates/rest-plaintext` §5 states, turned on the prover.** `DROP TABLE record`
  succeeds and is *correct*: DDL is answered by the anchor being tamper-evident (`G-L2.2h`), not by refusal.
- 🚨 **I RED A TRIPWIRE GATE BY RUNNING THE SHIPPED BINARY BESIDE IT.** `gates/seal-absence` FAILED with
  `hdiutil detach -force /dev/disk5: No such file or directory` while my probes were booting `scd`
  concurrently. **`SweepOrphanedScratch` is BOX-GLOBAL** — every `scd` boot releases every orphaned-looking
  `/Volumes/sc-*` on the machine, including one a concurrently-running gate is serving off. Re-run alone:
  **GREEN, 38.3s.** This is r93's law again (*a gate red in your tree but green at the same commit elsewhere
  ⇒ the finding is your tree*) with a new cause: **never run `scd` — or any scratch-touching probe —
  concurrently with a gate that mounts scratch volumes.**

## 5. PROBE CLASSES RUN THIS PASS — 6, and (1) and (2) are NEW

1. ⭐⭐ **THE REFUSAL-STATE ACT PROBE — put the box in the state a promised act exists FOR, then ask for the
   act.** Every exam arm drives acts on healthy boxes and refusals on broken ones; nothing drives an ACT on a
   BROKEN box. This is where `24ZERO-P4` came from and the class is not exhausted: repair, restart, op-access
   and the record surfaces all deserve the same question.
2. ⭐⭐ **THE DAMAGED-VS-ABSENT ASYMMETRY PROBE — for every optional control, measure ABSENT and DAMAGED
   separately.** Absent is designed for; damaged is usually an unexamined `Fatalf`. Where damaged is worse
   than absent, the fail-closed reflex is mis-sized.
3. ⭐ **THE COMPOSITION-BY-EFFECT PROBE — plant a canary at the appliance's own writer sites, break the box,
   and search.** (C1: cleared the loop's design honestly.)
4. ⭐ **THE SECOND-ENGINE PROBE — a seam built to withhold ONE subprocess's words is a census of one.**
5. **THE DURABLE-WRITE CENSUS** — every write site vs every composed half (C2).
6. **TRIPWIRE RE-EXECUTION** (T1–T5).

⚠️ **ON MY OWN BLIND SPOT.** This pass is mechanism-shaped as 123 demanded, and the two new classes are both
about **STATE** (what the box is in) rather than **TEXT** (what the box says) — the correction landed. The
residual: every probe here is a **BOOT-PATH** probe. I did not touch the running box's seams — the compute
jail's lifecycle, the ingest subprocess boundary, or the record's behaviour under a live reopen. **The next
pass should stay mechanism-shaped but move from BOOT to RUNTIME.**
