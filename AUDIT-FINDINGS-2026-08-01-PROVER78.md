# PROVER PASS 78 — out-of-loop falsification of `24REC-P8` (`112712a1`) and `G-REC-e`

*Parent audited: `e80ff0da` (pass 77). HEAD audited: `07ac634e`. All verdicts RUN on go1.26.4, darwin/arm64.
Working copy `/tmp/p78`, destroyed at end of pass. Live tree touched only to append this file, the
`OPEN-FINDINGS` row, and the `AUDIT-LOG` entry.*

---

## 0. HEADLINE

**The `24REC-P8` fix is real, correct, and I could not break it on the axis it was built for.** The
discrimination holds in both directions, including under a load class the builder did not test.

**1 finding (HIGH, REVIEWER lane): `24REC-P9` — the publish is wired to the writer's check, and the writer's
check is strictly weaker than the verifier's.** `anchorAgreementTx` compares three things against the anchor
(count, tail `row_hash`, `lastSeq`). `VerifyRecord` compares those *and walks the chain*, recomputing
`chainRow` for every row. Two tamper classes live in that gap — `chain break at seq N` and `row N hash
mismatch — its contents were edited` — and an in-place edit of a **non-tail** row leaves all three of the
writer's comparands untouched. Measured live: the box serves the edited body 200 as fact, the intervening
`/v1/ask` is served normally, and the operator's log carries nothing. This is `24REC-P8`'s exact shape and
exact window, for the class its fix does not reach.

**The sharpest single piece of evidence is the contrast, on the same box, same surfaces, same window:**

| tamper class | writer sees it? | `/v1/transparency` after one ordinary verb | operator log |
|---|---|---|---|
| INSERT (competently chained) — every `G-REC-c/d/e` fixture | **yes** | **503** | **names the verdict** |
| in-place EDIT of a non-tail row | **no, ever** | **200, serving the edited body** | **silent** |

---

## 1. WHAT I COULD NOT BREAK — the `24REC-P8` fix itself

### 1.1 The discrimination is not too wide (the safety half, `H-b47-1`'s property)

`recordEnvelope` publishes on `errors.Is(err, knowledge.ErrRecordUnattested)`, and publishing turns a
transient failure into permanent state: `recordFault` is cleared only by `attestRecord` on a *successful*
verify, which runs at store-install seams. A false publish costs the operator both audit surfaces and all
three verbs until reboot, on a box with no terminal.

The builder measured this against **cancellation**, both ways. I re-ran the builder's own test verbosely
first, because a `t.Skip` on INCONCLUSIVE reads as `ok` (documented gotcha) and both negative cases have one:

```
--- PASS: TestOnlyATamperVerdictCarriesTheSentinel/a_client_that_hangs_up_before_the_transaction_opens
    not a verdict, correctly: knowledge: append tx "cancelled-early": context canceled
--- PASS: TestOnlyATamperVerdictCarriesTheSentinel/a_client_that_hangs_up_INSIDE_the_agreement_check
    not a verdict, correctly: record extent: context canceled
--- PASS: .../an_envelope_the_store_refuses
    not a verdict, correctly: knowledge: refusing invalid envelope: envelope: empty ID
```

**All four arms genuinely RAN — no skips, real error strings.** The builder's claim is honest and measured.

Cancellation is not the only way an append fails on an intact record. `store.go:67` opens WAL with
`busy_timeout(5000)` and **no `SetMaxOpenConns`**, so the HTTP server can run two appends on two connections
at once. If concurrency could make an intact record look like it disagrees with its own anchor, ordinary load
would publish a permanent tamper verdict about a record nobody touched. **MEASURED** (`n` concurrent
`Append`s onto a seeded, intact store):

| n | succeeded | **TAGGED (would publish)** | untagged | `VerifyRecord` after |
|---|---|---|---|---|
| 2 | 2 | **0** | 0 | attests |
| 4 | 2 | **0** | 2 | attests |
| 16 | 5 | **0** | 11 | attests |

Every untagged failure is `knowledge: appending "conc-N": database is locked (5) (SQLITE_BUSY)` or `(517)`
(`SQLITE_BUSY_SNAPSHOT`, which the busy handler does not retry). **Zero false verdicts, record intact every
time.** The check-then-use seam is also clean: every read in `anchorAgreementTx` goes through `tx` — the
extent read, `lastHashTx`, `readAnchorFrom(ctx, tx)`, `keyedMarkerPresentFrom(ctx, tx)` — so there is no
torn-read route to a false disagreement. **CLEARED.**

### 1.2 A failed record write never serves an unrecorded answer

All four consumption sites fail closed — `verbs.go:259`, `verbs.go:335`, `verbs.go:654`, `compute.go:179`
each emit an `error` event and `return` without serving. So the `SQLITE_BUSY` losses above cost availability,
never auditability. **CLEARED.**

*Noted, not raised:* two simultaneous verb requests refuse one of them, and the operator sees raw
`database is locked (5) (SQLITE_BUSY)` text. `store.go`'s comment says *"one writer by design, but the tx
makes the invariant explicit"* — the invariant it claims (chain integrity) does hold; concurrent appends fail
rather than corrupt. Correct direction, so not a finding by this project's own rule that a refusal is not a
finding. Recorded so the next prover does not re-run it blind.

---

## 2. THE FINDING — `24REC-P9` (HIGH, REVIEWER lane)

### Where

- `services/knowledge/record_chain.go:321` (`anchorAgreementTx`) — compares count, tail `row_hash`, `lastSeq`
- `services/knowledge/record_chain.go:445` (`VerifyRecord`) — the same three **plus** a full chain walk with
  `chainRow` recomputation per row
- `cmd/scd/main.go:124` (`recordEnvelope`) — publishes on `ErrRecordUnattested`, which only the first of
  those two functions ever returns

### The property claimed

`gates/record-wiring/CONTRACT.md` §`G-REC-e`: *"A tamper the PRODUCT HAS ALREADY DETECTED is PUBLISHED, not
handed back to one client … Without rebooting: the two record-serving surfaces do not serve the forgery as
fact, and the operator's log carries the verdict."*

The gate's stated scope is *"the same competently-chained forgery"* — an INSERT. The **product's** obligation,
from `docs/00` §3 (*the system reports its own truth*), is not class-scoped.

### The effect measured

**(a) Unit level** — `services/knowledge`, on a record the product's own `Append` built:

```
BEFORE: 3 product-written rows, VerifyRecord = ATTESTS (nil)
seq=2 body as the product wrote it: "body-genuine-2"  class=measured

TAMPER: DROP TRIGGER record_no_update/record_no_delete; UPDATE record SET data=<edited> WHERE seq=2
        (seq, prev_hash, row_hash columns untouched — count, tail hash and lastSeq all unchanged)

AFTER edit, VerifyRecord = REFUSES:
  record verify: row 2 hash mismatch — its contents were edited
                 (stored "656f9a07b689", recomputed "29eeec81a7a9")

Append #0 onto the EDITED record: SUCCEEDED — no verdict, nothing published
Append #1 onto the EDITED record: SUCCEEDED — no verdict, nothing published
Append #2 onto the EDITED record: SUCCEEDED — no verdict, nothing published

Query serves genuine-2 body="THE APPLIANCE NEVER SAID THIS" class=measured   <-- what the operator reads
VerifyRecord still REFUSES after the appends (NOT laundered)
```

Three appends, all clean. This is not *"not yet detected"* — the writer's comparands are unaffected by the
edit, so **no quantity of subsequent product activity will ever reveal it.**

**(b) Live**, on the `G-REC-e` fixture daemon, tamper applied on a second SQLite connection while the
product's own `*Store` was open on the file, and the box never stopped:

```
BEFORE: /v1/transparency serves 2 rows
TAMPER: edited body of seq=1 in place (tail is seq=2); count/tail/lastSeq unchanged

INTERVENING /v1/ask -> HTTP 200
  the verb was SERVED normally (no record complaint)

/v1/transparency -> HTTP 200   servesTamperedBody=TRUE
  {"id":"cecf77744598550ca98f42a6a2c2ad7a", … "producer":{"model":"fixture-reason","tier":"T1",
   "prompt_version":"prompt-v1-sha256:42d33e…"},
   "body":"VEhFIEFQUExJQU5DRSBORVZFUiBTQUlEIFRISVM="}      <-- "THE APPLIANCE NEVER SAID THIS"
/v1/worthalook  -> HTTP 200   lists the row: {"id":"cecf7774…","why":"ungrounded answer record, just now"}

daemon log delta names a tamper verdict: FALSE
log delta contains 'DOES NOT ATTEST':    FALSE
(406 bytes of delta, all unrelated corpus-guard lines)
```

The fabricated body is served with the **genuine** producer, tier and prompt-version the appliance really
used — the metadata that makes it read as fact is authentic; only the sentence is the attacker's.

**(c) The contrast that isolates the cause** — same harness, same surfaces, INSERT class instead
(`H-b47-4`'s probe, §3):

```
INSERT class, BEFORE any verb: /v1/transparency 500, log silent
INSERT class, AFTER one verb:  /v1/transparency 503, /v1/worthalook 503,
                               log names a tamper verdict: TRUE, 'DOES NOT ATTEST': TRUE
```

One axis changed — the tamper class — and the entire `24REC-P8` publish machinery either fires or does not.

**(d) Not laundering, and tripwire 4 is not contradicted.** `VerifyRecord` still refuses after the appends,
so the next boot catches it and `attestRecord` publishes then. The defect is the **running-box window**,
which is precisely the window `24REC-P8` established as worth closing.

### Why the gate and its mutants both missed it (`docs/06` §0)

**Every tamper fixture in the unit is one class.** `G-REC-c`, `G-REC-d` and `G-REC-e` all call the same
`forge()` helper, which INSERTs a competently-chained row; `CONTRACT.md` records the fix at acceptance that
made it chain onto the product's real tail (`H-b45-4`). The unit therefore has excellent coverage of *one*
detector branch and **no arm anywhere that edits a row in place** — I grepped: zero occurrences of `in-place`,
`contents were edited`, or `row hash mismatch` in the contract, the gate files, or the builder's report.

**The disclosed holes are about the wrong axis.** `CONTRACT.md` §6 discloses that `G-REC-e` does not pin
*where* the verdict is published, that arm 1 cannot prove a hang-up reaches the writer, and that no gate
covers blocked/errored paths. **None of them is about which tamper CLASS the writer can see.** The class
question was never asked, so it was never disclosed.

**No mutant can red it.** Mutants perturb the code under the fixture. The fixture is an INSERT; the code that
would have to change is a comparison `anchorAgreementTx` does not contain. This is the pass-77 shape again —
missing code is not mutable code — but one level deeper: there, the verdict was computed and thrown away;
here, **for this class the writer never computes a verdict at all.**

**And the law it pays for:** *a fix at one site is a hypothesis about a CLASS.* `24REC-P8` was written against
the tamper the prover happened to hand the loop, and wired the publish to the detector that catches *that*
tamper. The generalisation — *every* tamper the product can detect must publish — was never separated from the
instance.

### Reachability / blast radius

- **Reach:** file write access to `.run/store.db` **plus one DDL statement** (`DROP TRIGGER record_no_update`).
  This is strictly one step above `G-REC-c/d/e`'s own fixtures, which need only INSERT. The store's schema
  comment already discloses the DDL route (*"DROP TRIGGER+DELETE or DROP TABLE can still destroy the trail"*)
  and the builder's own sentinel test takes it for two of four branches — so it is an in-scope attacker move,
  not an exotic one. **Dave may reasonably downgrade to MED on this delta; I grade HIGH because the
  consequence is identical to `24REC-P8`'s and strictly more durable.**
- **Window:** from the edit to the next `attestRecord` — i.e. the next reboot or provision/ingest swap — on
  an appliance not expected to restart and which will not restart itself. Unlike the INSERT class, **no
  amount of ordinary use shortens it.**
- **Payload:** worse than the INSERT class. An INSERT adds a row the operator never saw before; an EDIT
  **changes an answer the appliance really gave**, keeping its authentic id, timestamp, producer and tier.
- **Key-independent:** the anchor MAC is never consulted, because the anchor never disagrees.

### The shape of the fix — a property, not code

*For the reviewer, who should author the gate without reading this probe:*

**The set of tampers the appliance's WRITE PATH publishes must not be a proper subset of the set its
BOOT-TIME VERIFIER detects.** If the product can name a tamper at boot, meeting that same record on a
production write must reach the same published state — the surfaces that serve the record stop serving it as
fact, and the operator's log carries it — without a reboot.

The gate's new arm is `G-REC-e`'s scenario with **one axis changed: the tamper is an in-place edit of a
non-tail row rather than an appended forgery.** `G-REC-e` as it stands is that arm's control.

⚠️ **Care at the intersection with `24REC-P7` and with `G-REC-e` arm 1.** The cheap fix — make the writer call
`VerifyRecord` — is a full chain walk on every append, which is exactly the per-read cost `b45` rejected and
`G-REC-d`'s struck exemption rested on. It also re-opens the false-positive risk arm 1 exists to catch, since
a chain walk on the client's context gives cancellation many more places to land. **The cost argument that was
falsified for the INSERT class is NOT falsified here** — for this class the verdict is genuinely not already
computed. So this is a real design fork and the reviewer should gate the *property*, leaving the mechanism
(walk on append vs. walk on a timer vs. walk on first read after a write) to the builder.

⚠️ **Do not let the fix narrow to "also check row hashes on append."** That would be the same mistake one
class further along. The property is the **subset relation between the two detectors**, and it should be
gated as such.

---

## 3. `H-b47-4` — the reach pass I owed from pass 77: SUBSTANTIALLY CLOSED, NOT A NEW ROW

Pass 77 carried a candidate: one undecodable `data` blob denies `/v1/transparency` with nothing published.
That was measured **before** `24REC-P8` landed. Re-measured at HEAD, INSERT-only (no DDL — the cheapest
tamper there is):

```
BEFORE any verb:
  /v1/transparency -> HTTP 500  knowledge: unmarshalling record seq 2: invalid character '\x00' …
  /v1/worthalook   -> HTTP 200  []
  log names a tamper verdict: FALSE

INTERVENING /v1/ask -> HTTP 200, refusedNamingRecord=TRUE

AFTER the verb:
  /v1/transparency -> HTTP 503  "the appliance's append-only record does not verify, so this surface is refused…"
  /v1/worthalook   -> HTTP 503  (same)
  log names a tamper verdict: TRUE      'DOES NOT ATTEST': TRUE
```

**The `24REC-P8` fix converts it.** The residual is only the window before the first verb runs: a read-only
operator sees a raw 500 with an internal unmarshalling error and nothing published. Two small honest notes,
recorded rather than raised:

- `/v1/worthalook` answers **200 with `[]`** in that window — it reports "nothing worth a look" when the
  truth is "I cannot read the record". A silent empty is a weaker report than a 500.
- The 500 body is raw internal error text on a surface reachable by an operator.

Both self-heal at the first verb and neither is an integrity defect. **Recording as cleared-with-residual so
the next prover does not re-run it blind; Dave may fold the two notes into `24REC-Q1`'s radius question.**

---

## 4. CLEARED THIS PASS (7)

1. **The `24REC-P8` discrimination is not too wide under CONCURRENCY** — 0 tagged verdicts at n=2/4/16, record
   attests every time. New axis; the builder tested cancellation only.
2. **The builder's four negative arms genuinely RAN** — no `t.Skip`, real error strings printed.
3. **`anchorAgreementTx`'s check-then-use is on the same OBJECT** — every read through `tx`, no torn-read
   route to a false disagreement.
4. **All four record-error consumption sites fail closed** — a `SQLITE_BUSY` loss refuses the verb, never
   serves an unrecorded answer.
5. **The edit class is NOT laundering** — `VerifyRecord` still refuses after three appends; the next boot
   catches it. Tripwire 4's line (*no deletion, no in-place edit, reaches it*) concerns what the product's own
   API permits, and stays true: the edit arrives by DDL, outside it.
6. **`gates/record-wiring` GREEN at HEAD** (`ok 16.064s`) — `24REC-P9` is a **blind** gate, not a red one.
7. **`H-b47-4` substantially closed by the P8 fix** (§3).

⚠️ **My own oracle was wrong once and the control caught it.** The live edit probe's first run reported
`servesTamperedBody=false` — a clean-looking result that would have killed the finding. `envelope.Body` is
`[]byte`, so it arrives base64 and my plaintext substring match could not fire. Fixed by checking both forms
**and printing the raw body**. This is the third consecutive pass in which a prover oracle was wrong in the
direction of a false clean; the rule that keeps paying is **print the payload, do not just assert on it.**

---

## 5. TRIPWIRES — ALL FIVE EXECUTED IN THE LIVE TREE, none unreachable-by-prover

| # | property | verdict |
|---|---|---|
| 1 | seal fails closed | `gates/provision-dek` **ok 0.348s** |
| 2 | sandbox denies network **by enforcement** | `TestG12a_NetworkDeniedByEnforcement` **--- PASS 0.08s** (`-tags 'gate livegate'`, genuinely ran) |
| 3 | provenance never launders | `gates/L2.1` **ok 0.304s** + live `TestG13b` **PASS 1.80s** / `TestG13e` **PASS 1.54s** |
| 4 | the record is append-only | `gates/L2.2` **ok 0.440s** |
| 5 | no unauthenticated file read on loopback | `TestGStoreI_TraversalTagFailsClosed` **--- PASS** (confirmed with `-v`, not a bare `ok`) |

**Tripwire 2 re-confirmed NOT a hardware-day item** — it runs here in 0.08s.
⚠️ **Gotcha re-paid:** `TestG13b`/`TestG13e` live in **`gates/L1.3`**, not `gates/L3` — `./gates/L3` returns
`FAIL [setup failed]`, which is not a red gate, it is the wrong package.

---

## 6. PROBE CLASSES RUN THIS PASS (6)

1. **Probe the fix that closed my own last finding** — the standing opener.
2. **Attack the DISCRIMINATION a fix hangs on, from an axis the builder did not test** (concurrency, not
   cancellation) — the safety half of any sentinel-based fix.
3. **⭐ Compare the DETECTION POWER of two detectors the product ships for the same property, and probe the
   gap** *(new, and the productive one)*. `VerifyRecord` and `anchorAgreementTx` both answer *"does this record
   attest?"*; one is strictly stronger; the fix published from the weaker. **Generalises to every fix that
   wires a consequence to one of several detectors of the same property — ask which detector was wired, then
   enumerate what the others see that it does not.**
4. **⭐ Vary the TAMPER CLASS while holding the entire live scenario fixed** *(new)*. The unit had one forgery
   helper used by three gates; changing that one axis separated "the box publishes tampers" from "the box
   publishes *this* tamper".
5. **Verify a gate's disclosed holes are on the axis the defect lives on** — the holes were real and honest,
   and all about *where/whether published*, none about *which class*.
6. **Re-measure a carried candidate after an intervening fix** (`H-b47-4`) — differential against my own
   earlier measurement rather than against a parent commit.

⚠️ **Coverage note.** Seventh consecutive pass on the record / `cmd/scd` build front. Classes 3 and 4 are
genuinely new and class 3 produced the finding, so I do not read this as exhaustion — but **the tree outside
`services/knowledge` + `cmd/scd` was again seen only through the five tripwires.** Pass 77 owed a census
outside that front and paid it; this pass did not. **Owed to pass 79: a directed probe at a unit the builder
has NOT touched recently** — the standing candidates are `gates/L2.2`'s own append-only surface, the
`api/grounding` + `services/guard` pair (last directed look pass 72), and the operator/`run.sh` boot seam.

**§4b NOT run** — ran at pass 76, slower cadence. `24REC-Q1` and `24INTENT-Q4` both still live and
unadjudicated, and this pass adds material to `24REC-Q1` (§3's two notes).

---

*Toolchain go1.26.4. All verdicts RUN, none reasoned. `/tmp/p78` destroyed at end of pass.*
