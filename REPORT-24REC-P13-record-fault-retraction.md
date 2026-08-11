# REPORT — `gates/record-fault-retraction` (`24REC-P13`), builder b91

| | |
|---|---|
| gated by | `REVIEW-r90` (`818b836a`), `gates/record-fault-retraction/CONTRACT.md` §1 |
| orientation | `main`, clean, `scripts/mutants.sh --exam-residue` → **rc=0** |
| product change | **`cmd/scd/main.go` only** — two composed sentences, at `1837becb` |
| gates | `G-RTR-a` **PASS** · `G-RTR-b` **PASS** (both were the gate's own RED at authoring) |
| neighbours | `record-fault-readers` · `record-fault-truth` · `record-wiring` · `gates/D0` — all green, §3 |
| gates written by me | **none.** Not a test file, not a contract row, not a comment in `gates/`. |

---

## §1 WHAT WAS WRONG, AND WHAT I CHANGED

The appliance published a state and named two acts to end it. `G-RTR-a`'s census — green from the first run,
and it is the whole argument — says where the state is actually retracted:

```
CLEARS the state:  attestRecord  (main.go:233)
SEAM: main.go:563 in main calls attestRecord              — the act "restart the appliance"
SEAM: provision_ingest.go:201 in handleProvisionIngest …  — the act "re-provision the mission"
ACT:  "restore the record"  —  reaches NO clearing seam
```

So of the two acts printed on the only channel a terminal-less box has, the one an operator can perform
against a running appliance reached nothing, and the one that did reach a clearing seam destroys the mission.
The act that works — a restart — was named nowhere.

**I changed what the appliance says, at both places it says it, in one commit.** `recordBacked`'s 503 and
`publishRecordFault`'s log line now name the SEQUENCE `G-RTR-b` measures working — *restore the record, then
RESTART the appliance* — state why (the record is put to the question only where a store BECOMES the served
store, so a repair made underneath a running process is not looked at until the next start), say that neither
half alone gets the operator served, and demote `re-provision` to what it is: the way back when there is no
record left to put right.

**THE LATCH IS UNTOUCHED, DELIBERATELY.** `CONTRACT.md` §5.3 refuses making the state clear itself on a
re-read on two grounds and both hold: it is `24REC-Q1`'s radius, which is the operator's question and not a
builder's to close, and it would let a read that established nothing retire a verdict some earlier read
established — which `attestRecord`'s `default:` branch refuses on purpose (`24REC-P10`, built and accepted).
§8.4 says in as many words that a fix leaving the latch exactly as it is is a full pass. ⚠️ **That does not
make the latch right — see HOLE 1.**

## §2 THE FREEZE CHECK, RUN BEFORE THE EDIT

`cmd/scd/main.go` is named by **51** mutant scripts. Narrowed by exact string to the text I touched:

- `RECORD DOES NOT ATTEST` — **4 scripts** (`g-rft-c1`, `grec-c`, `grec-e` ×2). The headline is **byte-identical
  after my change**; my edit is downstream of it inside the same format string.
- `REFUSED until` · `Restore the record` · `restored or the mission` · `mission re-provisioned` — **zero
  scripts**. The remedy clause was anchored by nothing, which independently confirms `REVIEW-r90` §2 HOLE 6.
- `\t\t\t\t*fault+` (2 scripts), `http.StatusServiceUnavailable)`, `s.recordFault.Load()`,
  `func (s *server) recordBacked(…)`, `s.recordFault.Store(&reason)`, `s.recordFault.Store(nil)`,
  `st.VerifyRecord(ctx)`, both `s.publishRecordFault("…` prefixes — **every one re-counted after the edit and
  every count unchanged** (§3's post-check block).

And the two assertions that read this text: `G-REC-e` arm 3's `namesATamperVerdict` needs `does not attest`
(kept by the frozen headline), and `G-RFR-b` applies `rfrFindingWords` to the isolated constant — so my new
words were written against that closed list and contain none of `does not verify` / `do not verify` /
`no longer verifies` / `walked` / `tamper` / `edited` / `moved behind` / `forged` / `fabricated`.

## §3 THE EXACT COMMANDS

```sh
git symbolic-ref --short HEAD                      # main
sh scripts/mutants.sh --exam-residue               # rc=0, no output

go test -tags gate -run TestGRTR -v ./gates/record-fault-retraction/
#   BEFORE: G-RTR-a PASS ; G-RTR-b FAIL — "DOING EVERYTHING IT NAMES — restore the record —
#           LEAVES THE STATE EXACTLY WHERE IT WAS: /v1/transparency still answers 503"  (both channels)
#   AFTER : ok  superconductor/gates/record-fault-retraction  3.314s
#           "after [restore the record then restart the appliance], /v1/transparency answers 200 (polled 5s)"

# every frozen anchor re-counted on the CODE after the edit (not on the comments):
for probe in 'log.Printf("scd: RECORD DOES NOT ATTEST' 's.recordFault.Store(&reason)' \
              's.recordFault.Store(nil)' 's.recordFault.Load()' 'http.StatusServiceUnavailable)' \
              'func (s *server) recordBacked(h http.HandlerFunc) http.HandlerFunc {' … ; do
    grep -cF -- "$probe" cmd/scd/main.go ; done        # all 1, unchanged
gofmt -l cmd/scd/main.go                                # empty
go build ./cmd/scd                                      # OK

go test -tags gate -p 1 ./gates/record-fault-readers/ ./gates/record-fault-truth/ ./gates/record-wiring/
#   ok record-fault-readers 2.170s · ok record-fault-truth 4.637s · ok record-wiring 24.272s
go test -tags gate ./gates/D0/                          # §3.2
```

### §3.1 I PROVED THE GATE BITES ON THE TWO CHEAPEST GREENS BESIDE MY FIX

A green is worth what the red beside it is worth, so both were measured through the shipped binary, applied
to committed code, and reverted with `git status` verified clean after each.

| probe | what it does to both channels | result |
|---|---|---|
| **A** | names the RESTART ONLY (`restore` removed from the code entirely) | **RED** — `DOING EVERYTHING IT NAMES — restart the appliance — LEAVES THE STATE EXACTLY WHERE IT WAS` |
| **B** | the remedy clause DELETED outright | **RED** — `NAMES NO ACT AT ALL — an operator with no terminal is refused and told nothing they can do about it` |

⭐ **PROBE B IS THE MEASURED ANSWER TO `record-fault-readers` §8.5.** That unit's hole is that its property is
satisfied by deleting the constant — re-measured at r90 as `ok 2.376s` over a deleted prefix. **The same
deletion, one clause over, REDS HERE.** `CONTRACT.md` §4's claim that a list of acts to LOOK FOR has no
gradient toward saying less is not an argument in this unit; it is a fact about it, and this is the
measurement. ⚠️ It closes the silence gradient for the REMEDY clause only.

### §3.2 `gates/D0`

Run last, on a clean tree, with nothing else in flight and no commit made while it was running. Result in §6.

## §4 HOLES

### HOLE 1 — the sentence is now true and the appliance is still one an operator has to reboot
The only fix the contract admits makes the instruction correct. It does not make the box better: a record
fault can still be retired **only** by restarting a box `main()`'s own comments call *"not expected to
restart"*, under launchd KeepAlive. `CONTRACT.md` §8.4 says this and calls it *"a product decision nobody has
ratified"*. ⚠️ **It is not ratified by this unit going green, and a green here should not be read as the
question being closed.** It is Dave's.

### HOLE 2 — ⭐⭐ THE FIRST ACT MY OWN SENTENCE NAMES MAY BE ONE ONLY A FIXTURE CAN PERFORM, AND THIS TREE HAS ALREADY RULED ON THAT EXACT SHAPE ONCE
**This is the highest-value thing in this report and I could not fix it inside this row.**

`G-RTR-b` performs *"restore the record"* by writing back a cell **the gate itself measured before it did the
damage**. A real operator has no such measurement. For `24REC-P11`'s third-state member the cell is
*unreadable* — there is nothing to read it back from — and `grep -rn 'backup' cmd/ services/ api/` finds no
backup, export or record-repair facility anywhere in the product. So the honest reading is that *"restore the
record"* may be, on a real box, an act with **no means**, which would leave `re-provision` — the destructive
one — as the only remedy an operator can actually reach.

⭐ **AND THE TREE HAS DECIDED THIS EXACT QUESTION BEFORE, THE OTHER WAY.** `services/knowledge/seal_repair.go`
opens by stating the identical defect for the sealed-commitment refusal:

> *"WHAT WAS MISSING IS THE OTHER HALF: the refusal named two acts, and NEITHER of them returns the mission on
> a box with no backup. 'Put the companion back from the backup you restored from' is not available … and
> 'remove both' destroys the mission"*

That is `24SPILL-P29`, and it was **not** fixed by rewording. It was fixed by giving the box a **third act it
can actually perform** — the operator-invoked `-repair-commitment` mode, in a process that does not serve, so
that the box never decides. **The record fault is now in precisely the state the seal commitment was in before
that work**, and my fix is the wording half of it.

⚠️ **I DID NOT BUILD THE STRUCTURAL HALF, AND THE REASON IS THE EXAM, NOT RESTRAINT.** An operator-invoked
mode that re-asks the record question would be a NEW CLEARING SEAM, and `G-RTR-a`'s §7 handshake reds on a
seam no act in `rtrActs` claims — correctly, because `rtrActs` is `gates/` and **a builder may not add the act
to the table or drive it**. So the structural fix is un-buildable by me by design, and I am handing it back
rather than routing around it. I cannot file `OPEN-FINDINGS` rows; it is here.

### HOLE 3 — `restart the appliance` is an act with no door on this box
`docs/00` §5: there is no terminal. The 503 now tells the operator to restart the appliance and the appliance
exposes no way to do it — there is no restart route on the wire, and `superd` restarts a target it supervises
on its own schedule, not on the operator's word. The instruction is TRUE (`G-RTR-b` drives it) but the
operator's route to performing it is outside this binary and I could not find it stated in `docs/`. I have not
invented one: a restart endpoint is product API (`docs/07` forbids it) **and** a new clearing seam (HOLE 2).

### HOLE 4 — ⭐ THE ARM'S OWN FAILURE MESSAGE COMMITS THE DEFECT THIS ARC IS ABOUT
Measured in probe A. When a channel's named acts do **not** include the restore, `G-RTR-b` still prints:

```
DOING EVERYTHING IT NAMES — restart the appliance — LEAVES THE STATE EXACTLY WHERE IT WAS:
/v1/transparency still answers 503, with the cause of the fault removed.
```

**The cause was NOT removed** — that sequence never restored anything. It is a per-call-site CONSTANT asserted
over a set whose members disagree, which is `H-b88-1`'s law and `24REC-P12`'s finding, committed by the
failure message of the arm that grades the next instance of it. It changes no verdict (the red is correct and
its first two lines are true), and I have not touched it — `gates/` is not mine. The honest form is the one
the arm already computes: the cause is removed only when `performable` contains the restoring act.

### HOLE 5 — "both channels are graded" is today one drive reported twice
`G-RTR-b` memoises by `rtrNames(performable)`, so two channels naming the same performable set are measured
once and the second reads the first's result. That is sound — the acts are identical, so the effect is — but
it means the CHANNEL axis is closed by the naming half only, and today the two channels coincide. A future
defect where one channel names a working act and the other names a different working act would be graded
correctly; one where a channel's sentence is *positionally* misleading is `CONTRACT.md` §8.3's stated ceiling.
Recorded so the phrase *"both channels driven"* is not read as two independent measurements.

### HOLE 6 — `24REC-Q1` is about to split the same way twice
`H-b89-2` deferred `publishRecordFault`'s copy of this clause to `24REC-Q1` on the COST reason; `b90` argued
that deferred the MECHANISM half on a reason covering only the other half; `24REC-P13` is that argument
measured. ⭐ **The LATCH is the next instance**: *how long the state lasts* reads like a cost question and is
graded by nothing, while *which act ends it* is now graded. A round that closes `24REC-Q1` on cost alone will
leave the latch exactly where the remedy clause was for nine rounds.

## §5 WHAT I THINK IS WRONG IN `GATES.md`/`CONTRACT.md` — ONE THING, AND IT IS SMALL

`CONTRACT.md` §5.1 refuses *"rewording `recordBacked` alone"*. **I read that as refusing the SITE and not the
ACT** — a reword of `recordBacked` offered as the whole discharge is refused; a reword of both composing sites,
which is what §1's quantifier over channels actually demands, is the intended fix and §5.2 admits it. This is
the same collision `REVIEW-r90` §4 ratified on `record-fault-readers` §5.1 and diagnosed as *a refused-green
list that names ACTS instead of CLAIMS*. **It has now recurred in the very next contract**, and it is worth one
row: §5.1's claim is *"correcting one composing site discharges a property quantified over all of them"*, not
*"rewording is refused"*. I have not edited the file.

Everything else in the contract held under use, including the two places it argues against itself (§5.2's
admission and §3.1's own-error note), which is what let me build without guessing.

## §6 STATE AT HANDOVER

- `gates/record-fault-retraction` — **both arms green**, `mutants/` **absent**: the reviewer's pass is what
  makes this sufficient, and I have not written one.
- `OPEN-FINDINGS.md` **not edited** (Dave sets `Status`). `24REC-P13`'s row still reads `OPEN · REVIEWER`.
- **HOLE 2 is the one to read first** — it says this fix is the wording half of a defect this tree has already
  fixed structurally once, and that the structural half is un-buildable by a builder by the exam's own design.
