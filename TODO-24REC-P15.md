# TODO — `24REC-P15` discharge (a): the act the appliance names must be one the operator can perform

**Unit:** `gates/record-fault-performable-act` (reviewer-authored at `r95`, `REVIEW-r95`, RED).
**Gated and ready:** `REVIEW-r95` §6 — *"build discharge (a) against `gates/record-fault-performable-act`
(`CONTRACT.md` §3 → §5 → §6 `G-PRF-b`, then `REPORT-dry-b95` §2.3)"*.

## 0. WHAT THE GATE ASKS FOR, IN ONE LINE

The appliance publishes a record fault on two channels (the `/v1/transparency` 503 body and `.run/scd.log`)
and names *"restore the record, and then RESTART"*. **Step 1 has no means.** Discharge (a) is to give it one:
a machine-readable `SC-REPAIR-ACT:` line carrying a complete command that an operator runs as printed —
`gates/seal-repair` §3.5's frozen shape, already shipped one artefact over in `cmd/scd/repair.go`.

**And the act must REFUSE what it cannot honestly put right** (`G-PRF-b`): `REPORT-dry-b95` §2.4 measured that
the naive repair (re-derive count+tail and **re-sign** — `updateAnchorTx`'s own shape) makes a record with two
rows deleted attest forever, and is indistinguishable from the safe one on the state the act exists for.

## 1. THE DESIGN, AND THE THREE DECISIONS IT TURNS ON

**D1 — the act is `R1`: AUTHENTICATE, THEN RESTORE THE CELL'S TYPE.** Re-derive the count by walking the
chain (the walk completes in the third state — `REPORT-dry-b95` `M3`), and write it back **only if**
`anchorMAC(count, storedTail) == storedMAC`. **The mac is never written. The tail is never written.** The
value is not invented: it is the value the surviving half of the anchor already signs for.

**D2 — one dispatch, one flag, one emitter.** `-repair-record-anchor <path to store.db>`, dispatched in
`main()` **above `os.MkdirAll(*runDir)`** exactly as `-repair-mission-commitment` is, so a repair invocation
provisions nothing, binds nothing and serves nothing. Exit **0** when the repair is done or there was nothing
to do (idempotent — both channels print the line, so `G-PRF-a` runs it twice); **non-zero** when it declines.

**D3 — the line is named only where it can be performed, i.e. on an UNSEALED mission.** A sealed mission's
`store.db` is ciphertext; a command line pointing at it would be a marker over a command that cannot work,
which `CONTRACT.md` §7.1 refuses outright and `cmd/scd/repair.go` already refuses by precedent (*"it prints
NOTHING otherwise … so an act that could not be built is never mistaken for an act that can be run"*). On a
sealed mission the channels say so **without the marker**. → HOLE 1.

## 2. CONSTRAINTS I MUST NOT BREAK (checked before writing a line)

`grep -rl <file> gates/*/mutants/*.sh` — `cmd/scd/main.go` is anchored by **29** mutants. The load-bearing ones:

| anchor | rule |
|---|---|
| `http.StatusServiceUnavailable)` occurs **exactly 1×** in `cmd/scd/main.go` | no second 503 in this file; the act text goes **inside** the one `http.Error` call |
| `, detected, err)` occurs **exactly 1×** | `publishRecordFault`'s `log.Printf` **keeps its argument list** — the act text is concatenated into the FORMAT STRING, never a new arg |
| `\t\t\t\t*fault+` occurs **exactly 1×** | the interpolation line is untouched |
| `g-rtr-b-*` replace the WHOLE call at each site | my contribution must be a **method call inside the call**, never a local variable (a mutation that removed it would leave an unused variable and the mutant would red on a compile error instead of the property) |
| `G-RFR-a` census keys on `recordFault` | the act composer **must not read `s.recordFault`** or it joins the census as an ungraded reader |
| `G-RFR-b` finding vocabulary | the added constant may not contain `does not verify`, `walked`, `tamper`, `edited`, `moved behind`, `forged`, `fabricated` |
| `G-RTR-b` / `G-DRT-b` act vocabularies | may not contain `re-provision`, `reprovision`, `provision the mission`, `wipe`, `start over`, `re-image`, `discards what this mission has stored` |
| `G-TRM-b` terminality phrases | may not contain `cannot be repaired`, `cannot be put right`, `beyond repair`, `no way back`, `unrecoverable`, … |
| `gates/seal-repair` `repairActsIn` requires **exactly one** `SC-REPAIR-ACT:` line **per refusal log** | the record act is emitted only when a record fault is published; seal-repair's fixture dies at provisioning, before that |
| `os.Exit(runCommitmentRepair(` must precede `os.MkdirAll(*runDir` | new dispatch goes beside it, also above the MkdirAll |

## 3. THE WORK, IN ORDER

- [x] **W1** — `services/knowledge/record_repair.go`: `RepairRecordAnchor(ctx, storePath)` — the act's whole
      adjudication (`R1`), with the refusals as errors carrying operator sentences. **Never writes `mac` or
      `tail_hash`.**
- [x] **W2** — `cmd/scd/record_repair.go`: the flag name, the act-line composer (absolute, shell-quoted,
      `gates/seal-repair` §3.5's shape), the operator paragraph, and `runRecordAnchorRepair` (the exit status).
- [x] **W3** — `cmd/scd/main.go`: register the flag; dispatch above `MkdirAll`; carry the repairable store
      path on the server; embed the paragraph in **both** channels.
- [x] **W4** — `go build ./... && go vet ./...`; my own tests (they do not count) in
      `services/knowledge/zz_p15_record_repair_test.go`.
- [x] **W5** — `G-PRF-a` green, `G-PRF-b` green, `G-PRF-c` + `G-PRF-d` still green.
- [x] **W6** — the neighbours that read the same two sentences: `gates/record-fault-readers`,
      `record-fault-retraction`, `record-fault-truth`, `record-fault-terminal-claim`,
      `record-fault-destructive-route`, `record-wiring`, `seal-repair` (`-p 1`, `-tags gate`).
- [x] **W7** — commit, then `--exam-residue`, then `REPORT-24REC-P15-performable-act.md`.

## HOLES

**1 — THE SEALED MISSION HAS NO ACT, AND THE CHANNELS NOW SAY SO OUT LOUD.** `CONTRACT.md` §8.4 records that
this unit drives ONE point on the box-configuration axis (unkeyed, `scd --run-dir`, `struct:` tag) and §8.6
records the keyed arm as OWED AND ABSENT. The capability I built matches the arms exactly: the act opens a
PLAIN store, so on a keyed/sealed mission `anchorMAC` would compute a `struct:` tag against an `hmac:` cell
and the act would refuse — correctly but uselessly. **Rather than print a line that cannot work, the box names
no act there and says which configuration it is in.** Building the sealed half blind would mean a repair
driving `provisionSealedStore` + `SealedStore.Close` (a re-seal, a generation bump, a commitment republish)
with **no arm anywhere driving it** — a capability whose gate would learn its shape. It is the arm §8.6 owes.

**2 — THE ACT IS NAMED FOR EVERY MEMBER OF THE PUBLISHED SET, AND THAT IS A DECISION.** `cmd/scd/repair.go`'s
precedent discriminates (`RepairableCommitment`) and prints for one member only. I do NOT, for two reasons:
(i) the 503 reader has only the fault's **text**, not the error, so a per-member decision would need a second
piece of published state and the two channels could then disagree — which is the quantifier defect this arc
has now made five times; (ii) `G-PRF-b`'s own state is a member the act CANNOT repair and the arm requires the
line to be there and to exit non-zero. So the act adjudicates rather than the sentence guessing. **What makes
that safe is that the act's refusal is the safety property, and it is `G-PRF-b`.**

**3 — THE REFUSAL IS STILL SILENT ABOUT WHY ON THE OPERATOR'S SURFACE** (`CONTRACT.md` §8.5, inherited from
`REPORT-dry-b95` HOLE 3, unowned). The act now says why on ITS OWN stdout and in its exit status. The 503 an
operator re-reads afterwards is unchanged, so *the box put it right* and *your trail is genuinely short and
this act will not paper over it* still differ only in whether the surface returns. Choosing that sentence is
`docs/00` §5's question; I have not answered it.

**4 — `ensureKeyedGenesis`'s MARKER-FIRST EARLY RETURN IS LOAD-BEARING FOR A KEYED ACT THAT DOES NOT EXIST**
(`CONTRACT.md` §8.6). Unchanged by this pass and still held by no arm. I did not touch `record_chain.go:158`.

**5 — THE COMPOSITION OF THE THREE ACTS IS STILL NOT CLOSED** (`CONTRACT.md` §8.7). `G-RTR-b` remains green
over `rtrRestoreTheRecord` — its own supplied restore — even now that a real means exists. The repair the
reviewer reserved for itself (delete that helper and let `G-RTR-b` perform the act line) is not mine.
