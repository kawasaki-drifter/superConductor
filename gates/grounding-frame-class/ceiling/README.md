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
Its `G-FPS-c` arm holds the lexicon FIXED and varies the SITE — five operators the product already refuses
fronted, moved to the trailing position — so it is the first arm anywhere that can observe condition (5)
doing anything at all. Its `G-FPS-a` and `-b` arms are the finding that the same rule closes only one site.

**This probe is the measurement that made writing that unit non-optional**, and the two were authored in the
order that keeps that honest: `G-FPS` first, blind to the source, and only then this acceptance read.
