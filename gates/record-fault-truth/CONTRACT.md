# `gates/record-fault-truth` — A PUBLISHED RECORD FAULT MUST BE A STATEMENT ABOUT THE RECORD

**Reviewer-authored at r85 for `OPEN-FINDINGS.md` `24REC-P10` (HIGH · REVIEWER lane, gate first).**
Authority: `docs/00` §3 (*"the system reports its own truth"*), `docs/01` (*the record is the memory and the
audit trail at once*), and `RULING-H1-SCOPE-2026-08-10` clause **(b)** by name — an availability failure
reachable with no adversary, no key and no live box, in ordinary operation.

This file does not restate `docs/`. It fixes what the arms may and may not assume.

---

## §1 THE PROPERTY

> **THE APPLIANCE PUBLISHES A RECORD FAULT ONLY ON A STATEMENT ABOUT THE RECORD, AT EVERY DETECTOR THAT CAN
> PUBLISH ONE — NEVER ON A FAILURE TO READ IT. AND IT STILL PUBLISHES ON EVERY TAMPER IT ACTUALLY DETECTS.**

Both halves, and they fail in opposite directions:

- **Too WIDE** — the live defect. A client closes a tab mid-ingest and `attestRecord` publishes
  `record verify: query: context canceled` as a TAMPER. `recordBacked` then refuses **five** surfaces (both
  audit surfaces and all three verbs) **until reboot**, on a box `cmd/scd/main.go`'s own comments call *"not
  expected to restart"*. The operator is told their audit trail is compromised over a record the appliance
  has measured intact, and the sentence names a **destructive** remedy — *"restore the record or re-provision
  the mission"* — against an undamaged mission.
- **Too NARROW** — `24REC-P8`, one detector over, fixed at `112712a1`. A verdict that reaches nobody leaves
  the attacker's rows being served 200 as fact for the rest of the boot.

The property is **quantified**, never a site fix:

| axis | domain | how it is obtained |
|---|---|---|
| DETECTOR | the callers of `publishRecordFault` | **ENUMERATED FROM THE PACKAGE** by `G-RFT-b`, never hand-listed (`24SPILL-P43`'s law) |
| READ | the ways a read can fail having detected nothing | cancelled context · expired deadline · closed store |
| RECORD | the ways a record can genuinely stop attesting | tail truncation · middle deletion · in-place row edit · anchor removed · anchor rewritten |

---

## §2 THE DISCRIMINATOR IS NOT THIS UNIT'S TO CHOOSE

`knowledge.ErrRecordUnattested` is **already frozen** as the appliance's one programmatic answer to *"is this
error a statement about the record?"* — by the shipped writer (`cmd/scd/main.go:135` guards on it and on
nothing else) and by `gates/L2.2` `G-L2.2j`, accepted with a mutant pass. Its own doc comment declares that it
exists so *"a CALLER can tell a TAMPER VERDICT apart from every other reason an append can fail"* and rejects
prose matching by name.

**This unit therefore does not invent a discriminator. It requires the OTHER detector's oracle to answer THE
SAME QUESTION.** That is not implementation-pinning: `publishRecordFault`'s own comment says both detectors
route through it *"so the two cannot drift on what a tamper costs"*, and the finding is that they **do** drift
on what a tamper **is**. One publish site, one cost, one discrimination.

⚠️ A fix that introduces a *second* discriminator satisfies neither this unit nor `G-L2.2j`, and that is
deliberate.

---

## §3 THE ORACLE PROBLEM, AND THIS UNIT'S ANSWER TO IT

⭐ **AN ORACLE IS EXEMPT FROM THE RULE IT ENFORCES.** `G-L2.2j` already carries the cancel case, the deadline
case and the closed-store case, already names `24REC-P7`, and **still cannot see this defect** — because it
grades `Append` **against `VerifyRecord`**, which it names *"the ORACLE THE PRODUCT ALREADY SHIPS AND THIS
GATE DOES NOT AUTHOR"*. The question *"does `VerifyRecord`'s own error distinguish a verdict from a failure to
read?"* is unaskable inside an exam that has made `VerifyRecord` the definition of the answer.

**So this unit's ground truth is its own construction and no product call.** A record is TAMPERED here iff
**this gate** applied a raw statement that affected ≥ 1 row to a record that verified healthy immediately
before, under a healthy read. A record is HEALTHY iff this gate did nothing to it. Nothing downstream re-asks
a product function whether the record attests.

Grading `VerifyRecord` against `Append` instead would only rotate the exemption by one seat.

### §3.1 THE QUADRANT THIS UNIT REFUSES TO GRADE

`RECORD × READ` has four quadrants and only two are determinate:

| | healthy read | broken read |
|---|---|---|
| **healthy record** | control: no error at all | **the detector detected NOTHING** ⇒ must NOT be publishable |
| **tampered record** | **the detector detected a TAMPER** ⇒ MUST be publishable | *indeterminate* |

The tampered × broken-read cells are **observed and printed and NOT graded**. A cancelled read of a tampered
record has learned nothing; an error there is accidentally correct at best, and an arm that graded it would be
asserting an opinion the reviewer cannot defend. Printing them is the point — the blind quadrant is visible
rather than absent.

---

## §4 THE ARMS

### `G-RFT-a` — THE MATRIX, AT EVERY DETECTOR'S ORACLE (`//go:build gate`)

The full product `{detector} × {record} × {read}`, driven, printed as a grid per detector. Rules per §3.1.
`RED at authoring time` for the tampered × healthy-read row of the `attestRecord` detector: `VerifyRecord`
composes the distinction away at `services/knowledge/record_chain.go:694-701` — `errors.As(werr, &verdict)`
already branches, and both branches render into the same untyped `fmt.Errorf`.

**ANTI-VACUITY, three clauses, all INCONCLUSIVE rather than pass:**

1. **The instrument bites.** At least one cell in the whole matrix must be publishable. `publishable()` that
   can never return true makes every *"must NOT be publishable"* cell pass for free. The writer detector
   supplies this at HEAD, which is exactly why both detectors are in one matrix rather than two files.
2. **Non-degeneracy per detector.** Each detector must have occupied both graded buckets at least once.
3. **Every setup must produce the failure it names.** A tamper that affected zero rows, or a broken read that
   produced no error, is a mutation that mutates nothing and reports success (`docs/04` #3).

**IT DOES NOT ASSERT** that a detector must FAIL on every tamper class — `G-L2.2j` refuses the same converse
for the same reason and `G-REC-f` owns the relation. Cells where the detector returned `nil` are counted and
printed, never graded.

### `G-RFT-b` — EVERY PUBLISHER IS GRADED (`//go:build gate`)

Parses `cmd/scd` and enumerates the functions whose bodies call `publishRecordFault`. **GREEN at authoring
time, and it is the arm that keeps `G-RFT-a` honest as the package grows**: a third detector wired to the
publish site with an oracle nobody has graded reds here, naming itself. This is `G-SXS-b`'s shape (*a new exit
joins the package unseamed*) at the publish site.

It is INCONCLUSIVE — never a pass — if it cannot find `publishRecordFault`'s declaration, or if it finds fewer
callers than `G-RFT-a` grades. An oracle that cannot see a thing it must see is not a pass.

### `G-RFT-c` — THE EFFECT, ON THE OPERATOR'S SURFACES, THROUGH THE SHIPPED BINARY (`//go:build gate`)

`G-RFT-a` grades the **oracle's error**. A fix that made `VerifyRecord`'s error discriminable and left
`attestRecord` publishing on `err != nil` would satisfy it and ship the defect. So `G-RFT-c` observes the
published state itself, over the wire, on the FIELD build (no `gate` tag — a gate-tagged build can wire
something the field build does not):

- **c1, the positive half.** A record this gate genuinely tampered, present at boot ⇒ `/v1/transparency` and
  `/v1/worthalook` **REFUSE**. Without it, *"the surfaces stay up"* is satisfied by never publishing at all.
- **c2, the defect.** A clean record; the client hangs up on `POST /v1/provision/ingest`; the ingest completes
  and the served store swaps ⇒ the five `recordBacked` surfaces stay up and the operator's log does not name a
  tamper. `r.Context()` at `provision_ingest.go:201` is the **only** consultation of the client's context in
  that handler (`:83` is `exec.Command`, not `CommandContext`; `reopenStore(path)` takes none), so the window
  is the width of the whole ingest, not of the verify.

**c2 IS NON-VACUOUS ONLY IF THE INGEST REACHED THE SEAM**, and it must prove that rather than assume it: the
staged corpus exists **and** `/v1/library` serves the corpus canary, which means the swap at
`provision_ingest.go:196` committed and `attestRecord` ran at `:201`. It reports INCONCLUSIVE otherwise.

⚠️ **`G-RFT-c` fakes the resident embedder and nothing else** — `SC_OLLAMA_ENDPOINT` at a loopback host, the
route `gates/remote-host` `G-RH-f` already proved without `livegate`. Every part of the appliance is the real
one. The daemon's environment is stripped of every channel that can move that socket, for `G-RH-h`'s reason.

---

## §5 THE CHEAPEST GREEN, NAMED SO IT CANNOT BE TAKEN QUIETLY

Swapping `r.Context()` for `context.Background()` at `provision_ingest.go:201` turns `G-RFT-c` green and
leaves the whole class in place — the closed store and the expired deadline still publish, at both detectors,
and the next detector inherits it. **`G-RFT-a` is what refuses that green**, and it is why the property is
written about the DISCRIMINATION rather than about one argument at one call site.

Whether the ingest's attestation *should* run on the client's context at all is a separate scope question. It
is recorded, it is not this unit's, and no arm here asserts either way.

⚠️ Equally refused: matching on `context.Canceled`. It passes the cancel column and fails the other two, and
it is the message-match `ErrRecordUnattested`'s own doc rejects by name.

---

## §6 WHAT THIS UNIT DOES NOT DECIDE

- **The blast radius of a real fault.** `24REC-Q1` asks the operator what it should be; no arm widens or
  narrows `recordBacked`'s five surfaces.
- **Where the discrimination lives.** `verifyRecord` already branches on `errors.As(werr, &verdict)`; carrying
  the sentinel on that branch, as `chainAgreementTx:451` already does for the writer, makes `attestRecord`'s
  guard a one-line `errors.Is`. That is the cheap route and it is **not** required by any arm — only the
  effect is.
- **Availability class (b)'s other shapes.** Full disk, partial write and bit rot at `attestRecord` are in
  scope for the property and are **not** in this unit's matrix: the prover's own gap (`24REC-P10`, *"no real
  `ENOSPC` at `attestRecord`"*) is unclosed, and an arm asserting a shape nobody has driven is the vacuity
  this exam exists to prevent. Recorded as a hole in `REVIEW-r85`, not silently omitted.

---

## §7 FROZEN

Signatures this unit reads, and it reads no others:

```go
knowledge.Open(path string) (*knowledge.Store, error)
(*knowledge.Store).InstallAnchorKey(key []byte) error
(*knowledge.Store).Append(ctx context.Context, e envelope.Envelope) error
(*knowledge.Store).VerifyRecord(ctx context.Context) error
(*knowledge.Store).Close() error
knowledge.ErrRecordUnattested                       // the discriminator, frozen by G-L2.2j
envelope.New(id string, t time.Time, kind envelope.Kind, class envelope.Class,
             p envelope.Producer, body []byte) (envelope.Envelope, error)
```

`cmd/scd` is `package main` and cannot be imported. `G-RFT-b` reads it as **source**, by `go/ast`, for a
census and for nothing else; `G-RFT-c` reads it as a **built binary**, over the wire. Neither reads it as
prose, and no arm greps it.
