# `gates/scan-destination` — THE CLASS RULE A FIX FREEZES FOR ITS SUCCESSORS: the frozen contract

*Written by the reviewer against `OPEN-FINDINGS.md` `24SPILL-P8` (LOW — latent, zero live reach today;
prover pass 83; **OPEN · BUILDER — gate first: REVIEWER**). The finding's own text is the specification.*

---

## 0. THE DISCIPLINE BREACH, AND A SECOND ONE DECLARED WITH IT

`services/knowledge` is long since built, so this unit was authored after the code (`docs/03` §4). The
mitigation is construction and it is stated in §3.

**And the second declaration, which matters more here than the first: THIS GATE IS GREEN AT HEAD, AND THAT
IS THE ROW'S OWN FINDING RATHER THAN A HOLE IN THE GATE.** `24SPILL-P8` says it in as many words:

> **A GATE CANNOT FAIL ON A MEMBER OF A CLASS THAT HAS NO INSTANCE YET.** […] the defect is in the RULE the
> next builder will grep, not in the code.

There is no bool destination on the corpus read path today, so no gate over the product can be red about
one. What this unit does instead is make the rule EXECUTABLE and RE-MEASURED: it proves, every run, which
destination kinds actually leak — including the one the frozen rule wrongly clears — and it fails the day a
destination that is not on the measured-safe side appears on the corpus read path. **What it does NOT do is
assert what a comment says**, and §6 states why and what is therefore left ungated.

## 1. The property, in the finding's own words

> **`24SPILL-P7` FROZE ITS CLASS RULE AS *"whenever the destination is NUMERIC"*, AND THE MECHANISM IS WIDER
> THAN THAT WORD.** MEASURED […] **`*bool` → `sql: Scan error … couldn't convert "SECRET-CELL-VALUE-…" into
> type bool` — THE CELL, DISCLOSED, AND A BOOL IS NOT NUMERIC.** […] **The stated rule names one composer
> and there are two.** […] **FIX SHAPE (a property, not code): *the rule a fix freezes for its successors
> must be the rule the MECHANISM has, not the rule the fix's own call sites happened to need.*** Concretely,
> state the class by what is SAFE — *every scan destination that is not a string or a `sql.Scanner`* — a
> short, closed, checkable list, rather than by what leaks, which is an open list of stdlib code paths that
> grows when `database/sql` does.

| | |
|---|---|
| **`G-CELL-a`** | **Every scan destination on the corpus read path is on the SAFE side of the mechanism — and the safe side is MEASURED before the census is believed.** |

**One gate, two halves that cannot be separated.** The measurement without the census asserts nothing about
the product; the census without the measurement is a list of type names the reviewer believed. They are one
gate because the second is only meaningful if the first ran in the same process, against the same driver,
in the same minute.

## 2. Why the perimeter is stated by its SAFE side

The row's own argument, and it is the same inversion `core/opaque` already made: *what leaks* is an open
list of stdlib code paths that grows when `database/sql` does — pass 83 measured two distinct composers
already (`convertAssign`'s reflection branch with `%q`, and `driver.Bool.ConvertValue` with `%v`) — while
*what is safe* is short, closed and checkable. A perimeter stated by its unsafe side has to be re-derived
every time the standard library changes and nobody will notice when it should have been; a perimeter stated
by its safe side is falsified loudly the moment a member of it stops being safe, which is the measurement in
§4.

## 3. The frozen surface, and why this gate imports nothing from the product

`G-CELL-a` **does not import `superconductor/services/knowledge`**. It reads that package's SOURCE with
`go/parser` and it drives `database/sql` and the product's own driver directly.

That is the construction that answers §0's after-the-code authoring: the gate cannot be shaped around an
implementation it never links. It names no function, no table and no column — the corpus read path is
DISCOVERED (§5), and the destination types are resolved from the package's own declarations.

```
the driver:    modernc.org/sqlite, registered as "sqlite"     (the product's own — go.mod, one driver)
the perimeter: services/knowledge, non-test .go files, source only
```

## 4. The MEASUREMENT — the mechanism's real perimeter, re-run every time the exam runs

A cell holding a corpus-shaped string in an `INTEGER`-declared column, read through the real driver and the
real `database/sql`, into one destination of each kind. The matrix is printed pass or fail (r37).

**Clause 1 — EVERY KIND ON THE SAFE SIDE MUST MEASURE CLEAN.** `*string` and a destination implementing
`sql.Scanner` are the two the row names, and they are the two the shipped fix rests on. If either ever
discloses, the class rule the product froze is false in the direction that matters and every downstream
conclusion — including `24SPILL-P7`'s fix — is void. **This is the clause that keeps a stdlib change from
silently reopening the family.**

**Clause 2 — SOMETHING OFF THE SAFE SIDE MUST DISCLOSE.** Anti-vacuity: if no destination kind leaks at all,
the harness is not reaching the mechanism and every clean verdict below is a fact about the harness
(`docs/04` #3).

**⚠️ AND WHAT IS DELIBERATELY *NOT* ASSERTED: that `*bool` keeps leaking.** The matrix reports it — that
report IS `24SPILL-P8`, executable and re-measured — but a gate that FAILED when a leak stopped would be a
gate defending the defect. Clause 2 is a floor over the whole set, not a claim about any member.

## 5. The CENSUS — the corpus read path's destinations, discovered

**The path is discovered, never named.** Every `Scan` call in `services/knowledge`'s non-test sources is
found; the ones whose enclosing function carries a query naming a corpus table are IN the perimeter, and the
rest are REPORTED in the matrix and not judged. Nothing here names `Retrieve`, `chunkSources`, `loc_start`
or `intCell`.

**Clause 3 — EVERY IN-PERIMETER DESTINATION IS A STRING OR A `sql.Scanner`.** A destination that is neither
is RED, whether or not a poisoned cell can reach it today. That is the whole point: the gate fails on the
class's next member, on the day it arrives, which is the day the row says the silent failure would otherwise
begin.

**Clause 4 — AN UNRESOLVABLE DESTINATION IS INCONCLUSIVE, NEVER CLEAN.** If the census cannot determine
what a destination's type is, it fails loudly. A census that cannot read something and reports the product
clean is the failure this repository has paid for more than once; the error direction is chosen, not
inherited.

**What is REPORTED and not judged, and why that is a decision rather than an oversight.** The record path
scans `record.seq` into an `int64` and its errors reach the same channel (`H-b52-3`, the builder's, who
raised it rather than let it be found). It is outside this perimeter because the row's perimeter is the
CORPUS read path in as many words, and because record rows are written by the product — nothing outside the
appliance chooses those values. **It is printed in the census matrix every run so that the exclusion is
visible rather than invisible**, which is the difference between deferred-with-a-reason and forgotten.

## 6. What this unit does NOT gate, stated plainly

**The comment.** The row's live content is that a doc comment states a false class rule, and a gate that
asserted the WORDS of a comment would be a regex over prose — green the moment the rule is restated wrongly
in different words, and red the moment it is restated rightly in unexpected ones. That is the proxy failure
`docs/03` §4 lists first. So this unit does not read the rule; it MEASURES the rule's subject and it
CHECKS the product against the measurement, which is the executable form of the same obligation. **The
builder's remaining work on `24SPILL-P8` — correcting the frozen rule to its safe-side statement — is not
observed by this gate, and the reviewer says so here rather than letting a green suggest otherwise.**

**`24SPILL-P7`'s effect.** `gates/knowledge-spill` `G-KSP-b` drives the real store with poisoned cells and
asks what the error text discloses. This unit asks a different question — is the DESTINATION on the safe
side — and the mutant proves they are different questions: a bool destination reds this gate and leaves
`G-KSP-b` green, because a poisoned cell cannot reach the bool today. That is `24SPILL-P8` in one
measurement.

## 8. AMENDMENT 1 (r58, 2026-08-02) — `G-CELL-b` and `G-CELL-c`: the perimeter widened, and the safe side re-measured

**`G-CELL-a` above is FROZEN and UNCHANGED.** Not one byte of `g_cell_test.go` moved in this amendment.
Everything below is additive, and §8.4 states plainly what `G-CELL-a` still cannot see, because a hole a
reviewer finds in their own frozen gate is worth more written down than quietly patched.

### 8.1 Why the perimeter had to widen — and it is not this contract's idea

`REPORT-TRACKB-SEAL-S1.md` (attended session, 2026-08-02) MEASURED the RECORD read path composing a stored
cell verbatim into an error that `VerifyRecord`'s caller hands to `log.Printf`, i.e. onto
`runDir/target.log` — plaintext, 0644, on the volume carrying the sealed store and outside it. §5 above
*enumerates that very destination* and marks it **"reported only — not a corpus read"**.

> ⭐ **A CENSUS WHOSE PREDICATE EXCLUDES A MEMBER REPORTS THE CLASS CLEAN.**

§5's exclusion carried a reason — *"record rows are written by the product — nothing outside the appliance
chooses those values"* — and the reason was answering the wrong question. The property is **disclosure of
mission-derived bytes**, not **attacker control of them**; a record cell is mission-derived whoever wrote
it. The product half was fixed by that session (`85ccaf3b`, `intCell` extended to the record path). The
session did not touch `gates/` and recorded the widening as OWED TO THE REVIEWER. §8 is that debt.

> ⭐ **A DECLARED NON-ASSERTION IS A HOLE SOMEBODY WROTE DOWN — AND IT CAN BE THE LIVE ONE.**

### 8.2 And the widening could not be a one-word change: the frozen safe side is FALSE

§2 above states the safe side in `24SPILL-P8`'s own words — *"every scan destination that is not a string
or a `sql.Scanner`"* — and `G-CELL-a`'s clause 1 "measures" it with `scannerCell`, **one implementation the
gate writes itself**, which returns a constant error. Measured this round, through the product's own driver:

| `sql.Scanner` implementation | discloses the cell? |
|---|---|
| `sql.NullInt64`, `sql.NullInt32`, `sql.NullBool`, `sql.NullFloat64` | **YES — verbatim** |
| `sql.NullString`, `sql.NullTime`, `sql.RawBytes` | no |

> ⭐ **A MEASUREMENT OF ONE IMPLEMENTATION IS NOT A MEASUREMENT OF AN INTERFACE.**

This is `24SPILL-P7`'s defect one iteration later and it is the reviewer's, not the builder's: `24SPILL-P7`
froze the rule as *"whenever the destination is NUMERIC"*, pass 83 widened it to *"a string or a
`sql.Scanner`"*, and that second rule is wrong in the same direction for the same reason — **it names a
property the mechanism does not have.** `G-CELL-b` therefore clears nothing for belonging to an interface.

### 8.3 The two new gates

| | |
|---|---|
| **`G-CELL-b`** | **Every scan destination in `services/knowledge` that RECEIVES A STORED CELL is of a type THIS RUN measured clean.** Perimeter: no table predicate at all — a destination is in scope iff the SELECT-list expression it receives is a bare column reference. `COUNT(*)`, `MAX(seq)`, a literal and a `PRAGMA` are computed by SQLite and no stored byte reaches them, so they are reported and not judged. **RED AT HEAD**, see §8.5. |
| **`G-CELL-c`** | **No stored cell reaches the error text of any exported read.** The canary is planted in every column of every table the product's own schema creates, and every exported `*Store` read is driven against the poisoned file. No perimeter predicate, no type reasoning, no source parsing. |
| **`G-CELL-c2`** | **`G-CELL-c`'s driven set is the whole exported method set.** Reflection over `*knowledge.Store`: every exported method is driven or declared not-a-read with a reason. |

**Three properties of `G-CELL-b` that are decisions, not accidents:**

1. **The safe side is a MEASUREMENT, keyed by the type's spelling in Go source.** A destination type this
   run did not measure is **INCONCLUSIVE, never clean** — that hard stop is the only thing keeping the safe
   side from decaying into a list somebody typed.
2. **The Scan↔SQL join is nearest-literal-before-the-call, and its self-check is ARITY.** A mis-join almost
   always disagrees with the SELECT list's column count, and a disagreement is a hard stop, not a verdict.
   That is what makes a heuristic into a measurement.
3. **Both anti-vacuity halves.** A classifier that calls everything computed clears the product by saying
   nothing; a classifier that calls everything stored has stopped classifying. Each is a hard stop.

**And what `G-CELL-c` exists for, which neither census can do.** Both censuses clear an in-package
`sql.Scanner` — `G-CELL-a` by naming the interface, `G-CELL-b` by deferring to `G-CELL-c`. §8.2 is why that
is not enough: a `sql.Scanner` declared in `services/knowledge` that DELEGATES to `sql.NullInt64` is cleared
by both, reads as a careful fix, and discloses. The recorded mutant
`gcell-c-a-scanner-that-delegates-to-database-sql` is exactly that defect, and it leaves `G-CELL-a` green.

> ⭐ **A CENSUS CLEARS A NAME; ONLY A DRIVE CLEARS A BEHAVIOUR.**

### 8.4 What `G-CELL-a` still cannot see, stated rather than patched

Both of these are **fail-LOUD** directions — they make `G-CELL-a` red or inconclusive, never falsely green —
which is why the frozen gate is left alone rather than edited. `G-CELL-b`'s resolver handles both.

- **A named function RESULT or PARAMETER as a destination is unresolvable to it.** `readAnchorFrom` scans
  into its own named result `tailHash string`; §5 clause 4 would hard-stop on it — a `string`, the safest
  destination there is — if it were on the corpus path. A gate loud about correct code is a gate that gets
  switched off.
- **A `sql.Scanner` from OUTSIDE the package reads as off the safe side.** `lastHash` scans into
  `sql.NullString`, which is measured clean, and `G-CELL-a` would red on it if it were a corpus read.

There is also a **false-GREEN** in the interface clearance itself (§8.2) — an in-package Scanner that
delegates. It is not patched into `G-CELL-a` because `G-CELL-c` observes it by effect, which is strictly
stronger than any edit to a census could be.

### 8.5 `G-CELL-b` is RED at HEAD, and what it is red about

`Store.Query` (`store.go:439`) scans the stored column `record.seq` into a `*int64` — measured this run as a
destination `database/sql` composes the cell into. It is the **third** reader of that column; `85ccaf3b`
routed the other two (`walkChainFrom`, `carryRecord`) through `intCell`, on this reasoning, in its own
commit message:

> *"`seq` goes through it although INTEGER PRIMARY KEY is genuinely enforced by SQLite today: the rule is
> stated by its SAFE SIDE exactly so a destination need not be individually proven exploitable to be made
> safe — ⭐ a fix at one site is a hypothesis about a CLASS."*

**The delivery, probed rather than assumed, because it bounds the severity.**
`cmd/scd/worthalook.go:36` is the only production caller of `Store.Query` and it **drops** the error
(`if err == nil { … }`), so nothing composed here reaches a channel today. This is a RULE finding, not a
live spill — and that is precisely the argument the safe-side statement exists to refuse: `Store.Query` is
exported, and its next caller is the class's next member.

**No mutant is recorded for `G-CELL-b` in this round, deliberately.** A mutant cannot be written against a
RED gate (`H-r38-4`) — a red that goes redder certifies nothing. It is OWED at the acceptance that follows
the fix, and `REVIEW-r58-*.md` records the debt.

## 7. Change log (`docs/06` §3)

| date | change | reason |
|---|---|---|
| 2026-08-01 | created, `G-CELL-a` GREEN at HEAD with one mutant | `24SPILL-P8` (**OPEN · BUILDER**, gate first: REVIEWER). §0 records that green-at-HEAD is the row's own finding; §6 records what is left ungated and why. |
| 2026-08-02 (r58) | **AMENDMENT 1 (§8): `G-CELL-b`, `G-CELL-c`, `G-CELL-c2` added; `G-CELL-a` and §§0–6 UNCHANGED.** Two mutants recorded (both for the `c` arms); `G-CELL-b` red at HEAD, its mutant owed at acceptance. | The debt `REPORT-TRACKB-SEAL-S1.md` recorded as owed to the reviewer: §5's perimeter predicate excluded the record read path, which was then MEASURED disclosing. Widening it exposed that §2's frozen safe side is itself false — four standard-library `sql.Scanner`s compose the cell — so the safe side became a per-run measurement and the interface clearance became an effect gate. Authoring a gate for existing code is the §0 breach again; the mitigation is the same construction (§3) plus, for `G-CELL-c`, that it asserts the ABSENCE of a planted canary, which no implementation shape can satisfy vacuously and whose reach is proved by its own anti-vacuity clause. |
