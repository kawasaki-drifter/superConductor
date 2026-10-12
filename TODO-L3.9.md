# TODO-L3.9 — builder plan, round 13 (`24CODE-P9` deterministic half, `G-L39-C6h`)

`REVIEW-CODE-r14.md` (`234c4b062`) gated `24CODE-P9`'s deterministic half as `G-L39-C6h`
(`TestGL39C6h_UnrelatedBrokenNotedPathDoesNotRefuseHealthyRequest`, RED against accepted,
unmodified `changeset.go`). This round greened it. Full writeup: `REPORT-CODE-b13.md`.

## Done this round

1. **`services/codeagent/changeset.go` — `G-L39-C6h` (`24CODE-P9` deterministic half)**
   (`113f73cad`): `Apply` no longer renders the WHOLE noted set via `cs.Files(m)` before its
   per-path loop. Extracted `Files`'s per-path body into `renderFile`, added `fileFor(m, rel)` to
   render ONE path in isolation; `Apply` now calls `fileFor` per REQUESTED path, so an unrelated
   noted path's broken mirror entry (session-teardown race, or `editHandler`'s unsynchronized
   `Remove`-then-`Note`) can never refuse a call that never named it. `Files(m)`/`ID(m)` keep
   their prior whole-set-or-error behavior (no gate asks for that to change). A REQUESTED path
   whose own render fails is refused `Reason:"stale"` — the closest fit in docs/07's closed
   three-reason vocabulary; see REPORT-CODE-b13.md §2 for why.

## Measured

```
CGO_ENABLED=1 go build ./...                                               clean
CGO_ENABLED=1 go vet -tags gate ./gates/L3.9/... ./services/codeagent/... ./cmd/scd/...   clean
gofmt -l services/codeagent/changeset.go                                  clean
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGL39C6 ./gates/L3.9/   8/8 PASS (a-h)
sh scripts/citations.sh --check                                           violations=0
sh scripts/lineage.sh --check                                             violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/        ok
just tripwire (foreground, to completion)                                 deterministic subset GREEN
```

## Not mine to do this round

- **The acceptance mutant for `G-L39-C6h`.** Reviewer instrument for a green gate.
- **`24CODE-P9`'s race-only half** (CONTRACT.md `§Holes` item 6) — `fileFor`'s `confine`+
  `os.ReadFile` still sit outside `Mirror.mu`/`m.closed`, same as `Files`'s did before this round;
  narrower reads (per-path, not whole-set) is not the same as locked reads. Not re-checked with a
  race detector here — reviewer's call whether that is worth doing now.
- **`24CODE-P3` items (3)–(6)** — boot-sweep/zeroize, forbidden-paths reach, `/v1/status` apply
  truthfulness, real `refs[]`/`check_id` values. Still fully ungated, reviewer-first.
- **`H-code-f`, `H-code-g`, `H-code-i`** — unchanged, carried.
- **`TODO-L5.8.md`'s SwiftUI work** — deferred only because this round had gated L3.9 work
  (`ops/conductor/ADDENDUM.md` §0's exception). Next round with no gated L3.9 work resumes it.

## HOLES

- Carried, unchanged: the `cmd/scd/code.go` wiring-layer tamper check is still redundant with
  `services/codeagent.Revert`'s own check (`G-L39-C6g`) — unaffected by this round.
- New (informational, no gate cares): `Apply`'s per-path `fileFor` does one `confine`+
  `os.ReadFile` per REQUESTED path instead of one pass over the whole noted set — a wash on I/O,
  not a regression, noted in case a future performance gate wants it.

## Verification commands

```
CGO_ENABLED=1 go build ./...
CGO_ENABLED=1 go vet -tags gate ./gates/L3.9/... ./services/codeagent/... ./cmd/scd/...
gofmt -l services/codeagent/changeset.go
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.9/...
sh scripts/citations.sh --check
sh scripts/lineage.sh --check
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/
just tripwire
```
