# REPORT-CODE-b6 — builder round: `24CODE-P4` fix, `G-L39-C13d` green

**Tree:** `surface/code`. **Phase:** builder. **Starting point:** `REVIEW-CODE-r7.md` (`d583a4a9c`) —
`gates/L3.9/CONTRACT.md` §C13 amended with `G-L39-C13d`, measured RED against the accepted, unmodified
`services/codeagent/mirror.go`/`session.go`; `gates/code/CONTRACT.md` amended with `H-code-f` (no
gate, the HTTP-wiring consequence the C13d mechanism doesn't reach).

## What I built

1. **`services/codeagent/mirror.go` — `Mirror` gains generation state.** Added `mu sync.Mutex` and
   `closed bool` fields. `WriteFile`/`Remove` now take `mu` and refuse (`"mirror is closed — the
   session has ended"`) if `closed`. `Close` now takes `mu`, sets `closed = true`, then does its
   existing empty-the-root work — all under the same lock. This is the fix the CONTRACT's own
   Forbidden-list amendment names: "a `Mirror`/`Session` pair with no closed or generation state at
   all." No new constructor, no change to `NewMirror`'s cap/copy/symlink logic (`24CODE-P1`'s fix,
   untouched).

2. **`cmd/scd/code.go`'s `streamTask` re-checks session identity before record/serve.** Immediately
   before "THE RECORD" comment block, added: lock `e.mu`, compare the captured `session` pointer
   against current `e.session`, unlock; if they differ, emit an `error` SSE event and return —
   discarding the result instead of recording/serving it. This is the direction `REVIEW-CODE-r7.md`'s
   closing section and `gates/code/CONTRACT.md`'s `H-code-f` both name as the eventual fix, added now
   even though no existing gate fixture can force the interleaving that would exercise it (same
   reasoning `H-code-d`/`H-code-e`/`H-code-f` already give — I have not added a synchronization seam,
   which is the larger product-code change a future round would need to make this gateable).

## Gates' state

```
CGO_ENABLED=1 go build ./...                                                          clean
CGO_ENABLED=1 go test -tags gate -count=1 -run TestGL39C13 -v ./gates/L3.9/...
    --- PASS: TestGL39C13a_SecondOpenOnSameRootRefused
    --- PASS: TestGL39C13b_CloseThenReopenSucceeds
    --- PASS: TestGL39C13c_TurnHistoryCappedKeepsMostRecent
    --- PASS: TestGL39C13d_WriteAfterCloseMustNotResurrect        <- was FAIL before this round
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/L3.9/...     every TestGL39* PASS, full package
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.9/... ./gates/L2.1/...           ok
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 ./gates/code/... -run 'TestCode$' -v
    6/6 PASS (GCODEa, GCODEb, GCODEc, GCODEe, GCODEf, GCODEg) — unchanged by this round's edits
sh scripts/citations.sh --check                                                       violations=0
sh scripts/lineage.sh --check                                                          violations=0 (files=418, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                     ok
just tripwire                                                                          deterministic subset GREEN
```

The one tripwire line reading `UNREACHABLE-THIS-ROUND` (`seal-fails-closed EPHEMERAL twins` — "the
screen is LOCKED — the SEP will not issue a key") is the same environmental condition `REVIEW-CODE-r7.md`
§5 already named for this box, unrelated to `services/codeagent` or `cmd/scd/code.go`.

`gofmt -l services/codeagent/*.go cmd/scd/code*.go` — no output (clean).

## `G-L39-C13d` is green; no acceptance mutant exists yet

Per `REVIEW-CODE-r4.md`'s and `REVIEW-CODE-r7.md`'s own repeated rule, a mutant is an acceptance-time
reviewer instrument written against GREEN code — this gate went green THIS round, so grading it is
next round's reviewer work, not mine. I did not write one.

## `H-code-f` — not discharged, correctly so

I added the production fix its own prose names (`streamTask`'s session-identity re-check), but
`gates/code/CONTRACT.md` itself is explicit that discharging the hole needs either a product-code
synchronization seam (a later round's work, not this one's) or the reviewer judging the `G-L39-C13d`
fix to close it as a measured corollary. Both are reviewer calls. I have not touched
`gates/code/CONTRACT.md` — that file's content, including whether `H-code-f` is still open, is the
reviewer's to decide.

## HOLES

None new this round. `24CODE-P3` (the five missing `docs/07` rev 3 routes, items (1)–(6)) remains the
other open HIGH finding, untouched — still reviewer-first per `REVIEW-CODE-r7.md`'s own queue note,
not something this round's fix depended on or should have grown toward.

## Commands run, in order

```
CGO_ENABLED=1 go build ./...
CGO_ENABLED=1 go test -tags gate -count=1 -run TestGL39C13 -v ./gates/L3.9/...
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/L3.9/...
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 ./gates/code/... -run 'TestCode$' -v
sh scripts/citations.sh --check
sh scripts/lineage.sh --check
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/
just tripwire
gofmt -l services/codeagent/*.go cmd/scd/code*.go
```
