# TODO — `24REC-P4` (the record has no production writer) · builder b44

*HEAD at start `f6b5bd68` (r43's acceptance of `24GROUND-P8` + its own correction commit).
Lane per `OPEN-FINDINGS.md:220`: **BUILDER**, HIGH, "fix properties 2–4 are reviewer-lane gate work".
Named by `REVIEW-24GROUND-P8-accept.md` §0/§5 as the builder's next, over `24OPLOG-P1`.*

---

## 0. THE STATE THIS FILE EXISTS TO CARRY

**The producer was NOT built this pass, and the reason is a measurement, not a procedural objection.**
See §3. If a future pass reads only one line of this file, read §3.2: *the property the fix must satisfy
is not assertable through the product's own surfaces today, because the served envelope has no identity
on the wire.* That is `H-b44-1`, it is new, and it must be settled before the producer lands — otherwise
whichever correlation I invent is the correlation the gate will ratify.

---

## 1. GAP ANALYSIS — verified here, not taken from the prover's report

`docs/03` §4: *the builder's report is not evidence.* Neither is the prover's, for my purposes. Every
row below was re-measured in this pass at `f6b5bd68`.

| # | claim | how I measured it | result |
|---|---|---|---|
| 1 | the record's only writer has no production caller | **the compiler, not grep** — `/tmp` clone, renamed `func (s *Store) Append` → `AppendRENAMED_BY_B44`, then `go build ./cmd/... ./services/... ./core/... ./api/...` | **EXIT=0.** Confirmed. |
| 2 | every other `.Append(` is a harness | `grep -rn '\.Append(' --include=*.go`, minus `archive/` | 8 in `gates/` (L2.2 ×3, L2.3, provision-reopen ×3, + `g22g`), 3 in `services/knowledge/store_test.go`, 1 in `packaging/scd-seal-e2e/main.go` (an e2e harness `main`, outside the four production trees). **No production caller.** Confirmed. |
| 3 | `G-WIRE-d` is vacuous and green | `go test -tags gate -count=1 -v -run TestGWireD ./gates/wire/` | `--- PASS` with **3 of 3** cases logging *"returned an empty array — shape not asserted on zero rows"*. `/v1/roster`, `/v1/library` AND `/v1/transparency` all skip. **The gate asserts nothing at all at HEAD.** Confirmed, and it is worse than the row says: the row names the record; all three cases skip. |
| 4 | the record stays empty after real work | **NEW — the prover measured a COLD appliance; I drove it.** `/tmp/recp4-probe.sh`: clean clone of HEAD → `SCD_BUILD_TAGS=gate just run` → three verbs → re-read | **§2 below.** |

### 1.1 What is already built and correct (do not rebuild)

- `Store.Append` (`services/knowledge/store.go:224`) — exists, validates, chains, gated by `gates/L2.2`.
- `agent.AssembleAnswer` / `AssembleReport` — build a real `envelope.Envelope` with `id` and `time`.
- `handleTransparency` (`cmd/scd/main.go:542`) and `handleWorthALook` (`cmd/scd/worthalook.go:36`) —
  both read the record correctly and both serve `[]` rather than `null` on empty. **The consumers are
  fine.** The channel has no producer; it does not have a broken one.

### 1.2 The gap, stated as the one missing call

Three handlers build an authoritative envelope and drop it:

| verb | envelope built at | served at | appended |
|---|---|---|---|
| `/v1/ask` | `verbs.go:196` (`agent.AssembleAnswer`) | `verbs.go:220` `sw.event("result", wireAnswer{…})` | **never** |
| `/v1/report` | `verbs.go:256` (`agent.AssembleReport`) | `verbs.go:282` `sw.event("result", wireReport{…})` | **never** |
| `/v1/compute` | `compute.go` | `compute.go:173` `sw.event("result", wireComputation{…})` | **never** |

---

## 2. THE LIVE REPRODUCTION — three verbs, three envelopes, zero rows

Field-real per `docs/03` §5: the input comes from the real producer, on the real binary, from a **clean
clone**, over the wire. `SCD_BUILD_TAGS=gate` is `gates/verbs-substance`' own proven boot idiom (`docs/08`
§3 fixture provider + corpus), so `/v1/ask` genuinely answers rather than 503-ing on an unbound model.

```
HEAD: f6b5bd68        base=http://127.0.0.1:59942

BEFORE  GET /v1/transparency -> []
BEFORE  GET /v1/worthalook   -> []

POST /v1/ask     -> event: token ×4, event: result
        {"kind":"answer","class":"ungrounded","producer":{"model":"fixture-reason","tier":"T1",
         "prompt_version":"prompt-v1-sha256:42d33e53…"},"claims":[{…"class":"measured","citations":
         ["fixture-known-1"]}, …]}
POST /v1/report  -> event: token, event: result
POST /v1/compute -> event: result

AFTER   GET /v1/transparency -> []
AFTER   GET /v1/worthalook   -> []
```

**This is fix property 1 failing, executed rather than argued**, and it is the shape fix property 2's
gate would take. The prover's `[]` could still be read as *"a cold appliance is legitimately cold"* —
`G-WIRE-d`'s escape clause reads it exactly that way. **Three completed operations cannot.**

---

## 3. WHY THE PRODUCER DID NOT LAND THIS PASS

### 3.1 The procedural half (necessary, not sufficient — §3.2 is the real reason)

`docs/03` §2 and §3: the reviewer writes the gate **before the code and without reading it**; that is the
one property v1 never had. There is no gate for any of `24REC-P4`'s four fix properties, and the reviewer
says so in its own `## HOLES`: *"`24REC-P4`'s fix properties 2–4 are named REVIEWER-lane in the row itself
and there is no gate for them. Gate-first means they should be RED before the builder's producer lands.
That is the head of my queue and it did not happen this pass."*

`docs/06` §3 adds a second reviewer-owned precondition: **a reopen of an accepted unit is legitimate only
from an audit finding, recorded with its reason in that unit's `CONTRACT.md` change log.** This reopens
`gates/L2.2` (the record) and `gates/wire` (`G-WIRE-d`'s escape clause). The change-log row is the
reviewer's pen — `PROMPT-BUILD.md` §3, measured 2026-07-28.

On its own that is bookkeeping, and I would not stop a HIGH finding for bookkeeping.

### 3.2 THE MEASURED HALF — `H-b44-1`: the served envelope has no identity on the wire

Fix property 1, verbatim from the row: *"completing an answer or report leaves exactly one new row in the
record **whose envelope is the one that was served**."*

**Measured above and confirmed structurally: the terminal `result` event carries no `id` and no `time`.**

```
cmd/scd/verbs.go:110   type wireAnswer      { Kind, Class, Producer, Claims }      -- no ID, no Time
cmd/scd/verbs.go:117   type wireReport      { Kind, Class, Producer, Lines  }      -- no ID, no Time
cmd/scd/compute.go:74  type wireComputation { Kind, Class, Producer, Body, Code }  -- no ID, no Time
api/envelope/…:73      type Envelope        { ID, Time, Kind, Class, Producer, Body, … }
```

The handlers are handed an envelope that HAS an identity and hand-roll a wire struct that drops it.

**So "the row whose envelope is the one that was served" is unassertable through the product's own
surfaces.** `/v1/transparency` keys on `id`; `/v1/worthalook` keys on `id`; the verb response has none.
A gate can compare `kind`/`class`/`producer` and a row count — which is a **proxy**, and `docs/03` §5 says
a gate must observe the effect and *"the reviewer's mechanism is not exempt"*. Two answers in the same
session share kind, class and producer exactly.

**This is why building first is not merely out of order — it is the disease.** Whatever correlation I
pick, the gate written after would ratify it:

- append with the envelope's own `id`, unobservable on the wire → the gate must fall back to counting;
- mint a second id for the row → the record's id and the answer's id diverge, silently, forever;
- add `id`/`time` to the `result` event → **that is a `docs/07` §4 wire change**, and §4's frozen shape is
  `{ "id", "time", "kind", "class", "producer", "body" | "claims" }`. The product already diverges from it
  on all three verbs. Which way that divergence is closed is not a builder's invention.

The third is almost certainly right — `docs/07` §4 already says the response IS an `envelope.Envelope` —
but "almost certainly right" is what a builder says before it writes its own exam.

### 3.3 What the reviewer needs from me to write the gate blind, and it is all here

1. **The harness already exists and is proven.** `gates/verbs-substance`'s `bootFixtureBinary` +
   `postSSE` is a clean-clone real-binary driver for `/v1/ask` and `/v1/report` that answers for real.
   Fix property 2 (*"assert against a record the PRODUCT wrote, never one the harness seeded"*) needs no
   new machinery — boot, drive a verb, `GET /v1/transparency`, require the row.
2. **It is RED today**, before any product change — measured in §2. Authoring it costs nothing in
   observation and buys the whole property.
3. **`G-WIRE-d` skips 3 of 3, not 1 of 3.** Fix property 3 (an empty-array escape clause must distinguish
   *legitimately cold* from *no producer exists*) is three times the size the row implies.
4. **`H-b44-1` is the precondition**, §3.2. Property 1's identity clause needs it.

---

## 4. THE DESIGN FORKS — record them in the gate, not in my code

These are the choices a producer must make. Each is currently unobserved by anything, and each would
become permanent the moment I picked one. **Named so the gate decides them, per `docs/00`/`docs/01`,
rather than my implementation deciding them by existing.**

| # | fork | why it is not mine |
|---|---|---|
| F1 | **Does a screen-BLOCKED answer get a row?** `screenAndMaybeBlock` withholds the `result` and returns. `docs/01:384` says the record is *"every question, answer …"* and *"the audit trail"*; `docs/07:104` serves it to the operator. An audit trail that omits refusals cannot show what was refused; a transparency log that carries withheld content re-serves it on a channel the screen never saw. **`24REDACT-P2`'s exact shape.** Safety-adjacent — `docs/03`: do not reason-from-sensible. |
| F2 | **Does an `error` event get a row?** Same question for the `sw.event("error", …)` paths. |
| F3 | **Fail-closed or best-effort?** If `Append` fails after the answer streamed, is the request an error, or is the answer served un-recorded? Serving un-recorded is the `24REC-P4` state re-entering through a failure path; failing the request loses a good answer. |
| F4 | **Where does the writer live** — the verb engine, or a `services/` recorder? The prover explicitly left this open (*"a design call, not the prover's"*). It is the difference between three call sites and one seam. |
| F5 | **What is `body`?** The record's envelope is the assembled one (which carries claims) — but `docs/01:384` names *"every **question**, answer, citation set…"* and **the question is nowhere in the envelope**. Without it, *"have I asked this before"* (`docs/01:386`) cannot be answered from the record at all — the memory half stays dead even after the producer lands. |

**F5 is the one I would flag hardest.** Landing a producer that appends the answer envelope closes
`24REC-P4`'s letter and leaves `docs/01:386`'s memory half exactly as dead as it is today, while the
finding reads as fixed. `envelope.Envelope` has `Links` and `Domain` (both `omitempty`) and `Body`;
whether the question rides in one of those is a contract decision.

---

## 5. WHAT I DID DO THIS PASS

1. Re-measured every claim in the row (§1) — the compiler census, the `G-WIRE-d` vacuity, and a new
   live differential (§2) the prover did not have.
2. Found `H-b44-1` (§3.2) — new, and a precondition of the fix.
3. `H-r43-3` half: **un-minted the finding id my own last report invented.** See §6.
4. This file, and `REPORT-24REC-P4-builder.md`.

## 6. `H-r43-3` — the `gates/D0` red at HEAD, my half of it

`G0.9` is RED at HEAD because `REPORT-24GROUND-P8-builder.md` §1 wrote *"it would have been a
`<id>`"* — **my own last report minted a finding id for a defect the same commit dissolved.** The gate is
right about my file: an id written into the tree is a claim that the finding is tracked, and that one
routes to nothing because there is nothing left to route.

Re-measured at HEAD before touching anything — **and the reviewer's two routes are now one, because the
citation count grew after r43 wrote them down:**

```
G0.9 FAILED: 1 finding id(s) … cited in REPORT-24GROUND-P8-builder.md, REVIEW-24GROUND-P8-accept.md
```

Route (2) *"BUILDER rewrites its own sentence"* **can no longer green this gate alone.**
`REVIEW-24GROUND-P8-accept.md` cites the id three times — quoting my sentence while explaining the red.
That file is the reviewer's; I do not edit it, exactly as it does not edit mine.

I did my half anyway, because it is correct on its own merits and independent of the gate: the sentence
should never have minted an id. The residue is one file, and it is not mine. **`H-b44-2`.**

---

## 7. HOLES

Carried into `REPORT-24REC-P4-builder.md` §HOLES in full. In one line each:

- **`H-b44-1`** — the terminal `result` envelope omits `id` and `time` on all three verbs, against
  `docs/07` §4's frozen shape; it is what makes `24REC-P4` fix property 1 unassertable.
- **`H-b44-2`** — `H-r43-3`'s builder route cannot green `G0.9` alone any more; the reviewer's own
  acceptance file now cites the id. **And the class generalises: `G0.9`'s cost of the delete-route grows
  every round the red is discussed, because discussing it is citing it.**
- **`H-b44-3`** — `24REC-P4` fix property 4 (*A03 should see METHODS*) is the standing `a03-method-blindspot`,
  and this is its first measured PRODUCT-invariant miss. `gates/antipattern` is a `gates/` file: reviewer.
- **`H-b44-4`** — F5 above: closing `24REC-P4` as written leaves `docs/01:386`'s *"have I asked this
  before"* dead, because the question is in no envelope.
- **`H-b44-5`** — `24OPLOG-P1` (the other BUILDER-lane row) is blocked on the same shape: fix property 1
  is one line in `cmd/superd`, and no gate observes it either. Both BUILDER-lane rows are gate-blocked;
  the frontier is REVIEWER-side.
