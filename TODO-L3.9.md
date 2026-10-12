# TODO-L3.9 — builder plan, round 7 (24CODE-P4 fix: `G-L39-C13d`)

`REVIEW-CODE-r7.md` amended `gates/L3.9/CONTRACT.md` §C13 with `G-L39-C13d`, measured RED against the
accepted, unmodified code, and recorded `H-code-f` in `gates/code/CONTRACT.md` for the half it does
not reach. This round greens `G-L39-C13d` and, per r7's own "where this leaves the queue" direction
("the fix ... is builder work, next round, not foreclosed on how it gets there ... and a
session-identity re-check in `streamTask` before record/serve"), also adds the `streamTask` half even
though `gates/code` cannot gate it with its current one-call fixture.

## Done this round

1. **`services/codeagent/mirror.go` — `Mirror` gains generation state (`mu sync.Mutex`, `closed
   bool`).** `WriteFile`/`Remove` refuse once `closed`; `Close` takes the same lock and sets
   `closed = true` before emptying `Root()`. Whichever of a racing write or a `Close` actually
   acquires the lock first decides the end state — a write that wins lands and is then swept by the
   `Close` that follows it under the same lock; a `Close` that wins is observed by the write that
   follows, which refuses outright. Either order, nothing written through a pre-`Close` handle
   survives. Satisfies `G-L39-C13d` (measured — see below) without adding a second constructor or
   touching `NewMirror`'s cap/copy logic.
2. **`cmd/scd/code.go`'s `streamTask` re-checks `e.session == session` (the pointer captured under
   `e.mu` at entry) immediately before the record/serve step.** If the session ended or was replaced
   while the task was in flight, the result is discarded via an `error` SSE event — never recorded,
   never served as an ordinary success. This is the `H-code-f` direction named in `gates/code/
   CONTRACT.md`; it is NOT itself proven by a gate (no lever in `code_gate.go`'s one-call fixture
   forces the interleaving, same reason `H-code-f` gives), so `H-code-f` stays open in that file —
   discharging it is the reviewer's call, per this role's §3 ("you cannot declare a unit done"), not
   mine to close by editing `gates/code/CONTRACT.md`.

## Measured

```
CGO_ENABLED=1 go build ./...                                                          clean
CGO_ENABLED=1 go test -tags gate -count=1 -run TestGL39C13 -v ./gates/L3.9/...        4/4 PASS (C13d was FAIL before this round's mirror.go change)
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/L3.9/...                         every TestGL39* PASS (29/29)
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.9/... ./gates/L2.1/...           ok
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 ./gates/code/... -run 'TestCode$' -v   6/6 PASS, unchanged
sh scripts/citations.sh --check                                                       violations=0
sh scripts/lineage.sh --check                                                          violations=0 (files=418, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                     ok
just tripwire                                                                          deterministic subset GREEN (same SEP-locked UNREACHABLE-THIS-ROUND line r7 already named, unrelated to these files)
```

## Not mine to do this round

- **The mutant pass for `G-L39-C13d`.** Mutants are an acceptance-time, reviewer instrument for GREEN
  gates (r4/r7's own repeated reasoning) — this gate just went green this round, so grading it is the
  next reviewer round's work, not mine.
- **Discharging `H-code-f`** (`gates/code/CONTRACT.md`) — I added the production re-check its own
  prose names as the eventual fix, but the file itself says discharge needs either a synchronization
  seam (product code, which would make it gateable) or the reviewer observing the `G-L39-C13d` fix as
  a measured corollary. Both are the reviewer's call; I have not touched `gates/code/CONTRACT.md`.
- **`24CODE-P3`** (the five missing `docs/07` rev 3 routes, items (1)–(6)) — still reviewer-first, still
  untouched, still the other open HIGH per `REVIEW-CODE-r7.md`'s own queue note.

## HOLES

- None new. The two already-recorded (`H-code-f` above, and r3's `## HOLES` list in prior rounds of
  this file, superseded by this round's content) stand as the reviewer's files name them.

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
