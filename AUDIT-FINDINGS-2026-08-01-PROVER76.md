# PROVER PASS 76 — the record's writer re-signs the record's forger

**HEAD audited:** `b03fdbc8` (b45's report over `84e4e338`, the `24REC-P4` + `24REC-P5` build).
**Last prover pass:** 75 at `93db1454`. **Accepted since:** the reviewer's `gates/record-wiring`
(`a7185d9c`) and the builder's writer+verifier (`84e4e338`).
**Toolchain:** go1.26.4 darwin/arm64. **All verdicts RUN, not READ.** `/tmp/p76` destroyed after the pass.

Both findings are in the unit that landed this round, and both come from the same structural question:
**b45 gave `Append` its first production caller, and nobody asked what `Append` does to a record that has
already been tampered.**

---

## §1 — `24REC-P6` (HIGH): one ordinary answer re-signs a forged audit row into attestation

### Where

- `services/knowledge/store.go:224` — `Store.Append`, which calls…
- `services/knowledge/record_chain.go:252` — `updateAnchorTx`, an **unconditional** re-MAC of
  `(MAX(seq)+1, lastHash)` with no check that the record it is signing matches the anchor it is overwriting.
- `cmd/scd/main.go:134` — `attestRecord`, whose **only two call sites** are `main.go:318` (cold boot) and
  `provision_ingest.go:143` (the swap).
- `cmd/scd/main.go:113` — `recordEnvelope`, the production writer b45 wired at `84e4e338`.

### The property claimed

`services/knowledge/store.go:128`, and the whole of `24REC-P5`'s fix property: *"raw DDL is **DETECTED** by
VerifyRecord — the hash chain (middle edits) + the out-of-table anchor (wipe/tail-truncation), not
prevented."* `G-REC-c` operationalises it as: a forged row inserted by raw SQL is not served as fact.

### The effect measured

The forgery is detected — and then **un-detected by the product's own writer**. On a store in the
**strongest** configuration (anchor HMAC-keyed by the sealed mission key), attacker on a second SQLite
connection, raw `INSERT` only, **no DDL, no product secret, and the appliance never stopped**:

```
C1 control, 2 genuine rows:            ATTESTS (nil)
C2 forged row inserted (no DDL, no key): REFUSES: record verify: WIPE/TRUNCATION — anchor attests 2 row(s)
                                         but only 3 present: -1 row(s) removed
C3 after ONE product Append:            ATTESTS (nil)
C4 /v1/transparency now serves 4 rows:
     id=real-3     class=measured  body="an ordinary answer served during the window"
     id=FORGED-1   class=measured  body="the appliance never said this"
     id=real-2     class=measured  body="a genuine answer"
     id=real-1     class=measured  body="a genuine answer"
```

`C3` is the finding. Between `C2` and `C3` the appliance served **one ordinary `/v1/ask`**. Its answer of
record went through `recordEnvelope` → `Append` → `updateAnchorTx`, which recomputed `count` from
`MAX(seq)+1` (now including the forged row) and `tail_hash` from `lastHashTx` (now chained through the
forged row), and **signed the result with the mission key the attacker does not have**. The forged row is
now inside an authenticated high-water mark. `VerifyRecord` attests it on every subsequent boot, forever.

The attacker never touches `record_anchor`. **The product signs the forgery on their behalf.**

Two supporting measurements:

1. **Which mechanism actually catches a forged INSERT.** `G-REC-c`'s prose says *"The chain is exactly what
   is supposed to catch it: a row whose prev_hash chains to nothing."* Chain it to **something** —
   `chainRow` (`record_chain.go:40`) is an **unkeyed SHA-256** over public columns, so any forger can
   compute a valid `prev_hash`/`row_hash` pair. Measured, both configurations:

   ```
   keyed(HMAC mission key)  chained INSERT -> REFUSES: record verify: WIPE/TRUNCATION — anchor attests 1 …
   unkeyed(structural-tag)  chained INSERT -> REFUSES: record verify: WIPE/TRUNCATION — anchor attests 1 …
   ```

   The chain walk does **not** catch it. Only the anchor's `count` does — and the anchor is precisely what
   `Append` re-signs. The single mechanism standing between a forged audit entry and attestation is the one
   the new production writer overwrites without checking.

2. **The path went live at `84e4e338`.** Census of production `Append` callers at the parent `7fbcc30f`:
   **zero** (`git grep '\.Append(' 7fbcc30f -- cmd/ services/ api/` excluding tests returns nothing —
   pass 74's own result). At HEAD: four, all reached through `recordEnvelope`. **The laundering primitive
   existed before this round but was unreachable in the shipped artifact; `24REC-P4`'s fix made it live.**

### Why the gate and its mutant both missed it (`docs/06` §0)

**`gates/record-wiring` is GREEN at HEAD — `ok 10.816s`, executed this pass. This is a blind gate, not a red
one.**

The structural reason is an **ordering** one, and it is new: **`G-REC-c`'s fixture is the one ordering in
which the defence works.** The gate forges *while the appliance is stopped*, then boots, then reads the two
operator surfaces — forge → attest → read. In that order `attestRecord` runs **between** the forgery and any
`Append`, sets `recordFault`, and `recordBacked` 503s all five record-backed surfaces, so no write can reach
the store and the forgery stays detected. That is correct behaviour and the gate proves it.

The defect lives in the **complementary** order — forge → `Append` → attest — which the gate never
constructs, because `G-REC-c` is a single arm (`TestGRECc_ProductVerifiesTheRecordItServes`) that serves no
verb between the tamper and the read. The appliance does not need to be stopped for the attacker's `INSERT`
to land: my probe wrote to the file through a second connection **while the product's own `*Store` was
open on it**.

No mutant can red it either, for the sharper reason: **the defect is not in either mutated function.**
`G-REC-c`'s mutants orbit `attestRecord` and `recordBacked` — the mechanisms `24REC-P5` built. Both are
correct as written. The defect is `updateAnchorTx`'s unconditional re-sign in `Store.Append`, code that
predates this round, sits in a different package, and is owned by `24REC-P1`/`-P2` — units whose own gates
seed their rows with `Append` and therefore never observe an `Append` onto an already-broken record. This is
`H-b45-4`/`H-b45-5`'s seam (writer→verifier) with the arrow reversed: not *does the writer feed the
verifier*, but **does the writer destroy the verifier's evidence.**

It is also the fourth instance of the standing shape *a fix at one site is a hypothesis about a CLASS*: the
class here is "every product path that mutates the anchor", and `Append` was never asked the question.

### Reachability / blast radius

- **Capability required:** write access to `store.db` — identical to `G-REC-c`'s own threat model and to
  `24REC-P1`'s, already adjudicated as latent-not-open-door (same boundary as altering the binary/loadout).
  **Strictly weaker in one respect:** the attacker does *not* need to stop the appliance, which is the more
  observable half of the gated attack.
- **What is defeated:** the MAC-keyed anchor — the mechanism `store.go:156` calls *"FORGE-resistant once
  MAC-keyed by the sealed mission key (24WIRE-P1)"*. It is not forged; it is **re-issued**.
- **Blast radius:** a fabricated `measured`-class answer served verbatim on `/v1/transparency` and
  `/v1/worthalook` as attested fact, permanently and on every future boot. This is `docs/00` §3's provenance
  rule breached through the audit trail rather than through the router, and `docs/00` §2's *"never a
  fabricated source"* on the surface an operator consults precisely when they doubt the box.
- **Not a regression of anything previously true** — before `84e4e338` the record had no writer at all, so
  there was nothing to launder with. The exposure and the fix arrived together.
- **Window:** any interval during which the box is running and serving verbs. Unbounded in practice.

### Shape of the fix (a property, never code)

**The record's writer must not re-issue an authentication that the record it is extending does not already
satisfy.** Stated as the gate property: *appending to a record whose anchor does not match its rows must
fail, not repair* — an `Append` onto a store that would fail `VerifyRecord` must refuse and leave the fault
intact, rather than commit a fresh anchor over it.

Whether that is a verify-before-append inside the `Append` transaction, an attestation the writer consults,
or a monotonicity precondition on `updateAnchorTx` (the new `count` must exceed the *signed* count, not the
observed `MAX(seq)`) is a design fork and the builder's. Note that the cheapest correct-looking fix —
attesting more often — does **not** close it: any policy that leaves a window between the forgery and the
next attestation leaves this open, because the laundering completes in one `Append`.

**The gate property that would have caught it:** *drive a verb between the tamper and the read.* `G-REC-c`
asserts what the surfaces serve after a forgery; the missing arm asserts what they serve after a forgery
**and one ordinary served answer**. Second, `G-REC-c`'s stated mechanism should be corrected — the chain
does not catch a competently-chained `INSERT`, the anchor does, and the gate reasoning from the wrong
mechanism is how the anchor's sole custodianship went unnoticed.

---

## §2 — `24REC-P7` (MED): a cancelled operator request marks an intact record as tampered, and it sticks

### Where

`cmd/scd/provision_ingest.go:143` — `s.attestRecord(r.Context(), newStore)`. The verifier is handed the
**HTTP request's** context.

### The property claimed

`main.go:93`: *"`recordFault` carries the reason the SERVED store's record does not attest, or nil when it
does."* `recordBacked` refuses five surfaces on that signal.

### The effect measured

```
intact record, live context:      ATTESTS (nil)
SAME intact record, dead context: REFUSES: record verify: query: context canceled
```

`VerifyRecord`'s first act is `s.db.QueryContext(ctx, …)`. A cancelled context fails it before a single row
is walked, and `attestRecord` cannot distinguish that from tamper: every non-nil error becomes a
`recordFault`. So an operator who runs a provision/ingest and whose client goes away after the store swap —
closed laptop, `^C`, a proxy timeout — leaves a **perfectly intact record** marked as not attesting.

**And it sticks.** `attestRecord` has exactly two call sites (`main.go:318`, `provision_ingest.go:143`) and
`recordFault` is cleared nowhere else, so the state survives until a process restart or another successful
provision/ingest. Until then `/v1/transparency`, `/v1/worthalook`, `/v1/ask`, `/v1/report` and `/v1/compute`
all 503 — **all three of the product's verbs** — with a message telling the operator their append-only
record does not verify and to *"restore the record or re-provision the mission."*

The failure is in the fail-closed direction, which is why this is MED and not HIGH. But the *content* of the
refusal is false: the appliance tells the operator its audit trail is destroyed when it is intact, on a box
whose governing rule is *no terminal, ever* (`docs/00` §5) — the operator has no way to check.

### Why the gate and its mutant both missed it

`G-REC-c` supplies the fault by genuinely tampering the store, so the only `recordFault` any arm has ever
observed is a true one. **No arm asserts that an untampered record does *not* fault** through the
provision/ingest seam — the anti-vacuity control exists for the boot seam (a cold store attests) but not for
the swap, and the swap is the only site that passes a cancellable context. A mutant on `attestRecord` or
`recordBacked` cannot red this: both behave exactly as written. The defect is the **provenance of the
context**, which is a property of the call site, and gates observe call sites least well.

### Reachability / blast radius

Reachable by the operator alone, no attacker: one cancelled HTTP request during provisioning. Recoverable
(restart via the recovery shell, or a second successful ingest), so not a bricked box — but it converts a
routine network hiccup into "your audit trail is gone" plus total loss of the three verbs.

### Shape of the fix (a property, never code)

**An attestation verdict must not be derived from a context whose lifetime is a client's.** More precisely
the gateable property: *a record that attests under a live context must not be recorded as faulting under a
cancelled one* — a cancellation is an unknown, not a tamper, and the two must not collapse into the same
state. Whether that is a background context at the swap, or `attestRecord` distinguishing
`ctx.Err()`/infrastructure failure from a verification verdict, is the builder's fork.

---

## §3 — §4b intent pass (owed since pass 75; last run pass 71)

**Self-check first.** Re-read `docs/00-PRODUCT.md` from the file before judging any unit. **My working
summary and the file agree — no self-drift to record this pass.**

**`24REC-P4`/`-P5` reach `docs/00` directly, no chain.** §3 names *"the append-only record"* explicitly as
one of the two stores the single SE-wrapped DEK seals, and *"The system reports its own truth"* is the same
paragraph. A record with no writer and no verifier contradicts §3 on its face. **Not a drift candidate — the
opposite; this round is a correction toward intent, and the change logs read that way.**

**One question for Dave, framed as a question (`24REC-Q1`, OPERATOR lane).** `recordBacked` wraps the three
verbs, not just the two record-serving surfaces. The builder's reason is sound in isolation (*"an appliance
whose audit trail is compromised must not keep doing recordable work into it"*), and §1 above shows it is
what stops the stopped-box forgery being laundered — so I am **not** recommending it be removed. But it
means a single record-fault signal disables ANSWER, REPORT and COMPUTE — *"Everything else in this platform
exists to make those three trustworthy"* (§2), and here everything else switches all three off. The tension
is with `docs/00` §3's own recorded reasoning for **passive** capture-response: *"an unattended appliance
that can destroy its own data on a misread signal is a worse failure than capture."* §2 above measures a
**misread signal** — an intact record reported as faulting — and its consequence is the loss of all three
verbs on an appliance with no terminal. Same argument shape, opposite conclusion, both inside `docs/00`.
**Is verb-refusal the intended blast radius for a record fault, or did the loop widen it? Both readings are
defensible from the frozen file and choosing is a scope call, not mine.**

---

## §4 — CLEARED (recorded so the next prover does not re-run them blind)

1. **`carryRecord` does not re-sign.** `record_chain.go:235` carries `(count, tail_hash, mac)` **verbatim**
   from source to destination — read, and consistent with `24PROV-P2`. The provision/ingest swap is
   therefore **not** a second laundering site. Only `updateAnchorTx` re-MACs.
2. **All four production `Append` paths are behind `recordBacked`** (`verbs.go:259`, `:335`, `:654`,
   `compute.go:179`, all via `recordEnvelope`). The stopped-box forgery in `G-REC-c` is genuinely
   fail-closed; §1 is reachable only through the running-box order.
3. **The unkeyed store is no worse than documented.** `anchorMAC` with a nil key is a fixed structural tag
   the attacker can compute, so they need no laundering at all — already disclosed at `record_chain.go:56`
   as *"STRUCTURAL detection only"*. Not a new finding.
4. **`recordWithheld` does not leak withheld content.** Body is the `screenedEvent` payload; it goes through
   `envelope.New`, so no empty id or zero time reaches the operator's surface. F1 as designed.
5. **The ordering claim in `streamAnswer` holds.** `assemble → screen → RECORD → tokens → result`; the
   record call precedes the token loop and the terminal `result` at both verbs and at compute. Read, and the
   gate executes it.
6. **`gates/record-wiring` genuinely green at HEAD** — `ok 10.816s`, run this pass. Both findings are blind
   gates, not red ones.
7. **`recordEnvelope`'s nil-store guard** returns an error rather than silently dropping. Correct.

---

## §5 — Tripwires: ALL FIVE EXECUTED, none unreachable-by-prover

Run in the **live** tree (the `/tmp` clone is blind to ten gates — standing gotcha).

| # | Property | Observation | Verdict |
|---|---|---|---|
| 1 | Seal fails closed | `gates/provision-dek` | `ok 0.293s` |
| 2 | Sandbox denies network by enforcement | `TestG12a_NetworkDeniedByEnforcement` (`-tags 'gate livegate'`) | `--- PASS (0.09s)` |
| 3 | Provenance never launders | `gates/L2.1` `ok 0.299s` + live `TestG13b_SwapOnRealModelRefused` `PASS 1.84s`, `TestG13e_MlxLabelledSwapStillRefused` `PASS 1.60s` | green |
| 4 | Record is append-only | `gates/L2.2` | `ok 0.465s` |
| 5 | No unauthenticated file read on loopback | `TestGStoreI_TraversalTagFailsClosed` | `--- PASS` |

**Tripwire 2 re-confirmed NOT a hardware-day item** — it runs here in 0.09s.

**Standing note on tripwire 4.** It is green, and §1 is not a contradiction: `gates/L2.2` proves the record
refuses raw `UPDATE`/`DELETE` and that `VerifyRecord` detects tampering, both of which remain true. What §1
shows is that the *detection* can be retired afterwards by the product itself. **Tripwire 4's line reads as
"no deletion, no in-place edit, reaches it" and that is still exactly true — the forged row is an INSERT,
and its cover-up is an Append.**

---

## §6 — Probe classes run this pass (6)

1. **Ask what the product's own WRITER does to the DETECTOR's evidence** — *new, and the productive one.*
   Generalises: wherever a fix wires a first production caller to a previously exam-only mechanism, ask what
   that caller does to every invariant the mechanism depends on. Produced `24REC-P6`.
2. **Probe the ORDERING the gate's fixture fixes** — the gate forged-then-attested; I attested-then-forged.
   Sharpened from *"vary the axis the gate holds fixed"* to **order is an axis**.
3. **Test the property a COMMENT asserts** — `G-REC-c`'s *"the chain is exactly what catches it"* is false
   for a competently-chained INSERT; measuring it is what exposed the anchor's sole custodianship.
4. **Differential against the parent, by census** — zero production `Append` callers at `7fbcc30f`, four at
   HEAD; this is what dates the exposure to this commit rather than leaving it undated.
5. **Trace the PROVENANCE of a context handed to a security decision** — *new.* Produced `24REC-P7`.
   Generalises to any verdict computed under a caller-controlled cancellation.
6. **§4b intent trace from the frozen file** — run, self-check clean, one OPERATOR question raised.

**Coverage note, honestly.** Both findings are in the unit that landed this round, which is the fifth
consecutive pass whose findings track whatever the builder last touched. Classes 1 and 5 are genuinely new
and neither existed before this pass, so I do not read this as exhaustion yet — but the tree outside
`cmd/scd` + `services/knowledge` has again been seen only through the five tripwires. **Owed to pass 77 and
still unpaid from pass 75: point the C1 linker/DCE census at `cmd/` internals and at the `gates/`→product
direction.** If pass 77 is quiet on this unit, that is evidence I have run out of probe kinds here, not that
the tree is sound.
