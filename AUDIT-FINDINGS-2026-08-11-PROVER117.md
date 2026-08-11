# PROVER pass 117 — the availability shapes pass 116 named, against the record path

**HEAD at pass:** `9742797f` · **delta since last prover pass (`15d7601a`):** reviewer r84 (`ec5664b8`,
`6ea44da5`) + builder dry b86 (`258635cc`, `9742797f`) · **date:** 2026-08-11

**Orientation:** `./scripts/mutants.sh --exam-residue` → exit 0, clean (flag verified present in the script, so
the empty output is an answer and not a silent no-op).

**This pass was led by the blind spot pass 116 named in its own §2 log**, verbatim: *"I did not probe a single
availability shape — full disk, partial write, `ENOSPC` mid-append — against the record path, and
`RULING-H1-SCOPE` (b) says that is half the in-scope surface. That is the gap the next pass should take."*
It is taken. One finding, `24REC-P10`, measured end to end through the real handler.

---

## 1. `24REC-P10` — the boot verifier publishes a TAMPER when it merely failed to READ

### 1a. Where

- `cmd/scd/main.go:187` — `attestRecord` publishes on `err != nil`, with no discrimination.
- against `cmd/scd/main.go:134` — `recordEnvelope`, the WRITER, which discriminates with
  `errors.Is(err, knowledge.ErrRecordUnattested)`. That discrimination **is** `24REC-P8` (graded HIGH).
- reached at `cmd/scd/provision_ingest.go:201` — `s.attestRecord(r.Context(), newStore)`, the **client's HTTP
  context**, called AFTER the served-store swap has committed at `:196`.
- consumed by `cmd/scd/main.go:240` — `recordBacked`, wired at `main.go:616,617,637,638,644` over
  `/v1/worthalook`, `/v1/transparency`, `/v1/ask`, `/v1/report`, `/v1/compute`.
- the discarded distinction: `services/knowledge/record_chain.go:586` (`recordVerdict`) and `:308`
  (`ErrRecordUnattested`) — both already exist, and `VerifyRecord` composes them away into a plain
  `fmt.Errorf`.

### 1b. The property claimed

`publishRecordFault`'s own comment (`main.go:143-146`):

> *"publishRecordFault is the ONE place a tamper verdict becomes the appliance's PUBLISHED STATE (24REC-P8).
> Both detectors route through it — attestRecord … and recordEnvelope … — **so the two cannot drift on what a
> tamper costs**, and neither can quietly become a verdict that reaches nobody."*

And `recordEnvelope`'s (`main.go:122-127`), naming the exact hazard:

> *"Publishing on that would refuse both audit surfaces and all three verbs because someone shut a laptop —
> `24REC-P7`'s live defect, installed at a second site, on the operator's only box. `errors.Is` against the
> sentinel asks the question that actually matters: **did the appliance learn something about the RECORD, or
> did it merely fail to write?**"*

The two detectors agree on what a tamper COSTS. **They do not agree on what a tamper IS.** The writer asks the
question; the verifier does not ask it at all.

### 1c. The effect measured

**Run A — the unit, one variable (the context), record healthy and asserted healthy before AND after:**

| reaching `attestRecord` | record REALLY broke | fault published | `/v1/transparency` |
|---|---|---|---|
| CONTROL: healthy + live ctx | false | **false** | **200** |
| healthy record, client hung up | false | **true** | **503** |
| healthy record, deadline passed | false | **true** | **503** |
| healthy record, store closed under the verifier | false | **true** | 503 |
| GENUINE TAMPER: tail row deleted | true | true | 503 |

Published sentences, verbatim:

```
record verify: query: context canceled
record verify: query: context deadline exceeded
record verify: query: sql: database is closed
record verify: WIPE/TRUNCATION — anchor attests 3 row(s) but only 2 present: 1 row(s) removed …
```

**3 of the 5 published faults are not statements about the record.** The genuine tamper is named correctly, in
the appliance's own sentence — so the detector works and the discrimination is *available*; it is thrown away
at `VerifyRecord`'s boundary.

**Run B — END TO END through the REAL `handleProvisionIngest`, with `reopenStore` wired exactly as
`main.go:512` (the unsealed route).** The ingestion program is substituted — it is a SEPARATE program by
design (G2.2b), resolved as `scripts/ingest.sh` relative to the working directory — and exits 0 having written
a real corpus db. One variable: whether the operator's client is still connected.

|  | CONTROL (connected) | client hung up |
|---|---|---|
| ingest HTTP status | `200 {"ingested":true,…}` | **`200 {"ingested":true,…}`** |
| served store SWAPPED | true | **true** |
| new served record intact | **YES** | **YES** |
| `recordFault` published | false | **true — `record verify: query: context canceled`** |
| `/v1/transparency` | 200 | **503** |

The operator's log, in the order it was emitted:

```
scd: RECORD DOES NOT ATTEST — the BOOT-TIME verifier walked the append-only record's hash chain and its
out-of-table anchor at a store-install seam and they do not verify (24REC-P5). What the appliance has done
can no longer be read as fact; /v1/transparency, /v1/worthalook and the three verbs are REFUSED until the
record is restored or the mission re-provisioned: record verify: query: context canceled
scd: provision/ingest OK — staging corpus written at …/staging/corpus.db and served store reopened
```

**The appliance reports a completely successful ingest to the client and to its own log, having just bricked
its five record-backed surfaces on a record it has measured intact.** The published sentence is false in its
particulars: the verifier did **not** walk the chain and the anchor and find they do not verify — it never
read them. The remedy it names ("restore the record or re-provision the mission") points the operator at a
destructive act against a mission that was never damaged.

### 1d. Why this is not a narrow race

`r.Context()` at `provision_ingest.go:201` is **the only consultation of the client's context in the entire
handler**:

- `provision_ingest.go:83` is `exec.Command`, **not** `exec.CommandContext` — the ingestion subprocess, the
  slowest thing the box does, does not observe the hangup.
- `s.reopenStore(stagePath)` (`:187`, `main.go:512/489`) takes **a path and no context**.
- the shred, the `os.Rename` promotion and the pointer swap are all context-free.

So a client that hangs up at **any** point gets a fully successful ingest — corpus promoted, store swapped,
`/v1/library` correct — and the cancellation is consulted only at the final step, where it is converted into a
false tamper verdict. The window is not the width of the verify; it is the width of the whole ingest.

### 1e. Reachability / blast radius

No adversary, no key, no live box, nothing damaged. Ordinary operation: `curl` interrupted with Ctrl-C, a
reverse-proxy or gateway timeout, a closed laptop, a dropped link — on the endpoint with the longest runtime
on the appliance. Blast radius is `recordBacked`'s five surfaces: both audit surfaces (`/v1/transparency`,
`/v1/worthalook`) and all three verbs (`/v1/ask`, `/v1/report`, `/v1/compute`) — i.e. the appliance's entire
operator-facing function. `recordFault` is cleared only by a later SUCCESSFUL `attestRecord`, which runs at
exactly two seams: a cold boot, and another ingest. So it persists **until reboot**, on a box `main.go`'s own
comments repeatedly call *"not expected to restart"*.

### 1f. Why the gate and its mutants both miss it — and the general law

`gates/L2.2`'s `G-L2.2j` is the gate for exactly this discrimination. It already has the cancellation case AND
the deadline case AND the closed-store case, and its own header names `24REC-P7`. It misses this because:

1. ⭐ **THE GATE MAKES `VerifyRecord` ITS ORACLE.** Its stated rule (header, lines 24-29) is *"the ORACLE THE
   PRODUCT ALREADY SHIPS AND THIS GATE DOES NOT AUTHOR: `VerifyRecord`"*, then: *record does NOT attest
   (VerifyRecord refuses) ⇒ the error MUST carry `ErrRecordUnattested`; record DOES attest ⇒ it MUST NOT.*
   Every arm grades **`Append`** against **`VerifyRecord`**. **An oracle is exempt from the rule it enforces** —
   the question *"does `VerifyRecord`'s own error distinguish a verdict from a failure to read?"* is
   unaskable inside an exam that has already made `VerifyRecord` the definition of the answer.
2. **The consumer is in `package main`.** `attestRecord` appears in **0** gate files in the tree (counted).
   The verdict→publication hop lives where no gate reaches, which is `24REC-P5`'s own lesson
   (*a verdict computed is not a verdict published*) arriving one detector further along.

A mutant that deleted the sentinel check from `recordEnvelope` reds `G-L2.2j`. **A mutant that deleted the
sentinel check from `attestRecord` would find nothing to delete — the absence is the shipped state**, which is
`24MUT`'s own law that a mutant for a negative property must ADD code (third appearance; cf. `24SPILL-P50`).

### 1g. Fix shape — a property, not code

*THE APPLIANCE PUBLISHES A RECORD FAULT ONLY ON A STATEMENT ABOUT THE RECORD, AT EVERY DETECTOR THAT CAN
PUBLISH ONE — never on a failure to read it.*

Quantified over two sets, both of which must be classes (`REVIEW-r82` P7's law):
**{the callers of `publishRecordFault`}** — enumerated FROM THE PACKAGE, never hand-listed (`24SPILL-P43`'s
law; there are two today and the next one inherits the obligation) × **{the ways a read can fail without
detecting anything}** — cancellation, deadline, closed store, and the availability class
`RULING-H1-SCOPE` (b) names (full disk, partial write, bit rot).

⚠️ **NOT "check for `context.Canceled`".** That is the message-match `ErrRecordUnattested`'s own doc rejects
by name, and it passes the cancel case while failing the deadline case and the closed-store case — the gate's
own §"a discrimination is only as good as the failures it has actually been shown". The machinery already
exists and is one composition away: `recordVerdict` (`record_chain.go:586`) is produced by the single walk both
detectors call, and `verifyRecord` (`:694-701`) already branches on `errors.As(werr, &verdict)` — it simply
renders both branches into the same untyped `fmt.Errorf`. Carrying `ErrRecordUnattested` on the verdict branch
of `VerifyRecord`, exactly as `chainAgreementTx` (`:451`) already does for the writer, makes `attestRecord`'s
guard the same one-line `errors.Is` the writer has.

⚠️ **The arm MUST be a matrix over {detector} × {verdict, plumbing-failure} and print it** — an arm that only
re-tests `Append` is green on the shipped defect today, and an arm that only tests `attestRecord` under
cancellation is green on a fix that misses the deadline.

⚠️ **A second, separable question this does NOT settle** (recorded, not filed): whether the seam-time
attestation should be on the client's context at all. `provision_ingest.go:201` is the only line in that
handler that is, and the store it verifies is already serving. That is a builder/operator call about scope,
not a defect I measured, and it is the *cheapest* green available on this row — which is why the property
above is written about the DISCRIMINATION and not about the context. Swapping `r.Context()` for
`context.Background()` would make my Run B go green and leave the class (a full disk, a closed store, a bit-rot
read error at either detector) exactly where it is.

---

## 2. CLEARED — probes that failed to break something

Recorded so the next pass does not re-run them blind, and so "found nothing" stays distinguishable from
"stopped looking".

- **C1 — `carryRecord` under a failed carry (`sealed_open.go:312`, `store.go:234`).** Both reopen paths are
  fail-closed by READING: a non-nil `cerr` tears down the new store and returns, old store untouched and still
  serving. The row inserts and the anchor write share ONE transaction on `dst`, so a partial carry cannot
  commit. The wiped==cold laundering I hypothesised (InstallAnchorKey at `:292` mints a genesis anchor BEFORE
  the carry at `:312`, so a silently-failed carry would read as an honestly-cold keyed store) **does not fire**,
  because the carry's failure is not silent.
- **C2 — the seal write under a full disk.** Already atomic: `os.CreateTemp` → `Sync` → `os.Rename` → parent
  dir `Sync` (`seal_db.go:1052-1088`). The `os.WriteFile`/`O_TRUNC` shape that would have lost the mission is
  recorded at `:1025` as already-fixed.
- **C3 — `Append`'s amortised prefix under any failure.** `store.go:457-458` invalidates `s.attested`
  unconditionally before anything can fail, and only a committed append re-establishes it. Fail-safe by
  construction; no early return can leave a stale prefix that would let a later walk skip rows.
- **C4 — record-before-serve on the verb path.** `verbs.go:279-283`: a failed `record(...)` is a refusal to
  serve the answer, not a served answer with no row. An `ENOSPC` on append costs the operator the answer, not
  the accounting. `recordWithheld` (`:267`) does the same for the screened-block path.
- **C5 — the writer's own discrimination.** Re-measured, still correct: `ErrRecordUnattested` is attached only
  in `anchorAgreementTx`'s comparison branches and `chainAgreementTx`'s verdict branch; the plumbing errors
  (extent read, tail read, anchor read, walk query/scan/iterate) do not carry it. **`24REC-P8` is not
  regressed.** This finding is its exact property at the sibling detector, not a re-file.
- **C6 — the disk-full engine-words leak.** Measured and then **NOT filed**: `engineImageSentences`
  (`seal_image.go:541`) is four *corruption* sentences and carries nothing for `SQLITE_FULL`/`SQLITE_IOERR`.
  This is **already `24SPILL-P46` (A)**, which measured `knowledge: append commit …: database or disk is full
  (13)` on a real `ram://` volume. Checked against the row before writing; do not re-file.

---

## 3. Tripwires — state at pass 117

| # | property | this pass | how |
|---|---|---|---|
| T1 | the seal fails closed | ✅ **EXECUTED, green** | `go test -tags gate ./gates/seal-absence/` → `ok 38.404s` |
| T2 | the sandbox denies network | ✅ **EXECUTED, green** | `-tags livegate ./gates/L1.2 -run TestG12a_NetworkDeniedByEnforcement` → PASS, real `sandbox-exec` enforcement (⚠️ without `livegate` this arm silently does not run — "no tests to run") |
| T3 | provenance never launders | ⚠️ **NOT RE-RUN — 1 pass stale.** Both halves were closed by execution at 116; the product delta since is gates/mutants/contracts + one probe test file, nothing on the retrieval or tier path. Stale, not unreachable. |
| T4 | the record is append-only | ✅ **EXECUTED, green** | raw DML on a live store: `DELETE`, `UPDATE data`, `UPDATE row_hash` all → `constraint failed: record is append-only (docs/02 L2.2) (1811)`, record still attests. The DDL bypass (`DROP TRIGGER` + `DELETE`) is **detected**: `WIPE/TRUNCATION — anchor attests 3 row(s) but only 2 present` |
| T5 | no unauthenticated read on the loopback API | ✅ **EXECUTED, green** | 5 denial shapes through the real `s.product` wrapper (absent header, empty bearer, wrong token, token-as-prefix, missing scheme) → **401, handler never reached** on all five; control with the real token → 200. Route table re-read: every route but `/v1/status` is behind `s.product` |

---

## 4. Probe classes run this pass

1. **Availability shapes against the record path** — the class pass 116 named. Cancellation, deadline,
   closed-store, failed-carry, full-disk-on-seal, `ENOSPC`-on-append.
2. **The two-detector differential** — where a product has two detectors for one property, ask whether they
   agree on what the property IS, not only on what it costs. (This is `24REC`'s own standing law — *two
   detectors for one property ⇒ ask which one the fix wired the CONSEQUENCE to* — turned one notch: ask which
   one wired the DISCRIMINATION.)
3. **Grade the oracle** — take the function a gate declares as its oracle and ask what the exam therefore
   cannot see about it.
4. **End-to-end through the real handler**, with only the explicitly-separate program substituted.
5. **Anti-vacuity in both directions**, deliberately, per pass 113's rule: the control asserted BEFORE the
   reading (fault nil, surface 200, record attests) and the record re-verified AFTER it, plus a genuine tamper
   in the same matrix to prove the detector still fires.
6. **Check the finding against `OPEN-FINDINGS` before writing it** — which killed C6.

⚠️ **MY BLIND SPOT THIS PASS, NAMED.** I ran the availability class against the record path and found this by
the *cancellation* member of it — the cheapest one to induce. **I did not induce a real `ENOSPC` or a real
`SQLITE_IOERR` against the RECORD path on a real volume this pass** (`24SPILL-P46` did so for the engine-words
seam, on an 8 MB `ram://` volume, which is why I judged the marginal value low against the finding in hand).
The class matrix therefore covers three plumbing failures by construction and the disk ones by argument from
the same code path. If the fix lands as a `context`-only guard, that gap is exactly where it will survive —
**the next pass should drive a real full volume at `attestRecord`,** not just at `Append`.

⚠️ **A second thing I did not do:** I did not drive a real TCP client hangup against a listening `scd`. Run B
cancels the request context directly, which is what `net/http` does on a client disconnect, but it is a
faithful simulation and not the wire. Said plainly rather than implied.

**§4b (the intent pass): not run.** No tier has landed since `RULING-H1-SCOPE-2026-08-10`. I did re-read
`RULING-H1-SCOPE-2026-08-10.md` **from the file** before grading, and its clause (b) — *"AVAILABILITY failures
with NO adversary (full disk, bit rot, partial write)"* — is what put this finding in scope rather than
`24INTENT-Q6`'s out-of-scope live-scratch-writer bin. The anchor was used, not recalled. No drift in myself to
report.

---

## 5. Environment note (not a finding)

`go test ./services/knowledge/` is RED at HEAD. This is `H-b86-1`, already recorded by builder dry b86 as red
at HEAD **and** at `HEAD~1` (deliberate stale-baseline guards). I re-ran it in a clean `/tmp` copy of `9742797f`
to confirm my probes were not the cause; my probe files were written to `cmd/scd/` and the one I placed in
`services/knowledge/` was removed before the run (`FAIL … 275.730s`).

**The cause, confirmed, because it is queue-relevant:** the two failing tests are the builder's OWN committed
probe files — `zz_p43_sealed_class_probe_test.go:403` and `zz_p43_sealed_surface_probe_test.go:245` — and both
fail with the SAME message: *"`[ReopenCorpus]` no longer leak(s) on ANY damageable page, so the recorded open
set is STALE. Update this baseline and close `H-b82-4`, or the next reader believes an open row that is shut."*
⭐ **This red is a guard firing correctly to report GOOD news**: a fix has closed `[ReopenCorpus]`'s leak and
`H-b82-4`'s recorded open set has not been updated. It is a bookkeeping obligation on the queue, not a defect —
but note the standing law it re-earns: **a deliberate red is indistinguishable from an accidental one**
(`H-b86-1`), and this one has now cost two consecutive passes a baseline re-run to establish that.
⚠️ It also means `24SPILL-P47`'s `H-b82-4` half may be closable; that is the reviewer's call, not mine. **Nothing in this pass touched the live repo except this
file, the `OPEN-FINDINGS.md` row and the `AUDIT-LOG.md` entry.**
