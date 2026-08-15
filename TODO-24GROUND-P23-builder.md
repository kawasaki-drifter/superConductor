# TODO — `24GROUND-P23` (`gates/grounding-segmentation`, `G-SEG`)

Gate: `REVIEW-r140-gate-24LEDGER-P3-and-24GROUND-P23-segmentation.md` Part 2,
`gates/grounding-segmentation/CONTRACT.md`. Fix lives entirely in `api/grounding/support.go` (§2: no new
surface, `grounding.ChunkBacksClaim` unchanged signature).

## PLAN

1. Add a LINE-granularity fact split, one axis finer than `splitSentences`'s full-stop split, applied
   INSIDE each period-delimited sentence — a bullet list or a plain word-wrapped pair (`ingest.py`'s own
   accepted, unpunctuated shapes) currently arrives as ONE "sentence" and gets pooled the same way
   `24GROUND-P9` pooled a whole paragraph.
2. Apply the SAME split to the claim, not just the chunk, and require every one of the claim's own
   fact-lines to be independently backed by some fact-line of the chunk — this is what keeps `G-SEG-b`'s
   "chunk backs itself cited whole" subtest green without reintroducing pooling (a claim that is itself the
   whole multi-line chunk decomposes into the same per-line pieces on both sides).
3. The boundary decision (`startsNewFact`) needs two signals, not one — measured, not assumed:
   - an explicit list marker, or a leading capital/digit, signals a new fact (catches both the marker'd
     `bulleted` rendering and the marker-less `plain` one — `G-SEG-a`/`c` require both);
   - **but** a leading capital is not sufficient alone: `G-SEG-d`'s own wrap-fold, applied mechanically at
     the midpoint word of a longer sentence, lands mid-value for two of its four families (`bearing`'s
     "45\nNm", `sensor`'s "120\nC") — a capitalized UNIT ABBREVIATION straight after a bare number, which
     reads exactly like a new fact's capitalized subject under a case-only rule. Caught by running all four
     families, not by inspecting the two that happened to fold elsewhere. Fixed with a second guard: a line
     ending in a bare, unit-less number is never a boundary regardless of what follows — a spec value is
     always `NUMBER UNIT`, never a number alone, so a dangling number means the sentence isn't finished yet.

## DONE

Implemented in `api/grounding/support.go`: `factBacksClaim` (replaces the direct `sentenceBacksClaim` call
in `ChunkBacksClaim`'s loop), `splitLines`, `startsNewFact`, `endsMidValue`, `stripListMarker`,
`listMarkerPrefix`. `sentenceBacksClaim` itself (the six-condition core) is UNCHANGED — it is now called at
one finer granularity than before, nothing else.

`go test -tags gate -count=1 ./gates/grounding-segmentation/...`: all six arms (`a`-`f`) PASS.

Regression sweep — every gate package that imports `api/grounding` (grep'd, 15 gate directories + 5
service/cmd files), plus the ordinary (non-`gate`-tagged) test suites for `services/agent`,
`services/guard`, `cmd/scd`, `api/grounding`: all green. The one FAIL
(`gates/grounding-support-per-clause`) is a documented pre-existing standing-red, unrelated to this change
— confirmed byte-identical failure output via `git stash` before and after (`24GROUND-P10`, superseded by
the `24GROUND-Q1` (b)-redirect per `support.go`'s own condition-(5) comment; never built or certified).

## HOLES

- **The zero-newline safety argument is load-bearing and worth restating for the reviewer's acceptance
  measurement:** `splitLines` returns its input unchanged whenever no `\n` is present, so `factBacksClaim`
  reduces to exactly one `sentenceBacksClaim` call — identical to pre-fix behaviour — for every fixture in
  every OTHER gate package (prover pass 167 measured 0 of 539 `ChunkBacksClaim` calls across `gates/`
  carrying a newline). I did not re-measure that count myself; I relied on the finding's own instrumented
  number and the fact that the full regression sweep above stayed green, which is consistent with it but
  is not the same measurement.
- **`endsMidValue`'s dangling-number guard is a heuristic, named as one.** It is what makes `G-SEG-d` pass
  for `bearing`/`sensor` without hand-tuning the fixture, but it means a line that legitimately ends a fact
  in a bare number with no unit (rare in this domain, not exercised by any arm) will be wrongly joined to
  the next line instead of split — an OVER-JOIN, which lands on the safe side (pooling, same posture as the
  pre-fix behaviour) rather than a fresh false ADMIT. Not routed as a finding; recorded so the reviewer's
  mutant-acceptance measurement (CONTRACT §5) knows this guard exists and can target it if it wants a
  seventh prediction.
- **Numbered-list markers (`1. `, `12) `) are not recognised as explicit markers** — only `- `, `* `, `+ `.
  A digit-led line still splits via the leading-digit rule in `startsNewFact`, so a numbered list item still
  gets treated as a new fact; what is NOT stripped is the `1. ` prefix itself (it stays in the fact text as
  content tokens `1`, `.`-trimmed). CONTRACT §2 explicitly scopes this unit to "the plain -/no-marker shapes
  tested" and does not ask for numbered-list handling, so left as-is rather than guessed at.
- Markdown tables and nested lists: unchanged, CONTRACT §2 explicitly does not ask for this to change
  (already over-refused pre-fix, per the finding's own §5).
