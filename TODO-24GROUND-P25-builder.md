# TODO — `24GROUND-P25` (`gates/grounding-bare-value`, `G-BNV`)

Gate: `REVIEW-r142-reword-24LEDGER-P4-and-gate-24GROUND-P25-bare-value.md` Part 2,
`gates/grounding-bare-value/CONTRACT.md`. Fix lives entirely in `api/grounding/support.go`'s `endsMidValue`
(§2: no new surface, `grounding.ChunkBacksClaim` unchanged signature; §2.1: lexical/meaning axis untouched).

## PLAN

1. `endsMidValue` currently treats ANY trailing bare number as "awaiting a unit" (mid-value), which is
   right for a word-wrap fold (`"...torqued to 45\nNm..."`) but wrong for a complete `label: value` list
   item ending in a unit-less count (`"Primary pump count: 6"` is the WHOLE fact, not half of one).
2. The distinguishing signal CONTRACT §2 itself names as an acceptable mechanism: whether the line already
   reads as a complete `label: value` shape — i.e. the trailing bare number is directly introduced by a
   `:` immediately before it (only whitespace between). A word-wrap fold's break point is not preceded by a
   colon (`"...to 45"`, `"...at 120"` — no colon before the number), so this signal only fires for the
   `label:` shape and leaves the wrap-fold guard (`G-BNV-d`) untouched.
3. Add a second check inside `endsMidValue`: if the bare number is immediately preceded (after trimming
   whitespace) by a `:`, it is already a complete labelled value — return `false` (not mid-value), so
   `splitLines` treats the following line as its own fact boundary instead of merging.

## DONE

Implemented in `api/grounding/support.go`: `endsMidValue` now calls a new helper `endsInLabelledValue(prev,
lastField)` — strips the trailing bare-number field back off `prev`, trims trailing whitespace, and checks
whether what remains ends in `:`. If so, the trailing number is the value half of a `label: value` fact
already complete on this line, and `endsMidValue` returns `false`. No other function touched; no new
export; `sentenceBacksClaim`, `splitLines`, `startsNewFact`, `stripListMarker`, `listMarkerPrefix` all
unchanged.

`go test -tags gate -count=1 ./gates/grounding-bare-value/...`: all four arms (`a`-`d`) PASS
(`-a` 8/8, `-b` 20/20 + 4/4 whole-self, `-c` 1/1, `-d` 2/2).

Regression sweep — every gate package that imports `api/grounding` (grep'd, 21 gate directories including
nested `L3`/`SPINE`/`ceiling` packages), plus the ordinary (non-`gate`-tagged) suites for `cmd/scd`,
`services/agent`, `services/guard`, `api/grounding`: all green. The one FAIL
(`gates/grounding-support-per-clause`) is the same pre-existing standing-red `24GROUND-P23`'s report
recorded — confirmed byte-identical failure output via `git stash` before and after this change
(`24GROUND-P10`, superseded by the `24GROUND-Q1` (b)-redirect; never built or certified, not this unit's).

## HOLES

- **The colon-adjacency signal is a heuristic and is narrower than CONTRACT §2's full menu of acceptable
  mechanisms** (it also names a next-line-lookahead and a marker-only split as equally valid). Chosen
  because it is the smallest change that satisfies all four arms without touching `startsNewFact` or the
  wrap-fold guard, and because every `G-BNV` family/fixture and both `G-SEG-d` reuse fixtures were measured
  against it directly, not inferred. A `label: value` fact whose label itself ends in a number before the
  colon, or a value phrase with an internal colon (neither exercised by any arm, CONTRACT §2 does not ask
  for either), is unswept.
- **A line ending in a bare number with NO colon and NO following unit** (a genuinely unit-less trailing
  fact with plain-prose phrasing, e.g. "Six pumps were installed") still reads as mid-value and gets
  over-joined to the next line — same pre-existing over-join posture `24GROUND-P23`'s report already named
  for `endsMidValue`, unchanged by this fix, lands on the safe (pooling) side rather than a fresh false
  ADMIT, not exercised by any `G-BNV` arm.
- Numbered-list markers, markdown tables, nested lists: unchanged, same exclusions as `G-SEG`/`G-BNV`
  CONTRACT §2, not touched by this fix.
