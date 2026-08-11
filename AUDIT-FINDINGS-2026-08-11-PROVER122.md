# AUDIT FINDINGS — PROVER PASS 122 — 2026-08-11

**HEAD audited:** `09434bc7`. **Unit accepted since the last prover pass (`f8c008cb`):**
`gates/record-fault-retraction` (`24REC-P13`, ACCEPTED 8/8 at `8fd87ae0`).

**Orientation:** `./scripts/mutants.sh --exam-residue` → **clean, rc=0, no output**. `main` is not parked on an
applied mutant. All probing done in a disposable copy at `/tmp/prov122`; the live tree carries only this file
and one `OPEN-FINDINGS.md` row.

**FILED: `24REC-P15` (MED · REVIEWER lane, gate first — with a named OPERATOR sub-question).**

---

## 1. THE PROPERTY CLAIMED

`gates/record-fault-retraction/CONTRACT.md` §1:

> **EVERY ACT THE APPLIANCE NAMES AS A REMEDY FOR A STATE IT HAS PUBLISHED MUST BE AN ACT THAT ACTUALLY
> RETRACTS THAT STATE — AND AT EVERY CHANNEL WHERE IT NAMES ONE, IT MUST NAME AT LEAST ONE THAT DOES AND
> THAT DOES NOT DESTROY THE MISSION.**

`24REC-P13`'s fix (`1837becb`) rewrote both channels to name a **mandatory two-act sequence**:

> *"WHAT ENDS THIS: restore the record, and then RESTART the appliance — **both acts, in that order**."*
> — `cmd/scd/main.go:372` (`recordBacked`'s 503) and `cmd/scd/main.go:208` (`publishRecordFault`'s log line)

`G-RTR-b` drives that sequence end to end through the shipped binary and measures it working. **It does.**
The sequence is real and the arm is honest about what it performs.

## 2. THE EFFECT MEASURED

**The arm performs step 1 on the operator's behalf, using a capability the operator does not have and a value
only the arm possesses.** `gates/record-fault-retraction/harness_test.go:248-251`:

```go
// rtrRestoreTheRecord IS THE FIRST ACT THE APPLIANCE'S OWN SENTENCE NAMES, performed the way an operator with
// no terminal would have to perform it: the damaged cell is put back to the value THIS PACKAGE measured
// before the damage, against the RUNNING box.
func rtrRestoreTheRecord(t *testing.T, b *rtrBox) {
	rtrExec(t, b.storePath, "restoring the record",
		fmt.Sprintf(`UPDATE record_anchor SET count = %d WHERE id = 0`, b.anchorCount))
```

That comment is the load-bearing claim of the whole arm, and it is **false in both halves**:

1. **A raw `UPDATE` against `store.db` IS a terminal.** It is the exact act `docs/00` §5 forbids.
2. **`b.anchorCount` is the value the harness captured BEFORE it did the damage** (`harness_test.go:152-154`,
   `rtrSeed` at `:195-201`). No operator has it. The third state is *precisely* the state in which that cell
   is unreadable, so it cannot be recovered from the store by reading it.

**MEASURED — my probe removes exactly that one capability and re-runs the operator's remaining options.**
Shipped binary (`go build ./cmd/scd`, no `-tags gate`), real daemon, real per-run token, record seeded through
the product's own writer and asserted attesting first, then one `UPDATE` on a quiescent file (no adversary, no
key, no DDL — `RULING-H1-SCOPE-2026-08-10` clause (b) by name):

```
P122 CONTROL-1: undamaged /v1/transparency => 200
P122 STATE: third state reached, /v1/transparency => 503
P122 503-CHANNEL names acts: [restore the record  restart the appliance  re-provision the mission]
P122 503 body carries an SC-REPAIR-ACT line: false
P122 LOG-CHANNEL carries an SC-REPAIR-ACT line: false
P122 SURFACE GET /v1/status         => 200
P122 SURFACE GET /v1/wire           => 200
P122 SURFACE GET /v1/roster         => 200
P122 SURFACE GET /v1/library        => 200
P122 SURFACE GET /v1/worthalook     => 503
P122 SURFACE GET /v1/transparency   => 503
P122 ACT[restart alone, record untouched]: /v1/transparency => 503 (polled 8s)
P122 CONTROL-2[harness restore + restart]: /v1/transparency => 200

===== P122 RESULT =====
restart alone (the only act an operator with no terminal can perform): 503
harness raw-SQL restore + restart (G-RTR-b's graded sequence):         200
=======================
```

**`G-RTR-b`'s green is bought entirely by the harness's raw SQL.** Take that one statement away — which is
what the field is — and the sequence the appliance prints collapses to `restart alone`, which the appliance's
own new sentence correctly predicts *"arrives at the same refusal"*, and which I measured at **503, polled 8s**.

### 2.1 THE CENSUS: THERE IS NO MEANS, ANYWHERE

*"Restore the record"* is now the **mandatory first step** of the only non-destructive remedy the box names.
Every channel by which an operator could perform it, enumerated and checked:

| candidate means | result |
|---|---|
| **HTTP route** | 14 routes exist (`cmd/scd/main.go`). None writes `record_anchor`. Measured above: the operator's whole surface in this state is 4×200 / 2×503 and offers nothing. |
| **A `scd` flag** | 9 flags. The only repair flag is `-repair-mission-commitment` (`cmd/scd/main.go:396`), which republishes a **sealed store's commitment artefact** — a different artefact, a different fault, and it does not touch the record. |
| **A backup to restore from** | `grep -rniE '\-\-backup\|"backup"\|func .*Backup'` over `cmd services scripts app` → **nothing**. There is no backup or export facility in the product. `cmd/scd/repair.go:7-9` has already ruled on this shape for the sibling fault: *"put the companion back from the backup you restored from"* is an act *"which the two routine routes into this state do not have"*. |
| **The L5.6 recovery shell** | It **is** built (`superConductorRecovery/Recovery.swift`) and its Repair button is a **stub**: `Recovery.swift:63-64` → `lastAction = "Repair — stub. Needs a working router to diagnose (owed)."` Restart is a stub too (`:66-67`). |
| **An `SC-REPAIR-ACT:` line** | The product's own frozen shape for a runnable operator act (`gates/seal-repair/CONTRACT.md` §3.5). **Measured absent from both channels.** There is exactly ONE emitter in the product (`cmd/scd/repair.go:75`) and it fires only for the sealed-commitment refusal. |

**So the operator's performable-and-effective-and-non-destructive set is EMPTY**, and this composes with the
two prior passes to close the set over all three named acts:

| named act | performable by an operator? | retracts? |
|---|---|---|
| **restore the record** | **NO — no means exists** (this pass, censused above) | n/a alone (prover 120: still 503) |
| **restart the appliance** | yes (superd KeepAlive respawn; physical power-cycle) | **NO alone — 503, this pass, measured** |
| **re-provision the mission** | yes | **NO — prover 121 measured it retracts nothing on either member**, and it is destructive |

**One unprivileged write to one cell, no adversary, and the appliance is unrecoverable by any act it names
through any surface an operator has.** The exam that grades exactly this property is GREEN 8/8.

### 2.2 THE FIX MADE THE MEANS PROBLEM STRICTLY WORSE — AND THAT IS NEW

This is not the pre-existing gap re-described. Before `1837becb` the sentence was a **disjunction**:
*"Restore the record **or** re-provision the mission."* An operator with no means to restore had a second
branch to take. The fix replaced it with a **conjunction in a fixed order** — *"both acts, in that order"* —
and then explicitly **demoted the one act the operator can actually perform**:

> *"If the record cannot be put back, re-provision the mission — that discards what this mission has stored,
> so it is the way back only when there is no record left to restore."*

In `24REC-P11`'s third state there **is** a record left to restore; it merely cannot be read. So the sentence
now (a) makes an act with no means **mandatory and first**, and (b) tells the operator that the only act they
can perform is **not for their case**. It steers them away from their sole option, into an act no surface on
the box can execute. That direction of travel is the finding, and no arm in the tree observes it.

## 3. WHY THE GATE AND ITS EIGHT MUTANTS BOTH MISSED IT (`docs/06` §0)

⭐⭐ **THE ARM SUPPLIES THE MEANS FOR THE ACT IT IS GRADING, SO IT CANNOT SEE THAT THE ACT HAS NO MEANS.**

This is structural and it is forced by `CONTRACT.md` §3, which is otherwise good reasoning:

> *"AN ACT IS JUDGED AGAINST A BOX WHOSE CAUSE HAS ALREADY BEEN REMOVED, and that is deliberate: no act can
> honestly retract a state whose cause is still present … So the graded quantity is **what the act adds
> beyond removing the cause** — and for "restore the record" the act **IS** the removal."*

Because the restore *is* the cause-removal, §3 requires the harness to perform it as fixture setup. The act
therefore enters the arm **as a capability of the test package**, never as a question about the product. The
`drivable` flag records only *"this unit can perform the act end to end"* (`harness_test.go:43-45`) — a fact
about the **instrument**, which the arm then reads as a fact about the **operator**. `restore the record`
carries `drivable: true` (`:70`) on the strength of the harness's SQL.

**No mutant could have caught it.** All eight mutate the product or the table and ask whether the arm reds.
The defect is that a *green* arm's step 1 is unreachable in the field — a property of the **fixture**, and a
mutant pass by construction holds the fixture fixed. This is `24REC-P14`'s law one turn further on: there,
*an arm can grade a subset of the set its own §1 quantifies over*; here, **an arm can supply the missing
capability that its own §1 is about.**

The receptacle came close and stopped at the wrong boundary. §8.1 declares the ceiling for
`re-provision` — *undrivable, so not credited* — and `re-provision`'s undrivability was **environmental** (a
staging dir). Nobody asked the same question of the act marked `drivable: true`, where the answer is
different in kind: **the restore is undrivable BY THE OPERATOR, permanently, because the product implements
no such act.** `harness_test.go:50` even writes *"THE FINDING IS THAT `restore the record` HAS NONE"* — but
that sentence is about a **clearing seam**, not about a **means**, and the two were never distinguished. The
builder's unfiled HOLE 2 (`REPORT-24REC-P13`) reached for this and recorded it as a maybe; this pass measures
it and closes the census.

## 4. REACHABILITY / BLAST RADIUS

- **Reachability: one `UPDATE` on one cell of a quiescent file.** No adversary, no key, no live box, no DDL,
  no race. `record_anchor` carries **no append-only trigger** (`CONTRACT.md` §6, confirmed by T4 below: the
  `record` table refuses raw DML with 1811, the **anchor does not**). The same state is reachable with no
  actor at all — `RULING-H1-SCOPE-2026-08-10` (b)'s availability class: a partial write, a bit flip, or a
  full disk landing on that page.
- **Blast radius: `recordBacked`'s five surfaces** — `/v1/transparency`, `/v1/worthalook` and the three verbs
  (`ask`, `report`, `compute`) — i.e. **everything the appliance is for**, permanently, with no operator act
  available. `/v1/status`, `/v1/wire`, `/v1/roster`, `/v1/library` stay 200 (measured), so the box looks
  alive and answers nothing that matters.
- **`docs/00` breach, verbatim from the file** (§5, line 92-93):
  > *"**Corollary, and it is a hard rule:** no terminal, ever. Not in the recovery UI, **not in an error
  > message**, not as a stack trace leaking through a failure path."*

  The 503 body **is** an error message, and step 1 of its instruction requires a terminal.
- **It touches a frozen v1.0 completion criterion** (`docs/00` §6, row 2026-07-27, *"verbatim the final UAT
  script"*):
  > *"an operator can provision, go dark, ask, report, compute, review the library, engage op-access,
  > **recover**, and zeroize — **touching nothing but the UI**. Any step that needs a terminal fails §5's own
  > rule."*

  For this fault class, `recover` cannot be done by UI at all. **That is the OPERATOR sub-question in §5.**

## 5. THE SHAPE OF THE FIX — A PROPERTY, NOT CODE

**For the reviewer to gate.** The property, stated so it binds the class and not this sentence:

> **AN ACT THE APPLIANCE NAMES AS A REMEDY MUST BE AN ACT THE OPERATOR CAN PERFORM TOUCHING NOTHING BUT THE
> UI — OR IT MUST CARRY, ON THE CHANNEL THAT NAMES IT, A COMPLETE NON-INTERACTIVE MACHINE-READABLE ACT LINE
> THAT A UI BUTTON CAN EXECUTE UNCHANGED. AN ACT WITH NEITHER MUST NOT BE NAMED.**

⭐ **The product has already ratified this exact reconciliation for the sibling fault, and it should not be
re-litigated here** — `cmd/scd/repair.go:14-18`:

> *"WHY THE ACT IS A COMMAND LINE AND NOT A PROMPT. `docs/00` §5 is "no terminal, ever" and `docs/02` L5.6's
> recovery shell (Repair / Restart / Zeroize) is Track B and not built. `gates/seal-repair/CONTRACT.md` §3.5
> freezes the shape that works in both worlds: exactly one machine-readable line carrying a complete,
> absolute, non-interactive command. An operator can run it at the box today; an L5.6 Repair button can
> execute it unchanged tomorrow, which is why it is a command and not a sentence."*

So `24SPILL-P29` is not merely an analogy — it is the **precedent with a gate already on it**. This finding is
that the record fault deviates from a pattern the project has already built, gated and accepted for the fault
one artefact over.

**Two admissible discharges, and the choice is not the prover's:**

**(a) Make the act exist.** A repair act for the anchor, named on both channels as an `SC-REPAIR-ACT:` line.
⚠️ **READ, NOT RUN — the builder must establish this, it must not be assumed from this file.** The structural
reason to think it is constructible: `record_chain.go:524` authenticates the anchor as
`hmac.Equal(mac, s.anchorMAC(count, tailHash))` — the MAC covers `(count, tail_hash)`, and in the third state
`tail_hash` and `mac` are **undamaged** (only `count`'s stored type was broken). `verifyRecord` already
re-derives `count` by walking the chain (`record_chain.go:918`). So a candidate count can be **authenticated
against material the box already holds**, which means such a repair *invents nothing* and *launders nothing*:
a genuine wipe or tail-truncation yields a count whose MAC does **not** match, so the act refuses — the same
discrimination `RepairableCommitment` performs to refuse the rollback case (`repair.go:26-30`). This is a
hypothesis with a mechanism, not a measurement.

**(b) Stop naming it.** If no such act can be built, then *"restore the record"* must not appear, and §1's
*"at least one that does and does not destroy the mission"* becomes **unsatisfiable for this fault class**
without touching the latch — which escalates directly to `24REC-Q1` and §8.4's *"product decision nobody has
ratified"*. **That escalation is the honest outcome of (b) and must not be quietly avoided by taking (a) on
the assumption that (a) works.**

⚠️ **A GATE ON THIS MUST NOT KEY ON THE `SC-REPAIR-ACT:` MARKER ALONE.** A marker is a proxy; the effect is
that following the line gets the operator served. The precedent for the honest instrument is this unit's own
`G-RTR-b` — **execute the act line as printed, then re-read the surface.** A gate that greps for the marker
would be satisfied by a line that runs nothing, which is `114`'s law wearing a new hat.

## 6. RECORDED — WHAT I COULD NOT BREAK

Honest negatives, so the next prover does not re-run them blind:

- **C1 — `G-RTR-b` is not measuring its fixture.** Its §3 control is real: I reproduced CONTROL-1 (undamaged
  ⇒ 200) and CONTROL-2 (restore + restart ⇒ 200). The sequence genuinely works when step 1 is performed. The
  arm's measurement is sound; its *interpretation* of `drivable` is the defect.
- **C2 — the fix is not a wording-only patch.** Both channels really were corrected in one commit, and
  `G-RTR-a`'s derived-seam census is honest. `24REC-P13`'s own property (the named sequence retracts) holds.
- **C3 — restart is genuinely reachable in the field.** I initially suspected the *restart* was the
  unperformable act, and it is not: `packaging/launchagents/com.superconductor.superd.plist` carries
  `KeepAlive`+`RunAtLoad` with `SUPERD_RUN_DIR`/`SUPERD_TARGET_CMD` injected at registration, so a killed
  `scd` is respawned over the same run dir, and a physical power-cycle is always available. **Restart has a
  means; only the restore does not.** Recorded because it is the wrong turning I actually took.
- **C4 — the dev-path restart is destructive, but that is NOT the field path and I am not filing it.**
  `run.sh` puts the store at `${root}/.run/store.db` and `run-stop.sh` ends `rm -rf "${root}/.run"`; there is
  no `run-start` script, and `run.sh` step 0 also `rm -rf`s `.run`. So a developer "restart" destroys the
  mission the sentence promises it preserves. It is out of scope as a *product* finding because the field
  restart is superd's (C3) — but if any operator-facing procedure ever documents `run-stop.sh` as
  *"restart the appliance"*, §4's table cell `restart | destroys the mission | no` becomes false. Flagged,
  not filed.
- **C5 — no unauthenticated read anywhere on the loopback API, and the traversal template is closed** (T5
  below).

## 7. TRIPWIRES — §3, EXECUTED THIS PASS

| # | property | verdict |
|---|---|---|
| **T1** | the seal fails closed | ✅ **RUN** — `go test -tags gate -p 1 ./gates/sealed-exit-seam/` ⇒ `ok 84.656s` |
| **T2** | the sandbox denies network | ⚠️ **unreachable-by-prover** — needs `-tags livegate` on real hardware. Last genuinely proven: pass 117. Carried **two** passes now (121, 122) — approaching the staleness that is itself a finding. |
| **T3** | provenance never launders | ✅ carried — **discharged by execution at prover 121, both halves**, over this same HEAD's product code. Not re-run. |
| **T4** | the record is append-only | ✅ **RUN, 4/4 refused** — raw DML from a second connection, no product code in the way:<br>`UPDATE record SET data = X'6465616462656566' WHERE seq = 1` ⇒ **1811** `record is append-only (docs/02 L2.2)`<br>`DELETE FROM record WHERE seq = 1` ⇒ **1811**<br>`UPDATE record SET seq = 99 WHERE seq = 1` ⇒ **1811**<br>`DELETE FROM record` ⇒ **1811**<br>⚠️ **and the contrast IS this finding's reachability:** the same raw channel writes `record_anchor` freely. |
| **T5** | no unauthenticated file read on the loopback API | ✅ **RUN** — no-token GET ⇒ **401** on all of `/v1/transparency`, `/v1/library`, `/v1/worthalook`, `/v1/roster`, `/v1/wire`, `/v1/operator/zeroize`, `/v1/provision/ingest`. Traversal (`24SEC-1`'s template): `/v1/library/../../../../etc/passwd` ⇒ **404**, `/v1/transparency/%2e%2e%2f%2e%2e%2fetc%2fpasswd` ⇒ **404**, `leaked_passwd=false` both. |

## 8. PROBE CLASSES RUN THIS PASS

Logged per §2, so a future drop in coverage is visible rather than silent.

1. **REMOVE THE HARNESS'S CAPABILITY AND RE-RUN THE OPERATOR'S OPTIONS.** ⭐ *New class, and the one that
   found it.* Take the graded sequence, delete the step the test package performs for the product, and drive
   what is left. Generalises: **for any arm that performs a setup act which is ALSO a named product act, ask
   who performs it in the field.**
2. **CENSUS THE MEANS, NOT THE MECHANISM.** For every act a product names, enumerate every channel by which
   the named party could perform it (route, flag, script, UI button, printed command) and check each. The
   `24REC` arc has censused detectors, publishers, readers and clearing seams — never **means**.
3. **DIFF THE FIX'S DIRECTION.** Compare the pre-fix and post-fix sentence as *instructions*: disjunction ⇒
   conjunction, optional ⇒ mandatory, peer ⇒ demoted. A fix can satisfy its gate and worsen the property the
   gate is a proxy for.
4. **CHECK THE ARM'S OWN LOAD-BEARING COMMENT AS A CLAIM.** `"performed the way an operator with no terminal
   would have to perform it"` is a `#nosec`-shaped assertion — an annotation claiming a property the code
   does not have. This project's oldest law, applied to `gates/` instead of to product code.
5. **FIND THE RATIFIED PRECEDENT AND MEASURE THE DEVIATION.** When a fault class has a sibling that was
   solved, gated and accepted (`24SPILL-P29` / `SC-REPAIR-ACT:`), the finding is not "this could be better"
   but "this deviates from a pattern already built and gated one artefact over."
6. **FIELD-CONFIG vs HARNESS-CONFIG.** Read the launchd/packaging path, not just the test path, before
   claiming an operational act is or is not available (this is what produced C3 and C4).
7. **TRIPWIRES BY EXECUTION** — T1, T4, T5 driven; T3 carried with its provenance; T2 marked unreachable.

## 9. WHAT I DID NOT DO

- **No `§4b` intent pass this round.** I re-read `docs/00` §5 and the §6 completion row **from the file** (not
  memory) because the finding rests on them, and they say what I have quoted. A full intent pass over the
  `24REC` arc's nine rounds is owed and is not this pass — but §5's OPERATOR sub-question is the piece of it
  that this finding forces, so it is filed rather than deferred.
- **I did not execute the repair hypothesised in §5(a).** It is marked READ, not RUN, throughout.
- **Probes torn down.** `/tmp/prov122` is disposable; the two probe files
  (`zz_prover122_probe_test.go`, `zz_prover122_tripwire_test.go`) exist only there and are not committed. The
  live tree carries this file and one `OPEN-FINDINGS.md` row.
