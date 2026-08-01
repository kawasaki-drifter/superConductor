# TODO — `24REC-P4` (no production WRITER) + `24REC-P5` (no production VERIFIER) · builder b45

*HEAD at start `c5f8bacf` (r44's `gates/record-wiring` gate-first round + its §8 tree-wide commit).
Lane per `OPEN-FINDINGS.md:220` and `:221`: **BUILDER**, both HIGH. `24REC-P5`'s status line:
**"this must land WITH `24REC-P4`, not after it, or the HIGH row closes while tripwire 4's detection half
stays dead."** They are one item, not two.*

---

## 0. THE STATE THIS FILE EXISTS TO CARRY

**b44 refused to build and was right; the blocker it named is REFUTED and the gate now exists.** Everything
that stopped the last pass is gone:

| b44's blocker | status now |
|---|---|
| `H-b44-1` — *"the row whose envelope is the one that was served is unassertable through the product's own surfaces"* | **REFUTED BY EXECUTION**, twice (`H-p75-1` by the prover, then independently by r44). `Envelope.Body` IS served by `/v1/transparency`, and the committed `//go:build gate` fixture serves two answers IDENTICAL in `kind`/`class`/`producer` and DIFFERENT in content. `G-REC-a2` asserts exactly that. **No `docs/07` §4 wire change is a precondition.** |
| §3.1 procedural — *"there is no gate for any of the four fix properties"* | **GONE.** `gates/record-wiring` exists, three gates, all RED at HEAD, committed at `a7185d9c` **before** any of this code. |
| §3.1 — *"this reopens `gates/L2.2` and `gates/wire`, and the change-log row is the reviewer's pen"* | **GONE.** r44 put the properties in a NEW unit precisely so neither is reopened (`REVIEW` §7 last bullet: no change-log row is owed on either). |

**So the frontier is mine and there is nothing left to park.** What remains genuinely undecided is the five
design forks, and r44 declined to gate three of them **on purpose**, with an instruction attached
(`CONTRACT.md` §5): *"the builder must record which way it went and why, and the reviewer gates it at
acceptance. Landing it silently is the thing this row is against."* §4 below is that record. It is the
highest-value part of this file.

---

## 1. GAP ANALYSIS — re-measured here, not taken from the row or from r44's file

`docs/03` §4: *the builder's report is not evidence.* Neither is the reviewer's, for my purposes.

| # | claim | oracle | result |
|---|---|---|---|
| 1 | `Store.Append` has no production caller | `grep -rn '\.Append(' --include='*.go'` minus `gates/`, `archive/`, `*_test.go` | **0 production callers.** Every `.Append(` is a gate harness, a `store_test.go`, or `packaging/scd-seal-e2e`. Confirmed. |
| 2 | `Store.VerifyRecord` has no production caller | same | **0.** Every reference is `gates/L2.2`, `gates/provision-reopen`, or prose. Confirmed. |
| 3 | the three verbs build an envelope and drop it | read | `verbs.go:196` (`AssembleAnswer`) → `:220` `sw.event("result", …)`; `verbs.go:253` (`AssembleReport`) → `:282`; `compute.go:163` (`envelope.New`) → `:173`. **Three envelopes, zero appends.** Confirmed. |
| 4 | the consumers are correct and only the producer is missing | read | `handleTransparency` (`main.go:542`) and `handleWorthALook` (`worthalook.go:29`) both `Query`-then-serve, both serve `[]` not `null` on empty. **Do not rebuild them.** Confirmed. |
| 5 | nothing verifies what those consumers serve | read | Neither handler touches a hash. `Store.Query` (`store.go:274`) selects `seq, data` and never reads `row_hash`. Confirmed. |

### 1.1 The two structural facts that shape the fix

- **The served store is behind `atomic.Pointer[knowledge.Store]`** (`main.go:52`) and a provision/ingest
  SWAPS it (`provision_ingest.go:138`). **A writer that captures a `*Store` at wiring time writes into a
  store that is no longer served.** The recorder must `Load()` at call time. This is not hypothetical: Q2
  (`24PROV-P1`) exists precisely because the pointer moves under a running process.
- **`envelope.Kind` is a CLOSED SET OF FOUR and one of them is `question`** (`api/envelope/envelope.go:30`),
  with the package's own comment: *"the core's four are the record of the system's own acts: what it was
  asked, what it answered, what it reported, what it computed."* This matters for F5 — see §4 — and it is
  the one thing in this pass that neither b44, r44 nor the prover had.

---

## 2. THE PLAN, in dependency order

| # | item | blocks | state |
|---|---|---|---|
| 1 | **the recorder seam** — `server.recordEnvelope(ctx, env) error`, `Load()`s the served store and `Append`s | 2,3,4 | |
| 2 | **`/v1/ask` writes** — `streamAnswer` records the assembled answer of record BEFORE any channel delivers it | G-REC-a1/a2/a3/a4/a5 | |
| 3 | **`/v1/report` writes** — same, in `streamReport` | G-REC-a1/a3 | |
| 4 | **`/v1/compute` writes** — same, in `streamComputation` | G-REC-a1 (not driven by the gate; `docs/01` names computations anyway) | |
| 5 | **the verifier** — `server.attestRecord` calls `VerifyRecord` wherever a store BECOMES the served store | G-REC-c | |
| 6 | **acting on the error** — `recordBacked` middleware: while the record does not attest, the surfaces that SERVE it and the verbs that EXTEND it refuse 503, naming the record | G-REC-c | |
| 7 | tree-wide `just gates` + the two mutant-adjacent checks | — | |

**Order rationale:** 1 before 2–4 (one seam, three call sites, so the swap-safety fact from §1.1 is stated
once). 5 and 6 are one item in two halves — *a detector with no caller* and *a caller that ignores it* are
the same finding, and `24REC-P5` fix property 1 says **"calls `VerifyRecord` AND ACTS ON ITS ERROR"**.

**Both must land in ONE commit set.** `24REC-P5`'s own status line says so, and its blast-radius paragraph
says why: land `Append` alone and the record fills with rows nothing verifies while the HIGH row reads
CLOSED.

---

## 3. THE ORDERING RULE I AM BUILDING TO, stated once

> **The answer of record is RECORDED before any channel delivers it.**

This is `24REDACT-P2`'s ordering law (*the screen precedes every channel that carries the answer*) applied
to the record, and it is F3 resolved structurally rather than by a flag: if the append fails, nothing was
served, so there is no un-recorded answer to explain. The sequence in each verb becomes:

```
assemble -> screen -> RECORD -> token deltas -> terminal `result`
```

`RECORD` sits after the screen (so a blocked answer's content never reaches the record — F1) and before the
token loop (so no channel, not even the provisional one, outruns the audit trail).

---

## 4. THE FIVE FORKS — HOW I RESOLVED EACH, AND WHY

*`CONTRACT.md` §5 requires this record. Each row is a decision I am making because the gate declined to, and
each names the doc text it rests on. The reviewer gates them at acceptance.*

### F1 — does a screen-BLOCKED answer get a row? **YES, AND IT CARRIES THE REFUSAL, NOT THE CONTENT.**

Both pulls in the fork are real and both are satisfied by splitting the row from its body:

- `docs/01:386` — the record is *"the memory and the audit trail at once"*, and `docs/00` §3 makes
  op-access accountability one of the things it exists for. **An audit trail that omits the appliance's own
  refusals cannot show what was refused**, which is the single most audit-relevant event it produces.
- `24REDACT-P2` — withheld content must not reappear on a channel the screen never saw, and
  `/v1/transparency` serves `Envelope.Body` verbatim. **So the withheld text never enters the row.**

The row carries `{"withheld":true,"note":…,"categories":[…],"screening":…}` — **byte-for-byte the payload
the `screened` event already puts on the operator's wire**, and nothing more. That is the argument that
makes this safe rather than merely reasonable: the record discloses nothing the operator was not already
told. Same `id`/`time`/`kind`/`class`/`producer` as the answer would have had, because it IS that answer's
envelope with its content withheld.

### F2 — does an `error` event get a row? **NO, AND THE REASON IS STRUCTURAL, NOT A PREFERENCE.**

`envelope.Kind` is a closed set of four and **none of them honestly denotes "the appliance failed to produce
one"**. Recording a bind/generation/assembly failure as `kind:"answer"` would put a row on the operator's
audit surface asserting an answer happened when none did — `docs/04` #14's timestamp lie, on the audit
surface itself. Extending `Kind` is a core-contract decision (`api/envelope`'s own doc: *"a pack extends the
core deliberately, it does not pass any string"*), which is `docs/01`/`docs/02`, not a builder's.

**This differs from F1 for exactly one reason and it is the load-bearing one:** in F1 an answer of record
genuinely existed and was withheld, so `kind:"answer"` is TRUE. In F2 no envelope was ever assembled.
**Filed as a hole** (`H-b45-1`) rather than closed — the operational log is silent about these too, so a
model that fails every request leaves no trace on any operator surface.

### F3 — fail-closed or best-effort? **FAIL-CLOSED**, by ordering — §3.

`G-REC-a1` is an equality (*exactly N*), so a best-effort writer reds it the first time it drops a row and
is green the rest of the time — the worst of both. More importantly: serving un-recorded is the `24REC-P4`
state re-entering through a failure path, which is exactly what the row's own blast-radius paragraph warns
about for `24REC-P5`. **The operator can re-ask a question; they cannot re-create an audit trail.**

### F4 — writer in the verb engine, or a `services/` recorder? **ONE SEAM ON THE SERVER, THREE CALL SITES, AND THE WIRING IS IN UNTAGGED CODE.**

The deciding constraint is not tidiness, it is `G-REC-b`'s question. `wireVerbs`/`wireCompute` are
**`//go:build` split** (`verbs_prod.go` vs `verbs_gate.go`), so a `record` FIELD on the engine would have to
be set in both — and a writer wired only into the fixture build satisfies `G-REC-a` and `G-REC-c` while
shipping nothing. That is the failure mode `G-REC-b` exists to catch, and I am not going to build the thing
it is watching for and then rely on it to catch me.

So the recorder is passed **as an argument from the shared, untagged handlers** (`handleAsk`,
`handleReport`, `handleCompute` in `verbs.go`/`compute.go`, no build tag). The production and gate builds
execute the *identical* wiring line. A new engine composition physically cannot forget it — it is not a
field to remember, it is a parameter the compiler requires.

Not a `services/` recorder: `Store.Append` already IS that seam. The only thing that did not exist was a
caller holding the swappable pointer, and the boot seam is where that pointer lives.

### F5 — is the QUESTION in the row? **NO — AND I AM HANDING BACK A NEW FACT THAT MAKES THIS A GATE QUESTION, NOT A CONTRACT-FIELD ONE.**

`H-b44-4` / `H-r44-1` / `CONTRACT.md` §5 all frame F5 as *"`envelope.Envelope` has no question FIELD, and
inventing one is a `docs/02`/`docs/07` decision"*. **That framing is incomplete, and the missing piece is
already frozen in the core:**

> `envelope.Kind` has FOUR values and one of them is **`Question`** (`api/envelope/envelope.go:31`), under
> the comment *"the core's four are the record of the system's own acts: **what it was asked**, what it
> answered, what it reported, what it computed."*

**The question does not need a field. It needs a ROW, of the kind the core already reserves for it** —
and `envelope.Question` is a constant with zero production constructors today, which is `24REC-P4`'s own
finding shape one level down.

**I did NOT build it, and the reason is that `G-REC-a1` forbids it:** `grew != drivenOperations` fails on
anything but exactly one row per operation, so an ask that recorded its question AND its answer would red
a1 — for doing more of what `docs/01:384` asks for. The contract says F5 is NOT GATED; **`G-REC-a1`'s
equality gates it, in the negative.** That is a real divergence between `CONTRACT.md` §5 and the assertion,
it is not mine to resolve, and it is `H-b45-2` with the full argument in the report.

Consequence, stated plainly so the row does not close on a false reading: **landing this pass leaves
`docs/01:386`'s *"have I asked this before"* exactly as dead as it is today.** `24REC-P4`'s letter closes;
the memory half does not.

---

## 5. WHAT `24REC-P5` DECIDES — the verification fork, with the same treatment

`24REC-P5` names four paths (store-open / `superd` boot fail-closed / per-read attestation / operator verb)
and `G-REC-c` is *deliberately silent* on which. My choice and its reasons:

**Verify AT THE SEAM WHERE A STORE BECOMES THE SERVED STORE; refuse the record-backed surfaces while it does
not attest; keep `/v1/status` alive.**

1. **Not per-read.** `VerifyRecord` walks the WHOLE chain — it is unbounded in the record's size while
   `Query` is capped at `MaxLimit`. Putting an unbounded walk on every `/v1/transparency` read is a cost
   defect this tree has a whole finding family about (`24COST-*`). At the install seam it is O(record) once
   per boot and once per swap.
2. **Not refuse-to-boot.** `main.go:113-119` already reasoned this exact fork for the boot sweep and chose
   report-not-fatal, because *"it converts a leak into an appliance that can never come up"* — and under
   `launchd` KeepAlive a fatal boot path is a permanent crash loop (`24STAGE-P5`). An operator who cannot
   reach `/v1/status` cannot be told WHY the box is refusing.
3. **But fail-closed where it matters.** While the record does not attest, both surfaces that SERVE it
   (`/v1/transparency`, `/v1/worthalook`) and all three verbs that EXTEND it (`/v1/ask`, `/v1/report`,
   `/v1/compute`) answer **503 naming the record**. Refusing the verbs is not extra scope: an appliance
   whose audit trail is compromised must not keep doing recordable work into it.
4. `/v1/status`, `/v1/wire`, `/v1/roster`, `/v1/library` stay up — diagnosis needs a live box, and none of
   them serves record content.

`G-REC-c` accepts this: its per-surface arm treats a non-200 as *"the read REFUSED, which is one of the
four paths `24REC-P5` leaves open."*

**`knowledge.Open` is NOT changed.** Verifying inside `Open` would refuse to open a tampered store, and
`gates/L2.2`/`gates/provision-reopen` open a store and THEN tamper it — the change would red accepted,
mutant-certified gates for a reason that is not a defect (b42's law). The product's caller is the finding;
the mechanism is fine.

---

## 5.1 OUTCOME (filled in after PHASE 2 — this file is the memory, so the verdicts live here too)

**BOTH ROWS LANDED TOGETHER at `84e4e338`. `gates/record-wiring` ⇒ `ok 10.679s`, all three gates green,
from `FAIL 10.122s` at `c5f8bacf`. Tree-wide 54 ok / 1 FAIL (was 53/2); `A03` still exactly 14; 0 SKIPs.**
Full detail in `REPORT-24REC-P4-24REC-P5-builder.md`. Every risk in §6 was checked BY EXECUTION:

| risk | verdict |
|---|---|
| R1 gate reds elsewhere | **CLEAR.** Only delta tree-wide is this unit going green. `guard-output`, `verbs-substance`, `verb-cite`, `worthalook`, `provision-reopen`, `L2.2`, `D0` all `ok`. |
| R2 `G-WIRE-d` stops skipping | **UNCHANGED, as predicted.** It boots a COLD appliance and drives no verb, so `/v1/transparency` is still honestly `[]`. `gates/wire ok 14.097s`. |
| R3 a DB write inside the request | **CLEAR.** `verbs-substance 3.887s`, `verb-cite 0.329s`. |
| R4 the anchor round-trip | **MEASURED GREEN AND IT IS NOT GATED — `H-b45-5`.** `/tmp/recp45-probe.sh` ARM 1: 2 rows + anchor `2 rows, tail 24c93cc2` written by the product, read back on the NEXT boot ⇒ `200, rows=2`, `/v1/ask 200`. **No gate in the unit restarts over a non-empty record**, so a writer/verifier disagreement would brick every USED appliance on its second boot with all three gates green. |
| R5 `G-REC-c` only ever forges onto an EMPTY record | **CONFIRMED AS A GATE WEAKNESS — `H-b45-4`.** Its detection is always *chain break at seq 1*. ARM 2 forged onto a NON-EMPTY record with the chain join INTACT (`prev_hash` = the real tail): caught by a DIFFERENT branch, *row 4 hash mismatch*. The gate would be green against a verifier that only checked row 1 against genesis. |

## 6. RISKS I CARRIED INTO PHASE 2 (each checked by execution, not by reasoning — verdicts in §5.1)

- **R1 — a gate that boots the real binary over a record that does not verify.** New refusal paths can red
  an accepted gate. Mitigation: tree-wide `just gates` before the report, and compare against r44's §8
  baseline of **53 ok / 2 FAIL**.
- **R2 — `G-WIRE-d` stops skipping.** It boots a COLD appliance and drives no verb, so `/v1/transparency`
  stays `[]` and its escape clause still fires. Expected unchanged; verify, do not assume.
- **R3 — appending on every ask changes what `gates/verbs-substance` and `gates/verb-cite` see.** They read
  the SSE stream, not the record, but they now run a DB write inside the request. Verify.
- **R4 — the anchor.** `Append` writes `record_anchor` in the same tx; the NEXT boot's `attestRecord` then
  checks it. First time in this tree that a product boot reads an anchor a product run wrote. Verify by
  executing `G-REC-a` then relaunching, not by reading `updateAnchorTx`.
- **R5 — `G-REC-c`'s forged row.** `prev_hash` is 64 zeros; `genesisPrevHash` is the EMPTY STRING
  (`record_chain.go:37`), so on an empty record the forgery breaks the chain at seq 1 *and* trips the
  missing-anchor branch. Two independent detections — good, but it means a green here does not prove the
  anchor half alone. Note it; do not claim more than one detection was measured.

## 7. HOLES

Carried into `REPORT-24REC-P4-24REC-P5-builder.md` in full.

- **`H-b45-1`** — F2: the error paths (`bind` refusal, generation failure, assembly failure) leave NO trace
  on any operator surface — not the record (no honest `Kind`), and `sw.event("error", …)` is per-request.
- **`H-b45-2`** — `CONTRACT.md` §5 says F5 is NOT GATED; **`G-REC-a1`'s equality gates it in the negative.**
  And the framing both b44 and r44 used is incomplete: `envelope.Question` already exists and needs no new
  contract field. Full argument in §4 F5.
- **`H-b45-3`** — `/v1/compute` is the one verb with NO content screen (`streamComputation` has no
  `screenAndMaybeBlock`), so F1 has no compute half. Pre-existing, not introduced here, and out of both
  rows' scope — but the record now makes it visible, because computed rows reach `/v1/transparency`
  unscreened while answers reach it screened.
- **`H-b45-4`** — `G-REC-c` can only forge onto an EMPTY record, so it exercises ONE branch of the detector
  and would be green against a verifier that checked nothing but row 1 against genesis. Measured, §5.1 R5.
- **`H-b45-5`** — nothing in the unit reads back an anchor the WRITER wrote. That producer→consumer join is
  `docs/03` §3's seam mandate and both halves are inside this one unit. Measured green by hand, §5.1 R4.
- **`H-b45-6`** — an unattested record is UNREADABLE to the operator: the 503 protects them from a forged
  trail and denies them any view of it. No inspect-without-trusting or repair route exists.
- **`H-b45-7`** — the writer and the verifier are not registered capabilities, so `/v1/status`'s `exercised`
  says nothing about either (`docs/03` §4 item 3 is silent here). Consistent with retrieval/guard/sandbox.
