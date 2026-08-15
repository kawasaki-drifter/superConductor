# REPORT — `24GROUND-P25` (`gates/grounding-bare-value`, `G-BNV`)

## What I built

`gates/grounding-bare-value/CONTRACT.md`'s property: a list item's value may be a complete, unit-less fact
in its own right (a count, an index, a revision) — a line ending in a bare number must not be assumed to be
"awaiting a unit" and merged with the next line's subject when it is already the whole value.
`24GROUND-P23`'s own fix (`endsMidValue`) introduced this new surface: it treated every trailing bare
number as mid-value, which is right for a word-wrap fold split between a number and its unit but wrong for
an ordinary `label: value` list item whose value carries no unit.

Changed, `api/grounding/support.go` only (§2's frozen interface: `ChunkBacksClaim`'s signature is
untouched):

- `endsMidValue` now returns `false` (not mid-value) when the trailing bare number is directly introduced
  by a `:` immediately before it — a new helper, `endsInLabelledValue(prev, lastField)`, strips the number
  back off the line, trims trailing whitespace, and checks whether what remains ends in `:`.
- Nothing else moved: `splitLines`, `startsNewFact`, `stripListMarker`, `listMarkerPrefix`,
  `sentenceBacksClaim`, `factBacksClaim` are byte-identical to before this change.

The colon-adjacency check is one of the mechanisms CONTRACT §2 itself names as acceptable ("a fix that
makes `endsMidValue` check whether the line already reads as a complete `label: value`/`label is value`
shape") — chosen because a word-wrap fold's break point (`"...torqued to 45\nNm..."`, `"...trips at
120\nC..."`) is never preceded by a colon, so the new check only fires on the `label:` shape `G-BNV-a`
targets and leaves `G-BNV-d`'s wrap-fold guard untouched by construction, not by a separate carve-out.

## Gates' state

```
$ go test -tags gate -count=1 -v ./gates/grounding-bare-value/...
--- PASS: TestGBNVa_CrossLineRecombinationIsRefused        (8/8 subtests PASS)
--- PASS: TestGBNVb_TheAdmitFloorHoldsPerLine               (20/20 subtests PASS)
--- PASS: TestGBNVc_TheMixedNeighbourControlStillRefuses
--- PASS: TestGBNVd_TheUnitWrapFloorSurvives                (2/2 subtests PASS)
PASS
ok  	superconductor/gates/grounding-bare-value	0.330s

$ go build -tags gate ./...   # clean
$ gofmt -l api/grounding/support.go   # clean
$ go vet -tags gate ./api/grounding/...   # clean
```

**Regression sweep** — every gate package that imports `api/grounding` (grep'd, 21 directories including
nested `L3`/`SPINE`/`ceiling` packages), plus the ordinary (non-`gate`-tagged) suites for the four non-gate
importers (`cmd/scd`, `services/agent`, `services/guard`, `api/grounding` itself): all green —

```
grounding-bare-value, grounding-case, grounding-determiner(+ceiling), grounding-frame-class,
grounding-frame-position(+ceiling), grounding-frame-punctuation(+ceiling), grounding-negation-count,
grounding-segmentation, grounding-support, grounding-support-per-fact, grounding-support-within-sentence,
grounding-veto-coverage, L3/l33, L3/l34, SPINE/s2, SPINE/s3, known-set, provenance-class-closure   — all `ok`

go test ./cmd/scd/... ./services/agent/... ./services/guard/... ./api/grounding/...   — all `ok`
```

**One FAIL, pre-existing and unrelated**: `gates/grounding-support-per-clause` — confirmed via `git stash`
that this exact failure (`6 recombination(s) admitted as backed, 0 genuinely-stated clause(s) refused`),
with byte-identical output, exists before my change too. Same standing-red `24GROUND-P23`'s own report
named: `24GROUND-P10` is superseded by the `24GROUND-Q1` (b)-redirect and was never built or certified. Not
this unit's to fix.

**No mutants written** — none are owed by the builder; `CONTRACT §5` lists five hypotheses for the
reviewer's own acceptance measurement, explicitly not results. `gates/grounding-bare-value/mutants/` stays
empty, as the contract said it would until a fix existed.

## HOLES

- **The colon-adjacency signal is narrower than CONTRACT §2's full menu of acceptable mechanisms** (it also
  names a next-line-lookahead and a marker-only split as equally valid, and does not require either). Every
  `G-BNV` family/rendering and both reused `G-SEG-d` fixtures were measured against the colon check
  directly, not inferred from the mechanism's shape. Two shapes CONTRACT §2 does not ask for and this check
  does not handle: a label itself ending in a digit before the colon (e.g. `"Step 2: 6"`), and a value
  phrase containing an internal colon (e.g. a ratio `"3:1"` as the trailing field) — neither exercised by
  any arm.
- **A line ending in a bare number with no colon and no following unit is still treated as mid-value and
  over-joined to the next line** — plain-prose phrasing like "Six pumps were installed" rather than a
  `label:` shape. This is the same over-join posture `24GROUND-P23`'s own report named for `endsMidValue`
  generally (lands on the safe/pooling side, not a fresh false ADMIT) and this fix does not narrow it
  further — CONTRACT §2 does not ask for that shape to be handled and no arm exercises it.
- Numbered-list markers, markdown tables, nested lists: unchanged, same exclusions as `G-SEG`/`G-BNV`
  CONTRACT §2, not touched by this fix.

## Nothing in `GATES.md`/`CONTRACT.md` looked wrong

CONTRACT names no mechanism and offers the `label: value` check as one of several acceptable shapes; the
implementation satisfies it and all four arms (§4's table) exactly as predicted at `76b60f127` — `-a` moved
from RED 8/8 to GREEN 8/8, `-b`/`-c`/`-d` stayed green throughout. No place where the frozen text and the
property it states disagreed.
