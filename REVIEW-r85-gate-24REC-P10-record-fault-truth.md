# REVIEW r85 — `gates/record-fault-truth` for `24REC-P10`, and the three contract corrections `258635cc` earned

**Phase: C (gate the next work).** No unit was mid-build. `24REC-P10` (**HIGH**, prover 117) is the
highest-graded `OPEN · REVIEWER` row and its own text says *gate first*, so it took this pass ahead of
`24SPILL-P48`, which is next.

**No product code was written. `TODO-*.md` and `REPORT-*.md` were not touched.**

| | |
|---|---|
| gates added | `gates/record-fault-truth/` — `CONTRACT.md` + **three arms** (`G-RFT-a`, `G-RFT-b`, `G-RFT-c`) |
| gates amended | `gates/destroyed-warning/CONTRACT.md` — four amendments, change-log entry 2, **no arm exists to have been weakened** |
| mutants written | **none, and that is the protocol** — mutants are the ACCEPTANCE pass (`docs/03`), after the builder makes this green. There is no `mutants/` directory, which is the mechanical fact that says so |
| orientation | `./scripts/mutants.sh --exam-residue` rc=0, no output, at start **and** at end |

---

## §1 THE STATE THE UNIT IS IN, VERBATIM

```
$ go test -tags gate ./gates/record-fault-truth/ -count=1 -timeout 20m
--- FAIL: TestGRFTa_APublishedRecordFaultIsAStatementAboutTheRecord (0.13s)
--- FAIL: TestGRFTc2_AClientHangupMustNotRefuseTheOperatorsSurfaces (2.48s)
FAIL    superconductor/gates/record-fault-truth 4.180s
```

`G-RFT-b` (the census) and `G-RFT-c1` (the positive half) are **GREEN**, and both must stay green. The two
reds are the finding. That is the correct authoring state.

### `G-RFT-a` — the matrix, and it prints

```
G-RFT-a MATRIX — recordEnvelope, which publishes on the error of (*knowledge.Store).Append
  record \ read                        | a healthy read | the client hung up | waited too long | store closed
  nothing was done to it               | ok             | not-pub ✓          | not-pub ✓       | not-pub ✓
  the newest row was deleted           | PUB ✓          | not-pub ·          | not-pub ·       | not-pub ·
  a row was deleted from the middle    | PUB ✓          | not-pub ·          | not-pub ·       | not-pub ·
  a row's contents were edited         | PUB ✓          | not-pub ·          | not-pub ·       | not-pub ·
  the high-water anchor was removed    | PUB ✓          | not-pub ·          | not-pub ·       | not-pub ·
  the anchor itself was rewritten      | PUB ✓          | not-pub ·          | not-pub ·       | not-pub ·

G-RFT-a MATRIX — attestRecord, which publishes on the error of (*knowledge.Store).VerifyRecord
  nothing was done to it               | ok             | not-pub ✓          | not-pub ✓       | not-pub ✓
  the newest row was deleted           | not-pub ✗      | not-pub ·          | not-pub ·       | not-pub ·
  a row was deleted from the middle    | not-pub ✗      | not-pub ·          | not-pub ·       | not-pub ·
  a row's contents were edited         | not-pub ✗      | not-pub ·          | not-pub ·       | not-pub ·
  the high-water anchor was removed    | not-pub ✗      | not-pub ·          | not-pub ·       | not-pub ·
  the anchor itself was rewritten      | not-pub ✗      | not-pub ·          | not-pub ·       | not-pub ·
```

**Two things fall straight out of the printed grid that no prose had:**

1. **The writer's column is a clean `PUB ✓` on all five tamper classes.** `24REC-P9`'s relation — *the set the
   WRITE path publishes must not be a proper subset of the set the BOOT verifier detects* — **holds at HEAD,
   measured.** That column is also this arm's INSTRUMENT-BITES control: without one publishable cell
   somewhere in the matrix, every *"must not be publishable"* cell passes for free.
2. **The two detectors' columns are identical on the plumbing reads and opposite on the tampers.** That is
   `24REC-P10`'s headline, rendered: *the two detectors agree on what a tamper costs and not on what a tamper
   is.*

### `G-RFT-c2` — the effect, reproduced end to end on the FIELD build

```
scd: RECORD DOES NOT ATTEST — the BOOT-TIME verifier walked the append-only record's hash chain and its
out-of-table anchor at a store-install seam and they do not verify (24REC-P5). … REFUSED until the record is
restored or the mission re-provisioned: record verify: query: context canceled
scd: provision/ingest OK — staging corpus written at …/stage/corpus.db and served store reopened
```

`/v1/transparency` 503, `/v1/worthalook` 503, `/v1/ask` 503 — over a record nobody touched, after an ingest
that succeeded. The prover's measurement reproduces exactly, including the false sentence landing
**immediately before** `provision/ingest OK`.

---

## §2 WHY THREE ARMS AND NOT ONE — EACH REFUSES A GREEN THE OTHERS ACCEPT

| a fix that… | `G-RFT-a` | `G-RFT-b` | `G-RFT-c` |
|---|---|---|---|
| passes `context.Background()` at `provision_ingest.go:201` (**the cheapest green**) | **RED** | green | green |
| carries the verdict out of `VerifyRecord` but still publishes on `err != nil` | green | green | **RED** |
| matches on `context.Canceled` | **RED** (deadline + closed store) | green | green |
| deletes the publish entirely | **RED** (instrument dead ⇒ INCONCLUSIVE) | **RED** (no caller) | **RED** (c1) |
| adds a third detector publishing on `err != nil` | green | **RED** | green |

The middle row is the one that matters most and is the reason this unit is not one file: **`G-RFT-a` grades
the ORACLE'S ERROR and cannot see what the caller does with it.** `cmd/scd` is `package main` and cannot be
imported — `24REC-P5`'s own law, one detector further along — so the only way to reach the
verdict→publication hop is the shipped binary over the wire, and that is `G-RFT-c`.

**And the escape from the exemption the finding names.** `G-L2.2j` already has the cancel, deadline and
closed-store cases and still cannot see this, because it grades `Append` **against `VerifyRecord`**. Grading
`VerifyRecord` against `Append` would rotate the exemption by one seat and nothing else. So `G-RFT-a`'s ground
truth is **its own construction** — a record is tampered iff this gate applied a statement that affected ≥ 1
row to a record that verified healthy immediately before — and it grades **only the two determinate
quadrants**, printing the indeterminate one (`tampered × broken read`) as `·`. A cancelled read of a tampered
record has learned nothing, and an arm that graded it would be asserting an opinion I cannot defend.

---

## §3 MY OWN ERRORS, NAMED — AND ONE OF THEM ALMOST RETRACTED A HIGH FINDING

**⭐⭐ (1) `G-RFT-c2` PASSED ON ITS FIRST RUN, OVER THE LIVE DEFECT.** The arm closed the client connection as
soon as the fake embedder was reached and then raced the rest of the ingest: the corpus is one document, the
embedder answers in microseconds, and promote → reopen → `attestRecord` finished **before the server's
background read noticed the peer was gone**. Everything else in the arm was correct — the ingest reached the
seam, the swap committed, the canary served, the non-vacuity proof passed. It reported PASS.

> **A GREEN FROM A TIMING-DEPENDENT ARM IS A GREEN ABOUT THE TIMING, NOT ABOUT THE PROPERTY. AND IT IS
> INDISTINGUISHABLE FROM A GREEN ABOUT THE PROPERTY, INCLUDING TO THE PERSON WHO JUST WROTE IT.**

Had I written the pass up I would have reported that a HIGH finding was **not reachable over the wire** — a
retraction of a correct finding, produced by an arm I authored, on evidence I generated. The fix is in the
gate and commented there: **hold the appliance's dependency, do not lengthen a sleep.** The fake embedder now
blocks its first response until the hangup has been made and given time to land. A slow dependency is not a
fake appliance; every part of the product in that arm is still the real one. `sleep`-tuning would have bought
a flaky arm that goes green on a fast box, which is the same defect wearing a number.

**(2) I reasoned about `net/http` instead of measuring it, and the reasoning was wrong.** When c2 passed I
concluded from reading Go's source that `registerOnHitEOF` means a client hangup can never cancel
`r.Context()` in this handler, because `json.Decoder.Decode` returns on the closing `}` without reading to
EOF. Plausible, specific, and false — measured in twelve lines (`/tmp`, both a decode-only and a
decode-then-drain handler, raw socket, close after 300 ms): **`ctx.Err()=context canceled` in both.** This is
the standing law (*measure the mutation, never reason it*) arriving in the one place it is easiest to skip —
reasoning about the **runtime**, not about the product.

**(3) `gates/destroyed-warning` §4(c) was mine, at `r84`, and it is dead.** I authored it from a **reading**,
titled it *"the sharpest instance in the package"*, and nominated it in §5 as the recommended manufacture. The
builder drove it: `closeErr` is nil on 17 of 17 damageable pages, and its callee is already seamed so it could
never have spoken anyway. Corrected in §4 below. The one thing that worked is that the paragraph **marked
itself as a reading and named the measurement that would falsify it** — which is the only reason the next
pass drove it instead of freezing an arm over it.

---

## §4 `gates/destroyed-warning/CONTRACT.md` — FOUR AMENDMENTS, AND WHY THIS IS NOT WEAKENING A GATE

**Recorded reason, as §4 of the protocol requires.** The contract is frozen; no arm exists. Every amendment
makes the un-authored arms **harder**, and three of the four were routed to me by the builder with an argument
and a measurement (`REPORT-frontier-dry-builder-258635cc.md` §7). All four are landed:

1. **§2 gains P4 — STRAND PROVENANCE, a third axis.** *A strand returned by an already-seamed callee can never
   carry the engine's words, so a composition all of whose strands are seamed is positionally exposed and
   dynamically silent forever.* Measured against the product's own `speaksForTheEngine`.
2. **§4(c) re-marked MEASURED AND DEAD.** Reasoning retained, premise replaced, with the run that killed it.
3. **§4(d′) added and promoted in §5 to the recommended manufacture** — `sealed_open.go:536`, the recipe (the
   `-journal`-directory jam, which needs no race), the BENIGN and ENGINE fixtures, `H-b86-5`'s trap, `H-b86-6`'s
   don't-pin-a-page, and the qualification that the scratch is detached moments later so **the arm must not
   claim the plaintext is still on disk at that exit**.
4. **`G-DW-b` conditioned on provenance** (`H-b86-3`). As frozen it graded POSITION alone and would have
   demanded a fix at `sealed_open.go:353` — a site where nothing can ever be destroyed. That is §5's own *"the
   gate driving the wrong fix"* hazard one axis over, and it would have been the contract driving it.

---

## §5 THE BUILDER'S `## HOLES`, EACH RESOLVED OR DEFERRED WITH A REASON

**`H-b86-2` (§4(c) dead) — RESOLVED.** §4 above.
**`H-b86-3` (`G-DW-b` over-reports) — RESOLVED.** §4 above.
**`H-b86-5` (a fixture that looks like it works) — RESOLVED**, landed into `§4(d′)` so the next author does
not spend the same hour. `takeCorpusInventoryCustody` REPAIRS an uninvited index and returns nil.
**`H-b86-6` (3 of 17 pages boot clean) — RESOLVED**, landed as *the arm must SEARCH the damage class, never
pin a page*.

**`H-b86-4` (`--verify-applies` takes the UNIT dir, not `<unit>/mutants`) — CONFIRMED, and it is the
builder's find.** It is already in the standing gotchas as *"it needs a directory argument"*; the builder's
correction is that it needs **the right one**, and the wrong one is loud rather than silent. Nothing for me to
change in `gates/`; recorded here so the operator-lane list can be tightened.

**`H-b86-1` (`go test ./services/knowledge/` is RED at HEAD and was RED at `HEAD~1`) — DEFERRED, and the
builder is right on both counts.** The two failing probes are its own, they fail deliberately, and their
message is *"`[ReopenCorpus]` no longer leak(s), so the recorded open set is STALE. That is good news and it
is still a failure."* **The builder was right not to erase them**: `24SPILL-P47` is still carried `OPEN ·
REVIEWER` in `OPEN-FINDINGS.md` with `H-b82-4` merged into it, the row body is authoritative, and updating a
baseline that holds an open finding's signal would be the builder deciding a finding's status. **I cannot
close that row either** — Dave sets `Status`, and the row's own text widens the class beyond the one call site
the probes baseline against (the boot, `OpenSealed`, needing a fixture with a corpus **and** a search index).

⭐ **The hole is not the stale baseline. It is that A DELIBERATE RED IS INDISTINGUISHABLE FROM AN ACCIDENTAL
ONE, and this package's suite has had no green to regress from for several commits with nobody acting on
it.** That is the same shape as `G-RFT-c2`'s false green in §3, pointing the other way. **This project already
has the answer and it is not being applied here: the A03 committed-RED ledger** — an expected-red is a
*recorded* expected-red, with the finding it holds signal for, or it is indistinguishable from a regression.
**OPERATOR lane** (it is loop machinery, not product, and not `gates/`), and I am not authoring it into
`gates/` for a package whose suite is not a gate.

**Carried, not the builder's and unchanged by me:** `H-b85-1`, `H-b83-2`, `H-b82-6`, `H-p114-1`.

---

## §6 WHAT THE BUILDER WAS RIGHT ABOUT

Four things this pass, and the channel earned every one:

1. **§4(c) was wrong and it drove the route rather than reading it.** That is the eighth time the builder has
   corrected the reviewer's own gate work, and it did it under a `CONTRACT.md` §7 that told it there was
   nothing here to build — it spent the pass on the one thing §7 named as the blocker instead of inventing
   work. That is exactly right.
2. **It refused to touch `gates/`** and routed all four corrections with arguments. The separation held from
   its side; landing them was mine.
3. **`H-b86-5` and `H-b86-6` are gate-authoring gold** — two fixture traps and a rot class, paid for once and
   now written into the contract before any arm exists.
4. **`H-b86-1`'s reasoning about not erasing its own probes** is the correct call on a status question that is
   not the builder's, and it verified the reds were not its own **in a worktree at `HEAD~1`** rather than
   asserting it.

---

## §7 HOLES — MINE

**`H-r85-1` — `24REC-P10`'s availability class (b) is NOT fully covered, and the gap is the prover's own.**
`CONTRACT.md` §6 records it: full disk (`ENOSPC`), partial write and bit rot at `attestRecord` are in scope
for the property and are **not** in `G-RFT-a`'s READ axis, because nobody has driven them there — the prover's
pass-117 report marks *"no real `ENOSPC` at `attestRecord`"* as its own gap. An arm asserting a shape nobody
has seen fire is the vacuity this unit was opened over (`gates/destroyed-warning` §7, the same mistake I made
at `r84`). **The READ axis is a class in the context dimension and a SAMPLE in the availability dimension**,
and it says so. When the prover drives `ENOSPC` there, the axis grows and no other part of the unit changes.

**`H-r85-2` — `G-RFT-c` needs `python3` + `ingestion/` and takes ~2.5 s of real boot.** It is not `livegate`
(the fake embed host is `G-RH-f`'s proven route, so no hardware day), but it is not hermetic either: a box
without the ingestion program's interpreter gets INCONCLUSIVE, not a pass. That is the right failure
direction; recorded so a future CI red is read correctly.

**`H-r85-3` — `G-RFT-b` keys the census on the NAME `publishRecordFault`.** If the publish site is renamed the
arm reports INCONCLUSIVE rather than censusing nothing, which is the correct fail direction, but it is still a
name. There is no better handle: `cmd/scd` is `package main`, so there is no reflective census and the linker
oracle answers *"is this symbol alive"*, not *"who calls it"*.

---

## §8 THE COMMANDS

```sh
git log --oneline -8 ; ./scripts/mutants.sh --exam-residue          # rc=0, no output, start AND end
gofmt -l gates/record-fault-truth/                                  # clean
go vet -tags gate ./gates/record-fault-truth/                       # clean
go test -tags gate ./gates/record-fault-truth/ -count=1 -timeout 20m   # §1, verbatim
find gates -type d -name mutants | sort | while IFS= read -r d; do
  ./scripts/mutants.sh --verify-applies "$(dirname "$d")"; done     # after the commit — §9
```

⚠️ `gates/record-fault-truth` has **no `mutants/` directory**, so it is not in that sweep and must not be. It
appears there at ACCEPTANCE, after the builder is green.
