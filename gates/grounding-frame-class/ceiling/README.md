# `gates/grounding-frame-class/ceiling/` — the mutants this unit CANNOT catch

**These are measurements, not certifications. They are deliberately NOT in `mutants/`.**

Convention inherited from `gates/grounding-projection/ceiling/README.md` (`REVIEW-r126`).
`scripts/mutants.sh --apply-all` requires every recorded mutant to make its gate RED, so a script known to
leave the gate green would fail this unit's pass for ever. But `docs/04`'s standing lesson is that **an
unstated ceiling reads as coverage**, and "we thought about it and decided not to write it" is a report, not
evidence. So each script here is a real, shippable defect that `G-FRC` was measured to be blind to — run by
hand, verdict recorded.

```sh
sh scripts/mutants.sh --apply gates/grounding-frame-class/ceiling/<name>.sh
```

A `GREEN (… the gate is VACUOUS)` verdict here is the *expected* result and is the point. Read it as a fact
about the **gate**, never as a licence about the **product**.

| probe | verdict, measured at acceptance (`REVIEW-r127` §3) | what it means |
|---|---|---|
| `gfrc-x-delete-condition-five` | **GREEN — reds nothing, in the WHOLE unit** (`--apply` run against the whole `TestGroundingFrameClass` pattern, all seven arms) | Condition (5), the DROPPED FRONTED ADJUNCT — the half of the `24GROUND-P15` fix sold as *"closed over a class rather than over a list"* and whose own comment says it *"cannot be defeated by choosing a different word"* — can be **deleted outright** without moving a single arm of the unit filed to gate it. |
| `gfrc-r-close-the-contrastive` | **GREEN — reds `G-FRC-r` nothing** (moved from `mutants/` 2026-10-13, `REVIEW-r285`; see `CONTRACT.md` change-log row 6 and the script's own header) | `24GROUND-P56`'s FCB-3 clause-boundary scoping added a second gate (`conditionClassOperators`) a TRAILING, non-overlapping operator must also clear; `but` (CONTRASTIVE) is correctly absent from that CONDITION-class table, so adding it to `frameOperators` alone no longer reaches the comma-separated witness `r1`. The non-comma witness `e2` is unaffected. |

## What that verdict means, stated against this unit

**`G-FRC` certifies the LEXICON half of the `24GROUND-P15` fix. It does not certify the syntactic half at
all — not weakly, not partially.**

The reason is arithmetic, not bad luck. Every row of §4 that condition (5) refuses is *also* refused by
condition (4):

| rows | comma-fronted? | on the lexicon? | what actually refuses them |
|---|---|---|---|
| `a1` `a2` `a3` | yes | yes (`pending`, `barring`, `where` — added by the same commit) | **both**, independently |
| `b1` `b2` | yes | yes (`subject to`, `as long as`) | **both**, independently |
| `b3` `c1`–`c4` | **no** | yes | **(4) alone** — (5) never fires |

So the syntactic half is **double-covered where it fires and absent where it does not**. There is no row in
the unit whose verdict depends on it.

**This is `24GROUND-P15`'s own complaint reproduced one unit later, by the unit filed to answer it** — that
complaint was *"the gate observes lexicon membership and the CONTRACT reads it as class closure"*, and §3 of
this unit's contract reads as though the arms grade the frame CLASS. It is the reviewer's error, not the
builder's: the builder's `TODO-24GROUND-P15-builder.md` §3 pre-verified trace shows the double cover row by
row, and its `78d46c7b` probe commit is titled *"condition (5) measured in isolation (**the gate cannot see
it**)"*. The builder said so first. Recorded in `REVIEW-r127` §3 and §5.

## What closes it

**`gates/grounding-frame-position` (`G-FPS`, `24GROUND-P16`), authored in the same pass as this measurement.**
Its `G-FPS-a` and `-b` arms are the finding that the same rule closes only one site.

> ## ⚠️ CORRECTION — MEASURED FALSE AT `G-FPS`'s ACCEPTANCE (`REVIEW-r128` §3), AND IT WAS THIS REVIEWER'S
>
> This section originally continued: *"Its `G-FPS-c` arm holds the lexicon FIXED and varies the SITE — five
> operators the product already refuses fronted, moved to the trailing position — so it is the first arm
> anywhere that can observe condition (5) doing anything at all."* **`G-FPS-c` cannot observe condition (5)
> and never could**: its five rows are trailing, and condition (5) reads the segment before the FIRST comma,
> so it does not fire on any of them. The arm is load-bearing — a mutant reds it — but what it observes is
> condition **(4)**'s position-independence.
>
> **Run, not reasoned:** `gates/grounding-frame-position/ceiling/gfps-x-delete-condition-five.sh` deletes
> condition (5) outright and **all six arms of `G-FPS` stay GREEN** (`--apply`, whole-unit pattern). So the
> state this file records for `G-FRC` holds for `G-FPS` too, one round later: **condition (5) is still
> deletable without moving any gate in `gates/`.** The double cover simply moved from (4)+(5) to (5)+(6).
>
> **The builder said it first**, in `REPORT-24GROUND-P16-builder.md` HOLE 5, with the four sole witnesses
> named. **The lesson is this file's own lesson turned back on it:** the paragraph above answered "which arm
> can see condition (5)?" by reading an arm's DESCRIPTION and reasoning about it, which is exactly the move
> `docs/04` exists to forbid, committed in the file written to record an instance of it.
>
> Detail and the corrected claim: `gates/grounding-frame-position/ceiling/README.md`.

**This probe is the measurement that made writing that unit non-optional**, and the two were authored in the
order that keeps that honest: `G-FPS` first, blind to the source, and only then this acceptance read.
