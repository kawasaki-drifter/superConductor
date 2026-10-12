# REPORT-EXP-b3 — `surface/export` tree, builder round 3: `services/export` and `core/auth.Export` committed; both tree units green against committed HEAD

*Tree: `surface/export`. Reads `REVIEW-EXP-r3.md` and `REVIEW-EXP-r4.md` first — this round is exactly
r3's/r4's "what's next" item 1: the a03 hand-back landed (`798e0c388`), so the commit this role could not
make since `REPORT-EXP-b2.md` is now unblocked.*

## What this round did

Re-verified the dirty working tree matched what `REPORT-EXP-b2.md`/`REVIEW-EXP-r4.md` measured, before
acting on their word:

```
CGO_ENABLED=1 go build ./...                                                          # clean
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L2.7/...                            # ok, 14.3s
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.6/...                            # ok, 0.4s
CGO_ENABLED=1 go test -tags gate -count=1 -run TestA03Ledger_TheStandingSetIsFrozen ./gates/antipattern/...  # ok
```

Committed exactly the files `REVIEW-EXP-r4.md` named, nothing else (`ops/conductor/DIGEST-20261012.md`
left unstaged, as every round in this tree has done — pre-existing, not this tree's):

```
git add core/auth/auth.go services/export/ REPORT-EXP-b2.md
git commit   # ebb6bf169
```

No `guard-bash.sh` refusal this time — the a03 ledger row r3 landed (`798e0c388`) is what cleared it; the
same `git commit` shape that was mechanically blocked in b2 went through clean.

## Re-verified against committed `HEAD`, not just the working tree

```
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/L3.6/...
# PASS x19 (every TestG36* including sub-tests), ok  superconductor/gates/L3.6  0.225s
```

This is the one measurement `REPORT-EXP-b2.md` could only take against the dirty tree — now confirmed
against the actual committed artifact, same result.

## Standard post-commit integrity checks

```
sh scripts/citations.sh --check     # CENSUS: cited=421 resolving=416 declared=0 violations=0
sh scripts/lineage.sh --check       # files=416 json-bindings=11 violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   # ok
just tripwire                       # deterministic subset GREEN, foreground, to completion
```

## State now

Both of this tree's queued units (`Q-L2.7` → `Q-L3.6`) are built, committed, and green against committed
`HEAD`. `gates/L2.7` already has its accepted mutant pass (`REVIEW-EXP-r3.md`, `fdb58e14c`). `gates/L3.6`'s
real mutant pass is still owed — `REVIEW-EXP-r3.md`/`REVIEW-EXP-r4.md` both correctly deferred it until
`services/export/export.go` was committed (the restore mechanism needs a tracked baseline); that baseline
now exists (`ebb6bf169`). That pass is reviewer-lane work, not this round's.

## What's next (not this round)

1. **Reviewer**: `sh scripts/mutants.sh --apply-all gates/L3.6`, foreground, to completion, against
   committed `HEAD` — this tree's last owed acceptance step, per `REVIEW-EXP-r3.md`/`r4`'s own ordering.
2. Once `gates/L3.6` is accepted, both tree units are DONE and the operator's "coming home" merge
   (`ops/conductor/EXPORT-TREE.md`) is next — not this loop's.

## Holes

Carried forward unchanged from `REVIEW-EXP-r4.md` — nothing new this round:

- `H-L36-home`, `H-L36-live-mount`, `H-L36-pdfa-conformance`, `H-L36-operator-id-derivation`.
- Whether `services/export` is "done" with zero concrete `RenderFunc` ever written — unresolved,
  acceptance-reading question for the reviewer's `gates/L3.6` mutant-pass round.
- No prepared diff yet for `POST /v1/export`'s `docs/07` row — nothing in `gates/L3.6` requires it.
- `gates/L3.8` failing — confirmed out of this tree's scope (main tree's `24L38-P2`/`P3`/`D-29`); not
  re-verified this round (nothing this round touched anything near it).
- `24EXP-P1` (the ingestion-schema gap `REVIEW-EXP-r4.md` triaged) — its fix is main-tree/`24CORPUS-P1`
  work, not this tree's; not re-touched here.

## Commands I ran, in order

```
CGO_ENABLED=1 go build ./...
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L2.7/...
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.6/...
CGO_ENABLED=1 go test -tags gate -count=1 -run TestA03Ledger_TheStandingSetIsFrozen ./gates/antipattern/...
git add core/auth/auth.go services/export/ REPORT-EXP-b2.md
git commit -m "..."                                                                   # ebb6bf169
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/L3.6/...                         # PASS x19, against committed HEAD
sh scripts/citations.sh --check
sh scripts/lineage.sh --check
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/
just tripwire                                                                          # deterministic subset GREEN
```
