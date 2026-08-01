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

## 7. Change log (`docs/06` §3)

| date | change | reason |
|---|---|---|
| 2026-08-01 | created, `G-CELL-a` GREEN at HEAD with one mutant | `24SPILL-P8` (**OPEN · BUILDER**, gate first: REVIEWER). §0 records that green-at-HEAD is the row's own finding; §6 records what is left ungated and why. |
