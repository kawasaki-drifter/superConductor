# REPORT — `24GROUND-P39` (`SUP-5`), builder

## What I built

`gates/grounding-support` `CONTRACT.md` §14-16 (`REVIEW-r184`, `9ff425a31`) froze `G-SUP-v/w/x/y/z` RED at
HEAD against `admitsBlockRelocation`'s unbounded single-token `rest`. `REVIEW-r185` (`a50ff526a`) found a
candidate fix already sitting uncommitted in the working tree from a stalled prior builder round — content
verified by the reviewer on its merits, left uncommitted because it carried no `REPORT` and no accountable
commit. This round is that finish: same fix, re-verified independently this round, now committed and reported.

The fix, `api/grounding/support.go` (`admitsBlockRelocation`): the `rest` half of a claimed block-relocation
now needs the same `>= 2` token floor the `block` half already had —

```go
if len(rest) >= 2 && containsRun(chunkToks, block) && containsRun(chunkToks, rest) {
```

Without the floor, a single dangling token that merely recurs elsewhere in the chunk satisfied `containsRun`
trivially, so "the whole chunk sentence plus one repeated token" always passed as a "relocation" though
nothing was relocated. The bound is now symmetric with `block`'s own existing `>= 2` floor (line 3192).

## Gate state

```
CGO_ENABLED=1 go build ./...                                                   # clean
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/grounding-support/        # 28/28 PASS
sh scripts/citations.sh --check                                                # violations=0
sh scripts/lineage.sh --check                                                  # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/             # PASS
```

`G-SUP-v/w/x` now refuse (were ADMIT at RED); `G-SUP-y/z` (regression floors) still admit; all 25 frozen
`G-SUP-a..u` arms (`SUP-1`/`SUP-2`/`SUP-3`/`SUP-4`) independently re-verified unmoved in the same run.

**Extra check this round, beyond what `REVIEW-r185` could do without committing to my own change:** ran the
wider package suite, `CGO_ENABLED=1 go test ./api/grounding/...`. It FAILs — `TestP17Cost_WhatBoundingBy...`
reports 3 NEWLY ADMITTED, UNEXPLAINED spans via `admittedBySBLCarveOut`. I isolated whether this fix caused
it: temporarily reverted just this one-line change (`len(rest) >= 2 &&`) via edit-and-restore (not `git
checkout`, per the no-destructive-ops rule, since the working tree also carried this same uncommitted change
before I started) and re-ran the same probe at the pre-fix state. **Pre-fix, the same probe already fails,
with 65 unexplained spans, not 3.** This fix only narrows `admitsBlockRelocation` (strictly more refusals,
never more admits), so it cannot be the source of a REFUSED->ADMITTED transition — confirmed by the isolation
run, not just argued. The 65->3 improvement is a side effect of this fix; the remaining 3 are `24CONF-P17`
(MED), already surveyed and routed by `REVIEW-r185` §2 as direct builder work against the probe file itself
(`admittedBySBLCarveOut` is unexported, lives in a `_test.go` file headed "NOT A GATE", unreachable from
`gates/`, dormant in production per the finding's own text) — not this unit's gate, and not touched here.
`go vet ./...` is clean.

## Commands run, in order

```
CGO_ENABLED=1 go build ./...
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/grounding-support/
sh scripts/citations.sh --check
sh scripts/lineage.sh --check
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/
CGO_ENABLED=1 go test ./api/grounding/...                 # wider suite; TestP17Cost pre-existing fail, isolated below
CGO_ENABLED=1 go vet ./...
git commit
```

## HOLES

- **`24CONF-P17` (MED) remains open**, routed by `REVIEW-r185` as builder work against
  `zz_p17_punctuation_cost_probe_test.go`'s `admittedBySBLCarveOut` (not this unit, no gate owed) — the 3
  remaining unexplained spans measured above are that finding's own residue, not a new one. Not fixed this
  round; SUP-5 was the named priority and this report should not silently expand its scope.
- No stub, no `Built: false` — `admitsBlockRelocation` is the only touched function, unchanged signature.

## Nothing wrong with `GATES.md`/`CONTRACT.md` found this round.

The fix matches §14's `SUP-5` rule and §15's table exactly; no correction owed.
