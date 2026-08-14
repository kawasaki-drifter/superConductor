# `gates/grounding-frame-position/ceiling/` — what this unit CANNOT catch, and the run that measured it

**These are measurements, not certifications. They are deliberately NOT in `mutants/`.**

Convention inherited from `gates/grounding-projection/ceiling/README.md` (`REVIEW-r126`) and
`gates/grounding-frame-class/ceiling/README.md` (`REVIEW-r127`). `scripts/mutants.sh --apply-all` requires
every recorded mutant to make its gate RED, so a script known to leave the gate green would fail this unit's
pass for ever. But `docs/04`'s standing lesson is that **an unstated ceiling reads as coverage**, and "we
thought about it and decided not to write it" is a report, not evidence. So each script here is a real,
shippable defect this unit was measured to be blind to — run by hand, verdict recorded.

```sh
sh scripts/mutants.sh --apply gates/grounding-frame-position/ceiling/<name>.sh
```

`measure_test.go` also lives here: it is the reviewer's authoring-time measurement of the position axis
(`CONTRACT` §5), not an arm. It fails only on vacuity.

| probe | verdict, measured at acceptance (`REVIEW-r128` §3) | what it means |
|---|---|---|
| `gfps-x-delete-condition-five` | **GREEN — `gate TestGroundingFramePosition STAYED GREEN under this mutant — the gate is VACUOUS`** (the `.gate` pattern is the WHOLE unit: all six arms) | Condition (5), the DROPPED FRONTED ADJUNCT, can be **deleted outright** without moving a single arm of `G-FPS` — the second consecutive unit to measure that, and this one was written expecting the opposite. |

## The claim this probe was written to test, and it was the reviewer's own

`gates/grounding-frame-class/ceiling/README.md` — this reviewer's, one round back — measured condition (5)
invisible to all seven arms of `G-FRC` and then argued, in the same file, that `G-FPS` fixed it:

> *"Its `G-FPS-c` arm holds the lexicon FIXED and varies the SITE … so it is the first arm anywhere that can
> observe condition (5) doing anything at all."*

**That is a claim about a gate, and a claim about a gate is worth nothing until it is run.** Run: **the arm
observes nothing of the sort.** `G-FPS-c`'s five rows are lexicon operators in the TRAILING site, and
condition (5) reads the FRONTED site — it never fires on any of them. The arm does observe something real
(`gfps-c-restrict-the-frame-parity-to-the-fronted-site` reds it), but what it observes is condition (4)'s
**position-independence**, not condition (5) at all. The sentence quoted above has been corrected in that
file with a pointer here.

**The builder said it first**, in `REPORT-24GROUND-P16-builder.md` HOLE 5, from its own probe: condition (5)
retains four sole witnesses (`On battery power,` / `Following the 2019 recall,` / `Were the interlock to
trip,` / `Additionally,`) and **none of them is in `gates/`** — "still deletable without moving any gate,
including this new one." This probe is that statement run through the sanctioned runner. **That is the ninth
time the builder has been right about the reviewer's own gates, and the fourth about this exact function.**

## What it means, stated against this unit

**`G-FPS` certifies that the veto is SITE-INDEPENDENT. It does not certify the fronted-site rule, and it was
never able to** — because after `24GROUND-P16`'s fix every fronted row in the repo is refused twice, once by
condition (5)'s syntax and once by condition (6)'s head scan, so removing either leaves the other holding.
Condition (5) is now **double-covered where it fires and absent where it does not**, which is verbatim the
state `gfrc-x` recorded for it one round earlier — the difference being that the double cover has moved from
(4)+(5) to (5)+(6).

**A condition can be load-bearing in the PRODUCT and unobservable in `gates/` at the same time, and those are
different facts.** The four witnesses above are real spans on the served path; deleting (5) would serve them
as `measured` and cited. Nothing in `gates/` would say so. **The honest summary is that condition (5)'s reach
is carried by a builder probe (`api/grounding/frameposition_test.go`) and by nothing under `gates/`** — and a
probe is the builder's file, which the reviewer may not treat as an exam.

## What would close it

An arm whose rows are fronted adjuncts **on neither table** — headed by a word that is not a frame operator
and not a scope-adjunct head, so only the syntactic rule can refuse them. The builder's four witnesses are
exactly such rows and they are already measured. **This reviewer did not add that arm at acceptance and says
so plainly**: adding an arm at acceptance is legitimate only when the acceptance exposed a hole in the
protocol (`docs/03`), and this is a hole in COVERAGE — the ordinary kind, which is gated by a unit, not
patched into a frozen one. It is `REVIEW-r128` §7's queue entry, not a silent edit to a green unit.
