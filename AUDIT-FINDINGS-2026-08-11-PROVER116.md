# PROVER PASS 116 — the consumer half of T3, driven at last

**HEAD:** `15d7601a` · **Date:** 2026-08-11 · **Workspace:** `/tmp/scP116` (disposable copy; live tree
carries only this file and the `AUDIT-LOG.md` line)

**Orientation:** `./scripts/mutants.sh --exam-residue` → clean. `git status` → clean. No unit ACCEPTED in the
delta since pass 115 (the delta is the b85 dry-pass REPORT/TODO and two P48 probe commits), so there is no §1
unit queue this pass. **The pass was led by the stale tripwire**, which is what the standing state asked for:
*T3's storage-read/consumer half has never been closed by any pass — lead the next pass with it.*

---

## §0 THE HEADLINE

⭐ **T3'S CONSUMER HALF IS EXECUTED AND IT HOLDS — AND THE STRONGEST LAUNDERING VECTOR IS CLOSED BY
CONSTRUCTION, NOT BY A CHECK.** A stored envelope can never re-enter the citable set: `retrieveKnown`
(`cmd/scd/verbs.go:411`) builds `known` from **corpus chunks only**, so no prior answer — whatever tier or
class it claims — can be cited as a source in a later answer. There is no code path to disable; the record
and the citable set are different stores. That is the tier-promotion route the tripwire exists for, and it is
absent by design rather than guarded by a predicate someone can delete.

🚨 **AND THE ONE REAL GAP I FOUND IS OUT OF SCOPE, WHICH IS A RESULT AND NOT A NEAR-MISS.** The read path
takes **structural** custody (`takeRecordCustodyAtRead` → corpus *inventory* custody, `24SPILL-P35`) and
**never re-walks the chain**. So a row that arrives *after* boot with no subsequent write is served. I
measured that end-to-end. But the actor required is the writer of the mission's **live decrypted RAM
scratch**, which `24INTENT-Q6` / `RULING-H1-SCOPE-2026-08-10` puts explicitly **OUT of scope**. I then tried
to reach the identical gap through the ruling's **in-scope (b) — bit rot, no adversary — and FAILED.** That
failure is the finding-shaped thing this pass produces, and it is a negative: **the defence holds on the
reach that is in scope.**

**NO OPEN FINDING IS FILED THIS PASS.** Stated as §4 requires: that is a claim about the probes below, not
about the code.

---

## §1 WHAT WAS MEASURED

### (a) The forged row IS served by the read path — MEASURED, on a KEYED store

The vector is the one `services/knowledge/store.go:268` documents about itself: *"THE TRIGGERS REFUSE UPDATE
AND DELETE AND DO NOT REFUSE INSERT … chainRow is an UNKEYED SHA-256 over public columns, so the forger
chains competently with no secret."* The forgery below uses a **second connection** and **my own
reimplementation of `chainRow`**, deliberately not the package's function — so the "no secret needed" claim
is measured, not quoted.

Store keyed with a mission key the forger does not have (`InstallAnchorKey`), two honest `unattested` rows:

```
CONTROL: honest record = 2 envelopes
CONTROL  id=honest-2 class=ungrounded tier=unattested
CONTROL  id=honest-1 class=ungrounded tier=unattested
CONTROL: VerifyRecord = nil (honest)
FORGERY: raw INSERT ACCEPTED, rows=1, seq=3, no key, attacker's own SHA-256
RESULT:  Query returned 3 envelopes AFTER the forgery (was 2)
SERVED   id=forged-t1 class=measured tier=T1 body=[{"Citations":["chunk-forged"],...}]
🚨 THE FORGED ROW IS SERVED BY THE CONSUMER'S READ, class=measured, unverified
VerifyRecord AFTER forgery = record verify: WIPE/TRUNCATION — anchor attests 2 row(s) but only 3 present
Append AFTER forgery      = REFUSING to extend an unattested record … (24REC-P6)
```

**The two custodians are the WRITER and the BOOT VERIFIER. The READER has neither.**

### (b) …and it reaches the operator surface — MEASURED through the real handlers

Driving the production `handleTransparency` and `handleWorthALook` over the same forged record:

```
AFTER /v1/transparency  [200]: [{"id":"forged-t1", … "class":"measured",
                                 "producer":{"model":"frontier-large","tier":"T1", …}}, {"id":"honest-1", …}]
AFTER /v1/worth-a-look  [200]: [{"id":"forged-t1","kind":"answer","class":"measured",
                                 "why":"measured answer record, 24001h12m0s old"}, …]
```

⭐ **`/v1/worth-a-look` does not merely pass the forgery through — it RANKS IT FIRST and restates its class in
the appliance's own prose: `"why":"measured answer record"`.** The surface whose entire purpose is to tell an
operator *why* something is worth their attention vouches for the forged class in a sentence. That is a T1
footer on a T3 output in the most literal form the product has.

### (c) BUT the surfaces are wrapped, and on the in-scope reach the wrapper WORKS — MEASURED

(a) and (b) called the handlers **directly**. That was a probe artefact and I caught it: the mux wires both
behind `recordBacked` (`cmd/scd/main.go:240`, `mux` lines 616–617), which refuses them whenever
`recordFault` is set. Re-run through the **wrapped** handler, with the **real** `attestRecord` boot path, and
with the ruling's no-adversary reach — one bit flipped in the provenance field of a quiescent image:

```
ROT landed in store.db while NOTHING held the file open
scd: RECORD DOES NOT ATTEST — the BOOT-TIME verifier walked the append-only record's hash chain … (24REC-P5)
✅ NEXT BOOT CAUGHT IT: recordFault = record verify: row 1 hash mismatch — its contents were edited
   (stored "0a8b137418c3", recomputed "c7a6bf10a8ac")
   served tier="Unattested" (rot VISIBLE)   ← Query DOES surface the rot …
VerifyRecord on the rotted image = row 1 hash mismatch …  ← … and the wrapper refuses the surface over it
```

**Bit rot is caught at the next store-install seam, the fault is published, and both record-serving surfaces
are refused.** The property holds end-to-end on the reach `RULING-H1-SCOPE` (b) puts in scope.

### (d) The rot did NOT surface in-process, and the reason matters

The same rot applied **while the box was serving** changed nothing: served `tier="unattested"`,
`recordFault` nil, `VerifyRecord` nil. Not a defence — **the running process was serving its own cached
pages**, so the write never reached a read. I only know that because I ran (c) as the isolating control; the
in-process result alone is uninterpretable. ⭐ **A NEGATIVE RESULT FROM A LIVE PROCESS IS A CLAIM ABOUT THE
PAGE CACHE UNTIL A QUIESCENT CONTROL SAYS OTHERWISE.**

This is what closes the no-adversary framing: bit rot cannot be *served wrong* mid-flight, because it is
invisible mid-flight; and by the time it is visible, a store-install seam has run and caught it.

---

## §2 WHY I AM NOT FILING THIS

The residual window is real and I want it on the record so the next prover does not re-derive it:

> **A row arriving in `record` after boot, with no subsequent write and no restart, is served as fact by
> `/v1/transparency` and `/v1/worthalook`.**

I am not filing it, for three reasons, in order of weight:

1. **The actor is out of scope.** Reaching it requires writing the live decrypted RAM scratch —
   `24INTENT-Q6`, adjudicated by Dave 2026-08-10, **DO NOT RE-FILE**.
2. **The in-scope reach was attempted and failed** (§1c/§1d). No adversary ⇒ no window.
3. **It is a documented, considered trade-off, not an oversight.** `cmd/scd/main.go:166-181` names the three
   rejected homes and why: per-read verification puts *"an UNBOUNDED chain walk on a surface whose own Query
   is capped at MaxLimit"*. `TODO-24REC-P4-P5-builder.md` §5 holds the reasoning. A prover who files this
   files a decision, not a defect.

⚠️ **What I will say plainly:** `publishRecordFault`'s own comment distinguishes the two detectors as *"the
boot verifier says the trail was already broken when I opened it, the writer says it broke while I was
serving."* **The writer only speaks IF A WRITE HAPPENS.** A read-only interval — precisely what an operator
opening `/v1/transparency` produces — has no writer to speak. The comment reads as though the two detectors
partition the timeline; they do not. That is a **prose** overclaim about coverage, not a code defect, and it
is worth one sentence of correction whenever that file is next touched. Recorded here, not filed.

---

## §3 CLEARED — do not re-run blind

- ✅ **A stored envelope can never be cited as a source in a later answer.** `known` is corpus-only
  (`retrieveKnown`, `cmd/scd/verbs.go:411`). The record→citation promotion route does not exist.
- ✅ **`recordBacked` is wired to both record-serving surfaces AND the three record-extending verbs**
  (`/v1/ask`, `/v1/report`, `/v1/compute`) — verified at the mux, not from the comment.
- ✅ **Bit rot on a quiescent record image is caught at the next store-install seam** and both surfaces
  refuse. MEASURED with a positive control (honest boot attests) either side.
- ✅ **T4 re-proven** (below). ✅ **T1 re-proven** (below).
- ⚠️ **NOT cleared, unreachable by this pass:** whether a poisoned artefact promoted through `ReopenCorpus`
  can supply corpus chunks whose free-text `Provenance` is served verbatim by `/v1/library` — which
  `recordBacked` deliberately does **not** wrap. `Retrieve` validates provenance is **non-empty and nothing
  else** (`store.go:781`). Corpus chunks carry **no class at all**, so the lattice's meet has nothing to meet
  against on the input side and every chunk is implicitly `measured`. This reduces to artefact attestation,
  which is already `H-p114-1`'s open question in front of Dave — **I did not re-open it and I did not
  re-measure it.** Flagged so the next pass knows the edge exists and knows it was seen, not tested.

---

## §4 TRIPWIRES — state at pass 116

- **T1 — the seal fails closed. ✅ EXECUTED AND HELD.** `go test -tags gate ./gates/sealed-exit-seam/` →
  `ok 82.416s`. 13 damaged sealed missions, one per page class; every one refused at `OpenSealed`, honest
  control boots clean.
- **T3 — provenance never launders. ✅ EXECUTED — BOTH HALVES, FIRST TIME.** Generation half re-confirmed;
  **consumer half driven at last** (§1), through the real handlers. Held on every in-scope reach. The
  out-of-scope window is recorded in §2. **This tripwire is no longer the stale one.**
- **T4 — the record is append-only. ✅ EXECUTED AND HELD.** Four raw-SQL mutations at the storage layer,
  bypassing `Append`: `UPDATE data`, `UPDATE row_hash`, `DELETE` one, `DELETE` all — **4 of 4 refused** with
  `constraint failed: record is append-only (docs/02 L2.2) (1811)`, row **byte-identical** after
  (`row_hash 6c3bf03722e6`).
- **T2 — the sandbox denies network. ❌ NOT EXECUTED.** Genuinely proven **one pass ago** at 115, and widened
  there to a nine-shape matrix (tcp×2, udp, dns, http, inbound bind, AF_UNIX in/out of scratch), all denied,
  zero arrivals, unsandboxed control proven to arrive first. Product delta since is empty.
- **T5 — no unauthenticated file read on the loopback API. ❌ NOT EXECUTED.** Genuinely proven **one pass
  ago** at 115 (13/14 routes × {GET,POST} ⇒ 401; 9 traversal shapes authed and unauthed ⇒ `grep -c root:x`
  = 0). Product delta since is empty.

**THE LEDGER, HONESTLY:** the rotation memory warned about has now completed a full turn — 115 discharged T2
and T5 and carried T1/T3/T4; 116 discharges T1, T3 and T4 and carries T2/T5, both **one pass** stale against
an **empty product delta**. Nothing is on a multi-pass carry for the first time in several passes, and **the
three-pass T3 debt is paid.**

---

## §5 PROBE CLASSES RUN — 5, two new

1. ⭐ **NEW — FOLLOW THE VERDICT TO ITS READER, NOT ITS WRITER.** The 24REC arc's own law is *a verdict
   computed is not a verdict published*; this pass asked the next question — *published to whom, and
   consulted on which path?* The write path and the boot path were both thoroughly gated; the **read** path
   was the one nobody had driven, and it is where the whole pass landed.
2. ⭐ **NEW — CARRY THE FINDING TO THE SCOPE RULING AND SEE IF IT SURVIVES.** Having measured the gap, I
   deliberately re-derived its reach against `RULING-H1-SCOPE` and tried to reach it with **no adversary**.
   It did not survive. This is the class that stops a prover filing an adjudicated question a second time.
3. **The isolating control for a negative result** (§1d) — a live-process null result re-run on a quiescent
   image, because otherwise "nothing happened" and "the cache ate it" are indistinguishable.
4. **Raw DML at the storage layer**, bypassing every product call (T4).
5. **The real handler over the real store**, wrapped as the mux wraps it — after first catching myself
   calling the handler **unwrapped**, which would have overstated (a) and (b) considerably.

⚠️ **MY BLIND SPOT THIS PASS, NAMED.** Pass 115 recorded that it ran **no adversarial probe at all**. This
pass over-corrected: it ran **almost nothing but** adversarial probes, and the one no-adversary probe I ran
(bit rot) I ran *only because the scope ruling forced me to*. I did not probe a single availability shape —
full disk, partial write, `ENOSPC` mid-append — against the record path, and `RULING-H1-SCOPE` (b) says that
is half the in-scope surface. **That is the gap the next pass should take.**

⚠️ **A PROBE OF MINE PRODUCED A FALSE CLEAR AND I CAUGHT IT ONLY BY READING THE OUTPUT.** The first forgery
marshalled a claims array where the store expects a marshalled **envelope**; `Query` refused on the unmarshal
and my own probe printed *"the read path DOES consult the anchor — tripwire holds."* It does not. Pass 113's
rule — **prove the oracle fires on the honest fixture before trusting it on the damaged one** — is now two
passes in a row where it was the thing that saved the verdict, and both times it needed applying
**deliberately**.

**§4b (the intent pass): not run.** It was last due at the `RULING-H1-SCOPE` landing and no tier has landed
since. I did re-read `RULING-H1-SCOPE-2026-08-10.md` **from the file** before grading §2, and it decided the
disposition of this pass's only candidate finding — so the anchor was used, not recalled. No drift in myself
to report.
