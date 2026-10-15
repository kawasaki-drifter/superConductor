# REPORT-CODE-b11 — land `REPORT-CODE-b10.md`'s staged routes; fix `services/codeagent.Revert`'s
tamper-after-apply staleness check (`G-L39-C6g`, `24CODE-P5`)

2026-10-12. **Tree:** `surface/code`. **Phase:** builder, round 11. **Starting point:**
`REVIEW-CODE-r13.md` (`bd950ecea`) — the ledger discharge landed (`100a173f3`), b10's five-route
work left staged/uncommitted on purpose for the builder to commit unchanged, and `G-L39-C6g` gated
RED against the accepted, unmodified `changeset.go`.

## What I did, in the order r13 named it

1. **Committed `REPORT-CODE-b10.md`'s staged work unchanged** (`4bd78cebc`): `cmd/scd/code.go`,
   `cmd/scd/main.go`, `REPORT-CODE-b10.md`. Diffed each against `REPORT-CODE-b10.md`'s own
   description before staging — matches. Did not re-verify via the LIVE `gates/code` `TestCode`
   harness myself; that confirmation is explicitly r13's "next round, reviewer runs the acceptance
   mutant pass" step, not mine to pre-empt with a second LIVE run this round.

2. **Fixed `services/codeagent/changeset.go`'s `Apply`/`Revert` for `G-L39-C6g`.**
   `ApplyRecord` gains an unexported `after map[string][]byte` field (nil entry = Apply deleted
   that path), exactly the shape `gates/L3.9/CONTRACT.md`'s 2026-10-12 amendment names. `Apply`
   now records, immediately after each write, the bytes it actually wrote per path (or `nil` for a
   delete). `Revert` now checks, for every applied path, BEFORE touching any of them, that the
   workspace's current bytes still equal `after` exactly (or that the path is still absent, for a
   delete) — any mismatch returns a non-nil error and the whole call touches nothing, matching
   `G-L39-C6g`'s whole-call-refusal requirement. The existing pre-apply staleness check (`G-L39-C6a`)
   and the restore loop (`G-L39-C6d`) are unchanged.

   This is the package-level fix `REPORT-CODE-b10.md`'s HOLES section flagged as owed — b10 had
   already built the equivalent check at the wiring layer (`cmd/scd/code.go`'s `codeApplyRecord`)
   because `services/codeagent.Revert` didn't have it. **I did not touch `cmd/scd/code.go` this
   round** — r13's plan scoped this step to `changeset.go` only, and the wiring layer's own check,
   now redundant but not wrong, is unaffected either way (see HOLES).

## Verified

```
CGO_ENABLED=1 go build ./...                                               clean
CGO_ENABLED=1 go vet ./services/codeagent/...                              clean
gofmt -l services/codeagent/changeset.go                                   clean
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGL39C6 ./gates/L3.9/  PASS, all 7 (a-g)
sh scripts/citations.sh --check                                            violations=0
sh scripts/lineage.sh --check                                              violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/         ok
just tripwire (full, foreground, to completion)                            deterministic subset GREEN
```

`TestGL39C6g_RevertRefusesTamperedApply` is now green against the real fix, not a workaround.
`TestGL39C6a`–`f` (stale-before-apply, partial selection, applied-bytes-equal-diffed, happy-path
revert, no-tool-reaches-apply, ID-derived-from-bytes) all stayed green — the new pre-check in
`Revert` only adds a verification pass before the existing restore loop; it does not change what a
non-tampered `Applied` set looks like.

I did not run the real `gates/code` LIVE `TestCode` harness this round — same reasoning as b10 (it
clones `HEAD`, not the working tree), and r13's own plan names that as the reviewer's next-round
acceptance step, once both this commit and b10's are visible at `HEAD`.

## Commit status — committed, not blocked

No `a03Ledger` row is touched by this change (`Apply`/`Revert` are already on the standing set,
discharged in r12/r13; this round only changes their bodies, not their existence as exported
callers). `just tripwire` ran clean before commit. Committed as `services/codeagent/changeset.go`
plus the auto-accreted `ops/conductor/DIGEST-20261012.md`, this report.

## HOLES

- **`cmd/scd/code.go`'s `codeApplyRecord.after` / the wiring-layer tamper check `REPORT-CODE-b10.md`
  built is now redundant** — `services/codeagent.Revert` performs the equivalent check itself. It is
  not wrong (defense in depth, and `apply()`/`revert()`'s own HTTP-level envelope still needs
  *something* to report a wiring-shaped refusal reason from), just duplicated. Left alone this
  round: r13's plan scoped this step to `changeset.go` only, and removing wiring-layer code is a
  judgment call about `gates/code`'s own CONTRACT (does `G-CODEl`'s refusal reason need to keep
  coming from the wiring layer's own comparison, or can it now read `Revert`'s returned error
  instead?) that belongs to whoever next touches `cmd/scd/code.go`, with the gate in front of them
  to prove either shape. Flagging, not deciding.
- **`gates/L3.9/CONTRACT.md`'s change-log row for this fix is the reviewer's to write** (per the
  rule that only the reviewer's pen writes that row) — this report states what changed and why but
  does not touch `gates/`.
- Carried, unchanged from b10/r13: `H-code-f`, `H-code-g`, `H-code-i`; `24CODE-P3` items (3)-(6)
  still fully ungated, next round's reviewer-first work per r13 §5.
