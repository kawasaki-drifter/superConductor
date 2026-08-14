# TODO — `24GROUND-P17` / `G-FPP` (`gates/grounding-frame-punctuation`)

**Unit selected from `REVIEW-r128` §5**: gated RED at HEAD on `a` and `b`. `BUILD-QUEUE.md`'s NOT-QUEUED list
does not name it (it is a Track-A findings-arc unit, the same lane as `24GROUND-P13`…`P16`).

## STATE AT START (measured, not assumed)

```
go test -tags gate ./gates/grounding-frame-punctuation/     RED — G-FPP-a (row a1N), G-FPP-b (row b1N)
```

Accepted-arm baseline, `-count=1`, all at HEAD `951e6f2b`:

| unit | at HEAD |
|---|---|
| `grounding-support` · `-projection` · `-frame-class` · `-frame-position` · `grounding-veto-coverage` · `provenance-class-closure` · `verb-cite` | **GREEN** — must stay green |
| `grounding-support-per-clause` | **RED** (known: `24GROUND-P18`, finding SUPERSEDED, no `mutants/`, `REVIEW-r128` §8). Its 3 `cross_clause_*` rows are red; **its 2 `ctl_*` rows are GREEN and must stay green** — `ctl_neg_single_clause_stated` is `G-FPP-e6`. |

## THE DEFECT, READ OFF THE CODE (`api/grounding/support.go`)

Condition (6) `dropsScopeAdjunct` finds the adjunct by its HEAD at any offset and runs the phrase to the next
**clause break, coordinator, or the end of the sentence**. With no comma there is no clause break, so on
`Under sustained thermal load the pump delivers 300 litres per minute.` the phrase from `under` runs to the
**end of the sentence** and therefore contains `pump`, `delivers`, `300` … — all of which survive into the
claim. The "none of it survived" test then reads the whole sentence as *shortened, not dropped* and admits.
**The comma is doing the bounding.** That is exactly `FPP-1`'s complaint.

## THE FIX (one item, and it is the only one)

**Bound the phrase by the material the claim RETAINED, in addition to the marks already consulted.** The
extension loop stops at the first token that survived into the claim, as it already stops at a coordinator.

- It **never consults an offset and never consults the comma** — same two inputs condition (6) already reads
  (the head, and what the claim kept), so it is not `24GROUND-P16` again with punctuation enumerated.
- **It is monotone in the safe direction, provably**: the phrase can only get SHORTER, and a shorter phrase is
  a *prefix*; if the full phrase had no surviving token, neither does the prefix and it is non-empty (the
  truncation point IS a survivor, so there is none to truncate at). **Therefore no currently-REFUSED row can
  become ADMITTED.** `G-FPP-c` (6/6 refused today) and every refuse arm of `G-FRC`/`G-FPS` are safe by
  construction; the risk is entirely on the ADMIT floors, which is where the measurement has to go.

## ORDER

1. [x] Baseline every accepted unit, `-count=1`. **DONE — table above.**
2. [x] Hand-trace all 36 `§4` rows + the `d` floor before touching code. **DONE** — traced in this file's
       working notes; predicted `a` 12/12 REFUSED, `b` 2/2 REFUSED, `c` 6/6 REFUSED, `d` admitted, `e` 8/8
       admitted, `r` unmoved (no row of `r` has a listed head, so (6) never fires on it).
3. [ ] Implement in `dropsScopeAdjunct`.
4. [ ] `go test -tags gate ./gates/grounding-frame-punctuation/` — all six arms.
5. [ ] Re-run **every** unit in the baseline table; diff against it.
6. [ ] `go build ./... && go vet ./...`; the non-gate suite.
7. [ ] Prove the check bites: hand-revert the bound, confirm `a`/`b` red again (my own control, not a gate).
8. [ ] `/v1/status` `exercised`.
9. [ ] `REPORT-24GROUND-P17-builder.md` with `## HOLES`.

## HOLES

*(filled as they are found; this is the highest-value output — `PROMPT-BUILD` §7)*

1. **A token that occurs BOTH inside the adjunct and in the main clause truncates the phrase to nothing.**
   `Under load the load cell reads 3 N.` ⊢ `The load cell reads 3 N.` — `load` is retained, so the phrase from
   `under` is `Under` alone, whose content is empty, and the row is ADMITTED. This is a **new ceiling
   introduced by this fix** and it is a false ADMIT, i.e. the unsafe side. It is narrow (it needs a lexical
   collision between the frame and the main clause) and it is the same *shape* as condition (5)'s recorded
   "shortened, not dropped" ceiling, but it is not the same ceiling and I am not going to let it be read as
   one. **No arm of `G-FPP` covers it** — no row in §4 has that collision.
</content>
