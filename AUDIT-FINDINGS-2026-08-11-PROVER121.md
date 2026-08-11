# PROVER PASS 121 — out-of-loop falsifier — at `1837becb`

**Base:** pass 120 at `b30625a6`. **Delta:** reviewer `r90` (`6a759f5c`, `818b836a` — six mutants for
`gates/record-fault-readers`, that unit ACCEPTED 6/6, and `gates/record-fault-retraction` authored gate-first
for `24REC-P13`) + builder `b90`/`b91` (`2288945b`, `1837becb` — the `24REC-P13` fix, 48 lines of new prose at
two channels in `cmd/scd/main.go`). **i.e. this pass audits the fix to my own pass-120 finding.**

**Orientation:** `./scripts/mutants.sh --exam-residue` rc=0 and EMPTY, flag verified present in
`scripts/mutants.sh` first, so the empty output is an answer and not a missing flag. Working tree carried only
the untracked `REPORT-24REC-P13-record-fault-retraction.md`. All probing done in a disposable copy at
`/tmp/p121`; the live tree carries only this file and one `OPEN-FINDINGS.md` row.

**Gate state at HEAD, re-executed with `-v` (a bare `ok` can hide "no tests to run"):**
`gates/record-fault-retraction` — `G-RTR-a` PASS, `G-RTR-b` PASS (2.998s). **Both arms genuinely ran.**

---

## 1 FINDING — `24REC-P14` (MED)

> ### THE APPLIANCE NAMES `re-provision the mission` AS THE WAY BACK, AT BOTH CHANNELS, AND IT RETRACTS NOTHING ON EITHER MEMBER OF THE FAULT SET — ON ONE OF THEM IT REPORTS `{"ingested":true}` AND HTTP 200 WHILE STAYING REFUSED

### WHERE

- `cmd/scd/main.go:377-379` — `recordBacked`'s composed 503: *"If the record cannot be put back, re-provision
  the mission — that discards what this mission has stored, so it is the way back only when there is no record
  left to restore."*
- `cmd/scd/main.go:212-214` — `publishRecordFault`'s log line, the same clause on the other channel.
- The mechanism: `services/knowledge/record_chain.go:201` `carryRecord` → `services/knowledge/store.go:252`
  (unsealed reopen) → `cmd/scd/provision_ingest.go:201` `s.attestRecord(r.Context(), newStore)`.

### THE PROPERTY CLAIMED

`gates/record-fault-retraction/CONTRACT.md` §1, verbatim:

> **EVERY ACT THE APPLIANCE NAMES AS A REMEDY FOR A STATE IT HAS PUBLISHED MUST BE AN ACT THAT ACTUALLY
> RETRACTS THAT STATE** — and at every channel where it names one, it must name at least one that does and
> that does not destroy the mission.

`re-provision the mission` is an act the appliance names, at both channels, in the fixed sentence. **The
second half of §1 is satisfied** (restore+restart works, and `G-RTR-b` proves it). **The first half is
violated**, and the unit cannot see it: §8.1 marks `re-provision` `drivable: false`, so the arm neither
credits nor blames it.

### THE EFFECT MEASURED

Shipped binary (`go build ./cmd/scd`), real daemon, real HTTP, real per-run token, real separate ingestion
program (`scripts/ingest.sh` → `python -m ingestion.ingest`) against the resident `nomic-embed-text`. The
fault is reached the way the contract's §3 reaches it: one raw `UPDATE` on a quiescent store file, no DDL, no
key, no adversary.

**CONTROL — the act works on a healthy box** (without this, any failure below is my fixture, not the product):

```
CONTROL [healthy, before] /v1/transparency          => 200
CONTROL [healthy] POST /v1/provision/ingest         => 200  {"ingested":true,"staging":".../staging/corpus.db"}
CONTROL [healthy, after re-provision] /v1/transparency => 200
CONTROL staging corpus_chunk rows = 8
```

**MEMBER 1 — the record CANNOT BE READ** (`UPDATE record_anchor SET count = 'not-a-number'`; `24REC-P11`'s
third state — the exact member whose own 503 says nothing was established either way):

```
[control, healthy]  /v1/transparency => 200
[third state]       /v1/transparency => 503
P2 [re-provision] POST /v1/provision/ingest => 500
P2 BODY: ingest staged but the served store could not be reopened: knowledge: reopen (unsealed):
         carry record: carry record: read source anchor: sql: Scan error on column index 0, name "count":
         this stored cell is not an integer (...)
P2 [after re-provision, polled 8s] /v1/transparency => 503
P2 staging corpus.db exists=true, corpus_chunk rows AFTER = 8   <- the staging corpus WAS promoted
```

**MEMBER 2 — the record IS READ AND DISAGREES** (`UPDATE record_anchor SET count = 99`) — **this is the worse
one**:

```
[control, healthy]  /v1/transparency => 200
[member 2]          /v1/transparency => 503
M2 [re-provision] POST /v1/provision/ingest => 200
M2 BODY: {"ingested":true,"staging":".../staging/corpus.db"}
M2 [after re-provision, polled 8s] /v1/transparency => 503
M2 GET /v1/library => 200, serving the 8 NEW chunks   <- the swap COMMITTED; the corpus was replaced
scd.log: "provision/ingest OK — staging corpus written at ... and served store reopened"
scd.log: "RECORD DOES NOT ATTEST — ..."   x2  (once at boot, once at the ingest swap seam)
```

So on member 2 the appliance, in the same second, logs `provision/ingest OK`, answers the operator's client
**HTTP 200 `{"ingested":true}`**, swaps the served store, replaces the mission's corpus — and goes on
refusing `/v1/transparency` with a 503 whose closing sentence told the operator to do exactly that.

### WHY IT IS STRUCTURAL, NOT A FLAKE

`carryRecord` (`record_chain.go:201`) carries the record **VERBATIM** — rows and out-of-table anchor — so the
reopen reproduces the exact state the fault was published for, and `attestRecord` at the swap seam
re-publishes it. **A corpus re-provision cannot clear a record fault by construction: the record is precisely
what is carried across, and the record is what is broken.** The two members split only on where it fails:

| member | `carryRecord` can read the anchor | ingest returns | swap commits | surface after |
|---|---|---|---|---|
| record UNREADABLE (`24REC-P11`) | no — the unreadable cell is the one it must read | **500** | no | **503** |
| record READ AND DISAGREES | yes — carried verbatim | **200 `{"ingested":true}`** | **yes** | **503** |

And member 1 has a sharper edge: the sentence's own precondition is *"if the record **cannot be put back**"* —
which is the state in which `carryRecord`'s **first act is to read the record it cannot read**. **The remedy
is conditioned on exactly the state that makes it impossible.**

### WHY THE GATE AND ITS MUTANTS BOTH MISS IT (`docs/06` §0)

Not a defect in the unit — a **stated ceiling now shown to be load-bearing**.
`gates/record-fault-retraction/CONTRACT.md` §8.1 says, in the reviewer's own words: *"the prover's own reading
of the code — that the ingest seam genuinely re-runs `attestRecord` — is an argument, not a measurement. So
this unit cannot confirm that `re-provision the mission` retracts, and it does not credit it either way."*
`G-RTR-b` §7 performs *"every act that channel NAMES **which this unit can drive**"*; `re-provision` is
`drivable: false`, so it is skipped, and the channel passes on restore+restart alone. §8.1 closes with the
exact trigger this finding pulls: *"⚠️ If a future fix leans on re-provision as the working remedy, this
ceiling becomes the whole question."* **The fix did not lean on it — it kept naming it.** §1 quantifies over
*every* act named; the arm measures only the drivable subset. ⭐ **THE ARM GRADES A SUBSET OF THE SET ITS OWN
PROPERTY QUANTIFIES OVER, AND THE UNDRIVEN MEMBER IS THE DESTRUCTIVE ONE.**

I could drive it because the ceiling was environmental, not logical: `nomic-embed-text` is resident on this
box, so the real ingestion pipeline runs (the control proves it — 8 chunks, 200).

### REACHABILITY / BLAST RADIUS

No adversary, no key, no live box, no race — `RULING-H1-SCOPE-2026-08-10` clause **(b)**, an availability
failure. One `UPDATE` on a quiescent file; bit rot or a partial write reaches the same cell. The operator has
**no terminal** (`docs/00` §5), so the 503 body is the whole of what they have. Reaching for the last-resort
remedy on member 2 costs them the mission's corpus and returns a success code, and the box is exactly as
refusing as before. The operator-reachable act set on the loopback API is
`/v1/provision/{ingest,refresh,dark}` and `/v1/operator/zeroize`: **ingest is measured above**;
refresh/dark are loadout-manifest swaps that never touch the store or the record (`provision_refresh_dark.go`
— **READ, NOT DRIVEN**, stated as an argument); zeroize destroys the mission outright and is not the act the
sentence names.

### THE SHAPE OF THE FIX — a property, not code

**For the reviewer, not the builder, and it is a CONTRACT question before it is a code question.** §1 already
says what is wrong; what is missing is that the arm's `drivable` flag silently narrows §1's quantifier. The
property to observe:

> **AN ACT THE APPLIANCE NAMES MUST EITHER BE SHOWN TO RETRACT, OR NOT BE NAMED.** A channel may not name an
> act the exam declines to drive — *undrivable* is a fact about the instrument and must not read as a pass for
> the act.

Two admissible discharges, and the choice is not the prover's:
1. **Drive it.** §8.1's ceiling is environmental; `G-RTR-b` can extend to POST `/v1/provision/ingest` with a
   staging dir, over both members. It then reds until (2).
2. **Stop naming it**, or re-word it to what is actually true — that a corpus re-provision does not clear a
   record fault, because the record is carried across.

⚠️ **Whichever is taken, MEMBER 2's `{"ingested":true}` + HTTP 200 over a still-faulting record is a separate
truthfulness question** (`docs/00` §3): the ingest surface reports its own success while `attestRecord`
re-publishes a fault in the same breath. That may belong to `24REC-Q1`'s radius rather than here — flagged,
not filed, because a second row would prejudge the operator's question.

---

## CLEARED THIS PASS — do not re-run blind

- **⭐ `P1` — RESTART ALONE, over a record still damaged: the new sentence is TRUE.** The fix asserts *"a
  restart on its own, over a record still in the state described above, arrives at the same refusal"* —
  and `G-RTR-b` never performs it (it drives restore→restart in the table's order). **MEASURED: 503**, same
  body, and the daemon comes up and serves normally rather than dying at boot. `attestRecord` is not
  `log.Fatalf` and does not refuse the boot (`main.go:233`), so the operator who restarts first still has
  their channel. **This was my leading falsification candidate and it is CLEAR.**
- **The fix's other new factual claims, both measured true**: a repair made underneath a running process is
  not looked at until the next start (member 1: restore ⇒ still 503); the order matters (restore+restart
  ⇒ 200, `G-RTR-b` re-executed).
- **The healthy-box control**: re-provision over an undamaged record leaves the surface at 200 — so the
  failures above are the record state, not the ingest path.
- `refresh`/`dark` never touch the store or record — **READ, NOT DRIVEN.**

## TRIPWIRES — 5/5 EXECUTED GREEN THIS PASS. ⭐ `T3`'s LONG STALENESS IS DISCHARGED.

| | property | verdict | how |
|---|---|---|---|
| **T1** | seal fails closed | ✅ HELD | honest control OPENED; then 4 shapes over a 57 587-byte sealed artefact — 1 flipped byte / truncated to half / all zeros / absent ⇒ **all four REFUSED** (`cipher: message authentication failed`; the absent case refuses on the mission commitment) |
| **T2** | sandbox denies network | ✅ HELD | prover's own listener + **positive control that ARRIVED** (`127.0.0.1:49893`), then `sandbox.NewRunner()` with **real** `Limits{Wall:20s, MaxRSSKB:512Mi, MaxOutput:64Ki}` ⇒ `DENIED: PermissionError [Errno 1] Operation not permitted`, **nothing arrived** |
| **T3** | provenance never launders | ✅ **HELD — EXECUTED, staleness discharged** | a `T3`/`ungrounded` envelope written through the **product's own writer** (no forgery — `24INTENT-Q6` in-scope), read back through the shipped binary: served `class="ungrounded" tier="T3"`; `/v1/worthalook` cites it as `"ungrounded answer record"`; `/v1/library` does **not** contain it (`contains-t3-row=false`) — no promotion on any surface driven |
| **T4** | the record is append-only | ✅ HELD by refusal | `DELETE`/two `UPDATE`s ⇒ `constraint failed: record is append-only (docs/02 L2.2) (1811)`. A forged `INSERT` at seq=99 **is accepted by SQL** and is named by the verifier: `chain break at seq 99 — prev_hash mismatch` |
| **T5** | no unauthenticated read on loopback | ✅ HELD | all 10 endpoints ⇒ **401** with no token; three traversal shapes through a request-derived tag ⇒ 200 with the normal record array, **no `/etc/passwd` content** |

⚠️ **T4's verdict rests on `attestRecord`/`recordFault` gating the surfaces, not on `Store.Query`** — and this
pass's finding is about how that state ENDS, which does not weaken T4 (the box stays refused; that is the
fail-closed direction).

## ⚠️ RECORDED, NOT FILED

- **A doubled wrapper in the error text**: `carry record: carry record: read source anchor: …` — `carryRecord`
  wraps a message a caller has already wrapped (`record_chain.go:201` vs `store.go:252`). Cosmetic, on an
  operator channel; one line to correct whenever that file is next touched. Not worth a row, not worth a
  cycle on its own.
- **My own probe's first T3 run was a FALSE BREAK** and I caught it before believing it: a substring check for
  `"class":"measured"` over the whole `/v1/worthalook` body matched the **honest** row sitting beside the T3
  one. ⭐ **AN ASSERTION OVER A WHOLE RESPONSE IS AN ASSERTION ABOUT ITS FIXTURE TOO** — scoped to the T3 row's
  own object, the tripwire holds. Recorded because it is the exact defect class this role exists to catch in
  others' arms.

## PROBE CLASSES RUN THIS PASS: 6

1. ⭐⭐ **DRIVE THE ACT THE GATE DECLARED UNDRIVABLE.** A `CONTRACT.md` §8 receptacle naming a ceiling is a
   work order for the prover, not a closed question — the ceiling here was *environmental* (a resident
   embedder), and the property it hid was the whole of §1's first half.
2. ⭐ **ENUMERATE THE MEMBERS OF THE STATE, NOT THE STATE.** The fault set has two members and they behave
   *oppositely* at the same seam (500-and-no-swap vs 200-and-swap-committed); one member alone would have
   read as a plumbing failure rather than a class.
3. **Falsify the new prose's own factual assertions, one clause at a time** — the fix added three checkable
   claims; `P1` (restart-alone) was the one nothing grades, and it is TRUE.
4. **Positive control in the same run as the negative** (healthy-box re-provision; unsandboxed dial that
   arrives; honest sealed reopen) — "it refused" and "it never ran" are indistinguishable without one.
5. **Seam probing across a unit boundary** — `cmd/scd`'s remedy sentence × `services/knowledge`'s
   `carryRecord`; owned by neither, gated by neither.
6. **Tripwire re-proof with non-vacuity checks**, including the one stale for many passes (`T3`).

**BLIND SPOT I DID NOT COVER, named so the next pass can see the gap:** I probed the record fault's
*retraction* and nothing about its *radius* (`24REC-Q1`), and I drove no **sealed** mission at all this pass —
every measurement above is on an **unsealed** store. `carryRecord`'s sealed sibling (`sealed_open.go:312`
*"a sealed one re-seals it"*) is a **different** path with the same property, and I did not measure it. If
`24REC-P14` is taken up, the sealed member is the first thing to add.

**§4b intent pass NOT RUN this pass** — no whole tier landed since pass 120 (the delta is one prose fix at two
sites), and `24REC-Q1` remains un-adjudicated in front of Dave; a second intent question would not resolve the
first.
