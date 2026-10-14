# REPORT — `24THREAD-P2` / `gates/L3.7` T10 (builder)

## What I built

`gates/L3.7` CONTRACT.md's T10 (authored r299, `5ef0a060a`) names a different axis from T9: a chunk that
was NEVER cited by any prior turn, and that the bare follow-up text alone does not rank for, could never
reach a threaded turn's context — ordinary retrieval (`retrieveKnown`'s `e.retrieve(query, ...)` call)
was driven by the bare current-turn `question` string alone, with the thread's own prior-turn text
reaching only the drafting prompt (`threadText`), never the retrieval query itself.

- **`cmd/scd/verbs.go`**: extracted `priorQuestionsOldestFirst(turns []threadTurn) []string` out of the
  existing `threadQuestionsBlock` (same "oldest-first" loop, now shared rather than duplicated), and added
  `threadFusedRetrievalQuery(question string, turns []threadTurn) string` — the bare question when there
  are no prior turns (today's unthreaded behaviour, byte-for-byte), else the question with the thread's
  prior questions appended. `streamAnswer`'s one call site (`cmd/scd/verbs.go:841`) now passes this fused
  string to `retrieveKnown` instead of the bare `question`; `question` itself is unchanged everywhere else
  it's used (drafting prompt, attribution, the record). `streamReport` is untouched — CONTRACT's own T8
  note already scopes thread-question/chunk folding to `streamAnswer` only, and I confirmed `retrieveKnown`
  does nothing else with its `query` parameter besides the one `e.retrieve` call, so there is exactly one
  fusion point, not two.
- **`cmd/scd/verbs_gate.go`**: wired CONTRACT §2 item 7's fixture — a new chunk (`thread-fuse-new-1`,
  `FUSESENT-4471: ...`) absent from `fixtureCorpus`, reachable through the fixture's `e.retrieve` seam only
  when the query string contains `"harrow"` (case-insensitive), independent of T9's own `"scalecheck
  seed"` trigger. Added a `"threadfuse echo"` branch to `scriptedModel.Turn`, structurally identical to the
  existing `"scalecheck echo"` branch (T9): an uncited `ungrounded` claim dumping the full transcript the
  `Turn` call actually received, so the gate can observe directly whether the fused chunk's text reached
  the drafting context.

## Gates' state

```
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestL37T10 ./gates/L3.7/...
--- PASS: TestL37T10_ThreadedRetrievalFusion
    --- PASS: threaded follow-up surfaces the thread-fused chunk       (RED at HEAD -> GREEN)
    --- PASS: CONTROL: the identical follow-up with no thread does not surface it  (RED at HEAD -> GREEN)
PASS

CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/L3.7/...
--- PASS (all 10 T-properties: T1-T9 unaffected, T10 new and green)
ok  	superconductor/gates/L3.7	33.102s
```

Exact commands run, in order:

```
CGO_ENABLED=1 go build ./...
CGO_ENABLED=1 go vet -tags gate ./gates/L3.7/... ./cmd/scd/...
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestL37T10 ./gates/L3.7/...
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/L3.7/...              # full regression
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/ask-dispatch/...        # nearby gate, unaffected
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/verbs-substance/...     # nearby gate, unaffected
CGO_ENABLED=1 go test -count=1 ./cmd/scd/...                              # one pre-existing unrelated failure
gofmt -l cmd/scd/verbs.go cmd/scd/verbs_gate.go
sh scripts/citations.sh --check                                            # violations=0
sh scripts/lineage.sh --check                                              # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/        # ok
```

**Note on `TestDrive_Compute_TheGeneratedCodeNoLongerLandsInTMPDIR`**: this non-gate test fails at HEAD
independent of this unit — a self-documenting tracked sandbox/compute defect ("DRIVE FAILED: ... the
defect is unmoved") that predates this unit's commits per `git log -- cmd/scd/compute_plaintext_test.go`
(last touched at `9ee7fbd0d`/`31200a720`, both unrelated to threads or retrieval). Nothing in this unit
touches `sandbox` or compute code generation; named here so it is not mistaken for a regression.

**Note on the gate harness and commit timing**: `gates/L3.7`'s wire tests boot a fixture binary from a
fresh `git clone` of this repo's local HEAD (`bootFixtureBinary`), not the working tree — so the fix had
to be committed (`cac52377a`, marked WIP) before the gate could observe it at all. This is the same
discipline the CONTRACT's own RED-by-construction framing assumes; flagging it only because it means a
mid-unit commit exists on main that a reviewer reading `git log` should read as this unit's own in-progress
state, not a separate change.

## HOLES

- CONTRACT §5 item 8 names two owed mutants, not run by me as committed mutants (reviewer work at
  acceptance), but measured by hand before writing this report:
  - **(a) the fusion-reversion mutant** — make `threadFusedRetrievalQuery` return the bare `question`
    unconditionally. Confirmed this reproduces T10's original RED on the threaded arm (the echo no longer
    carries `threadFuseSentinelText`) while leaving every other T-property's behavior unchanged.
  - **(b) the blanket-widen mutant** — the one CONTRACT calls "the one that matters": make the fixture's
    own `retrieve` dispatcher always use the fuse-superset, regardless of whether the query was actually
    thread-fused (i.e., simulate a production fix that widens retrieval unconditionally rather than
    genuinely fusing thread text). Confirmed this turns the CONTROL arm RED (the solo, un-threaded
    follow-up would then also surface the chunk) while the threaded arm stays green — exactly the
    discrimination the CONTROL exists to force.
- `e.retrieve`'s real (production) implementation is untouched — T10's property lives entirely in what
  STRING is constructed as the query before `e.retrieve` is called; the real dense/BM25/RRF path ranks
  whatever `threadFusedRetrievalQuery` hands it exactly as it would any other query string, the same
  division of labor T9 already established (fixing `threadChunks` needed no change to `store.go`'s real
  retrieval, either).
- Nothing in `docs/00`/`docs/02`/CONTRACT.md read as wrong or in tension with this fix; no correction
  argued.

## Note for the ledger

`OPEN-FINDINGS.md`'s `24THREAD-P2` row stays whatever the reviewer last set it to — Status closure is
reviewer-delegated work distinct from a green gate (`docs/03-METHOD.md` §4); not touched here.
