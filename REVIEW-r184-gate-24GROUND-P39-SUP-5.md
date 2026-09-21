# REVIEW-r184 — gate `24GROUND-P39` (HIGH), `SUP-5` amendment to `gates/grounding-support`

## Phase

**C — GATE THE NEXT UNIT**, for an OPEN FINDING, not a `docs/02` deliverable. Per `ADDENDUM` §4
(severity-first): `24GROUND-P39` (HIGH, conformance audit pass 7) is the actionable HIGH named as "Next" by
my own prior round (`REVIEW-r182`) and again by `REVIEW-r183`'s acceptance of `SUP-4`. `24LINEAGE-P5` (HIGH)
and `24RETR-P20` (HIGH) were checked and are not reviewer-actionable this pass — `24LINEAGE-P5`'s reviewer-lane
parts (prepared diff, census gate `G-LIN-i`) are already staged and sitting on a named builder-fix dependency;
`24RETR-P20` is operator-adjudicated (GO on `24RETR-P21`) and closes on that campaign's own goldrun, not on
reviewer work. `24CONF-P17` (MED, same prover pass as `SUP-4`) ranks behind both HIGHs and is untouched.

Two commits landed on `main` since `REVIEW-r183` (`96619dac1`, `26eeeccc1`) — neither is this unit: the first
is a builder bug-fix greening an already-frozen `gates/verbs-substance` row (`G-VSUB-c`), the second is L5.7
Track-B shell work. Neither touches `gates/grounding-support`.

## What I did

**Read, did not write:** the finding's own row body (`OPEN-FINDINGS.md` `24GROUND-P39`), `CONTRACT.md`
(full), `admitsBlockRelocation` and `factBacks`/`splitClauseUnits`/`splitAndClauses` in `support.go` (all
already-shipped code from accepted units — `SUP-1..4` — not a not-yet-written unit, same posture every prior
`SUP-n` amendment in this file has taken), and the P17 probe
(`api/grounding/zz_p17_punctuation_cost_probe_test.go`) the finding cites as its evidence.

**Re-ran the finding's own cited evidence first**, RUN not read:

```
CGO_ENABLED=1 go test ./api/grounding/... -run TestP17Cost -v
```

Reproduced independently: **65 unexplained REFUSED→ADMITTED spans**, same count the finding names, first two
logged failures matching the finding's own two named corpus shapes verbatim (`gates/L1.3/fixtures/
grounding-corpus`'s bolt-torque paragraph and its four-step procedure paragraph).

**Traced the mechanism to its source, by execution, rather than stopping at the probe's own two corpus
examples.** Disposable in-package scratch probes (`api/grounding/zz_p39_scratch_probe_test.go` and
`_probe2_test.go`, written, run, deleted — `git status --short api/grounding/` confirmed no trace before and
after). Found: `admitsBlockRelocation`'s `block` half requires ≥2 tokens but its `rest` half carries no
minimum, so a claim built as "the chunk sentence verbatim, plus one extra token that recurs elsewhere in that
sentence" always satisfies `containsRun` on both halves and is admitted as a "relocation" though nothing was
relocated.

**This corrects the finding's own framing**, and I recorded the correction in `CONTRACT.md §14` rather than
silently building past it: `24GROUND-P39` frames the hole as a paragraph/sentence-boundary defect, plausible
from the corpus repro alone (the dangling token happens to be the next sentence's leading word). Measured
directly: the same admission fires with **no sentence boundary anywhere in the input** —
`"Bolt A-100 torques to 12 Nm and bolt A-200 torques to 18 Nm."` (one sentence, `SUP-3`/`SUP-4`'s own
and-joined domain) against `"Bolt A-100 torques to 12 Nm and bolt"` also admits. The true axis is
`admitsBlockRelocation`'s own asymmetric length bound, not sentence pooling — a fix shaped around
`splitSentences`/paragraph boundaries would have left the and-clause variant open. Named so a future round
does not rebuild a boundary-shaped fix against a bound-shaped hole.

**Added `SUP-5`** to `gates/grounding-support/CONTRACT.md` (§14–§16) and five new rows to
`g_sup_a_lexical_overlap_is_not_a_support_relation_test.go`'s `supportCases` table:

- `G-SUP-v` — two-sentence chunk, repeated leading label ("Bolt"); claim is sentence 1 verbatim plus sentence
  2's dangling leading word. The finding's own primary repro shape. **Required `false`. MEASURED `true` at
  HEAD — RED.**
- `G-SUP-w` — same hole, fresh domain (procedure, "Step N:") — closes the CLASS (24GROUND-P15), matches the
  finding's own second named repro. **Required `false`. MEASURED `true` — RED.**
- `G-SUP-x` — the SAME chunk as `G-SUP-v`; claim is the trailing unit token borrowed from sentence 1
  PREPENDED to sentence 2 verbatim — the mirror-image dangle, proving the hole is not locked to one edge.
  **Required `false`. MEASURED `true` — RED.**
- `G-SUP-y`/`G-SUP-z` — regression floors: the SAME chunk, claim is sentence 1 (resp. sentence 2) verbatim,
  no dangling extra. Required `true`, stays `true` — proves a fix cannot pass by refusing every claim against
  a chunk with a sibling sentence.

Non-vacuity count updated 23 → 28 with the reason spelled out inline (this file's standing convention).

**Ran it against the real product:**

```
CGO_ENABLED=1 go test -tags gate -v -run TestGSUP_ChunkMustActuallyBackTheClaim ./gates/grounding-support/
```

Result: **FAIL**, exactly as required — `dangling_repeated_leading_token_two_sentence_graft`,
`_procedure_graft`, `_mirror_prepend_graft` all `backs=true want=false` (3 contradictions admitted); every
other row, including all 25 frozen `G-SUP-a..u` arms (`SUP-1..4`) and the two new floor rows `y`/`z`, passed
with its required verdict.

**Per this file's own §16 (owed at acceptance, not now):** no mutant is owed yet — the defect IS the shipped
code's current behaviour, and the RED against the real, unmodified product is the evidence.

**Integrity checks, all clean:**

```
CGO_ENABLED=1 go build ./...                                          # clean
gofmt -l gates/grounding-support/g_sup_a_lexical_overlap_is_not_a_support_relation_test.go   # clean
sh scripts/citations.sh --check                                       # violations=0 (cited=360 resolving=355)
sh scripts/lineage.sh --check                                         # violations=0 (files=386)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    # ok
just tripwire                                                         # deterministic subset GREEN
```

## The builder's HOLES

None owed this pass on this surface. `96619dac1`'s builder round named one item for reviewer attention
(G-VSUB-a, `gates/verbs-substance`, possibly needing its CONTRACT updated to check `refused_claims`/`refusal`
instead of `claims[]` post-B7) — out of scope for this pass (different unit, lower severity than an actionable
HIGH per `ADDENDUM` §4), named here so it is not dropped.

## What the finding was right about, and where it needed correcting

`24GROUND-P39` correctly identified that `admitsBlockRelocation` has a real, live blind spot, correctly
re-ran `TestP17Cost` rather than trusting a stale count, and correctly declined to diagnose past what it had
measured ("Not diagnosed to a fix"). Its "paragraph/sentence boundary" framing was the natural read of the
two corpus examples it had — and was incomplete: the mechanism is boundary-independent, per the and-joined
counter-example above. Recorded per the reviewer prompt's own rule that the record is worth more than being
right the first time.

## Next

`24CONF-P17` (MED, the SBL-carve-out probe's own co-occurrence-not-drop soundness gap, dormant — the real
production path independently catches its one adversarial pair via `numericGuard` today) is the only
remaining OPEN reviewer-lane finding from this thread, ranked below any HIGH per `ADDENDUM` §4. `G-VSUB-a`
(named above) is untouched. No other actionable HIGH is known open in reviewer lane at this pass.
