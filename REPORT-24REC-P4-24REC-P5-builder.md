# REPORT — `24REC-P4` + `24REC-P5`: the product WRITES the record and the product CHECKS it

*Builder b45. HEAD at start `c5f8bacf` (r44's gate-first round). Implementation commit `84e4e338`; planning
commit `7fbcc30f`. **Both HIGH rows landed together, which `24REC-P5`'s own status line requires** — land
`Append` alone and the record fills with rows nothing verifies while the HIGH row reads CLOSED.*

*Diff for this round: `cmd/scd/verbs.go`, `cmd/scd/compute.go`, `cmd/scd/main.go`,
`cmd/scd/provision_ingest.go`, and my two own files. **Nothing under `gates/` was touched** — verified by
`git diff --stat c5f8bacf..HEAD -- gates/` returning empty.*

---

## 1. WHAT I BUILT

### 1.1 The writer (`24REC-P4`)

`server.recordEnvelope` (`cmd/scd/main.go`) is the production writer: it `Load()`s the served store and
`Append`s. **It loads at call time, and that is not incidental** — the served store is behind an
`atomic.Pointer` because a provision/ingest REOPENS it in the running process (Q2, `24PROV-P1`), so a
recorder that captured a `*Store` when it was wired would keep appending to a store that is no longer
served. That is a record which silently forks at the first ingest.

All three verbs record the answer of record **before any channel delivers it**:

```
assemble  ->  screen  ->  RECORD  ->  token deltas  ->  terminal `result`
```

`RECORD` sits after the screen (so withheld content never enters the record) and before the token loop (so
no channel outruns the trail).

### 1.2 The verifier (`24REC-P5`)

`server.attestRecord` calls `VerifyRecord` at every seam where a store **becomes** the served store — the
cold boot and the provision/ingest swap — and publishes the verdict into `server.recordFault`.
`server.recordBacked` is the ACT half: while the record does not attest, the two surfaces that SERVE it
(`/v1/transparency`, `/v1/worthalook`) and the three verbs that EXTEND it answer **503 naming the record**.
`/v1/status`, `/v1/wire`, `/v1/roster` and `/v1/library` stay up, because an operator diagnosing a tampered
box needs a box that still answers.

### 1.3 What I did NOT touch, deliberately

- **`knowledge.Open` is unchanged.** Verifying inside `Open` would refuse to open a tampered store, and
  `gates/L2.2`/`gates/provision-reopen` open a store and THEN tamper it — the change would red accepted,
  mutant-certified gates for something that is not a defect (b42's law). **The mechanism was never wrong;
  the missing caller was the whole finding.**
- **`handleTransparency` and `handleWorthALook` are unchanged.** The consumers were correct. The channel had
  no producer; it did not have a broken one.
- **`gates/wire`'s `G-WIRE-d` is untouched** (it is not mine to touch, and r44 recorded why it is not
  amended).

---

## 2. THE GATES — exact commands, exact output

```
$ go test -tags gate -count=1 -run TestGRECb ./gates/record-wiring/
ok  	superconductor/gates/record-wiring	3.372s

$ go test -tags gate -count=1 -v -run TestGRECa ./gates/record-wiring/
--- PASS: TestGRECa_ProductWritesTheRecord (3.28s)
    --- PASS: .../GRECa1_one_row_per_completed_operation
    --- PASS: .../GRECa2_the_row_is_the_envelope_served
    --- PASS: .../GRECa3_kinds_match_the_operations_driven
    --- PASS: .../GRECa4_shape_asserted_on_rows_the_product_wrote
    --- PASS: .../GRECa5_worthalook_surfaces_what_the_product_did

$ go test -tags gate -count=1 -v -run TestGRECc ./gates/record-wiring/
    G-REC-c: /v1/transparency returned 503 over a forged record — the read REFUSED, which is one of the
    four paths 24REC-P5 leaves open.
    body: the appliance's append-only record does not verify, so this surface is refused: record verify:
    chain break at seq 1 — prev_hash mismatch (row references "000000000000", chain tail is "") …
    G-REC-c: /v1/worthalook returned 503 over a forged record — the read REFUSED …
--- PASS: TestGRECc_ProductVerifiesTheRecordItServes (4.14s)

$ go test -tags gate -count=1 -p 1 ./gates/record-wiring/
ok  	superconductor/gates/record-wiring	10.679s          (was FAIL 10.122s at c5f8bacf)
```

**`G-REC-b` is the one worth reading twice.** It went from *"`Append` is in NO shipped binary … `VerifyRecord`
is in NO shipped binary"* to `ok` — the two symbols are now in the **production** link (no `gate` tag,
`-gcflags='all=-l'`), which is the only assertion in the unit that the fixture build cannot satisfy.

## 3. THE PROBE THE UNIT DOES NOT CONTAIN — and it found nothing wrong, which is the point

**`docs/03` §5: prove each check bites before trusting its green.** Two properties this fix depends on are
not observable by any of the three gates, so I measured them by hand on a clean clone
(`/tmp/recp45-probe.sh`, HEAD `84e4e338`, `SCD_BUILD_TAGS=gate just run`, stopped with SIGTERM rather than
`just run-stop` so `.run/store.db` survives):

**ARM 1 — does a record the PRODUCT wrote still attest on the NEXT boot?**

```
BOOT 1  /v1/transparency -> 200, rows=2          (one ask + one report, driven over the wire)
rows in store.db: 2      anchor: 2 rows, tail 24c93cc28abb
BOOT 2  /v1/transparency -> 200, rows=2          ← the writer's own anchor read back by the verifier
BOOT 2  /v1/ask          -> 200
```

**Why this needed measuring:** `G-REC-a` never restarts, and `G-REC-c`'s record is EMPTY when it forges. So
**nothing in the unit reads back an anchor that `Append` wrote.** A writer and a verifier that disagreed —
`Append` writing an anchor `VerifyRecord` rejects — would brick **every used appliance on its second boot**,
refusing all five record-backed surfaces, and all three gates would still be green. `H-b45-5`.

**ARM 2 — a forgery onto a NON-EMPTY record, with the chain join intact.** `G-REC-c` forges onto an empty
record, so its forged row's `prev_hash` cannot match the tail and the detection is always the
chain-break-at-seq-1 branch. I set `prev_hash` to the real tail hash, so only the row-hash recomputation and
the anchor count can expose it:

```
forged row present: 1     chain is INTACT at the join
BOOT 3  /v1/transparency -> 503   record verify: row 4 hash mismatch — its contents were edited
                                  (stored "deadbeefdead", recomputed "fd68b1aa5efb")
BOOT 3  /v1/worthalook   -> 503
BOOT 3  /v1/ask          -> 503
BOOT 3  /v1/status       -> 200   (diagnosis needs a live box)
BOOT 3  /v1/library      -> 200   (not record-backed)
scd log: RECORD DOES NOT ATTEST (24REC-P5) — … row 4 hash mismatch …
```

Both arms behave. **But `G-REC-c` would be green against a verifier that only checked whether row 1 chains
to genesis**, and that is `H-b45-4`.

## 4. TREE-WIDE

*Taken at `84e4e338` with the tree quiescent — `just gates` is an exam-applying target and a commit landed
during it is erased silently (measured 2026-07-29), so this report was written before it and committed
after.*

**`just gates` ⇒ 54 ok / 1 FAIL** (`grep -c '^ok'`, not `| tail`, which truncates the count). r44's baseline
at `a7185d9c` was **53 ok / 2 FAIL**, so **the entire delta is `gates/record-wiring` going green.**

| package | verdict |
|---|---|
| `gates/antipattern` | **FAIL — expected, and UNCHANGED.** `A03` = **exactly 14**, counted from the failure body. None of them is mine, and none of them moved: both symbols this round wired are **methods**, which `A03` cannot see (`a03-method-blindspot`). |
| `gates/record-wiring` | **`ok 10.780s`** — was `FAIL` at `c5f8bacf`. |
| everything else | `ok`, including `gates/D0` (`284.585s`), `gates/L2.2` (`0.468s`), `gates/wire` (`14.097s`), `gates/worthalook` (`4.440s`), `gates/guard-output` (`16.211s`), `gates/provision-reopen` (`7.321s`), `gates/verbs-substance` (`3.887s`), `gates/verb-cite` (`0.329s`). |

**Zero `SKIP` lines tree-wide** (`grep -c SKIP` ⇒ 0; `just gates` counts a SKIP as `ok` — `24MUT-P7` — so
this is checked explicitly, never assumed).

**The four packages most at risk from this change all held.** `gates/wire`'s `G-WIRE-d` still takes its
escape clause (it boots a COLD appliance and drives no verb, so `/v1/transparency` is still legitimately
`[]` — the vacuity r44 declined to fix is untouched by the producer landing, exactly as `CONTRACT.md` §6
predicted). `gates/guard-output` drives real blocks through the new F1 path and is green.
`gates/verbs-substance` and `gates/verb-cite` now run a DB write inside every request and are green.

---

## 5. THE FIVE DESIGN FORKS — WHICH WAY I WENT AND WHY

*`gates/record-wiring/CONTRACT.md` §5 requires this: **"the builder must record which way it went and why,
and the reviewer gates it at acceptance. Landing it silently is the thing this row is against."** Full
reasoning in `TODO-24REC-P4-P5-builder.md` §4; one paragraph each here.*

### F1 — a screen-BLOCKED answer: **RECORDED, carrying the refusal and never the content**

Both pulls in this fork are real, and splitting the row from its body satisfies both. `docs/01` makes the
record *"the memory and the audit trail at once"*, and an audit trail that omits the appliance's own
refusals cannot show what was refused — the single most audit-relevant event it produces. `24REDACT-P2`
forbids withheld content reappearing on a channel the screen never saw, and `/v1/transparency` serves
`Envelope.Body` verbatim. **So the body is the refusal note — byte-for-byte the payload the `screened` event
already puts on the operator's own wire, and nothing more.** That is the argument that makes it safe rather
than merely reasonable: *the record discloses nothing the operator was not already told.* Same
`id`/`time`/`kind`/`class`/`producer`, because it IS that answer's envelope with its content withheld, and
it goes through `envelope.New` — the one door.

This forced one structural change worth flagging: `screenAndMaybeBlock` **emitted the `screened` event
itself and returned a bool**, so a caller learned the answer was withheld only after the operator had been
told. It is now `screen` (decides) + `screenedEvent` (delivers), so the refusal can be recorded before it is
served. Same ordering rule as everything else here.

### F2 — an `error` event: **NO ROW, and the reason is structural**

`envelope.Kind` is a closed set of four and **none of them honestly denotes "the appliance failed to produce
one"**. Recording a bind/generation/assembly failure as `kind:"answer"` puts a row on the operator's audit
surface asserting an answer happened when none did — `docs/04` #14's timestamp lie, on the audit surface
itself. Extending `Kind` is a core-contract decision (`api/envelope`: *"a pack extends the core
deliberately, it does not pass any string"*). **The distinction from F1 is the load-bearing part:** in F1 an
answer of record genuinely existed and was withheld, so `kind:"answer"` is TRUE of it; in F2 no envelope was
ever assembled. Filed as `H-b45-1`, not closed.

### F3 — **FAIL-CLOSED, by ordering rather than by a flag**

If the append fails, nothing was served, so there is no un-recorded answer to explain afterwards. Serving
un-recorded is the `24REC-P4` state re-entering through a failure path — which is precisely what
`24REC-P5`'s blast-radius paragraph warns about. **An operator can re-ask a question; they cannot re-create
an audit trail.** (`G-REC-a1`'s *exactly N* equality also means a best-effort writer would red the first
time it dropped a row and be green the rest of the time, which is the worst of both.)

### F4 — **one seam on the server; the wiring is in UNTAGGED code**

The deciding constraint was `G-REC-b`'s question, not tidiness. `wireVerbs`/`wireCompute` are `//go:build`
split, so a `record` **field** on the engine would have to be set in both compositions — and a writer wired
into only the fixture one satisfies `G-REC-a` and `G-REC-c` (both drive the `SCD_BUILD_TAGS=gate` build)
while the shipped artifact carries nothing. **That is the exact failure `G-REC-b` was written to catch, and
building the thing a gate is watching for and then relying on the gate to catch me is not a design.** So the
recorder is a **parameter on the shared, untagged handlers**: production and gate execute the identical
wiring line, and a future composition cannot forget it, because the compiler requires it.

Not a `services/` recorder: `Store.Append` already IS that seam. The only thing that never existed was a
caller holding the swappable pointer, and the boot seam is where that pointer lives.

### F5 — the QUESTION: **NOT BUILT, and I am handing back a fact that changes the question** → `H-b45-2`

### 5.1 The verification fork (`24REC-P5` names four paths; `G-REC-c` is silent on which)

**Chosen: verify at the store-install seam; refuse the record-backed surfaces; keep the box alive.**

1. **Not per-read.** `VerifyRecord` walks the WHOLE chain — unbounded in the record's size — while `Query`
   is capped at `MaxLimit`. An unbounded walk on every `/v1/transparency` read is a cost defect this tree
   has a whole finding family about (`24COST-*`). At the install seam it is O(record) once per boot and once
   per swap.
2. **Not refuse-to-boot.** `cmd/scd/main.go:113-119` already reasoned this exact fork for the boot sweep and
   chose report-not-fatal, because *"it converts a leak into an appliance that can never come up"* — and
   under `launchd` KeepAlive a fatal boot path is a permanent crash loop (`24STAGE-P5`). An operator who
   cannot reach `/v1/status` cannot be told why the box is refusing.
3. **But fail-closed where it matters** (measured in §3 ARM 2), and refusing the verbs is not extra reach:
   an appliance whose audit trail is compromised must not keep doing recordable work into it.

**The cost of this choice, stated rather than hidden:** while the record does not attest, the operator
**cannot read `/v1/transparency` to see what is in it**. The refusal protects them from reading a forged
trail as fact and simultaneously denies them the trail. I judged unattested-and-refused better than
attacker-content-served — `docs/00` §3 — but a repair/inspection route is a real gap and it is `H-b45-6`.

---

## 6. HOLES

**The highest-value thing in this file. Each is something the docs, the contract or the gates did not
answer, and the first two are about the exam rather than the product.**

### `H-b45-2` (HIGH-value, REVIEWER) — `CONTRACT.md` §5 says F5 is NOT GATED. `G-REC-a1` gates it, in the negative. And the framing everyone has used is incomplete.

`H-b44-4`, `H-r44-1` and `CONTRACT.md` §5 all frame F5 as *"`envelope.Envelope` has no question FIELD, and
inventing one is a `docs/02`/`docs/07` decision"*. **The missing piece is already frozen in the core:**

> `envelope.Kind` has four values and one of them is **`Question`** (`api/envelope/envelope.go:31`), under
> the package's own comment: *"the core's four are the record of the system's own acts: **what it was
> asked**, what it answered, what it reported, what it computed."*

**The question does not need a field. It needs a ROW, of the kind the core already reserves for it** — and
`envelope.Question` has **zero production constructors today**, which is `24REC-P4`'s own finding shape one
level down, inside the type the whole record is built on.

**I did not build it, because `G-REC-a1` forbids it.** `grew != drivenOperations` fails on anything but
exactly one row per operation, so an ask that recorded its question AND its answer reds a1 — *for doing more
of what `docs/01:384` asks for*. The contract says F5 is not gated; the assertion gates it. That is a real
divergence between `CONTRACT.md` §5 and `G-REC-a1`, and it is not mine to resolve. **A one-line remedy
exists if the reviewer wants F5 open: count the rows whose `kind` is in the set the driven operations
produce, rather than the bare total.**

**Consequence, stated so the row cannot close on a false reading:** landing this pass leaves
`docs/01:386`'s *"have I asked this before"* **exactly as dead as it is today**. `24REC-P4`'s letter closes;
the memory half does not.

### `H-b45-4` (MED, REVIEWER) — `G-REC-c` can only ever forge onto an EMPTY record, so it tests one branch of the detector

`TestGRECc` drives no verb before it tampers, so the record has zero rows and the forged row's `prev_hash`
(64 zeros) cannot equal the tail (`genesisPrevHash` is the **empty string**, `record_chain.go:37`). The
detection is therefore always *chain break at seq 1*, and **it would be green against a verifier that
checked nothing but whether row 1 chains to genesis**. I measured the non-empty case by hand (§3 ARM 2) and
it is caught by a different branch entirely — the row-hash recomputation. **The gate should drive a verb
before it forges**, which costs it nothing: `bootFixtureBinary` already answers.

### `H-b45-5` (MED, REVIEWER) — nothing in the unit reads back an anchor the WRITER wrote; that join is the `docs/03` §3 seam and it is owned by neither gate

`G-REC-a` never restarts; `G-REC-c` restarts over an empty record. So **no gate observes `Append`'s anchor
being read by `VerifyRecord` on a later boot** — and a writer/verifier pair that disagreed would brick every
*used* appliance on its second boot while all three gates stayed green. This is the seam mandate exactly:
*"a unit's gates MUST include the seam to whatever consumes its output."* Here the producer and the consumer
are the two halves of this very unit. Measured green by hand (§3 ARM 1); **it should not stay a hand
measurement.**

### `H-b45-1` (MED, OPERATOR/REVIEWER) — F2: the failure paths leave no trace on any operator surface

A router refusal, a generation failure and an assembly failure produce no record row (no honest `Kind`) and
`sw.event("error", …)` is per-request and gone. **A model that fails every request leaves the appliance's
audit trail indistinguishable from an idle box.** Not fixable without a `Kind` the core does not have.

### `H-b45-3` (MED, BUILDER/REVIEWER) — `/v1/compute` has no content screen at all, and the record now makes it visible

`streamComputation` has no `screenAndMaybeBlock`/`screen` call — the compute verb's answer of record reaches
the operator unscreened, so F1 has no compute half. **Pre-existing and not introduced here**, but it changes
character now: computed rows reach `/v1/transparency` unscreened while answer and report rows reach it
screened, so the two classes on the same audit surface carry different guarantees. `docs/01` §6's screening
depth graduates by *tier + destination* and compute is named as sandboxed rather than exempt.

### `H-b45-6` (LOW, REVIEWER/OPERATOR) — an unattested record is unreadable to the operator, so it cannot be inspected or repaired

§5.1's cost. The 503 protects the operator from reading a forged trail as fact and simultaneously denies
them any view of it. There is no inspect-without-trusting route (an operator verb that serves the trail
*labelled* unattested, or a repair path). `24REC-P5` named an operator verb among its four forks; this is
the shape that would want one.

### `H-b45-7` (LOW, REVIEWER) — recording is not a registered capability, so `docs/03` §4 item 3 has nothing to say about it

`/v1/status` reports `exercised` per `capability.Registry`, and the only registered capability is `status`.
The record's writer and verifier now run on every verb and every boot and **the appliance's own truth-telling
surface does not know they exist**. Consistent with the rest of the tree (retrieval, the guard and the
sandbox are not registered either), so not a defect of this change — but `docs/00` §3's *"the system reports
its own truth"* points at it, and it is the reason item 3 of the definition of done is silent here.

---

## 7. WHAT I THINK IS WRONG IN `GATES.md`/`CONTRACT.md`, with the argument

**One thing, and it is `H-b45-2`:** `CONTRACT.md` §5's F5 row says the fork is *"NOT GATED … because the gate
cannot invent a wire/envelope field"*, and `G-REC-a1`'s equality gates it anyway, in the negative. The
premise of the exemption is also incomplete — no field needs inventing, because `envelope.Question` is
already frozen in the core's closed set. **I have not routed around it: I built to the gate as written, and
the divergence is here with the argument, which is where `docs/03` §2 puts it.**

Everything else in the unit I found sound, and two parts of it were better than they had to be:

1. **The prohibition in `CONTRACT.md` §0** (*this unit may not construct a `Store`, call `Append`, or call
   `VerifyRecord`*) is what made `G-REC-b` catch the design I would otherwise have written — an engine field
   set in two `//go:build`-split compositions. I changed the design because of that gate, before running it.
2. **`G-REC-a`'s premise assertions** (the discriminator must be present in the convoy answer and absent
   from the ordinary one) mean a fixture drift reds LOUDLY as INCONCLUSIVE instead of quietly degrading the
   content correlation into a row count. That is the difference between this gate and the proxy `H-b44-1`
   believed was all that was available.

## 8. WHAT IS OWED

- **The mutant pass.** Three gates, three mutants; `G-REC-c`'s must be *a verifier whose error is swallowed*
  (drop the `recordFault.Store(&reason)`), not a deleted call — r44 said so and it is the right shape,
  because a deleted call is `G-REC-b`'s question and would red two gates for one defect.
- **`H-b45-4` and `H-b45-5`** are gate work on this unit and both cost almost nothing to add.
- **`24REC-P4` fix property 4** (`A03` sees METHODS) remains undone and is the reviewer's next item by its
  own queue. Note for whoever takes it: **both symbols this round added production callers for are METHODS**
  (`(*Store).Append`, `(*Store).VerifyRecord`), so `A03`'s ledger should not move at all when they land —
  and when the predicate is widened, these two must appear as *discharged*, not as new red rows.
