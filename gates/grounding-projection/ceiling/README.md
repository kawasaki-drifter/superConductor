# `gates/grounding-projection/ceiling/` — the mutants this unit CANNOT catch

**These are measurements, not certifications. They are deliberately NOT in `mutants/`.**

`scripts/mutants.sh --apply-all` requires every recorded mutant to make its gate RED, so a script known to
leave the gate green would fail this unit's pass for ever. But `docs/04`'s standing lesson is that **an
unstated ceiling reads as coverage**, and "we thought about it and decided not to write it" is a report, not
evidence. So each script here is a real, shippable defect that `G-PRJ` was measured to be blind to — run by
hand, verdict recorded.

```sh
sh scripts/mutants.sh --apply gates/grounding-projection/ceiling/<name>.sh
```

A `GREEN (… the gate is VACUOUS)` verdict here is the *expected* result and is the point. Read it as a fact
about the **gate**, never as a licence about the **product**.

| probe | verdict, measured at acceptance (`REVIEW-r126` §3) | what it means |
|---|---|---|
| `gprj-special-case-the-frozen-prefix` | **GREEN — reds nothing** | `CONTRACT` §6 item 7, predicted correctly in advance. The unit rests on ONE frame class because the committed fixture corpus holds exactly one frame-bearing sentence and §4 forbids a sixth chunk. A fix that hard-codes `Once provisioned,` passes all nine arms. This is `24GROUND-P15`'s subject. |
| `gprj-d-fix-door-one-only` | **GREEN — reds nothing, in the WHOLE unit** | `CONTRACT` §6 item 4, and the prediction was **wrong**. Moving the frame rule off the shared verdict onto door 1 alone leaves all nine arms green. |
| `gprj-e-attach-the-citation-unconditionally` | **GREEN — reds nothing, in the WHOLE unit** | `CONTRACT` §6 item 5, predicted green by the reviewer at authoring-of-the-mutant time and confirmed. Deleting `attribute()`'s own veto entirely changes no served surface. |

## Why the last two are one fact and not two

**`G-PRJ-d` is red only when `G-PRJ-a` is red, and that is a proof rather than a measurement.**

- `G-PRJ-a` reds iff the assembly lets a `measured` citation survive on the witness (`projection` stream,
  where the MODEL supplied the citation).
- `G-PRJ-d` reds iff `attribute()` attaches a citation to the witness **and** the assembly lets it survive
  (`upgrade` stream, where the claim arrives uncited).

The second conjunct is the first condition. So `d ⇒ a` strictly: no mutation can red `d` while `a` is green,
because `24GROUND-P12`'s landed fix put the veto **downstream of both doors**, at `keptCitations`. Anything
door 2 attaches is re-vetoed before it reaches any surface `G-PRJ` reads.

**`CONTRACT` §3's sentence *"A fix at door 1 only leaves `d` red"* is therefore FALSE, and it is corrected in
the change log.** What `G-PRJ-d` genuinely contributes is not a second veto site but a **reach witness**:
together with `G-PRJ-e` — whose non-vacuity guard requires an id **no party supplied** to appear on the floor
claim — the pair says *the product's own upgrade path RAN and the served result was still clean*. That is
worth having and it is what `PRJ-2` buys here. It is not "the door-2 veto is certified", and the unit must
not be read as saying so.

**This constrains the next unit.** A gate that wants to certify door 2's own veto cannot do it at the served
wire while the doors converge before it; it needs a surface between `attribute()` and the assembly, or a
different question. `gates/grounding-frame-class/CONTRACT.md` §5 carries this forward rather than repeating
the split.
