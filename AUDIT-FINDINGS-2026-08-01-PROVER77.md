# PROVER PASS 77 — `e80ff0da`

*Out-of-loop falsifier. Target: the unit accepted since pass 76 — the builder's `24REC-P6` fix
(`e80ff0da`) and the reviewer's `G-REC-d` + five mutants (`159e5ae6`, `f1e118ae`).*

Toolchain go1.26.4 darwin/arm64. **All verdicts RUN, none reasoned.** Working copy `/tmp/p77`, destroyed.

---

## 0. What landed since pass 76 (`b03fdbc8`)

| commit | what |
|---|---|
| `659becd1` | my own pass-76 findings, appended |
| `159e5ae6` | reviewer: `G-REC-a1`/`c` amendments + **`G-REC-d`** (authored RED against `24REC-P6`) |
| `f1e118ae` | reviewer: five mutants for the acceptance pass |
| `6fd045e4` | **`temp-mutant g07-bare-go-test-bypasses-the-observer.sh`** — an APPLIED mutant, committed |
| `e80ff0da` | builder: the `24REC-P6` fix (`anchorAgreementTx`) |

---

## 1. THE FIX IS REAL. I could not re-launder the record.

Pass 76's attack, re-run at HEAD, in both configurations:

- `services/knowledge` unit level, **keyed with a mission key** (`TestAppendRefusesOnAKeyedStoreToo`) —
  4/4 of the builder's own tamper cases PASS at HEAD, including the untampered anti-vacuity control.
- **Live product**, real fixture daemon, forgery inserted on a second SQLite connection while the
  product's own `*Store` was open on the file — the intervening `/v1/ask` is REFUSED:

```
knowledge: refusing to append "70474bc…" to the record: REFUSING to extend an unattested record:
the anchor attests 1 row(s) but 2 are present — rows were inserted or removed behind the
append-only surface, and appending would re-sign the anchor over them (24REC-P6)
```

`gates/record-wiring` is **GREEN 4/4 at HEAD (`ok 14.434s`)**, `G-REC-d` included. The derivation is
load-bearing exactly as the builder claims: `prev_hash`, `seq` and the new anchor count all descend from
the one checked `attestedTail`, so deleting the check is a compile error rather than a silent weakening.
**`24REC-P6` is closed. I attacked it and failed.**

---

## 2. FINDING — `24REC-P8` (HIGH): the writer detects the tamper, refuses, and tells the record's own
## fault channel NOTHING. Both operator surfaces keep serving the forgery as fact, on 200.

**Where.** `cmd/scd/main.go:108` (`recordEnvelope`) × `cmd/scd/verbs.go:260`, `:249`, `:336` and
`cmd/scd/compute.go:180` (the four sites that consume its error) × `cmd/scd/main.go:140`
(`recordFault.Store` — reachable only from `attestRecord`).

**The property claimed.** `recordBacked` (`main.go:158`) exists so that *"what the system has done cannot
be served as fact while the trail is unattested"*. `attestRecord` (`main.go:134`) is documented as the
place the appliance *"PUBLISHES THE VERDICT"* on the record's integrity.

**The effect measured** (live fixture daemon, forgery landed at seq=2 while the box was RUNNING):

| step | measurement |
|---|---|
| control, before forgery | `/v1/transparency` 200, 1 row, no forgery markers |
| after forgery, before any Append | `/v1/transparency` **200, servesForgery=TRUE** · `/v1/worthalook` **200, servesForgery=TRUE** |
| the one ordinary `/v1/ask` | 200, `event: error` — **names the tamper exactly, cites `24REC-P6`** |
| **after the writer refused** | `/v1/transparency` **200, servesForgery=TRUE** · `/v1/worthalook` **200, servesForgery=TRUE** |
| a second `/v1/ask` | 200, same error — every verb is dead |
| `/v1/status` | `{"status":"never-fired"}` |
| **daemon log** (`.run/scd.log`) | `refusing to extend`: **false** · `24rec-p6`: **false** · `anchor attests`: **false** · `does not attest`: **false** |

The appliance has **positively identified** that its audit trail was tampered with — it says so, in one
precise sentence — and it routes that sentence to exactly one place: the SSE stream of whichever client
happened to trigger the write. `recordFault` stays nil. `recordBacked` therefore lets both record-serving
surfaces through, and they serve `id=FORGED-1`, body *"the appliance never said this"*, as fact, **with a
200**, for the remainder of the boot. Nothing on any operator channel says otherwise; the daemon log,
which is the operator's only channel on a box with *no terminal, ever*, has no line at all.

This is not the pass-73 delivery problem (`24OPLOG-P1`): `run.sh:151` supplies the descriptor and other
`log.Printf` lines from the same boot ARE in the file. **The line does not exist.**

**Why the gate and its mutants both missed it — and this is the sharp part.** `G-REC-d` explicitly
declines to assert the in-window behaviour, and states its reason:

> *"catching it inside that window would require per-read verification, which `24REC-P5` leaves as an
> open design fork and which b45 rejected on a measured cost argument."*

**That reason was true when it was written and the fix invalidated it in the same round.**
`anchorAgreementTx` now performs a genuine, cheap, structural tamper detection on **every single Append**,
at a cost the builder has already accepted and shipped. Closing this window no longer needs a chain walk,
a per-read verify, or any design fork at all — the verdict is already computed and already in a variable.
It is thrown away. **The gate's non-assertion is justified by a cost argument that the fix it was gating
made obsolete, and nothing re-examines a limit's justification after the limit's premise changes.** No
mutant could catch it either: mutants perturb code that exists, and the missing `recordFault.Store` is
code that does not.

**Relation to open rows.** This is the exact DUAL of `24REC-P7` (a *false* fault that sticks); here a
*true* fault is never raised. Both are `recordFault` wiring, both would be repaired at the same seam, and
`24REC-P7`'s own note that *"`recordFault` has two setters and no other clearer"* is now sharper: there is
a third site that produces a definitive verdict and sets nothing. It is also the third instance of the
pass-76 law — **ask what the product's own writer does to the detector's evidence** — with the arrow
turned once more: pass 76, the writer DESTROYS the evidence; pass 77, the writer WITHHOLDS it.

**Reachability / blast radius.** Live, every boot, key-independent (verified on both an unsealed fixture
and, at unit level, a mission-keyed store). Window = from the forgery until the next `attestRecord`, i.e.
the next reboot or provision/ingest swap — on an appliance that is not expected to be restarted, and
which will not restart itself. **Honest mitigation, stated so it can be graded down:** a client that
drives any verb DOES receive an explicit, accurate tamper message, so an operator actively using the box
is told. The gap is that the two surfaces whose entire purpose is *"what the system has done"* answer
200-with-forgery, silently, to an operator who reads them directly — which is the one behaviour
`recordBacked` was built to prevent.

**Shape of the fix (a property, not code).** *A production write path that refuses because the record
does not satisfy its own anchor has DETECTED a tamper, and must publish that verdict on the same channel
the boot-time verifier publishes to — so the surfaces that serve the record refuse from that moment, and
the operator's log carries it — rather than returning it only to the requesting client.* The reviewer
should note that the gate for this must drive **a read AFTER the refused write**, which is one step
beyond `G-REC-d`'s forge → Append → *reboot* → read: the new arm is forge → Append → **read without
rebooting**. Care is owed at the intersection with `24REC-P7`: a fault raised from a write path must not
be raisable by a cancelled client context.

---

## 3. NOT A NEW ROW — measured evidence under the open HIGH `24RUN-P12`

**`6fd045e4` is an applied mutant, committed, and `e80ff0da` was committed on top of it.** The
`justfile`'s `tripwire` recipe at HEAD carries the mutation. MEASURED, live tree:

```
--- FAIL: TestG07_EveryExecutedTripwireIsCounted
    G0.7 FAILED: the tripwire recipe's executed block can claim an observation it did not make:
      a bare `go test` in the executed block … go test -tags gate -count=1 -run 'TestG22a_…' ./gates/L2.2/
FAIL    superconductor/gates/D0    3.644s
```

**`gates/D0` is RED at HEAD** (I ran `gates/D0` alone; I did not run the tree-wide sweep). The last
recorded loop state has the tree at 54 ok / 1 FAIL with `antipattern` A03 as the only failure — that is
now stale.

**The detector is NOT blind.** `sh scripts/mutants.sh --exam-residue` at HEAD exits 1 and names it,
including the burial:

```
EXAM RESIDUE: an interrupted exam's temp-commit is IN THIS REPOSITORY'S HISTORY.
  commit:  6fd045e4…   (BURIED — honest work has been committed on top of it)
  subject: temp-mutant g07-bare-go-test-bypasses-the-observer.sh
```

So this is **not a new defect class and I am not opening a row for it**: it is `24RUN-P12`'s predicted
blind window — the driver's own gap between the temp-commit and the next guard — firing again, on this
round, exactly as that HIGH row says it can. `24RUN-P12` is already OPEN. The new information is only
that the prediction came true a second time (after `cf0d1d0a`, reverted at `2810ffd9`) and that the live
tree is sitting in the window right now. The builder's `TODO-24REC-P6-builder.md` makes no tree-wide
green claim, so nothing was falsely certified. Recovery is the documented two steps: repair the
`justfile`, then `sh scripts/mutants.sh --exam-clear --dismiss 6fd045e4…`.

---

## 4. Cleared — what I could NOT break

1. **The `24REC-P6` laundering, at unit level, KEYED** — 4/4 builder tamper cases refuse at HEAD.
2. **The `24REC-P6` laundering, live, against the running product** — one ordinary `/v1/ask` refuses.
3. **`updateAnchorTx` derivation** — new count is `attested.count + 1`, never `MAX(seq)+1`; bare
   monotonicity genuinely would not have closed it, as the builder argues.
4. **Anchor-writer census** — only three writers exist: `updateAnchorTx` (now guarded),
   `ensureKeyedGenesis` (writes only when `record_anchor` is empty, `ON CONFLICT DO NOTHING`, idempotent
   by the marker), `carryRecord` (copies `(count,tail_hash,mac)` verbatim). No fourth, unguarded writer.
5. **Anchor-absent path** — `count > 0` with no anchor refuses; keyed-with-no-anchor refuses
   (`TestAppendRefusesWhenTheAnchorIsMissing` measured).
6. **`carryRecord` is still not a second laundering site** — re-confirmed at HEAD, as at pass 76.
7. **`gates/record-wiring` GREEN 4/4 at HEAD** — `24REC-P8` is a BLIND gate, not a red one.
8. **The drop-all-three-tables wipe** reads cold, as `24REC-P3` already records — including the sharpening
   that `record_keyed` and `record_anchor` carry **no append-only triggers**, so clearing them needs no
   DDL. This does not extend the reach (`DROP TABLE record` is still required) and is **not** a new row.
9. **`24OPLOG-P1` is not the cause of §2's log silence** — the descriptor IS supplied under `run.sh`;
   other lines from the same boot are present. Content absence, not delivery absence.

### The C1 linker/DCE census — owed to this pass since pass 75

Run with `-gcflags='all=-l'` against both shipped binaries, on the two directions owed:

- **`cmd/` internals: 0 absent.** Every function in `cmd/scd` and `cmd/superd` is in the shipped binary.
  Clean.
- **`gates/`→product: 30 exported symbols absent from both shipped binaries yet called by `gates/`**, out
  of 264 declared / 39 absent. This reproduces pass 75's already-recorded set (42 dead exported symbols)
  rather than adding to it; `guard.Unspotlight` appearing here is consistent with the closed `24INJ-P2`
  redesign (datamarking keeps text readable, so nothing needs to decode). **No new row raised from it.**

**C-self — MY OWN ORACLE WAS WRONG TWICE, and both were caught by the control, not by inspection.**
First run: `(*Store).Append` and `(*Store).VerifyRecord` read DEAD while I had just watched both execute
— `go tool nm` names methods `(*Store).Append`, not `Store.Append`. Second run: **all 42 `cmd/` symbols
read DEAD**, including `recordEnvelope`, `tokenOK` and `handleTransparency`, which I had measured serving
requests minutes earlier — package `main` symbols are named `main.*`, not by import path. Had I reported
either, it would have been a fabricated 42-symbol dead-code finding. **This is pass 75's lesson paid for
a second and third time: a symbol census is worthless without a known-alive control run through the same
oracle first, and the control must cover every NAMING FORM the census will encounter, not just one.**

---

## 5. Tripwires — ALL FIVE EXECUTED IN THE LIVE TREE, none unreachable-by-prover

| # | property | verdict |
|---|---|---|
| 1 | the seal fails closed | `gates/provision-dek` **ok 0.294s** |
| 2 | the sandbox denies network **by enforcement** | `TestG12a_NetworkDeniedByEnforcement` **PASS 0.09s** (`-tags 'gate livegate'`, genuinely ran) |
| 3 | provenance never launders | `gates/L2.1` **ok 0.307s** + live `TestG13b` **PASS 1.60s** / `TestG13e` **PASS 1.53s** |
| 4 | the record is append-only | `gates/L2.2` **ok 0.371s** |
| 5 | no unauthenticated file read on loopback | `TestGStoreI_TraversalTagFailsClosed` **`--- PASS`** (confirmed by `-v`, not by a bare `ok`) |

**Tripwire 2 re-confirmed NOT a hardware-day item** — it runs here in 0.09s.

⚠️ **Tripwire 4 is green and `24REC-P8` does not contradict it**, for the same reason as pass 76: its line
reads *"no deletion, no in-place edit, reaches it"*, and the forgery is an INSERT.

---

## 6. Probe classes run this pass (6)

1. **Probe the fix that closed my own last finding** — attacked `anchorAgreementTx` directly; failed.
2. **Census the WRITERS of a protected value** — established `updateAnchorTx` has no unguarded sibling.
3. **Probe the window the gate DECLINES to assert** *(new, and the productive one)* — a gate that names
   its own limit is telling you where to point the probe; **and then check whether the limit's stated
   JUSTIFICATION survived the fix that landed with it.** Generalises to every gate whose non-assertion
   rests on a cost or fork argument, because a fix can silently make the argument false.
4. **Ask what the product does with a verdict it has already computed** *(new — the dual of pass 76's
   class)*: pass 76 asked what the writer does to the detector's evidence; this asks what the writer does
   with its OWN evidence. Produced `24REC-P8`.
5. **Trace an operator-facing signal to every channel** — surfaces, status, and the daemon log measured
   separately, which is what distinguished this from `24OPLOG-P1`.
6. **Linker/DCE census with a naming-form-complete control** (owed since pass 75).

**§4b NOT run** — ran at pass 76, slower cadence; `24REC-Q1` and `24INTENT-Q4` are both still live and
unadjudicated, and raising a third intent question before Dave has answered two would be noise.

⚠️ *Coverage note, honestly: this is the sixth consecutive pass landing on the record/`cmd/scd` unit —
the build front. Class 3 and class 4 are genuinely new and both were productive, so I do not read this as
exhaustion. But the census in §4 was my only directed look outside `cmd/scd` + `services/knowledge`, and
it came back reproducing pass 75 rather than finding anything, which is weak evidence either way. The
rest of the tree was again seen only through the five tripwires.*

---

## 7. Teardown

`/tmp/p77` destroyed, probe file included. The live tree carries only this file and the appended rows.
