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

🚨 **AMENDED AT `r86` FOR `24REC-P11`. THE `RECORD` ROW ABOVE IS A HAND-LISTED SAMPLE AND IT IS SHORT — SEE
§8.** Every one of its five members is a tamper that leaves the damaged cell READABLE, so the whole domain
sits on one branch of the reader. It stays exactly as written, because `G-RFT-a` is frozen and green and its
mutants certify it; §8 adds the domain the same axis needs to be a CLASS, in a new arm.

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

🚨 **`r86`: `G-RFT-a` GRADES THE CELL `24REC-P11` LANDS IN AND STAYS GREEN OVER IT.** The assertion is right;
the RECORD **domain** is a hand-listed sample, and every member of it leaves the damaged cell readable. That
sample is the reviewer's, at `r85`. `G-RFT-a` is not widened — it is frozen and its mutants certify it. **§8
is where the same axis is obtained as a CLASS**, in `G-RFT-d`.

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

### `G-RFT-d` — A TAMPER MUST NOT BE PUBLISHED AS A FAILED READ (`//go:build gate`) — **added at `r86`**

`24REC-P11`. Two arms, `d1` (every cell of the record's measured footprint) and `d2` (every table-leaf page of
the store file, no SQL at all). **RED at authoring time, at both detectors and on 20 of 20 driven pages.**
Full statement in **§8**, which is a contract amendment and not a restatement.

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

  🚨 **AMENDED AT `r86`, AND THIS IS THE SENTENCE THE BUILDER ASKED FOR (`REPORT-record-fault-truth` §6 /
  §8.1). SATISFYING §1 REMOVED A REFUSAL THE APPLIANCE SHIPPED AT `0bee665b`.** A bit-rotted record — two
  bytes on one b-tree page, `24SPILL-P38`'s manufacture — published at `HEAD~1` and does not publish now.
  `VerifyRecord` was the **only** surface that refused over that payload (`g-rbk-d`'s own header; `G-RBK-a`
  measured the box opening and serving 100 rows over the same image), so `/v1/transparency` now answers
  **200** over a record the appliance has just told itself it cannot read.

  ⭐ **THAT REFUSAL EXISTED AT `HEAD~1` ONLY AS A SIDE EFFECT OF PUBLISHING ON `err != nil` — THE SAME
  ACCIDENT THAT *IS* `24REC-P10`.** It is recorded here so the next reader meets it as a consequence of §1
  and not as a regression. **It is not a defect of the fix and it is not left alone:** the ADVERSARY-selected
  half of the same mechanism is `24REC-P11`, gated at §8 by `G-RFT-d2`, and the NO-ADVERSARY half — whether
  natural bit rot should refuse the operator's five surfaces — is `24REC-Q1`'s radius and the operator's
  (`H-b87-1`, HELD, adjudicated in `REVIEW-r86` §5).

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

---

## §8 AMENDMENT, `r86` — `24REC-P11`: A TAMPER MUST NOT BE PUBLISHED AS A FAILED READ

> **NO ACT AVAILABLE TO A TAMPERER MAY MOVE A RECORD FROM THE PUBLISHED BIN TO THE SILENT ONE. A READ THAT
> FAILED IS NOT A STATEMENT THAT NOTHING IS WRONG.**

§1's property and this one are **duals and not the same property**, and only one of them has an adversary in
it. §1 partitions the world into a READ domain whose every member is chosen by the WORLD and a RECORD domain
whose every member is chosen by the TAMPERER. **`24REC-P11` is that the tamperer can choose a member of the
READ domain, at the cost of one `UPDATE` on one cell of a table that carries no append-only trigger at all.**

### §8.1 THE THIRD AXIS, AND WHY IT IS NOT A THIRD AXIS IN THE ARM

The finding quantifies over `{detector} × {ways a read can fail} × {who chose that failure}`. **The arm does
not carry a third axis, because under §3 there is nothing to carry:** both of §1's axes are already about
**what this gate DID**, never about what came back.

| | |
|---|---|
| a record is TAMPERED | iff **this gate wrote it** |
| a read is HEALTHY | iff **this gate did nothing to the READER** — no cancelled context, no expired deadline, no closed store |

⭐ **THIS IS THE ANSWER TO THE LABELLING PROBLEM `24REC-P11` NAMES.** The row says an arm must contain a
fixture that is BOTH a tamper AND a failed read, and that §3's construct-the-oracle scheme cannot label it.
It can. The reader is untouched, so the read is healthy **by construction**; the record was written by this
gate, so it is tampered **by construction**; and the fact that reading it then failed is **not a third
label — it is the finding.** *"This stored cell is not an integer"* is a statement about the record.

⚠️ **A gate that labelled by OUTCOME would let the tamperer choose which quadrant to be graded in**, which is
`24REC-P11` restated as a gate defect. §3.1's indeterminate quadrant is *"this gate broke the reader too"*,
and it stays exactly that narrow.

### §8.2 THE RECORD DOMAIN IS OBTAINED BY CONSTRUCTION — `r82`'s LAW, PAID

`24SPILL-P43`'s enumerate-from-the-package law was applied to the DETECTOR axis only. `r82`'s law — *a
property over a PRODUCT of two sets needs BOTH to be classes* — is what §1's RECORD row does not satisfy, and
`G-RFT-d` obtains it two ways, because **one manufacture is one branch of the reader**:

| | domain | how it is obtained |
|---|---|---|
| `d1` | every **cell** the tamperer can write in the record's footprint | the footprint is **MEASURED**: the set of tables whose contents change when the PRODUCT'S OWN WRITER appends one envelope. Columns from `pragma_table_info`. **No table name and no column name appears in the arm.** |
| `d2` | every table-leaf **page** of the store FILE | the image's own page size and page types. **No SQL at all** — two bytes per page, `24SPILL-P38`'s manufacture. |

A table the record's writer starts touching joins `d1` on its own; a column added to `record` or
`record_anchor` joins it on its own; a taller record grows `d2`'s domain on its own. **The census is
behavioural, not by name and not by prefix** — a table that merely shares a name prefix never enters it, and
one that carries the record's data under any name always does.

### §8.3 THE FOUR CHEAPEST GREENS, AND WHICH ARM REFUSES EACH

| the cheap green | refused by |
|---|---|
| make the integer-cell scan error a verdict | `G-RFT-d2` — it greens every cell of `d1` and leaves every page of `d2` exactly as silent, because that failure is a different branch of the same reader |
| publish on read failure generally | `G-RFT-a`, frozen, green, adjacent — it reinstates `24REC-P10` |
| match on the prose *"not an integer"* | `CONTRACT.md` §2 and `ErrRecordUnattested`'s own doc, which rejects message-matching by name |
| a **second** discriminator at the publication site | §2 and `gates/L2.2` `G-L2.2j` |

The builder has already argued the shape that survives all four and deferred it (`H-b87-1`): a **third
published state** — *attested / tampered / **cannot be attested*** — carried on the one frozen discriminator.
**No arm here requires that design.** Only the effect is required, and §6's *"where the discrimination
lives"* remains not this unit's.

### §8.4 WHAT `G-RFT-d` DOES NOT ASSERT

- **That any detector must fail on every tamper class.** Cells returning `nil` are counted, printed and never
  graded — `G-RFT-a` refuses the same converse for the same reason, and `G-REC-f` owns the relation.
- **That `Query` must refuse over a damaged record.** That is `24REC-Q1`'s radius and the operator's. The arm
  **PRINTS** what `Query` served, because §3.1's discipline is that the ungraded is made visible rather than
  left absent, and because that number is the harm: at `r86`, page 5 of a 200-row image refused
  unpublishably while the audit surface's own reader served **200 of 200 rows**.
- **That a store which refuses to OPEN is a defect.** Printed, not graded; what a refused `Open` costs is
  `24REC-Q1`'s.
- **The effect on the operator's five surfaces, over the wire.** `G-RFT-c1` already proves the
  publish→refuse hop for a tamper, and both of `attestRecord`'s publishing branches pass through the one
  guard `G-RFT-b`'s census enumerates, so the composition is closed by an arm that already exists. **That is
  a composition claim with a named premise, not a measurement** — recorded as a hole in `REVIEW-r86`, not
  silently omitted.

### §8.5 ANTI-VACUITY — `d1` AND `d2` FAIL IN THE *OPPOSITE* DIRECTION TO `G-RFT-a`

`G-RFT-a` asserts *must NOT be publishable*, so a dead `publishable()` passes it for free. **`G-RFT-d`
asserts *MUST be publishable*, so a dead `publishable()` FAILS it** — the vacuity risk is inverted and lands
elsewhere. The clauses, all INCONCLUSIVE rather than pass:

1. **The discriminator is not universal.** `publishable(errors.New(…))` must be false, or every cell passes
   for a reason that has nothing to do with the appliance.
2. **The domain is not empty**, and at least one footprint table carries an append-only trigger — otherwise
   the writes are ordinary ones and the RECORD axis is not an axis (`gates/L2.2` `G-L2.2g`'s property).
3. **The control is clean, per detector.** The identical machinery — seed, close, reopen, re-install the key,
   ask — with nothing written must come back with no error at all.
4. **At least one cell was GRADED, per detector** (`d1`) and **at least one page** (`d2`). A sweep in which
   every write was refused, or every damaged record read back without complaint, established nothing.
5. **Every accepted write affected ≥ 1 row.** A tamper that did not apply is `docs/04` #3.

### §8.6 FROZEN — WHAT `G-RFT-d` ADDS TO §7

```go
(*knowledge.Store).Query(ctx context.Context, q knowledge.Query) ([]envelope.Envelope, error)
knowledge.Query{Limit int}
knowledge.MaxLimit
```

`Query` is read for **one printed number** and nothing is graded against it (§8.4).

---
