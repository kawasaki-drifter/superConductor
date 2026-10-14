# REPORT — `24GROUND-P53` group A (`FCB-5`/`FCB-6`), `gates/grounding-frame-clause-boundary` amendment

## What I built

`REVIEW-r301` gated this amendment (CONTRACT §0c/§4 change-log #4): `frameClauseOverlapsClaim` was
testing a trailing operator's own sub-clause for overlap against the WHOLE of `rest` (everything after a
sentence's first comma), rather than against `rest`'s own comma-bounded sub-clauses. The Project Grayburn
passage's `rest` ("likely of a conventional layout rather than a bullpup, with up to four variants.") is
itself two sub-facts separated by a later comma; a claim stating only the later sub-fact ("will have up to
four variants") wrongly pulled in the earlier sub-fact's own hedge ("likely") because both sit on the
trailing side of the sentence's FIRST comma.

**`api/grounding/support.go`:**

- Added `frameRestSubclauses(rest string) []string` — splits `rest` on `,` into its own comma-bounded
  sub-clauses. No other change to `frameClauseSplit` itself (`rest` is still computed exactly as before;
  this is a further split of its own output, one level deeper, per `FCB-4`'s own requirement that
  `frameClauseSplit` stay untouched).
- `frameOperatorsScoped`: the single overlap test against undivided `rest` is now a loop over
  `frameRestSubclauses(rest)`. For each sub-clause: operators found in it (`frameOperatorsIn`) are
  required unconditionally if THAT sub-clause overlaps the claim; otherwise the existing FCB-3 CONDITION-
  class carve-in (unconditional regardless of overlap) still applies, scoped to that sub-clause's own
  operators rather than all of `rest`'s. The ATTRIBUTION/EVIDENTIALITY no-overlap exemption and the
  CONDITION-class carve-in from the prior amendment are both preserved, just evaluated per sub-clause
  instead of once over all of `rest`.

No other function touched.

## Gates' state

```
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/grounding-frame-clause-boundary/...
--- PASS: TestGroundingFrameClauseBoundary (0.00s)
--- PASS: TestGroundingFrameClauseBoundaryRestSubclause (0.62s)
PASS
ok  	superconductor/gates/grounding-frame-clause-boundary	0.947s
```

All pre-existing rows (`FCB-1`-`FCB-4`) still pass under the lexical default. The amendment's own
real-backend rows both pass: `G-FCB-rest-subclause-variants` (the finding — now correctly ADMITTED) and
`G-FCB-ctl-rest-subclause-layout` (the regression control — correctly stays REFUSED).

**§6 items 3/8 sibling re-run** (every unit whose CONTRACT names `frameGuard`/`frameOperatorsIn`, re-run
in full, unmutated — owed to the reviewer at acceptance, run here as my own pre-handoff check, not a
substitute for it):

```
CGO_ENABLED=1 go test -tags gate -count=1 \
  ./gates/grounding-frame-precision/... ./gates/grounding-frame-class/... \
  ./gates/grounding-frame-position/... ./gates/grounding-frame-punctuation/... \
  ./gates/grounding-fronted-redundancy/... ./gates/grounding-coordinated-disjunct/... \
  ./gates/grounding-premise-construction/... ./gates/grounding-acronym-lead-scope/...
```

All green, including `grounding-frame-class` and `grounding-coordinated-disjunct` (neither showed the
`D-30 servedOnly` collision this time). Also re-ran the rest of the `grounding-*` gate family for my own
confidence: everything green except `grounding-absence-cap`, `grounding-absence-scope`, and
`grounding-veto-coverage` — all three fail on an **unbuilt fixture claim** (`cmd/scd/verbs_gate.go`'s
`scriptedModel` not yet proposing the named witness claim), stated as "RED by construction, which is
correct" in their own test output. Pre-existing, unrelated to `frameGuard`/`frameOperatorsScoped`, not a
regression from this fix.

## Integrity checks

```
CGO_ENABLED=1 go build ./...            -> clean
sh scripts/citations.sh --check         -> CENSUS: cited=460 resolving=454 declared=2 violations=0
sh scripts/lineage.sh --check           -> LINEAGE: files=426 json-bindings=12 violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   -> ok (5.8s)
CGO_ENABLED=1 just tripwire             -> TRIPWIRE: deterministic subset GREEN
```

## HOLES

None named by this round beyond CONTRACT §5's own already-named residuals (items 8-10), which this fix
does not claim to close:

- **Item 8** — the NO-COMMA coordinate-clause shape `24GROUND-P53-ROWS` groups separately under group A
  (e.g. the NCSC "may" sentence) is untouched by this fix; `frameRestSubclauses` only splits on commas.
- **Item 9** — fixing `FCB-5`/`FCB-6` is not claimed sufficient for every group-A row; the CONTRACT's own
  §0c names a second candidate fixture (the IISS procurement passage) that was measured and dropped
  because it is ALSO refused by `adjunctGuard`, a sibling unit's territory.
- **Item 10** — fix shape still not prescribed beyond "the boolean result of `grounding.ChunkBacksClaim`."

## Nothing in `GATES.md`/`CONTRACT.md` struck me as wrong

The CONTRACT's own §0c measurement, fixture, and §6 mutant predictions (items 6-7) all matched what I
found building against them — no correction owed back.

## Owed to the reviewer (§6, at acceptance)

Items 6-7 are not mine to write: a mutant deleting `frameRestSubclauses` (reverting to the whole-`rest`
test) must red `G-FCB-rest-subclause-variants` while `G-FCB-ctl-rest-subclause-layout` and every
pre-existing arm stay green; a mutant widening the split to drop `rest`'s overlap requirement entirely
must red `G-FCB-ctl-rest-subclause-layout` (wrongly admitted) while `G-FCB-rest-subclause-variants` stays
green. Item 8's full sibling re-run is the reviewer's own obligation; my run above is a pre-handoff check,
not its certification.

Commit: (this round).
