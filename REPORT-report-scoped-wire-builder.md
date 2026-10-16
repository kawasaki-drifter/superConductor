# REPORT `gates/report-scoped-wire` — builder: green `RSW-1`…`RSW-6` (24REPORT-P1 wire integration)

## What I built

`REVIEW r350` gated `gates/report-scoped-wire` (`G-RSW`), RED by construction — the wire half of
`24REPORT-P1` that `gates/report-scoped-retrieval/CONTRACT.md` §5 residual 1 explicitly deferred,
recording a recommended shape. I built exactly that shape.

- `cmd/scd/verbs.go`: `verbEngine` gains two new nil-able fields — `retrieveScoped func(query string, k
  int, docIDs []string) []knowledge.Chunk` and `knownDocIDs func() []string`. `handleAsk`'s and
  `handleReport`'s request structs gain `Documents []string \`json:"documents,omitempty"\``.
  `streamAnswer`/`streamReport` each gain a `docIDs []string` parameter, threaded straight through to
  `retrieveKnown`, which gains the same parameter: `len(docIDs) > 0` calls `e.retrieveScoped` instead of
  `e.retrieve` (never both); `len(docIDs) == 0` is the unchanged byte-for-byte path.
- A new `scopeError(docIDs []string) (status int, msg string)` method on `verbEngine` validates a scope
  request BEFORE either handler dispatches to a stream: `retrieveScoped == nil` or `knownDocIDs == nil`
  refuses 500 (RSW-7 and its own symmetric safety case — a coherent request this engine has no seam to
  answer); an id not in `knownDocIDs()` refuses 400, naming the id (RSW-5). Both handlers call it
  immediately after their existing empty-question/request check, before thread resolution or any stream
  write.
- `cmd/scd/verbs_prod.go`: `retrieveFunnel` gains a `docIDs []string` parameter — the BM25 arm passes it
  straight through `RetrieveQuery.DocIDs` (nil/empty is byte-identical per G-RSR's own `RSR-3`); the dense
  arm branches explicitly, since `RetrieveDenseScoped` treats an empty scope as "scoped to nothing" (zero
  rows) rather than "unscoped" — NOT interchangeable with `RetrieveDense` on empty input. New
  `queryAwareRetrieveScoped` calls `retrieveFunnel` against the mission store only (§1 residual 1: the
  appliance self-knowledge store stays opt-in on question content, never threaded through `documents`).
  New `missionDocIDs` wraps `store.DistinctDocIDs`, queried fresh per call. Both wired onto the production
  `verbEngine` composition.
- `cmd/scd/verbs_gate.go`: `fixtureRetrieveScoped` (CONTRACT §3's own recommended shape — `plainRetrieve`
  then a Go-side `DocID` filter) and `fixtureDistinctDocIDs` (computed once over `fixtureCorpus` at wiring
  time) are wired onto the fixture `verbEngine`. Neither touches `fixtureCorpus` or its three existing
  retrieval closures (`plainRetrieve`/`scaleSeededRetrieve`/`fuseSeededRetrieve`) — per CONTRACT §3's own
  warning about that shared fixture file.
- `cmd/scd/verbs_knownset_test.go` (my own test, not a gate): two `retrieveKnown` call sites updated for
  the new parameter (a third `nil` — no scope).

## Gates' state

```
go test -tags gate -v -p 1 -parallel 1 ./gates/report-scoped-wire/...
--- PASS: TestGRSW_AskScope                   (RSW-1/RSW-2)
--- PASS: TestGRSW_ReportScope                (RSW-3/RSW-4)
--- PASS: TestGRSW_UnknownDocIDRefuses        (RSW-5, both verbs)
--- PASS: TestGRSW_AbsentVsEmptyByteIdentical (RSW-6)
ok
```

Confirmed RED before committing (ran against an uncommitted tree — the gate's own clone-HEAD harness
cannot observe uncommitted work, so I committed the wiring once satisfied it was correct, then re-ran):
pre-fix, `RSW-2`/`RSW-4` wrongly stayed `measured` when scoped away from the citing document, and
`RSW-5` returned `200` instead of a `4xx` for an unknown id.

Sibling regression, all green (CONTRACT §6 item 5's named list, plus the directly upstream unit):
```
go test -tags gate -p 1 -parallel 1 \
  ./gates/ask-dispatch/... ./gates/verb-injection/... ./gates/L3.7/... \
  ./gates/verbs-substance/... ./gates/report-scoped-retrieval/...
```

Integrity checks, all clean:
- `CGO_ENABLED=1 go build ./...` — clean.
- `sh scripts/citations.sh --check` → `violations=0`.
- `sh scripts/lineage.sh --check` → `violations=0`.
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`.
- `just tripwire` → deterministic subset GREEN.

Commits: `ec9a634b6` (the build — committed as a checkpoint so the gate's clone-HEAD harness could
observe it, then verified green).

## Mutant debt

Owed at acceptance per CONTRACT §6 — the unit was RED at HEAD before this round. `RSW-7`'s guard
(`scopeError`'s `retrieveScoped == nil` branch) is latitude, not a fixture-driven RED/GREEN pair (§5
residual 4) — the mutant pass is its only certification, exactly as the CONTRACT anticipates: delete that
branch of `scopeError` and `RSW-5`'s refusal-before-stream property should still hold for an unknown id,
but a request naming a *valid* scope with no seam wired would silently fall through to `retrieveKnown`'s
`len(docIDs) > 0` branch calling a nil `e.retrieveScoped` — a nil-pointer panic under the fixture build
(which always wires the seam once built), so this specific mutant cannot be driven by the fixture harness
either; it needs the reviewer's own structural argument, as CONTRACT §5 residual 4 anticipated.

## HOLES

None new beyond what `CONTRACT.md` §5 already named:
1. Self-knowledge store scoping (residual 1) — `documents` validates and scopes against the mission store
   only; an appliance self-knowledge document id is refused as unknown by `RSW-5`'s own mechanism
   (`missionDocIDs`/`fixtureDistinctDocIDs` never include one). Conservative-safe, not support.
2. `template`/`24REPORT-P2` and per-section composition/`24REPORT-P3` — untouched, not this unit.
3. The unknown-id status code: I used `400`, the existing sibling convention in both handlers
   (`strings.TrimSpace` checks immediately above), per residual 3's own default.
4. `RSW-7`'s guard — certified structurally at acceptance, not by a fixture RED/GREEN pair (see Mutant
   debt above).

One thing I noticed but is not a hole in this unit: `scopeError`'s two 500 branches (`retrieveScoped ==
nil`, `knownDocIDs == nil`) are currently indistinguishable from the caller's perspective (both just "no
scoped seam"), which is fine for today's wiring (production always sets both together, or neither) — I
did not invent a finer distinction the CONTRACT never asked for.

## Anything I think is wrong in the gate/contract

Nothing. CONTRACT §2's frozen signatures and §3's recommended fixture shape were both directly
implementable without needing a correction.
