# REVIEW r343 — gate `24REPORT-P1` as `gates/report-scoped-retrieval` (`G-RSR`)

## Phase

Read state at session start: `git status` showed only `ops/conductor/DIGEST-20261015.md` dirty (the
digest log itself) atop a clean HEAD (`ffa0394f7`, r342's own accept commit). `REVIEW-r342` had already
measured **zero RED-and-waiting units** after its own acceptance and, under this arc slot's
keep-the-builder-fed rule, read `ops/24REPORT-design/DESIGN.md` and the real retrieval call sites
(`cmd/scd/verbs_prod.go`'s `queryAwareRetrieve`/`retrieveFunnel`, `cmd/scd/verbs.go`'s `handleReport`) far
enough to confirm `24REPORT-P1` (scoped retrieval) is well-posed against the real code, but chose not to
author the CONTRACT that round, naming the reasons (context already spent; a CONTRACT needs the same
care as the round's own acceptance work). This is phase **C — the newest unit is done, gate the next
unit** (`PROMPT-REVIEW.md` §2).

## What I checked before trusting that conclusion

Did not take "nothing else is actionable" on faith. Re-derived the work-selection rule
(`ops/conductor/ADDENDUM.md` §4: HIGH-before-MED-before-LOW among actionable reviewer-lane findings)
against `OPEN-FINDINGS.md` myself. Two old HIGH rows (`24PROV-P6`, `24REC-P17`) still carry a literal
`OPEN — REVIEWER lane` status cell. Traced both via `git log`: both already have an ACCEPTED, mutant-proven
gate for the property their own status cell names as gateable (`G-POI`, r106/r107; `G-PRF-e`, r96/r97) —
hundreds of rounds before this one, part of a since-completed `24PROV`/`24REC` arc (`docs/02`'s own round
index corroborates this). Their `Status` cells are stale bookkeeping from before that arc closed, not a
live, unworked HIGH. Flagging rather than silently passing over, per this file's own discipline on a
stale-but-not-reopened finding — an adjudicator or a hygiene pass should flip both to CLOSED with a
pointer to their accepting rounds; I did not do it myself because `Status` closure requires independently
re-verifying the ENTIRE row's substance (including the un-gated P1-P3 sub-items each row's prose still
names), which is more than this round's scope and not what blocked me from gating `24REPORT-P1`.

Confirmed `24GROUND-P53`'s remaining groups, `L3.7`, `24SERVE-P1/P2`, `24GUARD-P2` are exactly where
`REVIEW-r342` left them (no new commits landed between `ffa0394f7` and this session's start) — nothing
reopened them as more-actionable than `24REPORT-P1` in the interim.

## What I gated

`gates/report-scoped-retrieval/CONTRACT.md` + `g_rsr_scoped_retrieval_test.go` — `RSR-1`..`RSR-4`, four
arms, against `services/knowledge` only.

**Deliberately split the finding.** `24REPORT-P1`'s own design doc specifies both a retrieval-layer
mechanism (scope the funnel's candidate set before fusion) and a wire integration (`documents` field on
`/v1/ask`/`/v1/report`, unknown-id 4xx). I gated the first and explicitly named the second OUT of this
unit's scope (CONTRACT §1/§5 residual 1). Reason, traced rather than asserted: the wire half must thread a
new scope parameter through `verbEngine`/`e.retrieve`, which in the `-tags gate` build is backed by
`cmd/scd/verbs_gate.go`'s `fixtureCorpus` — a single shared fixture file whose own comments state FOUR
separate times that its exact chunk count and retrieval-selectivity boundary is load-bearing for other
ACCEPTED gates ("a sixth chunk makes retrieval selective... four other ACCEPTED gates' own fixed fixture
questions depend on NOT happening"). Reading that file end to end before touching it is real work this
round's budget did not have left over after authoring the retrieval-layer CONTRACT with the care
`REVIEW-r342` itself insisted a CONTRACT needs. Recorded the recommended shape for that follow-up unit in
CONTRACT §5 residual 1 (an additive, nil-able `retrieveScoped` field alongside the untouched `retrieve`
field) so the next round does not re-derive it from nothing.

**Why `RetrieveDenseScoped` is a NEW function, not a changed signature on `RetrieveDense`.** `RetrieveDense`
has three real call sites today, one of them inside a FROZEN gate (`gates/engine-words-seam`). Changing its
signature would force an edit to that gate with no finding driving the edit — exactly the
"never weaken/touch a frozen gate without a recorded reason" rule, applied prospectively rather than
discovered as a regression later.

## Verified RED, for the right reason

```
CGO_ENABLED=1 go vet -tags gate ./gates/report-scoped-retrieval/...
  vet: g_rsr_scoped_retrieval_test.go:149:91: unknown field DocIDs in struct literal of type knowledge.RetrieveQuery
CGO_ENABLED=1 go build ./...                     clean (nothing else touched)
gofmt -l gates/report-scoped-retrieval/*.go       clean, no output
```

Does not compile, for exactly the reason it should not yet: `DocIDs` and `RetrieveDenseScoped` do not
exist. Per `docs/03`/this file's own method, that is the correct RED-by-construction state for a unit
gated before its code exists — not asserted, the compiler's own refusal is the evidence.

## Integrity checks (commit discipline)

```
sh scripts/citations.sh --check     CENSUS: cited=475 resolving=469 declared=11 violations=0
sh scripts/lineage.sh --check       LINEAGE: files=428 json-bindings=12 violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    ok
just tripwire                       TRIPWIRE: deterministic subset GREEN
```

No mutant is owed yet (CONTRACT §6 — nothing is built; the three predicted mutants are recorded for
acceptance). `gates/report-scoped-retrieval/mutants/` is empty by construction, same as every freshly
gated unit.

## Where the design doc and `REVIEW-r342` were right

`ops/24REPORT-design/DESIGN.md`'s own wording — "a post-filter on the top 8 starves the set" — named the
exact defect shape `G-RSR-a`/`b` now measure mechanically (filler-doc's `wideK`=75 rows fill an unscoped
cut and doc-b's own genuinely-matching chunk never survives it, in both the BM25 and the dense arm).
`REVIEW-r342`'s own read of `verbs_prod.go`/`retrieveFunnel` before declining to author this round was
accurate and saved me re-deriving the funnel's shape from nothing.

## My own uncertainty, named

I chose the dense arm's cosine values (1.0 for filler, 0.6 for doc-b) and the BM25 fixture's padding text
to GUARANTEE the starvation premise rather than merely make it likely — both are asserted as a SETUP
check (not the gate's own pass/fail line) before the scoped assertion runs, so a future sqlite/fts5 version
change that shifts bm25's exact ranking would fail loudly at the premise, not silently pass a gate that
stopped measuring anything. I have not run this against a REAL embedder's output distribution — the
handcrafted vectors are a controlled mechanism fixture (CONTRACT §3), same standing as `G-RCD`'s synthetic
controls, not a claim about real embedding geometry.

## HOLES

None from a builder — nothing is built yet. Named residuals are in CONTRACT §5: (1) the wire integration
(next unit), (2) the no-`Text` `RetrieveQuery` branch is signature-only, untested by this unit's fixtures
(not on `/v1/ask`'s call path today), (3) `24REPORT-P2`/`P3` untouched.

## Keep-the-builder-fed check (arc slot) — stopping at one unit this round

RED-and-waiting after this: `gates/report-scoped-retrieval`, now fed. Per `ops/conductor/ADDENDUM.md`'s
"KEEP THE BUILDER FED" rule I looked for a second unit to gate in the same session and chose not to: the
natural next candidate (the wire integration this unit's own §5 residual 1 names) requires the
`verbs_gate.go` fixture-file read I already deferred once this round for the same reason, and rushing it
now repeats the exact mistake `REVIEW-r342` avoided by stopping rather than reaching for a second unit
with the budget already spent on the first one done carefully.
