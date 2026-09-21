# REPORT — `gates/L5.7` (Unified shell, "Instrument")

First builder round on this unit. `gates/L5.7/` was authored by REVIEW-r176 (`d0daca555` line, gated
2026-09-21); no prior `REPORT-L5.7*.md` or `TODO-L5.7*.md` existed.

## What I built

**`cmd/scd/main.go` — `requireMethod`, a 405-before-handler guard.** L5.7's System surface
(`docs/design/L5.7-unified-shell.md` P8) claims "no control on this surface mutates anything" — a claim
the SwiftUI client alone cannot make true if the wire itself would accept a mutation through the same
routes. Wraps the four routes P8's System surface reads: `/v1/status`, `/v1/roster`, `/v1/library`,
`/v1/transparency`. Any non-`GET` now gets `405` (with `Allow: GET`) before the real handler runs.
`/v1/wire` and `/v1/worthalook` are untouched — outside what G-L57-e asserts and outside P8's named
surface; not this gate's business.

That is the entire code change. G-L57-a/b/c/d (livegate) were already PASSING at authoring time per
REVIEW-r176 — the wire seams they observe (badge/refusal signal, six-marker SSE ordering,
citation↔library resolution, citation↔worth-a-look disjointness) were already built by Phase B,
`gates/L1.3`, `gates/wire`, and `gates/worthalook`. Nothing to build there this round; I re-ran them to
confirm my change didn't regress them (it doesn't touch `/v1/ask`, `/v1/library`'s GET body, or
`/v1/worthalook` at all).

## The gates' state (exact commands)

```
CGO_ENABLED=1 go build ./...                                                    # exit 0
CGO_ENABLED=1 go test -tags gate -run TestGL57e -v ./gates/L5.7/...             # PASS, all 4 subtests
CGO_ENABLED=1 go test -tags livegate -run 'TestGL57a|TestGL57b|TestGL57c|TestGL57d' -v ./gates/L5.7/...
                                                                                  # PASS, PASS, PASS, PASS
                                                                                  # (24.6s/25.9s/25.2s/30.3s)
sh scripts/citations.sh --check                                                  # violations=0
sh scripts/lineage.sh --check                                                    # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/               # ok
```

Every gate that exists in `gates/L5.7/` today is green.

**I cannot declare this done.** No mutants exist yet for `gates/L5.7` — correct per
`docs/03-METHOD.md` §3 (a mutant patches an implementation, so it cannot precede one). The six named in
`CONTRACT.md` §4 (refused-as-error, fabricated `refused` class, reordered progress lane, dangling
citation, merged citation/worth-a-look shape, method-open route) are the reviewer's to write at
acceptance. `/v1/status`'s never-fired→exercised claim is unaffected by this change (the guard sits in
front of the existing handler, which still runs identically on `GET`).

## What is NOT built, and why that is correct right now

- **P1, P4, P7's hold-timing/no-dialog rule, P8's client half, P10, P11's client half** — SwiftUI-only,
  named HOLE in `CONTRACT.md` §1/§3 (H-L57-0), accepted LIVE per the `gates/L5` H1 precedent. Not
  buildable or gateable from `go test`; not this lane's work.
- **P2's rail/strip state, P7's Library table fields, P8's roster digest/lineage, P9's per-step
  attestation + dark-state readback** — H-L57-1, forked to `D-15` in
  `ops/conductor/DECISIONS-PENDING.md`, **OPEN at the time of this round** (not ruled). No gate exists
  for these fields. Building backend support for them now would mean inventing the wire shape myself,
  which is exactly the inversion `docs/07`'s header and the addendum's proposer-never-decider rule
  forbid. I did not touch it. This is the only blocked item; nothing else in this unit's `gates/`
  directory is waiting on anything.

## HOLES

None new. H-L57-0 and H-L57-1 are the reviewer's, carried verbatim — not mine to resolve or restate as
if I'd found them.

## Nothing in CONTRACT/GATES I think is wrong

`gates/L5.7/CONTRACT.md`'s disposition table and the two test files match what they claim: G-L57-e was
genuinely RED at HEAD (measured, not assumed) and is now genuinely GREEN off one small, scoped change;
G-L57-a/b/c/d's already-green state at authoring time is explained credibly (this unit re-presents,
does not re-decide, so it inherits a floor three other units already proved) and I re-confirmed it
rather than trusting the review's own measurement. No objection to file.

Next unblocked work in this unit is nothing — it waits on D-15's ruling (not mine to make) and on the
operator dogfooding the SwiftUI shell (LIVE holes, not mine to close). Stopping here.
