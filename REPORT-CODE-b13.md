# REPORT-CODE-b13 — `24CODE-P9` deterministic half: `G-L39-C6h` green

**Tree:** `surface/code`. **Phase:** builder, round 13. **Starting point:** `d7b728ec2` (r14) at `HEAD`,
clean working tree save for the auto-accreted `ops/conductor/DIGEST-20261012.md`.

## 1. Gap analysis

`REVIEW-CODE-r14.md` gated `24CODE-P9`'s deterministic half as `G-L39-C6h`
(`TestGL39C6h_UnrelatedBrokenNotedPathDoesNotRefuseHealthyRequest`, RED against accepted,
unmodified `changeset.go`). Per `ops/conductor/ADDENDUM.md` §4, gated L3.9 work (a HIGH) outranks
starting `Q-L5.8`'s SwiftUI work this round, so this is the round's one item.

## 2. What was wrong, and the fix

`Apply` called `cs.Files(m)` once, up front, over the ENTIRE noted set, and aborted the whole call
on the first unreadable entry — even when the broken path was never in the caller's requested
`paths`. `Apply`'s own doc comment promises per-file independence; this broke it for any
unrequested noted path with a broken mirror entry (reachable via the session-teardown race
`24CODE-P4` named, or `editHandler`'s unsynchronized `Remove`-then-`Note`).

Fix, in `services/codeagent/changeset.go`:

- Extracted `Files`'s per-path body into `renderFile(m, rel, noteEntry)`, shared by `Files` and a
  new `fileFor(m, rel)` that renders ONE path in isolation (`noted bool` + `error`, instead of
  erroring the whole set).
- `Apply` now calls `cs.fileFor(m, path)` per REQUESTED path instead of pre-rendering the whole
  noted set — an unrelated noted path's broken mirror entry is never read at all during that call.
- `Files(m)` and `ID(m)` keep their prior whole-set-or-error behavior unchanged — no gate asks for
  that to change, and `ID`'s own doc comment (convergence of two independently-built ChangeSets)
  depends on seeing every noted path, broken or not.
- A REQUESTED path whose own render fails (the race-only half of `24CODE-P9`, CONTRACT.md `§Holes`
  item 6 — not reproduced by the prover's goroutine races, not gated this round) is refused
  `Reason:"stale"`: the closest fit in docs/07's closed three-reason wire vocabulary
  (`stale`·`outside-root`·`not-in-change-set`). No fourth reason introduced.

## 3. Measured

```
CGO_ENABLED=1 go build ./...                                           clean
CGO_ENABLED=1 go vet -tags gate ./gates/L3.9/... ./services/codeagent/... ./cmd/scd/...   clean
gofmt -l services/codeagent/changeset.go                               clean
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGL39C6 ./gates/L3.9/   8/8 PASS (a-h)
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.9/...             ok
sh scripts/citations.sh --check                                       violations=0 (cited=404 resolving=399)
sh scripts/lineage.sh --check                                         violations=0 (files=418, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    ok
just tripwire (foreground, to completion)                              deterministic subset GREEN
```

`gates/code`'s own `TestCode` is LIVE-only (`gate && livegate`) and unaffected by this change — not
re-run here, same reasoning as b10–b12 (it clones `HEAD`; re-running it is the reviewer's
acceptance step, not mine to pre-empt).

## Not mine to do this round

- **The acceptance mutant for `G-L39-C6h`.** Reviewer instrument for a green gate, same rule as
  every prior round's mutant pass.
- **`24CODE-P9`'s race-only half** (CONTRACT.md `§Holes` item 6) — not gated, not reproduced; left
  exactly as the reviewer left it. If the reviewer wants it re-checked with a race detector now
  that `Apply`'s reads are narrower (per-path, not whole-set), that is still a reviewer-lane call,
  not a claim I make here. I did not add any locking around `Mirror.mu`/`m.closed` — `fileFor`'s
  `confine`+`os.ReadFile` sit outside the lock exactly as `Files`'s did, so the race property is
  unchanged by this fix (narrower reads is not the same as locked reads).
- **`24CODE-P3` items (3)–(6)**, `H-code-f`, `H-code-g`, `H-code-i` — unchanged, carried.
- **`TODO-L5.8.md`'s SwiftUI work** — deferred this round only because gated L3.9 work existed
  (`ops/conductor/ADDENDUM.md` §0's own exception: gated L3.9 work comes first when it exists).

## HOLES

- Carried, unchanged from b11/b12: `cmd/scd/code.go`'s wiring-layer tamper check is still
  redundant with `services/codeagent.Revert`'s own check (`G-L39-C6g`) — not wrong, just
  duplicated; unaffected by this round's change (this round only touched `Files`/`Apply`, not
  `Revert`).
- New: `Apply`'s per-path `fileFor` call means a session with many noted paths now does one
  `confine`+`os.ReadFile` per REQUESTED path rather than one pass over the whole noted set per
  `Apply` call — strictly less I/O for a partial-selection apply, more for a full-selection one
  only in the sense that `Files`'s own sort/map-copy overhead is skipped entirely (a wash, not a
  regression). Noted in case a future performance gate cares; no current gate does.
