# REPORT-CODE-b8 — greens `G-L39-C6f`: `ChangeSet.ID` derived from `Files(m)`'s bytes

**Tree:** `surface/code`. **Phase:** builder, round 8. **Starting point:** `REVIEW-CODE-r9.md`
(`611423516`), which reopened `gates/L3.9/CONTRACT.md` §C6 for `24CODE-P3` item 2 and measured
`G-L39-C6f` RED (compile-red: `ChangeSet` had no `ID` method).

## What I built

1. **`services/codeagent/changeset.go`** — `func (cs *ChangeSet) ID(m *Mirror) (string, error)`.
   Calls `cs.Files(m)` (already re-reads `m`'s present content on every call, never cached — the
   same property `Files` already had) and hashes each `ChangeFile`'s `Path/Op/BaseDigest/NewDigest/
   Diff`, `\x00`-separated per field, in `Files(m)`'s own deterministic (by-Path) sort order; sha256,
   hex. Nothing else enters the hash — no `time.Now`, no `math/rand`/`crypto/rand`, no counter, no
   `*ChangeSet` pointer identity, no memoization — matching CONTRACT §C6's amended Forbidden list
   verbatim.
2. **`cmd/scd/code.go`'s `streamTask`** — the `ChangeSetView.ID` assignment (previously `genID()`,
   the same generic random-id helper every other verb's envelope `id` uses) now calls
   `changes.ID(mirror)`. `ID`'s error path (only reachable if `Files(m)` itself errors) surfaces as
   the same `error` SSE event the adjacent `RegisterTools`/`NewLoop` failure paths already use.
   `genID()` is untouched and still live at its other two call sites (every other verb's envelope id,
   and `provision_ingest.go`'s staging filename) — this was the one site `r9` named.

## Gates

```
CGO_ENABLED=1 go build ./...                                                          clean
gofmt -l services/codeagent/changeset.go cmd/scd/code.go                              clean
CGO_ENABLED=1 go test -tags gate -count=1 -run TestGL39C6 -v ./gates/L3.9/...         6/6 PASS
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/L3.9/...                         34/34 PASS
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.9/... ./gates/L2.1/...           ok
CGO_ENABLED=1 go test -tags 'gate livegate' -count=1 ./gates/code/... -run 'TestCode$' -v   6/6 PASS, unchanged
sh scripts/citations.sh --check                                                       violations=0 (cited=402 resolving=397 declared=0)
sh scripts/lineage.sh --check                                                          violations=0 (files=418, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                     ok
just tripwire                                                                          deterministic subset GREEN, unrelated to these files
```

`git status --porcelain` before this commit showed only `cmd/scd/code.go`, `services/codeagent/
changeset.go`, and the pre-existing, not-mine `ops/conductor/DIGEST-20261012.md` row every round
since r2 has noted and left untouched.

## Not mine to do this round

- **The `G-L39-C6f` mutant pass** — an acceptance-time, reviewer instrument for GREEN gates
  (`r4`/`r7`/`r9`'s repeated reasoning); this gate just went green.
- **`§Holes` item 5** (the apply-time id-mismatch refusal) — needs `/v1/code/apply` (`24CODE-P3`
  item 1) first, per `r9`'s own text.
- **`24CODE-P3`'s other six items** and **`H-code-f`** — unchanged, still reviewer-first.

## HOLES

None new.

## Disposition

Stopping cleanly. Next reviewer round: mutant-certify `G-L39-C6f`, then resume `24CODE-P3`'s
remaining items by the priority `r9` §2 argued (item 1, the five missing routes, is next and
largest).
