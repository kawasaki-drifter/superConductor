# TODO-L3.9 — builder plan, round 8 (24CODE-P3 item 2: `G-L39-C6f`)

`REVIEW-CODE-r9.md` reopened `gates/L3.9/CONTRACT.md` §C6, added `ChangeSet.ID(m *Mirror) (string,
error)` to the frozen signature, and measured `G-L39-C6f` RED (compile-red — `ID` did not exist).
This round greens it.

## Done this round

1. **`services/codeagent/changeset.go` — added `func (cs *ChangeSet) ID(m *Mirror) (string, error)`.**
   Calls `cs.Files(m)` (already always re-reads `m`'s present content, never cached) and hashes each
   `ChangeFile`'s `Path/Op/BaseDigest/NewDigest/Diff` (with a `\x00` separator per field so no two
   fields' boundary can collide) in `Files(m)`'s own sort order, sha256, hex. No memoization, no
   `time.Now`/`math/rand`/`crypto/rand`/counter/pointer input — satisfies CONTRACT §C6's amended
   Forbidden list and `G-L39-C6f` (measured, below).
2. **`cmd/scd/code.go`'s `streamTask`** — the `ChangeSetView.ID` assignment now calls `changes.ID(mirror)`
   instead of the generic `genID()` random-id helper. `genID()` itself is untouched and still used by
   every other verb's envelope id and by `provision_ingest.go`'s staging filename — this was the one
   call site `REVIEW-CODE-r9.md` named as stamping `change_set.id` with the wrong kind of id. `ID`'s
   error (only possible if `Files(m)` itself errors) is surfaced as the same `error` SSE event the
   adjacent `RegisterTools`/`NewLoop` failures already use, rather than silently falling back to a
   random id.

## Measured

```
CGO_ENABLED=1 go build ./...                                                          clean
gofmt -l services/codeagent/changeset.go cmd/scd/code.go                              clean
CGO_ENABLED=1 go test -tags gate -count=1 -run TestGL39C6 -v ./gates/L3.9/...         6/6 PASS (C6f was FAIL-to-compile before this round's ID method)
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/L3.9/...                         every TestGL39* PASS (34/34)
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.9/... ./gates/L2.1/...           ok
CGO_ENABLED=1 go test -tags 'gate livegate' -count=1 ./gates/code/... -run 'TestCode$' -v   6/6 PASS, unchanged
sh scripts/citations.sh --check                                                       violations=0 (cited=402 resolving=397 declared=0)
sh scripts/lineage.sh --check                                                          violations=0 (files=418, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                     ok
just tripwire                                                                          deterministic subset GREEN, unrelated to these files
```

## Not mine to do this round

- **The mutant pass for `G-L39-C6f`.** Mutants are an acceptance-time, reviewer instrument for GREEN
  gates (`r4`/`r7`/`r9`'s own repeated reasoning) — this gate just went green this round.
- **`§Holes` item 5** (`gates/L3.9/CONTRACT.md`) — the apply-time "refuse a mismatched id" half of
  `24CODE-P3` item 2. Needs `POST /v1/code/apply` to exist (item 1) and a session-level id-comparison
  surface; `gates/code`'s to gate once that route lands, per `r9`'s own text. Not touched here.
- **`24CODE-P3`'s other six items** — (1) the five missing routes, (3) boot-sweep/zeroize, (4)
  forbidden-paths reach, (5) `/v1/status` apply reporting, (6) `refs[]`/`checks[].check_id` real
  values. Still reviewer-first, unchanged.
- **`H-code-f`** (`gates/code/CONTRACT.md`) — unchanged from `r8`'s review, still OPEN, not this
  round's to re-litigate.

## HOLES

- None new. `§Holes` item 5 above (already the reviewer's own, from `r9`) and `H-code-f` stand as the
  reviewer's files name them.

## Verification commands

```
CGO_ENABLED=1 go build ./...
gofmt -l services/codeagent/*.go cmd/scd/code*.go
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.9/...
CGO_ENABLED=1 go test -tags 'gate livegate' -count=1 ./gates/L3.9/...
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L2.1/...
CGO_ENABLED=1 go test -tags 'gate livegate' -count=1 ./gates/code/...
sh scripts/citations.sh --check
sh scripts/lineage.sh --check
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/
just tripwire
```
