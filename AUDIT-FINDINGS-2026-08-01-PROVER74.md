# Prover pass 74 — out-of-loop falsification at `f7d915ce`

*Pass 73 (`04aaadab`) closed with an explicit instruction to itself: **"Pass 74 should open on the seams, not
on `gates/known-set`"** — because 5 of its 6 probe classes had been on that one unit for a fifth consecutive
pass, and the single class that left it found the higher-severity finding on its first attempt. This pass
honoured that instruction. It did not open on `gates/known-set` at all.*

**Method: pass 73's class 6 — PROBE THE DELIVERY, NEVER JUST THE CONTENT — generalised past the unit that
produced it, exactly as that class's own note said it should be: to "every operator-facing, fail-safe-disclosure
and audit-record channel in the tree."** The record is the audit-record channel. It is the one this pass found.

---

## 1. `24REC-P4` — **THE APPEND-ONLY RECORD HAS NO PRODUCTION WRITER. THE APPLIANCE RECORDS NOTHING IT DOES.**

**Severity: HIGH.** Four rounds of work (`24REC-P1`, `-P2`, `-P3`, plus `carryRecord`) have perfected the
tamper-evidence of a table that, in the field, **is never written to.**

### Where

| Site | What it is |
|---|---|
| `services/knowledge/store.go:224` | `func (s *Store) Append(...)` — **the only path that inserts a row into `record`** |
| `services/knowledge/record_chain.go:230` | `carryRecord` — the *only* other `INSERT INTO record`, and it copies `src`→`dst` verbatim |
| `services/agent/answer.go:121` | `envelope.New(...)` — the fully-formed, validated answer envelope **is built** |
| `cmd/scd/verbs.go:219-224` | *"The one authoritative envelope. Provenance (class, producer, citations) lives ONLY here."* — **emitted to the SSE wire, then the function returns. Never appended.** |
| `cmd/scd/verbs.go:283-285` | same shape on the report path |
| `cmd/scd/main.go:542` | `handleTransparency` — **reads** the record |
| `cmd/scd/worthalook.go:36` | `handleWorthALook` — **reads** the record |

### The property claimed

- `docs/01-ARCHITECTURE.md:384` — **"The record | *what the system has done* | Every question, answer, citation
  set, computation and report — timestamped, provenanced, carrying the model + tier + prompt version that
  produced it. Append-only."**
- `docs/01-ARCHITECTURE.md:386` — **"The record is the memory and the audit trail at once"**, and is what makes
  *"have I asked this before"* work.
- `docs/02-DELIVERABLES.md:54` (L2.2) — *"the record (**what the system has done**; append-only)"*.
- `docs/00-PRODUCT.md` §3 lists the record among what makes this **NATSEC rather than a RAG app**; §-zeroize
  names it the "evidentiary record".

### The effect MEASURED

**(a) The compiler says there are zero production callers.** Renaming the sole writer and rebuilding the
entire product tree:

```
$ perl -pi -e 's/func \(s \*Store\) Append\(/func (s *Store) AppendRENAMED_BY_PROVER(/' services/knowledge/store.go
$ go build ./cmd/... ./services/... ./core/... ./api/...
EXIT=0
```

**Every production package still compiles with the record's only writer renamed out of existence.** This is not
a grep result; it is the type checker's verdict over `cmd/`, `services/`, `core/` and `api/` together.

**(b) The live binary serves an empty record on both operator surfaces.** `just run` on a clean clone of HEAD:

```
/v1/transparency => []
/v1/worthalook   => []
/v1/status       => {"status":"never-fired"}
```

**(c) The gate that would have noticed asserts nothing — and says so itself.** `G-WIRE-d`, whose stated purpose
is *"the read surfaces DECODE to their documented required-key shapes"*, run against the real binary:

```
$ go test -tags gate -count=1 -p 1 -v -run TestGWireD_ReadShapesDecode ./gates/wire/
    g_wire_transport_test.go:225: G-WIRE-d: /v1/roster returned an empty array — shape not asserted on zero rows.
    g_wire_transport_test.go:225: G-WIRE-d: /v1/library returned an empty array — shape not asserted on zero rows.
    g_wire_transport_test.go:225: G-WIRE-d: /v1/transparency returned an empty array — shape not asserted on zero rows.
--- PASS: TestGWireD_ReadShapesDecode (3.90s)
```

**All three of its three cases take the empty-array escape. The gate is 100% vacuous at HEAD and passes.** Its
own comment is honest — *"a silent skip must not read as coverage"* — but it emits `t.Logf`, which nothing
reads, and returns green. (`/roster` and `/library` are empty because the clone is unprovisioned, which is a
legitimate cold state; **`/transparency` is empty structurally**, per (a) — no provisioning, no operation, and
no amount of use can ever put a row in it.)

**(d) `carryRecord` cannot rescue it.** Its two callers (`store.go:95`, `sealed_open.go:193`) copy store→store
on reopen/seal-swap. With no appender anywhere, `src` is always empty, so carry is empty→empty. **Empty is the
record's fixed point.**

### Why the gate AND its mutant both missed it — the structural reason (`docs/06` §0)

**The harness is the record's only writer.** Eight `.Append(` call sites across **seven gate files in four
units** — `gates/L2.2` (×3), `gates/L2.3`, `gates/provision-reopen` (×3) — each seed the rows whose
tamper-evidence they then prove. Every property ever gated about the record has been gated over rows **the test
put there.**

This is precisely the shape pass 73 measured one unit over in `24OPLOG-P1`, where `gates/superd:221` and
`run.sh:151` both supplied the file descriptor `spawn()` leaves nil: **the harness makes the channel work, so
no mutant of the product can red it.** Here it is worse, because there is no product-side mechanism to mutate
at all — a mutant can only perturb code that exists, and *the call that should exist is the defect.*

And the one gate positioned to catch it — `G-WIRE-d`, which boots the **real binary** and would have seen the
empty array — **excuses the empty array by design.** The escape clause was written to tolerate a legitimately
cold appliance and cannot distinguish that from a channel with no producer. The two states are
indistinguishable at the surface, which is exactly why the property has to be asserted somewhere else.

`A03` (`gates/antipattern/antipattern_test.go:96`) cannot see it either: it filters on `fn.Recv == nil`, so
**exported METHODS are invisible to it** — the known method blindspot. `Append` is a method. A dead top-level
`Append` would have been caught the day it was written.

### Reachability / blast radius

- **Two production operator surfaces are permanently empty**, both authenticated and both documented in
  `api/wire/wire.go` and `docs/07-APP-API.md:104`: `GET /v1/transparency` (the L5.4 transparency log) and
  `GET /v1/worthalook` (the Tier-2 *worth a look* list, `docs/01` §2.4, `docs/02` L3.5/L5.2).
- **A whole built-and-gated unit runs only on empty input in production:** `services/agent/salience.go`
  (`agent.Rank`), `gates/worthalook` (**ok, 4.345s** — green, over fixtures it supplies itself).
- **The "memory" half of `docs/01:386` does not exist.** *"Have I asked this before"* has no data to answer from.
- **The evidentiary record of a NATSEC appliance is empty.** An operator who is asked to justify what the box
  told them has nothing to produce; four rounds of tamper-evidence protect a table with no rows.
- **Not a regression, and not disclosed.** I searched `gates/*/CONTRACT.md`, `BUILD-QUEUE.md` and `docs/*.md`
  for any statement that the record has no writer yet: **none exists.** `gates/L2.2/CONTRACT.md` documents
  `Append`'s signature and its 2026-07-27 anchor rewrite and never mentions that nothing calls it.
  `gates/worthalook/CONTRACT.md:28` treats *"an empty record"* as an edge case to serve `[]` for, not as the
  permanent state. **The consumers were built and gated before the producer existed** — which is itself the
  tell: three readers were specified, built, gated and accepted against a channel nobody had wired a writer to.

### Fix shape — a property for the reviewer to gate, never code

1. **The authoritative envelope must be recorded, not merely transmitted.** `cmd/scd/verbs.go:219` calls
   `ans.Envelope` *"the one authoritative envelope"* where *"provenance lives ONLY here"* — a value with that
   description that reaches only a transient wire event is retained nowhere. **Property: completing an answer
   or report leaves exactly one new row in the record whose envelope is the one that was served.**
2. **The gate must be asserted against a record the PRODUCT wrote, never one the harness seeded.** This is the
   generalisation of `24OPLOG-P1`'s fix property 3, and it is the property that would have been red from the
   day `handleTransparency` was written: **drive a real operation through the real binary, then read
   `/v1/transparency` and require the row.** Every current record gate seeds its own rows and therefore cannot
   fail this way.
3. **An empty-array escape clause in a shape gate must distinguish "legitimately cold" from "no producer
   exists."** `G-WIRE-d`'s skip is currently unconditional and unconditionally green. **Property: a read
   surface whose emptiness the gate excuses must have a gate elsewhere proving the surface is non-empty after
   the operation that populates it** — otherwise the skip is permanent and the gate is vacuous forever.
4. **`A03` should see methods, not only top-level funcs.** Recorded as the standing method blindspot; this
   finding is the first measured case where it hid a *product invariant*, not merely a dead helper.

**Note on lane and scope.** Whether the writer belongs in `cmd/scd`'s verb engine (at the two envelope sites)
or behind a `services/` recorder is a design call, not mine. And **whether the record was deliberately deferred
to a later phase is Dave's to say** — but if so it is undisclosed in every contract and every queue row I
searched, while three of its consumers are built, gated and accepted, which is the asymmetry that makes this a
finding rather than a schedule.

---

## 2. TRIPWIRES — ALL FIVE EXECUTED, none unreachable-by-prover

| # | Property | Verdict |
|---|---|---|
| 1 | **The seal fails closed** | `gates/provision-dek` **ok** 0.288s |
| 2 | **The sandbox denies network by enforcement** | `TestG12a_NetworkDeniedByEnforcement` **`--- PASS` 0.09s** (`-tags 'gate livegate'`, `./gates/L1.2/`) |
| 3 | **Provenance never launders** | `gates/L2.1` **ok** 0.298s |
| 4 | **The record is append-only** | `gates/L2.2` **ok** 0.439s |
| 5 | **No unauthenticated file read on the loopback API** | `TestGStoreI_TraversalTagFailsClosed` **`--- PASS` 0.00s** (`./gates/STORE/`) |

**Tripwire 4 needs a caveat this pass, and it is §1's finding in one line: the record is provably append-only,
and provably never appended to.** The tripwire is true and green; it is also, in the field, a statement about
an empty table. That does not weaken the gate — it re-scopes what its green means, and no future pass should
read tripwire 4 as evidence the audit trail works.

⚠️ Tripwire 3's LIVE half (`G13b`/`G13e`, real-model swap refusal) was **not** run this pass; the gate half is
green. Last genuinely proven live: pass 72 (`TestG13b_SwapOnRealModelRefused` PASS 1.73s) — two passes stale.

---

## 3. PROBE CLASSES RUN THIS PASS (5)

1. **PROBE THE DELIVERY, NEVER JUST THE CONTENT, GENERALISED TO A NEW CHANNEL** (pass 73's class 6, applied off
   its home unit as its own note directed). Produced §1.
2. **ASK WHETHER A CHANNEL HAS A PRODUCER, NOT WHETHER IT HAS A CONSUMER** (NEW, and the productive one). The
   loop's dead-wiring instinct — `A03`, `docs/04` #11/#12 — is entirely **consumer**-directed: it hunts symbols
   nothing calls. **The dual defect is a consumer with no producer, and nothing in the tree looks for it.**
   Three built, gated, accepted readers sat on a channel with no writer for the whole build.
3. **FALSIFY A CALLER CENSUS WITH THE COMPILER RATHER THAN WITH GREP** (NEW). Renaming the symbol and rebuilding
   the product turns "I found no callers" into "there are no callers", and it is one command.
4. **READ A GATE'S SKIP PATH, NOT ITS VERDICT** (sharpened from pass 71's *read the arms, never the pass*). A
   `t.Logf`-and-`continue` is a silent skip wearing a green badge; `G-WIRE-d` takes it on 3 of 3 cases.
5. **RUN THE SAME DELIVERY PROBE AGAINST A SECOND CHANNEL TO AVOID A ONE-NOTE PASS** (standing discipline).
   Applied to the capability ledger — **cleared**, see C3.

**Coverage, honestly.** Zero probes on `gates/known-set` this pass, which was the instruction and is the right
correction — but it means **`24GROUND-P8`/KS-5, built at `8fb2a4f9` and awaiting acceptance, was NOT probed by
this pass.** Pass 69's standing class (*probe the pending fix before the reviewer gates it*) is therefore
**owed** and should open pass 75, before the reviewer accepts. I traded it deliberately for the coverage
correction; the builder's two handbacks (`H-b43-1`, `H-b43-6`) are both self-reported as measured, so the
pending fix is not unexamined, only not examined *by me*.

**§4b intent pass: not run.** `24INTENT-Q4` is still open and unadjudicated on the operator lane, and passes
70–72 each ran §4b; a Q5 on top would be noise. I did run the **self-check**: re-read `docs/00-PRODUCT.md` and
`docs/01-ARCHITECTURE.md` §7.0 from the files *before* leaning on them in §1, rather than from my working
summary. **One correction to my own compression, recorded per §4b's instruction:** my summary held the record
as *"the audit trail"*; `docs/01:386` says it is **"the memory and the audit trail at once"**, and the memory
half — *"have I asked this before"* — is a product function I had dropped entirely. Had I judged §1 from my
summary I would have under-scoped the blast radius to the transparency surface and missed both `worthalook` and
the recall function.

---

## 4. CLEARED — recorded so pass 75 does not re-run them blind

| # | Probe | Result |
|---|---|---|
| C1 | Any indirect/interface-dispatched writer of the record | **None.** Compiler-confirmed: rename `Append` ⇒ `cmd/`+`services/`+`core/`+`api/` all build, EXIT=0 |
| C2 | `carryRecord` as an alternative producer | **No** — store→store copy only, 2 callers, empty is the fixed point |
| C3 | **The capability ledger — same class-6 probe on a second channel** | **LIVE, cleared.** `Registry.Invoke`→`markExercised`→`persist` has real production callers (`cmd/scd/main.go:479` status, `services/agent/loop.go:102` tools). `never-fired` is a genuine runtime state, not a stuck one |
| C4 | Is the missing writer DISCLOSED in any contract/queue/doc? | **No** — searched all `gates/*/CONTRACT.md`, `BUILD-QUEUE.md`, `docs/*.md` |
| C5 | Is `/v1/worthalook` a real production route? | **Yes** — `cmd/scd/main.go:351`, behind `s.product` auth |
| C6 | `gates/worthalook` green over its own fixtures | **ok 4.345s** — green, and its only production input is permanently empty |

---

*Probes torn down; `/tmp/sc74`, `/tmp/sc74probe` destroyed, daemon stopped (`just run-stop`). No product code
and no `gates/` file was written or modified by this pass. `Status` on the row is Dave's.*
