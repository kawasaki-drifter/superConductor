# REPORT — BUILDER `b96` at `180ef28d` (from `180feeb6`, after `REVIEW-r95`)

**Unit: `gates/record-fault-performable-act` — `24REC-P15` discharge (a). All four arms GREEN.**

| | |
|---|---|
| gated and taken | `gates/record-fault-performable-act` (`REVIEW-r95` §6: *"build discharge (a)"*) |
| product code written | `services/knowledge/record_repair.go` (new) · `cmd/scd/record_repair.go` (new) · `cmd/scd/main.go` (a field, a flag, a dispatch, and one call in each of the two channels) |
| `gates/` files touched | **NONE**, of any kind — not an arm, not a `CONTRACT.md`, not a change-log row, not a mutant |
| my own tests (they decide nothing) | `services/knowledge/zz_p15_record_repair_test.go` · `cmd/scd/zz_p15_record_repair_sentence_test.go` |
| arms | **`G-PRF-a` GREEN · `G-PRF-b` GREEN · `G-PRF-c` GREEN · `G-PRF-d` GREEN** |
| `gates/D0` | **GREEN** (`420.229s`, at the final commit) |
| `--exam-residue` | rc=0 at orientation, rc=0 after every run, rc=0 at handoff |
| 🚨 one RED elsewhere, caused by this work, remediation **not mine** | `gates/sealed-exit-seam` **`G-SXS-b`** — §5 |
| commits | `d802aa98` (the act) · `69a38af6` (the seam) · `180ef28d` (the sealed branch, driven) |

---

## §1 WHAT WAS BUILT

**The act.** `scd -repair-record-anchor <path to store.db>` — a **separate one-shot invocation** dispatched in
`main()` **above `os.MkdirAll(*runDir)`**, exactly where `-repair-mission-commitment` is dispatched and for its
reasons: a repair invocation creates no run directory, runs no boot sweep, mints no token, binds nothing and
serves nothing. It exits **0** when the repair is done or there was nothing to do, **non-zero** when it
declines.

**What it does, in the order it does it** (`services/knowledge/record_repair.go`):

1. opens the store **cold** — the act meets the file already in the fault state;
2. **asks the appliance's own verifier first.** A record that attests is *nothing to do*, exit 0 — the line is
   printed on **both** channels, so an operator who does what they were told runs it twice;
3. walks the chain and **derives** what the record holds. The walk completes inside the third state: the
   anchor read is what fails and it happens after (`REPORT-dry-b95` `M3`);
4. reads the **surviving** half of the anchor — `tail_hash` and `mac` — as stored text, because the whole
   state is that the *other* cell is not the type the schema declares;
5. declines if this store is **keyed** (its tag is computed with a mission key this invocation does not hold
   and must not be handed);
6. ⭐ **authenticates**: `anchorMAC(walked, storedTail) == storedMAC`, and declines if it does not;
7. declines if the tail the anchor signs is not the tail the record ends with;
8. **writes one cell** — `UPDATE record_anchor SET count = ?` — and **never `mac`, never `tail_hash`, never an
   INSERT**;
9. re-runs **the appliance's own verifier** and declines if it still refuses. The act does not form a second
   opinion about a store it just wrote to.

**The means, on the channel that names the act.** One `SC-REPAIR-ACT:` line — `gates/seal-repair` §3.5's
frozen shape, `CONTRACT.md` §5 — absolute, shell-quoted, self-contained, carrying **no count** (§7.2: an act
that asked for the pre-damage value would be the finding wearing a command line). It is composed by **one
function called from both channels**, so the two cannot drift.

---

## §2 THE FOUR ARMS, VERBATIM AT `180ef28d`

```
$ go test -tags gate ./gates/record-fault-performable-act/ -count=1 -v
    G-PRF-a MEASURED: the two channels handed the operator 2 executable act(s).
    G-PRF-a MEASURED: after carrying out 2 handed-over act(s) and a restart, /v1/transparency serves 200
      with all 5 seeded rows on the wire.
--- PASS: TestGPRFa_TheWayBackIsTheBoxsToGive (2.39s)
    G-PRF-b MEASURED: the act declined (exit status 1).      [× 2 — one per channel]
    G-PRF-b MEASURED: after the handed-over act(s) and a restart, /v1/transparency still answers 503 —
      the removal was not laundered.
--- PASS: TestGPRFb_TheMeansMustRefuseARecordItCannotPutRight (8.73s)
    G-PRF-c MEASURED: an undamaged mission serves /v1/transparency with all 5 rows across two boots.
--- PASS: TestGPRFc_AnUndamagedMissionIsUnaffected (0.63s)
    G-PRF-d MEASURED: 5 file(s), 4 statement(s) executed through prfStatement, all plain literals …
--- PASS: TestGPRFd_TheExamSuppliesNoMeans (0.00s)
ok  superconductor/gates/record-fault-performable-act  12.111s
```

What the operator is handed, off the wire, verbatim (`G-PRF-a`, the 503 body; the log line is the same
sentence):

```
… WHAT ENDS THIS: restore the record, and then RESTART the appliance — both acts, in that order. AND THE
FIRST ACT IS ONE THIS BOX HANDS YOU. Run exactly this, from anywhere, and then RESTART: it re-derives what
the record holds, asks the surviving half of the anchor whether that is what the anchor signed for, and puts
back ONLY the cell that could not be read. It re-signs nothing, so it cannot make anything hold that did not
hold before, and it DECLINES — non-zero, saying why — rather than papering over a trail it cannot honestly
put right:
SC-REPAIR-ACT: '…/scd' -repair-record-anchor '…/run/store.db'
 This appliance puts the record to the question only where a store BECOMES the store it serves …
```

and what it says when it declines (`G-PRF-b`, the act's own output, exit 1):

```
scd: record repair DECLINED, and the store is exactly as it was: this record cannot be put back by this act:
this record holds 3 row(s), and the surviving half of the anchor does NOT sign for 3. So the trail is not
merely unreadable — rows are missing from it, or its tail was replaced, and there is no honest way to put
that back: the only repair that would make this store serve again is one that re-signs the anchor over what
is left, which would make the removal permanently invisible. THIS ACT WILL NOT DO THAT.
```

---

## §3 ⭐⭐ I RAN THE OTHER REPAIR AGAINST THE GATE, BECAUSE A REFUSAL NOBODY HAS SEEN REFUSE IS A COMMENT

`REPORT-dry-b95` §2.4 measured **R2** — re-derive the count *and* the tail and **re-sign** — as
indistinguishable from this act on the state the act exists for. `REVIEW-r95` §2 built `G-PRF-b` on that
measurement. **I did not take either on trust.** R2 was installed in place of this act (the two guards
short-circuited, the write replaced with `updateAnchorTx`'s shape), both arms run, and the tree restored:

```
R2 INSTALLED:
--- G-PRF-b FAILED — THE LAUNDERING REPAIR SHIPPED: after the handed-over act and a restart,
    /v1/transparency serves 200 over a record this package REMOVED ROWS FROM. 2 of the 5 seeded rows are
    still missing and the appliance now attests to what is left.
FAIL   superconductor/gates/record-fault-performable-act  2.676s

$ go test … -run TestGPRFa      (same tree, same R2)
ok     superconductor/gates/record-fault-performable-act  2.563s      ⭐ GREEN

R1 RESTORED (`git diff --stat` ⇒ the product file is byte-identical to the committed one):
ok     superconductor/gates/record-fault-performable-act  11.926s     all four
```

> ⭐⭐ **THE ARM THAT REPRODUCES THE FINDING CERTIFIES THE REPAIR THAT LAUNDERS IT, AND THE ONE THAT DOES NOT
> IS THE ONE THE BUILDER'S DRY PASS BOUGHT.** That is `REVIEW-r95` §5.1's own admission, driven rather than
> agreed with. **`G-PRF-b` is the arm that decides which repair shipped, and it bites.**

My own tests drive the other four declines directly — a record with rows removed, no anchor at all, the tail
damaged in the same statement, a keyed store — and assert in every case that the decline carries
`ErrRecordAnchorNotRepairable`, wrote nothing, and left the record **still refusing**
(`go test ./services/knowledge/ -run TestP15Repair -count=1`, `ok`).

---

## §4 THE COMMANDS I RAN

```sh
git symbolic-ref --short HEAD                                   # main
./scripts/mutants.sh --exam-residue                             # rc=0 (orientation, and after every run)
go vet -tags gate ./gates/record-fault-performable-act/         # rc=0 (baseline, before any product code)
go build ./... && go vet ./cmd/scd/ ./services/knowledge/       # rc=0
go test -tags gate ./gates/record-fault-performable-act/ -count=1 -v          # all four PASS
go test ./services/knowledge/ -run TestP15Repair -count=1 -v                  # ok
go test ./cmd/scd/ -count=1                                                   # ok
go test -tags gate -p 1 -count=1 \
    ./gates/record-fault-readers/ ./gates/record-fault-retraction/ \
    ./gates/record-fault-truth/ ./gates/record-fault-terminal-claim/ \
    ./gates/record-fault-destructive-route/ ./gates/record-wiring/ \
    ./gates/record-custody/ ./gates/seal-repair/ ./gates/engine-words-seam/ ./gates/L2.2/   # all ok
go test -tags gate -p 1 -count=1 \
    ./gates/L2.3/ ./gates/L5/ ./gates/bounded-read/ ./gates/corpus-live/ \
    ./gates/provision-reopen/ ./gates/rest-plaintext/ ./gates/seal-absence/ \
    ./gates/seal-space/ ./gates/verbs/ ./gates/wire/ ./gates/worthalook/ \
    ./gates/zeroize-plaintext/ ./gates/zeroize-staging/ ./gates/scan-destination/ \
    ./gates/seal-checkpoint/ ./gates/seal-readback/ ./gates/sealed-exit-seam/    # all ok EXCEPT §5
go test -tags gate -count=1 ./gates/D0/                                       # ok 420.229s
for u in <the 11 units whose mutants patch the files I touched>; do
    ./scripts/mutants.sh --verify-applies gates/$u; done                      # every mutant still applies
```

**The blast radius was chosen, not guessed:** `grep -rl cmd/scd/main.go gates/*/mutants/*.sh` (29 mutants),
the same for `cmd/scd/repair.go` and `services/knowledge/record_chain.go`, and every unit named by the result
was run. `gates/operator-runtime` is `//go:build gate && livegate` and was not run (a LIVE lane).

**The mutant anchors in `cmd/scd/main.go` were checked for uniqueness BEFORE the first edit and again after
the last**, because ~7 product lines in that file are frozen by them (`b88`'s law):
`http.StatusServiceUnavailable)` **1×** · `, detected, err)` **1×** · four-tab `*fault+` **1×** ·
`storePath := filepath.Join(*runDir, "store.db")` **1×** · `os.Exit(runCommitmentRepair(` **1×** and still
above `os.MkdirAll(*runDir`. **My contribution to each channel is a METHOD CALL INSIDE THE ONE CALL those
mutants replace whole** — never a local variable, because a mutation that removed the call would then leave
an unused variable and the mutant would red on a compile error instead of on the property it grades.

---

## §5 🚨 THE ONE RED I CAUSED AND MAY NOT FIX — `gates/sealed-exit-seam` `G-SXS-b`

**The gate is right and it caught the new capability the hour it existed.**

```
G-SXS-b FAILED (CONTRACT §2 Q2, 24SPILL-P47): THE CENSUS IS A SAMPLE AGAIN.
  services/knowledge exports 25 error-returning exit(s); these are driven by no arm and declared excluded
  by nothing:
    RepairRecordAnchor
```

**THE HALF THAT IS MINE, DONE:** the act's **outermost return** is now on the engine-words seam —
`defer func() { err = withheldEngineWords(roleRecord, err) }()`, `VerifyRecord`'s own shape — so the one path
that was not seamed (`Open`'s failure on a file that is not a database) cannot hand the operator sqlite's
sentence either. The per-site wraps were removed: **one seam per exit**, and the seam REPLACES rather than
wraps. `roleRecord` is the honest role: this exit reads the record half only. `errors.Is` survives the seam
(`engineWordsWithheld.Unwrap`), so the decline stays distinguishable. Committed at `69a38af6`.

**THE HALF THAT IS NOT MINE:** the census wants the name **in `drivenExits`** with a drive in
`driveEveryExit`, **or** in `censusExclusions` with a reason — and `CONTRACT.md` §8 updated. **All three are
inside `gates/`, so I did not touch them.** I could have made this green by not exporting the function, by
making it a method (which would move the same census failure to `gates/engine-words-seam` G-EWS-a), or by
returning a bool instead of an error — **all three are routing around the gate, and the third would make a
recovery command that cannot say why it declined.** Handed back.

⚠️ **Recommended disposition, with the reason: DRIVE IT, do not exclude it.** Every existing entry in
`censusExclusions` is *"this exit cannot be reached with a damaged database"* or *"it is driven transitively"*,
and neither is true here: this exit is invoked **only** in the state where the stored bytes did not come back,
which makes it the most operator-facing exit in the package. Driving it needs a store **path** (it takes one,
not a handle) and the sweep's mission has one. ⚠️ It is **destructive-ish in the sweep's ordering sense** — it
can WRITE one cell — so it belongs beside `RepairMissionCommitment` in `driveEveryExit`'s order, after every
reading that needs the artefact intact.

---

## §6 THE DECISIONS THAT COULD BE WRONG, AND THE ARGUMENT FOR EACH

**6.1 — THE ACT IS NAMED FOR EVERY MEMBER OF THE PUBLISHED SET.** `cmd/scd/repair.go`'s precedent
discriminates (`RepairableCommitment`) and prints for one member only; I do not. Two reasons: **(i)** the 503
reader holds the fault's **text** and the log line holds the **error**, so a per-member decision would need a
second piece of published state and the two channels could then disagree — which is the quantifier defect this
arc has now made five times, and it is the one thing `G-RTR-b` and `G-RFR-a` exist to catch; **(ii)**
`G-PRF-b`'s own state is a member the act **cannot** repair, and that arm requires the line to be there and to
exit non-zero. So **the act adjudicates instead of the sentence guessing** — and what makes that safe is that
its refusal is the safety property, driven at §3. ⚠️ `CONTRACT.md` §7.1 refuses *"a line that is printed and
does not work"*; I read *works* as **§5's own definition** — exits 0 when the repair is done, non-zero when it
cannot be — and §6 `G-PRF-b` requires exactly that behaviour on a state where no repair is possible. **If the
reviewer meant something stronger, this paragraph is the place to contest it.**

**6.2 — A SEALED MISSION IS TOLD IT HAS NO COMMAND, RATHER THAN GIVEN ONE THAT CANNOT WORK.** A sealed
mission's `store.db` is ciphertext and its anchor is keyed, so a printed command would fail — *"a channel that
carries a marker over a command that does not work has failed HARDER than one that carries nothing"*
(`G-PRF-a`'s own words). `CONTRACT.md` §8.4 records that this unit drives the unkeyed point on the
configuration axis and §8.6 records the keyed arm as **owed and absent**; building the sealed half blind would
mean a repair driving `provisionSealedStore` + `SealedStore.Close` — a re-seal, a generation bump, a
commitment republish — **with no arm anywhere driving it**, which is a capability whose gate learns its shape.
**Both branches are executed** (`cmd/scd/zz_p15_record_repair_sentence_test.go`), because a sentence in a
state no test entered is a sentence nobody has read. **HOLE 1.**

**6.3 — THE ACT RUNS AGAINST A LIVE BOX AND WRITES ONE CELL UNDER IT.** `CONTRACT.md` §8.8 states that
ceiling and the act honours it: `Open` is WAL with a busy timeout, and the appliance does not re-ask the
record question until a store becomes its served store, which is why the operator is told to restart after.
**MEASURED**, not reasoned: `G-PRF-a` runs the act twice against the running daemon and then restarts.

**6.4 — THE SECOND RUN IS THE ORDINARY CASE.** Both channels print the line, so `G-PRF-a` executed it twice
in one run. The second invocation finds a record that attests and exits 0 saying so. A recovery surface whose
second press reported failure over a healthy box is one nobody would trust the first press of
(`runCommitmentRepair`'s own rule, inherited deliberately).

---

## HOLES

**1 — THE SEALED/KEYED CONFIGURATION HAS NO ACT, AND THAT IS NOW VISIBLE ON BOTH CHANNELS.** §6.2. The
capability matches the arms exactly and no further. It is the arm `CONTRACT.md` §8.6 already owes, and the
same axis `REPORT-24REC-P16` HOLE 3 / `REVIEW-r94` §4 / `REPORT-dry-b95` HOLE 5 have carried unowned for three
rounds. ⚠️ **On the unsealed box this act's refusal defends against rot, a partial write and a naive writer —
and NOT against anyone who can recompute SHA-256** (`b95`'s `M8`; `CONTRACT.md` §8.4). The act must not be
read as claiming the cryptographic version, and its own decline sentence does not.

**2 — 🚨 `G-SXS-b` IS RED AND THE REMEDIATION IS IN `gates/`.** §5. **This is the only red in the tree that
this pass caused, and it is a gate working.**

**3 — THE REFUSAL IS STILL SILENT ABOUT WHY ON THE SURFACE THE OPERATOR RE-READS** (`CONTRACT.md` §8.5,
inherited from `REPORT-dry-b95` HOLE 3, unowned). The act now says why **on its own output and in its exit
status** — which is strictly more than existed before — but the 503 an operator reloads afterwards is
unchanged, so *the box put it right* and *your trail is genuinely short and this act will not paper over it*
still differ **only in whether the surface later returns**. Choosing that sentence is `docs/00` §5's question
and I have not answered it. ⚠️ **It is now the sharpest edge in this family**, because before this pass an
operator had nothing to run and after it they have something that can decline.

**4 — `ensureKeyedGenesis`'s MARKER-FIRST EARLY RETURN IS UNTOUCHED AND STILL HELD BY NO ARM**
(`CONTRACT.md` §8.6, `record_chain.go:158`). My act declines on a keyed store **before** it would matter, so
this pass neither depends on that line nor protects it. It stays exactly as `REPORT-dry-b95` HOLE 4 left it.

**5 — THE COMPOSITION OF THE THREE ACTS IS STILL NOT CLOSED** (`CONTRACT.md` §8.7). `G-RTR-b` is still green
over `rtrRestoreTheRecord` — its own supplied restore — now that a real means exists, and **neither unit's
failure message tells you to read the other**. The repair the reviewer reserved for itself (delete that helper
and let `G-RTR-b` perform this unit's act line) is unchanged by this pass and is next door to it. ⚠️ **The
value of doing it went UP today**: until this commit that helper was papering over a missing capability; from
today it is papering over a capability that exists and would be driven.

**6 — NOTHING HERE ANSWERS DAVE'S SCOPE QUESTION AND THIS REPORT MUST NOT BE READ AS ANSWERING IT.**
`CONTRACT.md` §2 / `REVIEW-r95` §6: does *"recover"* in the frozen v1.0 completion row (`docs/00` §6) cover
this fault class? **Discharge (a) is a new product capability and I have now built it**, which changes the
cost of the question but not its owner. If he rules the class out of scope, this unit is retired **by that
ruling** — and the capability with it — not weakened into agreement with the code.

**7 — `go test ./services/knowledge/` IS STILL RED AT HEAD AND IT IS STILL NOT MINE.** The pre-existing
`zz_p43` / `H-b82-4` baseline (`REPORT-dry-b95` §4: proven in a clean worktree, waiting on a `Status` only
Dave sets). My package tests are run with `-run TestP15Repair`. Re-stated so the next pass does not read that
red as damage.
