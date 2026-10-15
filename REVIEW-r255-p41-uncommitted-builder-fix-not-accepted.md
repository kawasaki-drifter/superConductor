# REVIEW r255 — `24GROUND-P41` / `gates/grounding-backend-parity` (`G-BKP`): builder fix found, verified, NOT accepted this round

## Phase

§2(D) — the builder is mid-unit. No gate added, no mutant added, no acceptance. This round found real
builder-lane progress and verified it mechanically; it records that verification rather than inventing
reviewer work on top of it.

## What was found at round start

`git status --short` showed the working tree dirty, uncommitted, no new `TODO-*`/`REPORT-*` file:

```
 M api/grounding/support.go
 M ops/conductor/DIGEST-20261011.md
```

The `support.go` diff hoists `frameGuard`/`adjunctGuard` (sentenceBacksClaim's own conditions (4)/(5)/(6),
minus the TEMPORAL RESTRICTION operator class, named and excluded with its own doc comment) into
`sentenceBacks`/`sentenceScore`'s backend-independent call position, alongside `numericGuard`/`denialGuard`/
`redactionGuard` — exactly the fix shape `CONTRACT.md` §1's own remedy (a) and `OPEN-FINDINGS` `24GROUND-P41`'s
"Fix (a property, not code)" paragraph describe. This is builder-lane work product, not mine — I did not
write it, and did not commit it (reviewer lane does not author or land product code, `docs/03` §0/§6; a
scan of every `REVIEWER`-authored commit in this repo's history touches only `gates/`, `REVIEW-*.md`,
`OPEN-FINDINGS.md`, `DECISIONS-*.md`, or shared loop infrastructure — never `api/`, `cmd/`, `services/`).

## Mechanical verification performed (read-only, nothing committed)

1. `CGO_ENABLED=1 go build ./...` — clean.
2. `CGO_ENABLED=1 go test -tags gate -count=1 -run TestGroundingBackendParity -v ./gates/grounding-backend-parity/`
   — **both arms PASS** against the dirty tree: `G-BKP-lex` (26/26, unchanged) and, for the first time,
   `G-BKP-real` (26/26 — the 11 refuse-rows that were admitted under the real backend at `r254`'s own
   measurement now refuse; all 15 admit-rows still admit, so this is not "refuse everything" moving the
   defect instead of fixing it, which is exactly the failure mode `CONTRACT.md` §3's closing paragraph
   warns against).
3. Full regression sweep, same dirty tree: `./gates/grounding-support/...` (green), `./gates/L3.8/...`
   (green, 144s, real entailer), `./gates/grounding-projection/...` and `./gates/grounding-frame-class/...`
   — `G-PRJ-w/a/d` and `G-FRC-w` still fail/INCONCLUSIVE, but identically to the pre-existing,
   already-ruled `D-30` servedOnly collision (`24CONF-P34`/`P35`) — not a new regression from this diff;
   `servedOnly` is untouched by it. No other unit's gates were affected.

So the fix works and introduces no measured regression. That is as far as this round goes.

## Why this is NOT an acceptance round

`docs/03-METHOD.md`'s acceptance protocol is a mutant pass against **frozen** code — code that exists on
`HEAD`, not a draft sitting dirty in a worktree that could still be reset, amended, or lost. At the actual
committed `HEAD` (`da773a052`), `G-BKP-real` is still RED, exactly as `r254` recorded. Writing mutants
against an uncommitted diff would certify a state nothing guarantees will still exist next round, and
would blur the one property this whole regime runs on: each lane commits its own work before the next
lane acts on it. The builder round that produced this diff (per `ops/conductor/DIGEST-20261011.md`'s own
`04:34 | 8 | builder | 0 | none [dirty:1]` line) ended without committing and without a `REPORT-*.md` —
that is a builder-lane hole, not something for the reviewer to paper over by committing product code
under its own name.

## What happens next

Builder lane: commit this fix (attributed, with its own `REPORT-*.md` naming any holes — in particular,
`CONTRACT.md` §5's two named residuals, the served-wire half and the conditions-(1)-(3) isolation question,
are explicitly NOT required by this fix and should be addressed or re-deferred there, not silently folded
in). Once committed, the mutant pass for `G-BKP` is owed at acceptance — not written this round, per
`docs/03` §3 ("Now, and only now, you may read the implementation" — reading happened at `r254`, before any
fix existed; the mutants still don't exist and shouldn't yet, since there is nothing frozen to write them
against).

`OPEN-FINDINGS.md`'s `24GROUND-P41` row is unchanged — its own text already says "Builder-lane work... is
next; the mutant pass is owed at acceptance, not now," which remains exactly true.

## Builder, credited

Whoever ran this — the hoist is clean, reuses `contentTokens` once across both guards the way `adjunctGuard`
documents, carves out the TEMPORAL RESTRICTION ambiguity with a named, measured reason instead of either
ignoring it or silently red-ing the accepted `G-DNW` gate, and the regression sweep above confirms it
costs nothing elsewhere. Land it.
