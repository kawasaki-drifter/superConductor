# REPORT — `24GROUND-P23` (`gates/grounding-segmentation`, `G-SEG`)

## What I built

`gates/grounding-segmentation/CONTRACT.md`'s property: a chunk's fact boundary may not be decided by
whether its author typed a full stop. `splitSentences` only recognises `.`/`!`/`?`, but `ingestion/ingest.py`
chunks on blank lines only, so a bullet list or a plain word-wrapped pair arrives as ONE "sentence" and gets
pooled the same way `24GROUND-P9` pooled a whole multi-sentence paragraph — a claim could recombine one
line's subject with another line's value and be served `class=measured`, cited, against a chunk that never
states it.

Changed, `api/grounding/support.go` only (§2's frozen interface: `ChunkBacksClaim`'s signature is
untouched):

- `ChunkBacksClaim`'s loop now calls a new `factBacksClaim(sentence, claim)` instead of calling
  `sentenceBacksClaim` directly.
- `factBacksClaim` splits BOTH the sentence and the claim on the new LINE axis (`splitLines`) and requires
  every one of the claim's own fact-lines to be independently backed by some fact-line of the sentence —
  never by pooling the sentence's lines into one bag. This is what keeps a chunk cited back at itself,
  whole, still admitted (`G-SEG-b`'s "whole-self-bulleted" subtests): the claim, being the same multi-line
  text, decomposes into the same fact-lines on both sides, and each one trivially backs its own identical
  twin.
- `splitLines` treats a newline as a fact boundary only when the following line (a) carries an explicit
  list marker (`- `, `* `, `+ `) or starts with a capital letter or digit, AND (b) the line it follows does
  not end in a bare, unit-less number (`endsMidValue`). `sentenceBacksClaim` itself — the six necessary
  conditions of entailment — is unchanged; it is now called at one finer granularity than before, nothing
  else about it moved.

**The dangling-number guard was not in my first draft; it is the one thing I got wrong while building,
caught by running all four families rather than two.** A case-only rule (uppercase after `\n` ⇒ new fact)
passed `valve` and `pump`'s wrap-floor subtests (`G-SEG-d`) but failed `bearing` and `sensor`'s: their
fixture's mechanical word-wrap fold (`words[:len(words)/2]` / `words[len(words)/2:]`) happens to land
between a bare number and its unit abbreviation — `"...torqued to 45\nNm under..."`,
`"...trips at 120\nC under..."` — and `Nm`/`C` are capitalized exactly like a genuine new fact's subject
would be, which a case-only rule cannot distinguish. Fixed by adding the second guard: a specification value
is always `NUMBER UNIT`, never a number alone, so a line ending in a bare number is mid-value, not a
completed fact, regardless of what follows. Re-ran all four families to confirm.

## Gates' state

```
$ go test -tags gate -count=1 ./gates/grounding-segmentation/... -v
--- PASS: TestGSEGa_CrossLineRecombinationIsRefused        (8/8 subtests PASS)
--- PASS: TestGSEGb_TheAdmitFloorHoldsPerLine               (20/20 subtests PASS)
--- PASS: TestGSEGc_TheConverseAHedgeOnOneLineDoesNotRefuseAFlatClaimOnAnother  (8/8 subtests PASS)
--- PASS: TestGSEGd_TheWrapFloorASoftWrappedSentenceIsStillOneFact
--- PASS: TestGSEGe_ThePunctuatedControlAlreadyRefusesTheRecombination
--- PASS: TestGSEGf_TheFamiliesVaryTheLineBreakAxisAndOnlyThatAxis
PASS
ok  	superconductor/gates/grounding-segmentation	0.328s

$ go build -tags gate ./...   # clean
$ gofmt -l api/grounding/support.go   # clean
$ go vet -tags gate ./api/grounding/...   # clean
```

**Regression sweep** — every gate package that imports `api/grounding` (15 directories, grep'd), plus the
ordinary (non-`gate`-tagged) suites for the four non-gate importers (`services/agent`, `services/guard`,
`cmd/scd`, `api/grounding` itself): all green —

```
grounding-support-per-fact, grounding-support, grounding-negation-count, grounding-determiner(+ceiling),
grounding-support-within-sentence, grounding-veto-coverage, grounding-case, grounding-frame-position(+ceiling),
grounding-frame-punctuation(+ceiling), grounding-frame-class, grounding-projection, grounding-segmentation,
provenance-class-closure, L3/l33, L3/l34, SPINE/s2, SPINE/s3, known-set, L1.3   — all `ok`

go test ./services/agent/... ./services/guard/... ./cmd/scd/... ./api/grounding/...   — all `ok`
```

**One FAIL, pre-existing and unrelated**: `gates/grounding-support-per-clause`
(`6 recombination(s) admitted as backed, 0 genuinely-stated clause(s) refused`). Confirmed via `git stash`
that this exact failure, with byte-identical output, exists before my change too. It is a documented
standing-red — `support.go`'s own condition-(5) comment records it: "NOT accepted and NOT mutant-certified
… has been RED since it was gated RED-by-assertion … its finding `24GROUND-P10` is SUPERSEDED by the
`24GROUND-Q1` (b)-redirect, so it will never be built or certified." Not this unit's to fix.

**No mutants written** — none are owed by the builder; `CONTRACT §5` lists six hypotheses for the
reviewer's own acceptance measurement, explicitly not results.

## HOLES

- **The zero-newline safety argument is load-bearing for the reviewer's acceptance measurement, and I did
  not independently re-verify its count.** `splitLines` is a no-op whenever its input carries no `\n`, so
  `factBacksClaim` reduces to exactly one `sentenceBacksClaim` call for any chunk/claim pair without a
  newline — identical to the pre-fix code path. `CONTRACT §1` cites prover pass 167's measurement of 0 of
  539 `ChunkBacksClaim` calls across `gates/` carrying a newline; I relied on that number and on the full
  regression sweep above (which stayed green) rather than re-instrumenting the veto myself. If the reviewer
  wants that count re-verified independently of the finding that produced it, it is not yet done twice.
- **`endsMidValue` is a heuristic, and it is where the fix's own ceiling is.** A line that legitimately ends
  a fact in a bare number with no trailing unit (uncommon in this domain, not exercised by any arm) is
  wrongly joined to the following line as a continuation instead of split into two facts — an over-join.
  This lands on the SAFE side of the asymmetry (pooling, the same posture the pre-fix code already had for
  every such case), not a fresh false ADMIT, so it does not reopen `docs/00:47`. Named here rather than
  silently, because CONTRACT §5's owed mutants are hypotheses about the WHOLE fix and this guard is a
  plausible target for a seventh if the reviewer wants to measure it directly (e.g. a mutant that always
  reports `endsMidValue` false, or always true).
- **Numbered-list markers (`1. `, `12) `) are not recognised as an explicit marker** — `startsNewFact`'s
  leading-digit rule still splits at a digit-led line, but `stripListMarker` only strips `- `/`* `/`+ `, so
  a numbered item's `1. ` prefix survives into the fact text as ordinary (harmless, since coverage is
  one-directional) content tokens. `CONTRACT §2` explicitly scopes this unit to the `-`/no-marker shapes
  tested and does not ask for numbered-list handling; left unaddressed rather than guessed at.
- Markdown tables and nested lists are unchanged — `CONTRACT §2` explicitly does not require this to
  change (already over-refused pre-fix, per the finding's own §5, and not this unit's property).

## Nothing in `GATES.md`/`CONTRACT.md` looked wrong

The contract names no mechanism and the arm table (§4) is exactly what the implementation had to satisfy
jointly — I did not find a place where the frozen text and the property it states disagreed. The one thing
worth flagging for the reviewer's own measurement (not a correction, an observation): §5's six mutant
predictions are about the LINE-SPLIT mechanism generally; `endsMidValue` is a mechanism I added that CONTRACT
could not have anticipated (it names no mechanism at all), so none of the six predictions specifically
targets it — see HOLE 2 above.
