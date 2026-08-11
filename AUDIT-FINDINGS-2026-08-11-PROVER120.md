# PROVER pass 120 — out-of-loop falsification at `b30625a6`

**Delta since pass 119 (`4b2fdf0d`):** reviewer `r89` (`e9db42c4`, `f3fff0b0`, `e9f04c15` — three re-anchored
mutants, `gates/record-fault-readers` authored, `24REC-P12` gated) + builder `b90` (`78aa592c`, `b30625a6` —
the `24REC-P12` fix). **This pass audits the fix to my own pass-119 finding.**

Orientation `./scripts/mutants.sh --exam-residue` rc=0 and EMPTY, with the flag verified present in
`scripts/mutants.sh` (dispatch at `:19`, `:140`) FIRST — so the empty output is an answer and not an unknown
flag silently succeeding.

**THE PASS WAS LED BY THE BLIND SPOT PASS 119 NAMED IN ITS OWN §2 LOG**, which was conditional and the
condition fired:

> *"(1) I did NOT induce SQLITE_BUSY on a READ … **If `24REC-P12` lands as a reword only, that is the shape
> that still turns a transient lock into a permanent verdict — the next pass should drive it.**"*

`24REC-P12` landed as a reword only (`git show 78aa592c -- cmd/scd/main.go` is one `http.Error` string and
two comment blocks). So the shape was driven. **It is a CLEAR, and the reason it is a clear is structural
rather than lucky** — see C2. The finding this pass files came from somewhere else, and from checking the
builder's own holes before writing.

---

## THE FINDING — `24REC-P13` (MED · REVIEWER)

### Where

- `cmd/scd/main.go:328-337` — `recordBacked`'s composed 503, the **REMEDY clause**.
- `cmd/scd/main.go:222-234` — `attestRecord`, the **only** writer that clears `recordFault`, and it runs at
  exactly two store-install seams (`main.go:563` cold boot; `provision_ingest.go:201` ingest swap).
- `cmd/scd/main.go:182` — `publishRecordFault`'s copy of the same clause (`H-b89-2`).
- `gates/record-fault-readers/CONTRACT.md` §2 / §4 — which puts the remedy clause out of both arms' reach.
- `REPORT-24REC-P12-record-fault-readers.md` §4 **HOLE 1** — the origin.

### The property claimed

The appliance reports its own truth (`docs/00` §3) on the only channel a box with no terminal has
(`docs/00` §5). `recordBacked`'s 503 closes:

> *"Restore the record or re-provision the mission."*

### Origin — this is `b90`'s HOLE 1, and I am not claiming it as a discovery

`b90` wrote it down, argued it from the code, and argued its separability from `24REC-Q1` correctly:

> *"Neither is the act that clears the state. `recordFault` clears when `attestRecord` next sees `err == nil`
> at a store-install seam … **But it wants its own row** … `H-b89-2` deferred the publisher's copy of the same
> clause for the COST reason, so the mechanism half has now been deferred twice for a reason that only covers
> the other half of it."*

**What is new here is that it is now MEASURED END TO END THROUGH THE SHIPPED BINARY, and the measurement is
worse than the argument.** It is filed because the builder cannot file rows, it has been deferred twice, and
`b90` asked for it explicitly.

### The effect measured

Real `go build ./cmd/scd`, real daemon on `--run-dir`, real HTTP with the real token from `.run/token`.
`--run-dir` seeded with 5 rows **through the product's own writer** (`knowledge.Open` + `Append`), record
asserted **healthy immediately before** the damage. Damage on the **quiescent** file with the box stopped —
`attestRecord`'s own documented actor.

| step | act | `/v1/transparency` |
|---|---|---|
| control | none, 5 rows | **200** |
| third state | `UPDATE record_anchor SET count='not-a-number'` — **one statement, no DDL, no key, no adversary model** | **503** |
| **the operator performs the FIRST named remedy** | *"Restore the record"*: `UPDATE record_anchor SET count = 5`; `typeof(count)` re-measured **`integer\|5`**; the record now reads and attests perfectly | **503** |
| …three seconds later | nothing | **503** |
| **an act the sentence does NOT name** | a plain reboot — nothing restored, nothing re-provisioned | **200** |

So, of the two acts printed on the only channel there is:

- **"Restore the record"** — the one an operator can perform against a running appliance — **does not clear
  the state**, measured, with the record verifiably healthy afterwards.
- **"Re-provision the mission"** — which *does* clear it, because the ingest seam genuinely re-runs
  `attestRecord` — is a **destructive act against a mission with nothing wrong with it**.

And the member this was measured on is the one whose own sentence, two clauses earlier, says:

> *"This is NOT a finding that the trail was edited — **the appliance did not get far enough to have one**."*

**The paragraph asserts that nothing was established, and then prescribes as though something was.**

### The structural fact underneath: the state is LATCHED

`recordFault` is cleared in exactly one place — `attestRecord` storing nil on `err == nil` — and
`attestRecord` is called at exactly two sites. **Nothing re-asks the question for the life of the process.**
For a VERDICT that is right: the damage persists, so the refusal should. For the **third state** it is a
non-finding held forever on a box the file's own comments call *"not expected to restart"*.

### Why the gate and its mutants both miss it

⭐ **The unit that grades this sentence has the clause explicitly out of scope, and says so.**
`gates/record-fault-readers` §4's vocabulary is a closed list of FINDING words with *"every REMEDY word"*
deliberately excluded — because what a fault should COST is `24REC-Q1`, the operator's question. `b90`
confirmed mechanically that the entire remedy sentence sits inside the isolated **CONSTANT SUFFIX** and
produces **zero** vocabulary hits. So the defect and any fix for it are **both invisible to `G-RFR-b` by
construction**, and correctly so — this is not a hole in that unit, it is a clause no unit owns.

⭐ **The deeper axis nobody in the arc has graded is RETRACTION.** The whole `24REC` arc quantifies over how a
fault is DETECTED (`P5`, `P8`, `P10`), PUBLISHED (`P11`) and WORDED (`P12`, `H-b88-1`) — and **not once over
how it is CLEARED**. `24REC-Q1` asks what a fault COSTS (which surfaces, for how long); this asks **which act
ends it**, which is a fact about the binary rather than a policy the operator sets, and it stays false
whatever radius Dave picks.

### Reachability / blast radius

`recordBacked`'s five surfaces (both audit surfaces + the three verbs), 503 until a store-install seam. The
reach into the third state costs one UPDATE on a table carrying no append-only trigger, and pass 119 already
measured the same bin from **one byte on a b-tree page with no SQL at all**. The harm this row names is not
the 503 — that is correct and fail-closed — it is that the operator's **next act** is chosen from a list of
two, one of which does nothing and one of which destroys an undamaged mission.

### The shape of the fix — a property, not code

> *Every act the appliance names as a remedy for a published state must be an act that actually retracts it,
> and the appliance must name at least one act that does.*

Quantified over {sites composing a remedy for `recordFault`: `recordBacked` **and** `publishRecordFault`} ×
{members of the published set} × {the acts that reach `attestRecord`} — the third axis derived **FROM THE
WRITERS THAT CLEAR THE STATE**, exactly as `24REC-P12`'s axis was derived from the readers of it.

⚠️ **Cheapest greens, named so they are refused rather than discovered:**
- Reword `recordBacked` alone — `publishRecordFault` carries the same clause. The property is the
  QUANTIFIER, not the site, and that site is `H-b89-2`.
- Add *"or restart the appliance"* as prose — a constant asserting a mechanism nothing grades, i.e. this
  defect again one round later.
- Make the third state clear itself on a re-read — that is `24REC-Q1`'s radius question, **and** it would let
  a cancelled read retire a genuine verdict, which `attestRecord`'s `default:` branch refuses ON PURPOSE and
  correctly (*"a read that established nothing cannot retire a verdict some earlier read established"*).

⚠️ **The arm must distinguish an act that CLEARS from an act that is merely NAMED**, which means driving the
named act and re-reading the surface — a fixture that reboots, not one that greps the sentence.

---

## CLEARED — six, by execution

**C1 — `24REC-P12`'s fix is genuinely discharged at the reader, e2e through the shipped binary.** The 503 now
opens *"this surface is refused because the appliance's append-only record **has not come back attested** — the
detector's own sentence follows, and IT is what says WHICH: that the record was read and did not hold, or that
it could not be read at all"*. The false *"does not verify"* is **gone from the operator's channel**. Measured,
not read.

**C2 — ⭐⭐ `H-p119-1` (SQLITE_BUSY on a READ) PAID ON ITS FIRST ATTEMPT, AND IT IS A CLEAR: the
transient-lock-becomes-permanent-verdict shape DOES NOT EXIST.** Two orders, both measured:
- Neighbour arrives **first** (`locking_mode(EXCLUSIVE)` + a write, `busy_timeout(0)`), then this process
  boots: `knowledge.Open` refuses with `knowledge: schema "…/store.db": database is locked (5) (SQLITE_BUSY)`.
  **That is UPSTREAM of `attestRecord`** — the lock never reaches the publication decision at all.
- Product store already open, neighbour arrives second: the **neighbour** is the one refused
  (`database is locked (5)`); `VerifyRecord` CLEAR throughout.

So the latch has **no lock trigger**. This is why `24REC-P13` is MED and not HIGH: I went looking for a
transient trigger and there is not one.

**C3 — the DUAL of pass 119's ENOSPC clear: the READ path is entirely immune to a full volume.** A real
`hdiutil` 6 MB HFS+ volume attached at `/tmp/pv120mnt`, filled to genuine ENOSPC (ballast stopped at
**5 963 776 bytes**, `write …: no space left on device`, `df` **100%**, 60 KB free). `VerifyRecord`: CLEAR at
a cold open on the full volume, CLEAR on a store already open when it filled, CLEAR after the append, CLEAR
when space returned, CLEAR on a fresh reopen. **Reads need no writes, so no disk member reaches the third
state.** Pass 119 measured the write side (ENOSPC lands at `commit`, never marked, self-healing); this closes
the read side of the same class.

**C4 — `G-RFR-a`'s headline claim MEASURED, and it HOLDS.** The arm's own doc claims it is *"the census that
makes a second reader RED rather than silent"*. A second reader of `recordFault` composing a deliberately
false constant was added to `cmd/scd`; the arm FAILED and named it precisely:

```
pv120SecondReader   pv120_second_reader.go:9   READS it   UNGRADED
recordBacked        main.go:328                READS it   graded by G-RFR-b
```

Probe file removed; `cmd/scd` restored.

**C5 — `ReopenCorpus`'s destroy-on-every-exit obligation holds.** The defer covers the returns AND the
unwinding exit, with `recover()` ordered **before** the shred and `withheldEngineWords` before both. The
window it genuinely does not cover — process death between the promote and the reopen — is named in
`StagingHalf`'s own comment and closed by the zeroize half.

**C6 — the promoted-staging sidecar window is defended in depth.** `os.Rename(tmpPath, stagePath)` moves only
the main file, so a `corpus.db.staging-wal` can orphan; but the next ingest's `ShredCorpusFile(tmpPath)`
covers the sidecars **fail-closed** (it refuses the whole ingest if it cannot destroy them), and
`StagingHalf`'s `ShredStagingDir` sweeps the tree at zeroize. **This is the PROVER-lane "durable staging path"
item deferred for six passes; it is opened and it is a clear on this axis.**

Also checked and not filed: `/v1/status` makes **no health claim** — it serves `Registry.Status()`, a
per-capability `Exercised`/`NeverFired` map — so it does not contradict `recordFault`, and `recordBacked`'s
decision not to wrap it is documented, deliberate, and `docs/07` §3 freezes the endpoint table anyway.

**Checked against `OPEN-FINDINGS.md` and against `b90`'s two HOLES before writing**, which is what established
that `24REC-P13` is HOLE 1 rather than a rediscovery, and which kept `G-RFR-b`'s deletion blindness
(`b90` HOLE 2 — `ok 2.376s` with the constant deleted) **out** of this file: it is `gates/`, so it is the
reviewer's, and it is already measured and recorded.

---

## TRIPWIRES — all five EXECUTED, all GREEN, nothing on a carry

| # | property | result |
|---|---|---|
| T1 | the seal fails closed | ✅ `gates/seal-absence -tags gate` — `ok 41.604s` |
| T2 | the sandbox denies network, by enforcement | ✅ `TestG12a_NetworkDeniedByEnforcement` under `-tags 'gate livegate'` |
| T3 | provenance never launders | ✅ **executed** — 4/4 tiers served the tier they were produced under |
| T4 | the record is append-only | ✅ 4/4 raw DML refused `record is append-only (docs/02 L2.2) (1811)`; record still attests |
| T5 | no unauthenticated read on the loopback API | ✅ **8/8** denial shapes 401; control 200; `24SEC-1` traversal 404 |

⚠️ **T2's `ok` was NOT trusted.** The first run reported `ok … 0.429s`, which is the exact shape of this
gate's known silent *"no tests to run"* vacuity. Re-run with `-v`: `=== RUN TestG12a_NetworkDeniedByEnforcement`
/ `--- PASS … (0.08s)` — the arm genuinely executed.

**T3's execution half is PAID, not carried** — it was structurally re-verified but one pass stale at 119.
T5's shapes: absent header, bare `Authorization:`, bare `Bearer`, wrong token, token with no scheme, `Basic`
scheme, token+suffix, token prefix. `/v1/status` 200 tokenless is the documented `docs/07` §2 carve-out.

---

## PROBE CLASSES RUN THIS PASS

1. **Drive the blind spot the previous pass named, on the condition it named** (the reword landed ⇒ drive the
   lock). Produced a CLEAR, and the clear is structural.
2. **The DUAL of a prior clear** — 119 cleared ENOSPC on the WRITE path; this ran the READ path.
3. **Grade the newly-landed oracle by adding the thing it claims to catch** (C4 — a second reader).
4. **Follow the state to its WRITER-THAT-CLEARS, not its writer-that-publishes or its readers.** `24REC-P12`
   came from following the state to its readers; this pass asked *who retracts it*, which is the axis that
   produced `24REC-P13`.
5. **Perform the remedy the product prints, and re-read the surface** — i.e. treat the operator's next act as
   part of the system under test, not as prose.
6. **Open a deferred PROVER-lane item** (the durable staging path, C5/C6) rather than re-mining the arc that
   produced the last three findings.
7. **Capability-floor minimisation** (DDL → no DDL → no SQL) and **anti-vacuity in both directions** (a
   healthy control and a genuine third state in the same run).
8. **Anti-vacuity on my own instruments** — the `--exam-residue` flag verified present before trusting an
   empty result; T2 re-run with `-v` before trusting an `ok`.
9. **Check against OPEN-FINDINGS *and the builder's own HOLES* before writing** — which decided the framing
   of the one row filed.

---

## ⚠️ BLIND SPOTS NAMED

1. **I did not test the SECOND named remedy end to end.** *"Re-provision the mission"* reaches
   `attestRecord` at `provision_ingest.go:201` and therefore clears the fault — but that is **read from the
   call site, not driven**, because a real ingest needs the separate ingestion program and an embedding
   endpoint. The row states it as the reasoned half and marks it so. **The measured half is that the FIRST
   named act does not clear it and an unnamed act does.**
2. **No transient trigger for the third state was found, and I stopped after two.** Lock (C2) and full volume
   (C3) both clear. A genuine device-level `SQLITE_IOERR` — a momentarily unmounted or failing volume — is
   the member I did **not** induce, and it is the one that would re-grade `24REC-P13` upward, because it
   would mean a self-healing hardware blip becomes a five-surface refusal until reboot. **The next pass should
   drive a real I/O error at `attestRecord`, not a lock and not a full disk.**
3. **`H-b88-2`'s census arm untouched** — that is the DETECTOR axis and the reviewer's.
4. **§4b not run** (no tier landed since `RULING-H1-SCOPE-2026-08-10`). The ruling was **re-read from the
   file**, and its clause (b) — availability failures with no adversary — is what put C2 and C3 in scope
   rather than in `24INTENT-Q6`'s out-of-scope bin. Anchor used, not recalled; **no drift in my own summary of
   the intent to report.**

---

## ENVIRONMENT

`go test ./services/knowledge/` still RED at HEAD = **`H-b86-1` unchanged** (the two deliberate committed
`TestP43*` guards). Every probe this pass was a standalone `main` program under `/tmp/pv120/cmd/`, so the
baseline red was never confused with a result — **fifth consecutive pass this has cost a disambiguation step.**
Gate packages run one at a time (`-p 1`, `H-b87-4`).

Nothing was touched in the live repo but this file, the `OPEN-FINDINGS.md` row and the `AUDIT-LOG.md` entry.
Torn down: `/tmp/pv120` (working copy and all four probe programs), `/tmp/pv120run`, `/tmp/pv120run2`, the
built binaries, and the attached `hdiutil` volume at `/tmp/pv120mnt` with its `.dmg`. The `pv120SecondReader`
probe existed only inside the `/tmp` copy and was removed before the copy was destroyed.
