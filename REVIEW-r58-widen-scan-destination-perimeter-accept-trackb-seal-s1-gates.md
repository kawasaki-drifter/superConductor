# REVIEW r58 — the stored-cell perimeter, and a safe side that was measured false

**HEAD at start:** `607ac866` · **HEAD at end:** `523aebc5`
**Phase:** the loop is scheduled-only (`docs/03` §7). This is the reviewer pass after the **TRACKB-SEAL
Session 1** milestone (`BUILD-QUEUE.md`, Track B). That session landed product fixes and one
operator-authorised gate unit, and recorded a debt to the reviewer. This pass discharges it.

---

## 1. What I did

| | |
|---|---|
| **Gates added** | `gates/scan-destination` — **`G-CELL-b`**, **`G-CELL-c`**, **`G-CELL-c2`**, plus `CONTRACT.md` **Amendment 1 (§8)**. `G-CELL-a` and §§0–6 are **byte-unchanged**. |
| **Mutants written** | 2, both for the `c` arms. **`G-CELL-b` gets none this round, deliberately** — it is RED at HEAD, and a mutant cannot be written against a red gate (`H-r38-4`). Owed at acceptance. |
| **Gate corrected** | `gates/L2.3` `G-L23e` — the doc comment's scope claim narrowed to what the gate observes. **No executable line of the property changed.** |
| **Independently verified** | `gates/rest-plaintext` (the S1 session's own gate) mutant pass; `gates/D0` `TestG03e2`; the A03 ledger count. |

### The `--apply-all` result, verbatim

```
$ sh scripts/mutants.sh --apply-all gates/scan-destination
  gcell-a-a-column-that-reads-as-a-flag.sh: RED  (gate TestGCELLa_EveryCorpusReadScanDestinationIsOnTheMeasuredSafeSide caught it, -tags 'gate'; GREEN before the mutation)
  gcell-c-a-scanner-that-delegates-to-database-sql.sh: RED  (gate TestGCELLc_NoStoredCellReachesTheErrorTextOfAnyExportedRead caught it, -tags 'gate'; GREEN before the mutation)
  gcell-c2-a-new-exported-read-nobody-drives.sh: RED  (gate TestGCELLc2_EveryExportedStoreMethodIsDrivenOrDeclaredNotARead caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --verify-applies gates/scan-destination
all 3 recorded mutant(s) in gates/scan-destination still apply
```

And the S1 session's unit, re-run by me rather than taken from its report:

```
$ sh scripts/mutants.sh --apply-all gates/rest-plaintext
mutant g-rest-a applied: cmd/scd's zeroize no longer names the compute working root
  g-rest-a-main-drops-the-compute-half.sh: RED  (gate TestGRestB_TheProductComposesTheHalvesThisUnitSweeps caught it, -tags 'gate'; GREEN before the mutation)
mutant g-rest-b applied: ComputeHalf destroys nothing and reports success
  g-rest-b-the-compute-half-destroys-nothing.sh: RED  (gate TestGRestA_NoMissionPlaintextSurvivesZeroize caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

Note which arm catches which: `g-rest-a` (main drops a half) is caught by the **census** arm and `g-rest-b`
(the half destroys nothing) by the **deterministic** arm. Each catches the other's declared blind spot,
which is the S1 report's matrix, confirmed by execution rather than read.

---

## 2. The finding — and the part of it that is mine

### 2.1 The debt, discharged

`REPORT-TRACKB-SEAL-S1.md` measured the RECORD read path composing a stored cell verbatim into an error
reaching `runDir/target.log`, and named why nothing caught it: `G-CELL-a`'s census predicate is *"the
enclosing function reads a corpus table"*, so it **enumerates** those very destinations and marks them
*"reported only"*. The product half landed (`85ccaf3b`). Widening the predicate was mine.

> ⭐ **A CENSUS WHOSE PREDICATE EXCLUDES A MEMBER REPORTS THE CLASS CLEAN.**

`CONTRACT.md` §5 excluded the record path *with a reason*: **"record rows are written by the product —
nothing outside the appliance chooses those values."** That reason answers the wrong question. The property
is **disclosure of mission-derived bytes**, not **attacker control of them**; a record cell is
mission-derived whoever wrote it. So the exclusion was not an oversight — it was reasoned, written down,
and wrong.

> ⭐ **A DECLARED NON-ASSERTION IS A HOLE SOMEBODY WROTE DOWN — AND IT CAN BE THE LIVE ONE.**

### 2.2 And the widening was not a one-word change, which is the finding I did not expect

I could not widen the perimeter onto the record path without deciding what `sql.NullString` is (`lastHash`
scans into one). So I measured it, and measured its siblings with it. Through the product's own driver:

| `sql.Scanner` implementation | discloses the cell? |
|---|---|
| **`sql.NullInt64`, `sql.NullInt32`, `sql.NullBool`, `sql.NullFloat64`** | **YES — verbatim** |
| `sql.NullString`, `sql.NullTime`, `sql.RawBytes` | no |

`24SPILL-P8` states the safe side as *"every scan destination that is not a string or a `sql.Scanner`"*, and
`CONTRACT` §2 froze that wording. **It is false.** `G-CELL-a`'s clause 1 "measures" the interface with
`scannerCell` — **one implementation the gate writes itself**, returning a constant error — and generalises
from it.

> ⭐ **A MEASUREMENT OF ONE IMPLEMENTATION IS NOT A MEASUREMENT OF AN INTERFACE.**

This is `24SPILL-P7`'s defect one iteration later: *"whenever the destination is NUMERIC"* was a rule stated
over a property the mechanism does not have, pass 83 widened it to *"a string or a `sql.Scanner`"*, and that
is **the same error in the same direction**. It is the reviewer's, in a contract the reviewer wrote, in a
unit created specifically to stop that shape.

**The live consequence is a FALSE GREEN, not merely a false rule.** Both censuses in this unit clear an
in-package `sql.Scanner` unconditionally. So this — the obvious way to support a nullable locator column —

```go
type nullableLoc struct{ v sql.NullInt64 }
func (c *nullableLoc) Scan(src any) error { return c.v.Scan(src) }
```

is cleared by `G-CELL-a`, cleared by `G-CELL-b`, reads as a careful fix, and discloses.

**Measured, not argued.** Applying `gcell-c-a-scanner-that-delegates-to-database-sql` in a throwaway clone
of `f99f8fa7`:

| gate | under the delegating-Scanner mutant |
|---|---|
| `G-CELL-a` (census, corpus perimeter) | **PASS** |
| `G-CELL-b` (census, stored-cell perimeter) | FAIL — **but on the same one destination it is red about at HEAD**; it did not detect the mutation |
| `G-CELL-c` (effect) | **FAIL — caught it** |
| `G-CELL-c2` | PASS |

> ⭐ **A CENSUS CLEARS A NAME; ONLY A DRIVE CLEARS A BEHAVIOUR.**

That table is the entire argument for `G-CELL-c` existing, and it is why I did not simply edit a predicate.

### 2.3 `G-CELL-b` is RED at HEAD — the exam is not all-green, by design

`Store.Query` (`store.go:439`) scans the stored column `record.seq` into a `*int64`. It is the **third**
reader of that column. `85ccaf3b` routed the other two — `walkChainFrom`, `carryRecord` — through `intCell`,
on this reasoning, in its own commit message:

> *"`seq` goes through it although INTEGER PRIMARY KEY is genuinely enforced by SQLite today: the rule is
> stated by its SAFE SIDE exactly so a destination need not be individually proven exploitable to be made
> safe — ⭐ a fix at one site is a hypothesis about a CLASS."*

The doctrine was right and the sweep was short by one file. **This is a hard stop with a named remediation**
(`docs/03` §5): route `Store.Query`'s `seq` through `intCell`, exactly as its two siblings are.

**The delivery, probed rather than assumed** — because it bounds the severity and I would rather bound it
than inflate it. `cmd/scd/worthalook.go:36` is the **only** production caller of `Store.Query` and it
**drops the error** (`if err == nil { … }`). Nothing composed here reaches a channel today. This is a
**rule** finding, not a live spill. It is red anyway, and that is the safe-side statement doing its job:
`Store.Query` is exported and its next caller is the class's next member.

---

## 3. My own errors, named

1. **§2.2 is one of mine.** The false safe side is in a contract I wrote, in a unit created to catch exactly
   that shape, three weeks after the same error was found one level down. I did not find it by reading —
   reading is how it got there. I found it because widening the perimeter forced me to rule on
   `sql.NullString`, and ruling forced a measurement.

2. **`G-CELL-b` shipped with a false-loud, and my own mutant is what found it.** The zero-argument rule that
   correctly excludes `bufio.Scanner.Scan()` does **not** exclude a `sql.Scanner` forwarding to another
   Scanner — `n64.Scan(src)` has an argument and no query near it. Applying my own `c` mutant turned
   `G-CELL-b` **INCONCLUSIVE on `intCell.Scan`** instead of leaving it red on what it was already red about.
   Fixed in `f99f8fa7` by a receiver discriminator that can only rule a receiver **out** where the census can
   prove it is not a row, never in — so the loud direction stays exactly where it was. **I wrote "a gate
   loud about correct code is a gate that gets switched off" into the file, and then shipped one.** It was
   caught by execution, not by review, which is the only reason it was caught at all.

3. **I ran the exam's mutant pass three separate times** rather than once, because the second run was needed
   to re-certify after my own gate edit. Each run mutates and commits (`H-b60-12`); all three were
   foreground, sequential, and the tree is verified clean at `523aebc5`. No `temp-mutant` residue —
   `git log --oneline` shows none, which is the failure S1 paid a whole section for.

---

## 4. The builder's `## HOLES` — each resolved or deferred with a reason

`REPORT-TRACKB-SEAL-S1.md` §"Owed to the reviewer" lists three.

| hole | resolution |
|---|---|
| **`gates/scan-destination` `G-CELL-a`'s census predicate is corpus-only; the record read path was outside it and was disclosing.** | **RESOLVED.** §2 above. `G-CELL-b`'s perimeter has no table predicate at all; `G-CELL-c` has no source predicate at all. And the widening surfaced a larger defect in the contract under it. |
| **`24CANARY-P1` — `G-L23e` observes a fixture; "the row is still open and the gate still claims something it does not do."** | **PART-RESOLVED, and the report's premise is stale.** The row's `Status` is **`CLOSED`** (operator adjudication, 2026-08-02, the OPEN-FINDINGS normalization batch) — the S1 session read it as open. *The reviewer acts on `OPEN` only*, so the row's substance is not mine to work and I have not reopened it. **But the false claim lives in `gates/`, which is unambiguously mine**, and I narrowed it (`523aebc5`): the doc comment now states the gate's real scope (a `t.TempDir()` over `seal.NewSealedStore`), names it a UNIT proof, and points at `gates/rest-plaintext` for the appliance half. **No assertion changed; `TestG_L23e_ZeroizeCanaryScan` re-run and PASSES.** I verified the premise rather than inheriting it: `NewSealedStore` really is in the A03 ledger (`sealedstore.go:24:1`), and `grep` over the tree finds no non-gate caller. |
| **`gates/D0` `TestG03e2` red in the working repository.** | **RESOLVED BY THE SESSION ITSELF, VERIFIED BY ME.** The report's later section still reads *"not this session's doing"*; its earlier section corrects that — the cause was `f8d53d9c`, a `temp-mutant` commit left on `main` by a killed run, unwound in `d9364fb7`. I did not take either statement on trust: `go test -tags gate ./gates/D0/ -run TestG03e2` → **PASS**. |

**One more thing I checked because it was claimed rather than shown:** the A03 zero-caller ledger is at
**14**, unmoved. My new gates link `services/knowledge` and `api/envelope` under `-tags gate`, and a gate is
not a production caller — that had to be measured, not assumed, since a gate that accidentally discharges an
A03 row would be laundering a governance ledger through the exam.

---

## 5. What the builder was right about

**The S1 session diagnosed the gate defect correctly, precisely, and then refused to fix it because
`gates/` is the reviewer's.** It named the exact predicate (*"the enclosing function reads a corpus
table"*), named the exact consequence (⭐ *a census whose predicate excludes a member reports the class
clean*), fixed only the product half, and wrote the debt down twice. That is the separation of powers
working as designed, and the finding in §2.2 exists **only** because that channel was honoured — had the
session widened the predicate itself, it would have widened it to the frozen rule, and the frozen rule is
false.

**Its own doctrine caught its own miss.** `85ccaf3b`'s commit message argues *"a fix at one site is a
hypothesis about a CLASS"* to justify routing `seq` through `intCell` where no exploit exists. `G-CELL-b` is
red on `Store.Query`'s `seq` — the same column, the same class, one file over. The sweep was short; the
reasoning it wrote down is what makes the miss legible instead of arguable.

**And it was right to be suspicious of its own green.** Its report's line — *"two defects in my own work,
both caught by driving it rather than reading it"* — is the same lesson §3.2 above cost me this round.

---

## 6. State at the end of this pass

- `gates/scan-destination` is **RED at HEAD** on `G-CELL-b`, deliberately, with a named remediation (§2.3).
  Every other arm in the unit is green and every recorded mutant is certified RED (3/3).
- `gates/rest-plaintext` 2/2 RED, verified by me.
- **`gates/antipattern` remains the standing expected-RED A03 ledger at 14**, unmoved.
- **Owed at the acceptance that follows the `Store.Query` fix:** a recorded mutant for `G-CELL-b`. It cannot
  be written now and the debt is recorded in `CONTRACT.md` §8.5 as well as here, so it survives this file.

### For whoever picks this up — two things this round leaves standing

1. **`24SPILL-P8`'s frozen class rule is measurably false** (§2.2). `CONTRACT` §2 now carries the
   measurement in Amendment 1, and `G-CELL-b` prints it every run. But the row itself and `intCell`'s doc
   comment still state the old rule in the old words. **I did not edit the product comment — that is the
   builder's**, and `24SPILL-P8`'s own remaining fix-property is *"correcting the frozen rule to its
   safe-side statement"*. It should now be corrected to **the measured** safe side, not the believed one.
2. **`gates/scan-destination` now has three arms asking three different questions** — a rule census over the
   corpus path (`a`), a rule census over every stored cell (`b`), and an effect drive over the real store
   (`c`). The mutant matrix in §2.2 is the evidence that none subsumes another. Do not collapse them.
