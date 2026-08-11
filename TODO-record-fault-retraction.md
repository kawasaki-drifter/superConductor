# TODO — `gates/record-fault-retraction` (`24REC-P13`), builder b91

Gated by `REVIEW-r90` (`818b836a`). `docs/00` §3 *the system reports its own truth*, §5 *no terminal, ever*.

## 0. ORIENTATION, MEASURED

| | |
|---|---|
| branch | `main`, `git status` clean at `818b836a` |
| `scripts/mutants.sh --exam-residue` | **rc=0**, no output — no applied mutant parked on `main` |
| `go test -tags gate ./gates/record-fault-retraction/` | `G-RTR-a` **PASS** (census) · `G-RTR-b` **FAIL** — the finding |
| `gates/record-fault-retraction/mutants/` | **absent**, as expected for a just-gated unit |

`G-RTR-b`'s red, verbatim, on both channels:

```
DOING EVERYTHING IT NAMES — restore the record — LEAVES THE STATE EXACTLY WHERE IT WAS:
/v1/transparency still answers 503, with the cause of the fault removed.
```

and its own CONTROL in the other direction, on the same run:

```
after [restore the record then restart the appliance], /v1/transparency answers 200 (polled 5s)
```

⭐ **THE CONTROL IS THE FIX, ALREADY WRITTEN DOWN BY THE ARM.** The sequence that works is exactly the one the
appliance does not name. Nothing about the binary has to change for an operator to be served again — only what
the appliance tells them to do.

## 1. THE GAP, STATED AS THE DIFFERENCE BETWEEN TWO SENTENCES

`G-RTR-a`'s census (green, and it is the whole argument):

```
CLEARS the state:  attestRecord  (main.go:233)
SEAM: main.go:563 in main calls attestRecord              — the act "restart the appliance"
SEAM: provision_ingest.go:201 in handleProvisionIngest …  — the act "re-provision the mission"
ACT:  "restore the record"  —  reaches NO clearing seam
```

Two sites compose a remedy for `recordFault`, and **the census of the composers is not this unit's to make** —
it is `gates/record-fault-readers` `G-RFR-a`'s, which says there is exactly one READER (`recordBacked`), and
`publishRecordFault` is the one PUBLISHER. Confirmed mechanically over the product source rather than recalled:

```
grep -rn "estore the record|re-provision the mission|record is restored" --include=*.go cmd/ services/ api/ internal/
  cmd/scd/main.go:184   publishRecordFault's log line
  cmd/scd/main.go:334-335  recordBacked's 503
```

**Exactly two, and `G-RTR-b` drives exactly two channels.** The quantifier and the sites coincide today; §5.1 of
the contract is right that fixing one and not the other is the fifth instance of a fix this arc has made four
times, so both move in the same commit or neither does.

## 2. WHAT THE FIX IS, AND WHAT IT DELIBERATELY IS NOT

**IT IS A CORRECTION TO WHAT THE APPLIANCE SAYS, AND THE CONTRACT SAYS SO IN TWO PLACES.** §5.2 admits naming
the restart *because `G-RTR-b` drives the mechanism the sentence asserts* — the row's own refusal of that fix
was conditional on nothing grading it, and something grades it now. §8.4 says a fix that leaves the latch
exactly as it is is a full pass, deliberately.

**IT IS NOT A CHANGE TO THE LATCH.** Making the third state clear itself on a re-read is refused green §5.3 on
two independent grounds, and both hold: it is `24REC-Q1`'s radius (the operator's question, and a builder does
not close an operator question), and it would let a cancelled read retire a genuine verdict — which
`attestRecord`'s `default:` branch refuses **on purpose**, which is `24REC-P10`, which is built and accepted.

**IT IS NOT A NEW SURFACE.** A token-gated *"re-check the record"* route would be product API invented by a
builder (`docs/07` forbids it in its opening), and it would add a clearing seam that reds `G-RTR-a` until a
reviewer names and drives it — correctly, per §7's handshake.

⚠️ So the honest statement of the remedy is the one the arm measured: **restore the record, THEN restart the
appliance.** Neither act alone does it — a restart over a record still damaged re-detects and refuses again; a
restore under a running process is never looked at. And `re-provision the mission` stays named, because it is a
real way back for a record that cannot be put right, but it must not read as an equal first choice: it is
destructive against a mission that, on the third-state member, nothing has established anything about.

## 3. THE FREEZE CHECK, DONE BEFORE THE EDIT AND NOT AFTER

`grep -rl cmd/scd/main.go gates/*/mutants/*.sh` → **51 scripts**. Narrowed to the text I am touching, by exact
string, not by recollection:

| anchor | scripts | verdict |
|---|---|---|
| `RECORD DOES NOT ATTEST` | 4 (`g-rft-c1`, `grec-c`, `grec-e-*` ×2) | **FROZEN — the headline stays byte-identical**, and all four only require `log.Printf("scd: RECORD DOES NOT ATTEST` to be present/absent. My edit is downstream of it in the same format string. |
| `REFUSED until` · `Restore the record` · `restored or the mission` · `mission re-provisioned` | **0** | the remedy clause is anchored by nothing. Confirms `REVIEW-r90` §2 HOLE 6's claim independently. |
| `\t\t\t\t*fault+` | 2 (`g-rfr-b-the-constant-names-the-finding`, `…-the-suffix-names-what-was-found`) | **the four-tab `*fault+` line must stay exactly once** — both mutants key the substitution on it. |
| `http.StatusServiceUnavailable)` · `s.recordFault.Load()` · `func (s *server) recordBacked(` | 1 each (`…-the-refusal-is-softened-to-a-log-line`) | must each stay exactly once. |
| `s.recordFault.Store(&reason)` | 1 (`g-rft-c1`) | untouched. |

And the ASSERTIONS (not mutants) that read this text: `G-REC-e` arm 3 needs `does not attest` in the log
(`namesATamperVerdict`) — kept by the frozen headline. `G-RFR-b` applies `rfrFindingWords` to the isolated
constant, so the new words must contain none of: `does not verify`, `do not verify`, `no longer verifies`,
`walked`, `tamper`, `edited`, `moved behind`, `forged`, `fabricated`. The remedy clause sits in the isolated
SUFFIX, so this is a live constraint on my wording, not a theoretical one.

## 4. THE ITEMS, IN ORDER

1. ~~orientation + residue + run the gate + read the red~~ **DONE**
2. ~~freeze check by exact string, both clauses~~ **DONE**
3. **`cmd/scd/main.go:329-335`** — `recordBacked`'s 503: the remedy clause says restore **then restart**, names
   why the restart is needed (the record is put to the question only at a store-install seam), and demotes
   re-provision to what it is.
4. **`cmd/scd/main.go:183-185`** — `publishRecordFault`'s log line: the same correction, same commit. The
   headline is untouched.
5. the doc comments at both sites carry the RULE that comes out of this, at the state's declaration, in the
   idiom already there — *a remedy an appliance names must be one that ends the state.* **Comments are not
   evidence and none of this is a substitute for item 3/4.**
6. `go test -tags gate ./gates/record-fault-retraction/` — both arms.
7. **THE NEIGHBOURS, because this file is the most-graded file in the tree:** `record-fault-readers`,
   `record-fault-truth`, `record-wiring` (`-p 1` — multi-package `-tags gate` reds `record-custody`), then
   `gates/D0` last, with nothing else running and nothing uncommitted.
8. `REPORT-24REC-P13-record-fault-retraction.md` + `## HOLES`.

## HOLES

### HOLE 1 — the sentence is now TRUE and the appliance is still one an operator has to reboot to clear
The fix I am permitted to make (and the only one the contract admits) makes the instruction correct. It does
not make the box better: an appliance whose record fault can only be retired by a restart is still an appliance
that must be restarted, on a box `main()`'s own comments call *"not expected to restart"* and which launchd
KeepAlive supervises. `CONTRACT.md` §8.4 says this in as many words and calls it *"a product decision nobody
has ratified"*. **It is Dave's, and it is not closed by this unit going green.** Recorded here so the green is
not read as the question being settled.

### HOLE 2 — `24REC-Q1` now has a second half that is not a cost question, and the arc keeps deferring it as one
`H-b89-2` deferred `publishRecordFault`'s copy of the clause to `24REC-Q1` for the COST reason; `b90`'s HOLE 1
argued that this defers the MECHANISM half on a reason that only covers the other half; `24REC-P13` is that
argument, measured. ⭐ **The same split is about to happen again on the LATCH**: *how long the state lasts* reads
like a cost question and is graded by nothing, while *which act ends it* is now graded. A round that closes
`24REC-Q1` on cost alone will leave the latch exactly where the remedy clause was.

### HOLE 3 — `restart the appliance` is an act with no door on this box
`docs/00` §5: there is no terminal. The 503 now tells an operator to restart the appliance, and the appliance
exposes no way to do it: there is no `/v1/operator/restart`, and `superd` restarts a target it supervises on
its own schedule rather than on the operator's word. The instruction is TRUE — `G-RTR-b` drives it — but the
operator's route to performing it is outside this binary and is not stated anywhere I can find in `docs/`.
⚠️ I have NOT invented a route: a restart endpoint is product API (`docs/07`) and a new clearing seam
(`G-RTR-a` §7's handshake). Parked, not routed around.

### HOLE 4 — the fix's own truth has a precondition no arm states: that the operator CAN restore the record
`G-RTR-b` restores the record by writing back a cell **this package measured before it damaged it**. A real
operator has no such measurement — for the third-state member the cell is unreadable, so there is nothing to
read it back from, and `docs/` names no backup, export or repair tool for `record_anchor`. So *"restore the
record"* may be an act only a fixture can perform, which would leave `re-provision` — the destructive one — as
the only real remedy on the box. That is a bigger finding than this row and I cannot file rows; it is here.

### HOLE 5 — `gates/record-fault-readers` §8.5's unowned conjunct is load-bearing on THIS fix
r90 recorded that the arc grades *never say what it FOUND* and nothing grades *must say what it DID*, so the
cheapest green for any future member is silence. My new remedy clause is longer and more specific than the one
it replaces, and **nothing in the tree would notice if a later round deleted it** — `G-RTR-b` would then read
*"names no act"* and red, which is the one place the silence gradient is closed. ⭐ Worth recording that this
unit accidentally owns a slice of the conjunct r90 called unowned, for the remedy clause only.
