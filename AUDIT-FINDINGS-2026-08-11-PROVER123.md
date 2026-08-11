# PROVER PASS 123 — out-of-loop falsifier — HEAD `94fdf001` (previous pass: 122 at `4f486f53`)

Units accepted since pass 122: **`24REC-P14`** — reviewer `r92` (`e0492030`, `gates/record-fault-destructive-route`)
and builder `b93` (`c5dc61ba`, the product change), reported at `c0eb9e74`/`94fdf001`.

Orientation: `./scripts/mutants.sh --exam-residue` ⇒ **rc=0, no applied-mutant residue**. Working copy of
`HEAD` at `/tmp/p123`; the live tree carries only this file and the appended rows.

---

## 24REC-P16 — THE APPLIANCE NOW TELLS THE OPERATOR IT HAS **NOTHING ELSE TO OFFER**, AT BOTH CHANNELS, ON EVERY MEMBER OF THE FAULT SET — AND THE ACT IT DENIES IS THE ONE `docs/00` §3 DESIGNS, WHICH I DROVE FROM 503 TO 200

### Where

- `cmd/scd/main.go:233-237` — `publishRecordFault`'s composed log line, the clause installed by `c5dc61ba`.
- `cmd/scd/main.go:409-413` — `recordBacked`'s composed 503, **the sentence the operator's own client receives**.
- `gates/record-fault-destructive-route/harness_test.go:462` — `drtReProvision`, the unit's **only** driver
  for the act named *"re-provision the mission"*.
- `cmd/scd/provision_ingest.go:20-27` — that driver's own contract.
- `docs/00-PRODUCT.md:56-64` (§3 *Crypto-shred zeroize*) and `docs/00-PRODUCT.md:80` (§4 *A mission lifecycle*).

### The property claimed

`c5dc61ba` replaced the closing clause of both sentences. What stood there:

> *"If the record cannot be put back, re-provision the mission — that discards what this mission has stored,
> so it is the way back only when there is no record left to restore."*

What stands there now, verbatim on both channels:

> *"**AND IF THE RECORD CANNOT BE PUT BACK, THIS APPLIANCE HAS NOTHING ELSE TO OFFER:** loading a fresh corpus
> does not end this state — the record is carried across that reload VERBATIM, on purpose … — and **there is
> no other act here that puts an unattested record right**."*

That is a **universal negative over the appliance's acts**, conditioned on *"if the record cannot be put back"*.
The evidence base for it was **one act**: `POST /v1/provision/ingest`.

### The effect measured

**MEASURED, shipped binary (`go build ./cmd/scd`, no `-tags gate`), real daemon, real token, real run dir, one
`UPDATE` on a quiescent store file, no adversary.** Full probe at `/tmp/p123/probe123`, `/tmp/p123/probe123b`.

```
[CONTROL] healthy box, record undamaged
  CONTROL /v1/transparency => 200

[MEMBER] THE THIRD STATE — a cell the reader must scan is UNREADABLE (the clause's OWN precondition)
  BEFORE the act: /v1/transparency => 503   ("...THIS APPLIANCE HAS NOTHING ELSE TO OFFER...")
  [act] discarded the mission's stored content: 3 file(s) removed
  AFTER  the act: /v1/transparency => 200
  VERDICT: *** THE ACT ARRIVED: 503 -> 200. The state ENDED. ***

[MEMBER] A VERDICT — the anchor's count was moved to 99, every scanned cell readable
  BEFORE the act: /v1/transparency => 503
  AFTER  the act: /v1/transparency => 200
  VERDICT: *** THE ACT ARRIVED: 503 -> 200. The state ENDED. ***
```

And the act is **genuinely destructive** — `docs/04` #3, an act that did nothing must never read as an act
performed:

```
BEFORE the act: record rows = 5, anchor count = 5   <- THIS MISSION'S HISTORY
BEFORE the act: /v1/transparency => 503
[act] the mission's stored content was discarded
AFTER  the act: /v1/transparency => 200
AFTER  the act: record rows = 0, anchor count = <unreadable-in-old-file>  (a NEW store, new genesis)
AFTER  the act: /v1/transparency body: []
COST: the mission's history went from 5 rows to 0.
=> THE ACT IS GENUINELY DESTRUCTIVE **AND** IT ARRIVES. Both halves of the deleted clause hold.
```

**So the sentence `b93` deleted was TRUE — in both of its halves, on the member it was offered for — and the
sentence that replaced it is FALSE.** Under the precondition it states aloud (*the record cannot be put back*)
this appliance has exactly one more thing to offer, and it is the thing the deleted clause named: discard what
this mission has stored, and the box returns to service.

**And it is not an act the loop invented — it is the act the frozen intent document designs.** `docs/00` §3:
*"Scope is total under one key … one zeroize renders the whole workspace unrecoverable"*; §4, under **What it
is NOT**: *"A mission lifecycle — One workspace, one key, one zeroize. **Missions are a scope for shredding.**"*
Discard-and-start-over is this product's designed answer to an unrecoverable workspace. The appliance now
denies its existence on the only channel a field operator has.

### Why the gate and its mutant both missed it — ⭐⭐ THE LOOP DROVE THE NON-DESTRUCTIVE HOMONYM OF A DESTRUCTIVE ACT

`gates/record-fault-destructive-route` grades *"every destructive act this channel **NAMES** must be driven and
must arrive"*. Its act vocabulary (`harness_test.go:52`) is `re-provision`, `reprovision`, `provision the
mission`, `discards what this mission has stored`, `wipe`, … Its **one driver** for that act is
`drtReProvision` — `POST /v1/provision/ingest`.

That endpoint's own contract, four lines from the handler:

> *"It is token-gated … and **mutates only the STAGING corpus, never the served store**."*
> *"An unsealed reopen **CARRIES the record across** (`carryRecord`, 24PROV-P2)."*

**The endpoint preserves the record on purpose. It discards nothing the mission has stored. It is not the act
the sentence named — it is a same-sounding act with the opposite effect.** Prover 121 drove it and labelled the
run `[re-provision]`; `r92` gated that labelling; `b93` measured it on all three members, found it arrives on
none, and concluded *"it cannot be made to arrive from here"* — then deleted a true sentence and wrote a false
one in its place. **Nobody in the chain drove an act that discards anything.** The vocabulary matched the words
of a destructive act; the harness bound those words to the one provisioning route that is non-destructive by
construction.

The second structural reason, and it is the reusable one: **the gate is a NAMING detector, and the fix
discharged by ceasing to name.** `G-DRT-b` grades *named ⇒ arrives*. It has no arm for the converse — when a
channel asserts *"there is no such act"*, nothing goes and looks for one. `b93` saw the vacuity half of this
(their HOLE 2: *"the green will be a green about an EMPTY SET"*) and the rot half (HOLE 3). What neither they
nor the contract's §8 receptacle contains is: **the replacement sentence makes a positive claim about the
world, and the unit that certified the fix cannot read it.** This is `114`'s law — *"does not contain X" is
satisfied by DELETING text* — arriving one level up: the deletion passed, and the prose written to fill the
hole was never graded at all.

**Not already owned.** The nearest owned item is `b93`'s HOLE 3, and it is a different claim: HOLE 3 scopes
itself to *"loading a fresh corpus does not end this state"* — the **first** clause, which is **true**, and
worries it may rot later. This finding is the **second** clause, which is **false today, measured**. The gap
between them is a quantifier jump the builder did not notice they made: one act was measured, all acts were
denied.

### Reachability / blast radius

- **Both channels, every member.** The 503 body is what the operator's own client renders; the log line is
  `docs/00` §5's other channel. Measured on 2 of the 3 published members plus a healthy control; the third
  member shares the same composed sentence by construction (one emitter each).
- **The harm direction is worse than the defect it replaced.** The old sentence named an act whose *cost* the
  operator would pay for a benefit the loop believed absent. The new sentence tells an operator holding an
  appliance with an unrecoverable record that **the box is bricked**, when discarding this mission's history
  returns it to service. For a field appliance with no terminal, *"nothing else to offer"* and *"you can have
  the box back at the price of this mission"* are materially different operational decisions, and only one of
  them is true.
- **Graded MED**, on the same reasoning as `24REC-P13`/`P14`: the 503 is CORRECT and fail-closed; what is
  false is what the appliance says about itself — `docs/00` §3 *"the system reports its own truth"*.

### What I did NOT establish (and it matters to the fix)

- **I did not measure the front-door delivery of this act.** `POST /v1/operator/zeroize` on my unsealed box
  answered **`501 operator zeroize not armed (no operator key / no sealed mission)`**. On a sealed mission with
  an operator pubkey it is armed, but I did not drive zeroize→restart end to end this pass. So: the
  **mechanism** (discard the stored content ⇒ 503→200) is measured; **whether an operator with no terminal can
  reach it** is not, and that is `24REC-P15`'s axis, still open.
- That distinction does not rescue the sentence. `b93`'s own commit message states the fix *"does NOT claim the
  operator is left with a performable route — that is 24REC-P15"*. The sentence is therefore an **existence**
  claim, not a means claim, and the existence claim is the one that is false.

### The shape of the fix — a property, not code

1. **The appliance must not assert the non-existence of an act it has.** The true sentence under this
   precondition is the one that was deleted: name the destructive route, name its cost, name its precondition.
   `r92`'s own law — *a destructive act is a route of its own and must stand alone* — is satisfied by naming it
   as a standalone route, not by unnaming it.
2. **The gateable property is the CONVERSE of `G-DRT-b`'s.** `G-DRT-b`: *every destructive act NAMED must
   arrive.* The missing arm: **every destructive act the appliance HAS, that ends the state, must be NAMED —
   and a channel that asserts no such act exists is RED if the arm can drive one.** The arm's ground truth must
   be its own construction (drive an act, observe the surface go 503→200), never the product's vocabulary.
   ⚠️ Its driver must **not** be `POST /v1/provision/ingest`: that endpoint's contract says it preserves, so it
   can never be the witness for a destructive act. The witness is an act after which the record's rows are
   **fewer** and the surface serves.
3. **Whatever an arm drives as act *A*, it must assert *A*'s own contract says it does what *A* is named.**
   That is the general repair for the homonym, and it is cheap: one read of the driver's doc comment at
   authoring time would have caught this whole chain.

---

## Cleared this pass — what I could NOT break

- **C1 — the first clause.** *"Loading a fresh corpus does not end this state"* — I found no way to falsify it;
  `carryRecord` carries the record verbatim and `b93` measured it three ways. Inherited, not re-driven.
- **C2 — `--exam-residue`** clean at orientation, rc=0.
- **C3 — the front door.** I could not reach a destructive act over HTTP on an unsealed box: `/v1/operator/zeroize`
  ⇒ 501, not armed. Recorded so the next pass does not re-run it blind on the same box shape.
- **C4 — the append-only guard held against every shape I fired at it** (see T4).

## TRIPWIRES — §3, checked this pass

| # | Property | Verdict | How |
|---|---|---|---|
| **T1** | The seal fails closed | ✅ **GREEN** | `gates/seal-absence` + `gates/artefact-attestation`, `-tags gate -p 1 -count=1` ⇒ `ok` (52.5s / 3.2s). *Gate-asserted, not an independent prover probe this pass.* |
| **T2** | The sandbox denies network | ✅ **GREEN** | `gates/L1.2`, `-tags "gate livegate" -p 1` ⇒ `ok` (6.0s). ⚠️ `livegate` supplied — without it this arm silently reports "no tests to run". |
| **T3** | Provenance never launders | **DISCHARGED** (pass 121) — no new surface this pass. |
| **T4** | The record is append-only | ✅ **GREEN, EXECUTED BY ME** | 3 statement shapes on the raw file: `UPDATE record SET payload…` refused (no such column), `DELETE FROM record WHERE seq=1` and `DELETE FROM record` both ⇒ `constraint failed: record is append-only (docs/02 L2.2) (1811)`. |
| **T5** | No unauthenticated file read on the loopback API | ✅ **GREEN, EXECUTED BY ME** | **13/14 routes ⇒ 401** without a token, `/v1/status` the documented carve-out (matches pass 112 exactly). **7 traversal shapes** through the `tag`→path derivation (`../`, `%2f`, absolute, `....//`, `%2e%2e%2f`, across `/v1/library`, `/v1/worthalook`, `/v1/transparency`) ⇒ **0 occurrences of `root:x`**. |

## PROBE CLASSES RUN THIS PASS — 5, and class (1) is new

1. ⭐⭐ **THE HOMONYM PROBE — when a gate drives an act BY NAME, read the DRIVER'S OWN CONTRACT and ask whether
   it does what the name says.** This is the class that produced the finding, and it is general: an arm binds a
   word in the product's prose to a function in the harness, and nothing in the loop ever checks that binding.
   Here the binding was *"re-provision the mission (discards what this mission has stored)"* → an endpoint
   documented as *"mutates only the STAGING corpus"*. **Both the reviewer who wrote the arm and the builder who
   discharged it read the word, not the driver.**
2. ⭐ **THE QUANTIFIER JUMP** — a claim measured on ONE member of a set and asserted over ALL of it. Find the
   sentence's quantifier, then count what was actually driven. (One act measured; all acts denied.)
3. ⭐ **THE UNIVERSAL NEGATIVE** — when the product says *"there is no act that X"*, go and find one. A negative
   existential is the cheapest sentence to write and the only kind no green gate can defend.
4. ⭐ **THE DELETED-SENTENCE PROBE** — when a fix discharges by DELETING text, test whether the deleted text was
   TRUE. `114`'s law says a "does not contain X" arm is satisfied by deletion; the corollary is that the
   deletion is exactly where a true statement can be lost without any arm noticing.
5. **Tripwire re-execution** (T4, T5 driven independently; T1, T2 via the project's own gates).

**On my own blind spot.** Four of these five classes are *prose-and-quantifier* shaped, and the last three
passes have been the same. That is now a run long enough to name: I am reading the appliance's sentences well
and its **mechanisms** less. The `24REC` arc invites that — it is an arc about what the box says — but a pass
that only audits sentences will not find the next `L1.2`-shaped defect. **The next pass should open a
mechanism-shaped family** (the provisioning boundary's staging volume, `§8.6`'s unmeasured cost, or the sealed
zeroize→restart route this pass left unmeasured), not another sentence.
