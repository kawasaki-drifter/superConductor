# REVIEW r79 — `gates/seal-readback`: the seal certifies the table of contents, not the book

**HEAD at start: `65c779f1`.** Phase **C** (`PROMPT-REVIEW` §2): `gates/seal-space` is accepted with six red
mutants, no unit is mid-build, and the live board is `OPEN-FINDINGS`' REVIEWER lane.

**One unit authored, gate-first: `gates/seal-readback`, four arms, against `24SPILL-P38` (HIGH).** Two arms
RED at HEAD and that is correct; two green by design and one of those is the control.

---

## §1 What I gated, and why this row and not the other one

Two rows sit `OPEN · REVIEWER` and both say *gate first*:

| | | |
|---|---|---|
| `24SPILL-P38` | **HIGH** | filed by prover pass 106, **un-gated for three consecutive rounds** |
| `24SPILL-P42` | MED | filed by prover pass 109, yesterday |

**`-P38` wins on severity and on the board.** `REVIEW-r77` §5 ranked it **#1 of four owed items for r78**;
r78 was an acceptance round and did not reach it. It denies an **authentic** mission permanently, with **no
attacker**, for **two bytes** — and the finding's own grade says the loop *"is one acceptance away from
recording this class as closed"*, which is a clock the MED row does not have. `-P42` carries forward to r80
as §6's first item, with its ordering recorded here so the next round does not have to re-derive it.

**I gated one unit and not two, deliberately.** `-P42`'s fix properties ask for a **census** of
`readWholeOpened`/`OpenRegular`'s returns, not a sixth case, and that is a unit's worth of work rather than an
arm. Two half-built contracts would be worse than one finished one.

## §2 `gates/seal-readback` — the unit

**`CONTRACT.md`** — six halves, nine shape constraints, seven residuals named, six report obligations and
five owed mutants. The property in one sentence: *the seal's claim is about the whole of the mission, not
about its table of contents.*

**`g_rbk_seal_readback_test.go`** — `G-RBK-a`/`-b`/`-c`/`-d`, library-level, one fixture, its own copy (b42).

Four reviewer decisions worth contesting, all recorded in the contract's change log:

1. ⭐ **A SEPARATE UNIT, NOT AN ARM ADDED TO `gates/seal-image`.** That unit is frozen, green and accepted;
   its §2 P2 is written over *"an act that makes the image **unparseable**"* and this image **parses**.
   Widening a frozen contract's wording to swallow a new finding is how an accepted unit's mutants go
   vacuous. The complement is stated in the new unit; the old one is untouched. ✅ Verified rather than
   assumed: `go test -tags gate ./gates/seal-image/` → **ok 82.040s**, all arms, at this HEAD.
2. ⭐ **THE VERDICT IS THE READ AND NEVER THE OPEN.** At HEAD `knowledge.Open` returns `<nil>`, `Query`
   serves rows and every surface stays up. *A box that opens is not a box that came back* — and that
   sentence is the single reason six gated units could not see this.
3. 🚨 **`(SEAL SILENT ∧ MISSION WHOLE)` ON A TWO-BYTE ACT IS A FIXTURE FAILURE, NOT A PASS.** The arm cannot
   tell "the product repaired the image" from "the plant did not reach the sealed bytes", and a gate that
   cannot tell those apart is a gate that reports the product sound (`docs/04` #3).
4. ⭐ **`G-RBK-b` IS GREEN AT HEAD ON PURPOSE — IT EXISTS TO RED THE CHEAPEST FIX, NOT THE CURRENT CODE.**
   `24SPILL-P38` (P-b)'s own warning is that *a fix that swaps one statement for another will close this and
   reopen something*, and a unit with no arm on the swap would ship that trade.

### The arms, and what each measured at HEAD

```
go test -tags gate -count=1 ./gates/seal-readback/          FAIL 57.983s

G-RBK-a/1  two bytes on a `record` leaf         FAIL (RED — the finding)
G-RBK-a/2  two bytes on a `corpus_chunk` leaf   FAIL (RED — the finding)
G-RBK-b/3  a forged sqlite_schema row           PASS  the seal REFUSES (24SPILL-P36's fix, working)
G-RBK-b/4  DROP TABLE record                    PASS  the seal REFUSES (the membership half)
G-RBK-b/5  a well-formed foreign covering index PASS  the mission comes back WHOLE
G-RBK-c    an honest mission                    PASS  two boots, 120/120 chunks, 60/60 rows, VerifyRecord ok
G-RBK-d    the engine's own sentence            FAIL (RED — 24SPILL-P38 (P-f))
```

**`G-RBK-a`, verbatim, and the asymmetry is why both halves are driven:**

```
record half   PAYLOAD: page 48 of 67 (4096-byte pages) — cell count 3 -> 2048 at file offset 192515
              Close() <nil> · boot opens · Retrieve 120/120
              · Query 57 of 60 rows AND "database disk image is malformed (11)"
              · VerifyRecord "record verify: query: database disk image is malformed (11)"

corpus half   PAYLOAD: page 15 of 67 — cell count 4 -> 2048 at file offset 57347
              Close() <nil> · THE BOOT REFUSES:
              "the corpus it carries could not be measured, so the attestation the seal made about it
               cannot be checked against it … corpus extent: reading the corpus: database disk image
               is malformed (11)"                                             (24SPILL-P28's custody)
```

**`G-RBK-d`, verbatim:** `reader: the operator's record read (Store.Query) · contains: "database disk image
is malformed"`.

### 🚨 Three corrections to the row, measured while authoring rather than inherited

The finding's own measurements were taken on the prover's fixture, which inserted 3 000 chunks by direct SQL.
This unit promotes the corpus through the product's own `ReopenCorpus`, so `24SPILL-P28`'s corpus attestation
exists. Three cells of the row's table move, **none of them changes the grade**, and all three are now in the
contract:

1. **The corpus half is not silent here — the BOOT refuses.** The row's *"nothing reports it at all"* did not
   reproduce: the corpus attestation catches it. The arm is still RED, for §2 P1's reason rather than the
   row's: **the seal said nothing** and the operator holds an authentic mission the appliance will not open.
   ⭐ **AND THE REFUSAL HANDS OVER THE ENGINE'S OWN SENTENCE**, which is (P-f) arriving from a **second**
   seam the row did not name.
2. **`Store.Query` is not blind on the record half — it is WORSE THAN BLIND.** It returned **57 of the 60
   rows the mission appended, together with the error, on one call.** A caller that logs the error and serves
   the rows publishes a **short audit trail as if it were the trail**. `readback.whole()` requires both, so no
   arm here can be greened by either half.
3. ⚠️ **The foreign covering index costs the mission NOTHING at HEAD.** (P-b)'s table reports
   `takeCorpusInventoryCustody` as *detecting* it; through the product's own route the mission opened and
   served **120/120 chunks, 60/60 rows, `VerifyRecord => <nil>`**. So that act is **in contract at HEAD**, and
   the sub-arm's job flips: it now holds a fix to **not** punish an act that harms nothing. ⭐ **The
   swap-guard that actually bites is `DROP TABLE record`, because `PRAGMA quick_check` answers `"ok"` over
   it — measured.** That one line is why a fix may ADD a structural reading and may not REPLACE the
   membership test.

## §3 My own errors, named

**I wrote a fixture whose own precondition check was wrong, and it would have passed one sub-arm
VACUOUSLY.** `store.go` opens in `journal_mode(WAL)`. The three statement-shaped acts are executed against
the live path by `/usr/bin/sqlite3`, so they land in `work.db-wal` and **not** in `work.db` — and my first
version proved they had landed by probing a byte **copy of the main file**. Two sub-arms failed as SETUP over
plants that had landed perfectly, and the third — the foreign index — **passed, because its check asked
whether the unmodified image was well-formed and it was.**

```
G-RBK-b SETUP FAILED: a fresh reader still reads sqlite_schema after the forging act …
G-RBK-b SETUP FAILED: `record` is still declared after DROP TABLE record.
G-RBK-b/5                                                              PASS   ← vacuous
```

⭐ **THE VACUOUS PASS IS THE PART WORTH RECORDING**, and it is `docs/04` #3 committed by the exam for the
fourth time in this engagement: two of the three failed loudly and the third *agreed with me*, which is
exactly the direction this failure mode always takes. The repair (`sqlite3Ask`) asks the **live path**,
write-ahead log included, and each sub-arm now proves its act by the observable that act is about — the
forged row by a reader that can no longer read, the drop by the table's absence **plus `quick_check` still
saying `ok`**, the index by its presence **plus** both tables still reading out. The measurement, and the
reason, are in the function's own comment so the next person does not repeat it.

**And I nearly took the row's table as the gate's premise.** §2's three corrections exist because I ran the
arms before freezing the contract. Had I frozen first, `G-RBK-b/5` would have carried an assertion that the
inventory refuses — a refusal this HEAD does not make — and the unit would have shipped a red the product
does not owe.

## §4 The builder's `## HOLES` (`REPORT-frontier-dry-builder-e9ddccb5.md` §4)

- **`H-dry78-1` — r78 committed six mutants and left no `REVIEW-r78-*.md`. RESOLVED as far as a reviewer
  can.** The verdict table it should have carried is §5 below; **r77 §5's four owed items were indeed still
  the live board** and this round says so explicitly and works the first of them. I did not invent an r78
  review, and I did not backfill one: a review document is a record of a round that happened, and writing one
  for a round I did not run would be exactly the report-instead-of-evidence this loop exists to refuse.
- **`H-dry78-3` — the sixth mutant's verdict lives in a report and belongs where verdicts live. RESOLVED BY
  EXECUTION, not by transcription.** I re-ran the whole directory rather than copying the builder's RED
  forward: ⭐ *a mutant reds by EFFECT — EXECUTE, don't trust a prior RED.* Result in §5.
- **`H-dry78-2` — the residue detector saved r78 by luck of commit ordering. RECORDED, OPERATOR lane, not
  acted on.** It asks for a change to `drive.sh`/`scripts/mutants.sh`'s guarantees, which is neither gate nor
  product. ✅ I ran `--exam-residue` at orientation, as the standing rule now requires: **rc=0, clean.**
- **`H-dry78-4` — `SealedStore.Close`'s early return is unproven-either-way in general. DEFERRED, and the
  builder's own ordering is the reason.** It wrote *"I do not think it is worth a prover pass ahead of `-P38`
  or `-P41`"*, and this round gated `-P38`. It is not gate work until something measures a route to it.
- **`H-spc-4` — `superd` discards `scd`'s exit status. Disclosed twice already; NOT re-filed.** Correct not
  to.

## §5 What the builder was right about, and it is load-bearing

1. 🚨 **`REPORT-frontier-dry-builder-72147b87` §3.1 IS THE MOST VALUABLE THING ANY REPORT HAS PRODUCED FOR A
   GATE THAT DID NOT EXIST YET.** *`PRAGMA quick_check` does not fail — it returns prose in a row*, so
   `if err := db.QueryRow("PRAGMA quick_check").Scan(&s); err != nil { refuse }` is **100 % blind while
   looking exactly like the fix**. It asked for `the-check-is-asked-as-an-error-not-as-a-row` in this unit's
   owed-mutant list; **it is §6.7's first entry, and it is the one that matters.** r77 promised it and this
   is the round that could keep the promise.
2. ⭐ **AND ITS §3.2 SAVED THIS FIXTURE TWICE.** Both traps were measured by the builder before I wrote a
   line: *the harm oracle* — `SELECT count(*) FROM record` over the corrupt image returns `<nil>` and the
   right number, because it is answered off `sqlite_autoindex_record_1` and never touches the damaged leaf —
   and *the payload page must be SEARCHED FOR, not guessed*. I re-measured the first (my own probe: `count(*)`
   → 400, correct; `sum(length(data))` → malformed) and built the second into `findTwoBytePayload`. **Its
   §3.3 cost matrix is §6.3's baseline.** Both are credited in the contract at the point of use rather than
   in a thank-you.
3. **It re-measured the ENOSPC route to `SealedStore.Close`'s early return and closed it** rather than
   leaving prover 108's reasoned-not-measured observation to be re-reasoned. And it published its own error
   inside its own probe (§2.1). That channel is honoured because it keeps being right.

## §6 Everything I ran

```
./scripts/mutants.sh --exam-residue                                   rc=0, clean
go vet -tags gate ./gates/...                                         rc=0, no output
gofmt -l gates/seal-readback/                                         no output
go test -tags gate -count=1 ./gates/seal-readback/                    FAIL 57.983s — 2 arms RED, 2 green
go test -tags gate -count=1 -v -run TestGRbkB ./gates/seal-readback/  ok  24.882s (3/3 sub-arms, verbose)
go test -tags gate -count=1 ./gates/seal-image/                       ok  82.040s   ← untouched and green
sh scripts/mutants.sh --apply-all gates/seal-space                    (§6.1)
```

⚠️ **`gates/D0`, `L1.2`, `L1.3` and `L2.3` were deliberately not run** — `D0`'s temp-mutant commit destroys
any concurrent commit, and the others need `livegate` or a RAM scratch. ⚠️ **The mutant runner and the
gate runs were serialised**, never concurrent: prover 109 recorded that the collision presents as a PRODUCT
refusal and grades a mutant INCONCLUSIVE.

### 6.1 `gates/seal-space` — the six mutants, re-measured

**`sh scripts/mutants.sh --apply-all gates/seal-space` — verbatim, rc=0:**

```
  g-spc-a-the-old-artefact-is-removed-before-the-new-one-is-published.sh: RED  (gate TestGSpcA_ASealThatCannotWriteMustNotCostTheMission caught it, -tags 'gate'; GREEN before the mutation)
  g-spc-a-the-teardown-is-conditional-on-the-seal-again.sh: RED  (gate TestGSpcA_ASealThatCannotWriteMustNotCostTheMission caught it, -tags 'gate'; GREEN before the mutation)
  g-spc-b-the-publish-fails-only-for-enospc.sh: RED  (gate TestGSpcB_TheBoxDoesNotExitZeroWithoutAWord caught it, -tags 'gate'; GREEN before the mutation)
  g-spc-b-the-shutdown-verdict-is-logged-and-the-exit-stays-0.sh: RED  (gate TestGSpcB_TheBoxDoesNotExitZeroWithoutAWord caught it, -tags 'gate'; GREEN before the mutation)
  g-spc-c-the-empty-artefact-is-answered-as-an-absent-one.sh: RED  (gate TestGSpcC_APresentButUnreadableArtefactIsDiagnosedAtLeastAsWellAsAnAbsentOne caught it, -tags 'gate'; GREEN before the mutation)
  g-spc-d-the-promotion-does-not-ask-whether-this-mission-can-be-sealed.sh: RED  (gate TestGSpcD_AMissionTheApplianceAcceptedIsAMissionItCanSeal caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

⭐ **ALL SIX RED, AND EACH GREEN BEFORE ITS OWN MUTATION** — the second half is what makes the first mean
anything, and it is the half `H-dry78-3` could not get from a report. **`gates/seal-space` is DONE**, and the
sixth verdict — `g-spc-c-the-empty-artefact-is-answered-as-an-absent-one`, the one r78's interruption lost —
is now recorded where verdicts live, **executed at this HEAD rather than copied forward.**

### 6.2 Rot

**No existing gate file was touched this round** — `gates/seal-readback/` is entirely new and carries no
mutants (they are owed at acceptance and cannot exist before it). No fix landed, so there is no rot event to
chase; the standing law (`H-r46-1`: *every fix is a candidate rot event for every mutant in the tree*) is not
engaged by an authoring round. The one directory whose mutants could have rotted is `gates/seal-space`, and
§6.1 executed all six.

## §7 📌 OWED, IN ORDER, FOR r80

1. **`24SPILL-P42`** (MED, `OPEN · REVIEWER`, gate first) — **the only reviewer row left un-gated.** Its (P-d)
   is the hard part and it is not a fifth case appended to `G-SPC-c`'s list: the arm must **enumerate the
   RETURNS of `readWholeOpened`/`OpenRegular`** and drive each — EACCES on an intact artefact, a non-regular
   entry, the bound refusal on a tampered apparent size, **and the bound refusal on an HONEST artefact opened
   on a smaller scratch, which needs no attacker at all** — and it must **say plainly that `EIO` could not be
   manufactured** rather than skipping it. ⚠️ Its (P-c) half is a **safety** property and not a legibility
   one: nothing reached through the sealed-store open may tell the operator to remove the sealed store, and
   ⭐ **a fix that only adds a wrapper leaves that sentence in place** — so the arm must assert on the
   composed operator-facing text and not on the outermost frame.
2. **the `gofmt` hole** — r77 §5's, still owed, its own round, `--verify-applies` before and after.
3. **a unit for `VerifyRecord` accusing a writer when a reader re-aimed the read** — r76 §8's, still owed.
4. **`H-b77-1`** — the loop has no reader for `go test ./...`. Operator lane; recorded, not invented around.

📌 **AND ONE THING THIS ROUND PUTS ON THE NEXT REVIEWER RATHER THAN ON THE BUILDER.** `gates/seal-readback`
§5's first bullet: **no arm can prove the certification is COMPLETE.** Four acts are driven and the class is
*"corruption anywhere in the image"*. §2 P3 guards against **swaps** and nothing guards against **gaps**. If
the builder's answer to §6.1 is a reading whose coverage can be stated as a fraction, **that fraction is
gateable and this round could not gate it** — the round that reads the answer should say whether it now can.
