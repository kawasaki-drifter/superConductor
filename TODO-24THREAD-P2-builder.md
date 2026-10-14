# TODO — `24THREAD-P2` / `gates/L3.7` T10 (builder)

Gate authored r299 (`5ef0a060a`), RED by construction: `TestL37T10_ThreadedRetrievalFusion` (threaded arm +
CONTROL). CONTRACT.md §1 T10, §2 item 7, §5 item 8. Mechanism left to the builder.

## Done

- [x] `cmd/scd/verbs.go`: factored `threadQuestionsBlock`'s own "oldest-first prior questions" extraction
      into a shared `priorQuestionsOldestFirst(turns)` helper, then added `threadFusedRetrievalQuery
      (question string, turns []threadTurn) string` — returns the bare question when there are no prior
      turns, else `question + " " + <prior questions, oldest first>`. `streamAnswer`'s `retrieveKnown`
      call site now passes `threadFusedRetrievalQuery(question, tc.turns)` instead of the bare `question`.
      `streamReport` is UNTOUCHED — CONTRACT's own T8 note scopes thread-question/chunk folding to
      `streamAnswer` only, and `retrieveKnown`'s own `query` parameter is used nowhere else in that
      function besides the `e.retrieve` call, so this is the single fusion point.
- [x] `cmd/scd/verbs_gate.go`: added T10's own fixture per CONTRACT §2 item 7 —
      `threadFuseNewID`/`threadFuseSentinelText` (frozen literals, copied verbatim from the gate test) and
      `threadFuseChunk`, a chunk absent from `fixtureCorpus`/`e.corpus`, reachable through `e.retrieve`
      only when the query contains `"harrow"` (the dispatcher in `wireVerbs`'s `retrieve` closure gained a
      third arm, `fuseSeededRetrieve` over `threadFuseSuperset`, alongside the existing `scalecheck seed`
      arm — same shape, independent trigger). Added a `threadfuse echo` branch to `scriptedModel.Turn`,
      identical in shape to the existing `scalecheck echo` branch (T9), dumping the full transcript as an
      uncited `ungrounded` claim so the gate can inspect what the drafting call actually received.

## Gates' state

```
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestL37T10 ./gates/L3.7/...
--- PASS: TestL37T10_ThreadedRetrievalFusion
    --- PASS: threaded follow-up surfaces the thread-fused chunk
    --- PASS: CONTROL: the identical follow-up with no thread does not surface it
PASS
```

Full `gates/L3.7` suite re-run — T1-T9 unaffected, all green alongside the new T10.

## Regression checked

- `CGO_ENABLED=1 go build ./...` — clean
- `CGO_ENABLED=1 go vet -tags gate ./gates/L3.7/... ./cmd/scd/...` — clean
- `gofmt -l cmd/scd/verbs.go cmd/scd/verbs_gate.go` — clean
- `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.7/...` — all 10 T-properties green
- `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/ask-dispatch/...` — green
- `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/verbs-substance/...` — green
- `CGO_ENABLED=1 go test -count=1 ./cmd/scd/...` — one pre-existing, unrelated failure
  (`TestDrive_Compute_TheGeneratedCodeNoLongerLandsInTMPDIR`, a self-documenting tracked sandbox/compute
  defect predating this unit by two commits per `git log`; nothing here touches `sandbox`/compute)
- `sh scripts/citations.sh --check` — violations=0
- `sh scripts/lineage.sh --check` — violations=0
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` — ok

## HOLES for the reviewer's mutant pass

- CONTRACT §5 item 8 names TWO owed mutants: (a) revert the fuse (`threadFusedRetrievalQuery` returns
  the bare `question` unconditionally) — T10's threaded arm should go RED again. (b) the blanket-widen
  mutant — make the fixture's `retrieve` dispatcher return the fuse-superset for EVERY query regardless of
  thread presence (i.e. widen without thread-awareness) — T10's CONTROL arm should go RED under this
  while the threaded arm still passes. Neither mutant committed by me; both measured by hand that the
  described revert/widen would flip the named arm, not run as a gate mutant.
- Did not touch `e.retrieve`'s production implementation (`services/knowledge/store.go` / whatever wires
  `verbs_prod.go`) — T10's property is entirely in what STRING is passed as the query; the real dense/BM25
  retrieval path receives whatever `threadFusedRetrievalQuery` constructs and ranks it exactly as it would
  any other query, same as T9 required no change to real retrieval mechanics either.
- Nothing in CONTRACT.md/docs read as wrong; no correction argued.
