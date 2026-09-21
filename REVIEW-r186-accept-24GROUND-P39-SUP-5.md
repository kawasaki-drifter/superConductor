# REVIEW-r186 — ACCEPTANCE, `gates/grounding-support` (`SUP-5`, `24GROUND-P39`)

## Phase

`REVIEW-r184` (`9ff425a31`) authored `CONTRACT.md` §14-16 and `G-SUP-v/w/x/y/z` BEFORE the fix existed
(`§2A` of this file's own protocol). `REVIEW-r185` found a matching candidate fix already sitting
uncommitted in the working tree, verified it on its merits, and left it for the builder to finish rather
than committing it itself (reviewer never writes product code). The builder's `b58bdc30a`
(`REPORT-24GROUND-P39-SUP-5-builder.md`) committed that exact fix — `admitsBlockRelocation`'s `rest` half
now needs the same `>= 2` token floor `block` already had (`api/grounding/support.go:3200`) — and reports
all 28 `gates/grounding-support` rows PASS. That is phase A (§2 of this role's prompt): gates green, unit's
`mutants/` directory had no mutant for `v/w/x` yet. This round is that mutant pass.

## What I did

Read only `admitsBlockRelocation` (`support.go:3189-3206`) — the ONE function `CONTRACT.md` §16 names as
owing a mutant, already frozen and green; nothing else in the unit was read, per §3's rule that reading is
permitted only once gates are frozen and green.

Wrote `gates/grounding-support/mutants/g-sup-vwx-drop-rest-floor.sh` + `.gate`, matching §16's own
prescription exactly: revert the `len(rest) >= 2 &&` floor the fix imposes, restoring the pre-fix
unbounded-`rest` `containsRun` call. The mutant's own header states, and its `set -eu` preconditions
enforce, the same three-way discrimination §16 names as owed:

- `G-SUP-v/w/x` must independently go RED again (the dangling-token fabrication is re-admitted)
- `G-SUP-y/z` (regression floors) must independently stay admitting (`true`) against the fix AS SHIPPED
- `G-SUP-i/j` (`SUP-2`'s frozen genuine-relocation admits) must independently stay admitting

## `--apply-all` result, verbatim

```
sh scripts/mutants.sh --apply-all gates/grounding-support
  g-sup-d-drop-order-adjacency.sh: RED  (gate TestGSUP_ChunkMustActuallyBackTheClaim caught it, -tags 'gate'; GREEN before the mutation)
  g-sup-ij-drop-block-relocation.sh: RED  (gate TestGSUP_ChunkMustActuallyBackTheClaim caught it, -tags 'gate'; GREEN before the mutation)
  g-sup-lmn-drop-and-clause-axis.sh: RED  (gate TestGSUP_ChunkMustActuallyBackTheClaim caught it, -tags 'gate'; GREEN before the mutation)
  g-sup-qrs-drop-and-clause-partial-threshold.sh: RED  (gate TestGSUP_ChunkMustActuallyBackTheClaim caught it, -tags 'gate'; GREEN before the mutation)
  g-sup-veto-admits-everything.sh: RED  (gate TestGSUP_ChunkMustActuallyBackTheClaim caught it, -tags 'gate'; GREEN before the mutation)
  g-sup-vwx-drop-rest-floor.sh: RED  (gate TestGSUP_ChunkMustActuallyBackTheClaim caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

All six mutants in the unit — the five pre-existing (`SUP-1..4`, `veto-admits-everything`) plus the new
`SUP-5` one — RED their gate under mutation and GREEN before it. Working tree confirmed clean after the
sweep (`git status --short`: only the two new mutant files, no residue, no stray restore failure).

## Integrity checks

```
sh scripts/citations.sh --check                                         # violations=0
sh scripts/lineage.sh --check                                           # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/      # PASS
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/grounding-support/ # 28/28 PASS, all named cases logged
```

## `SUP-5` — DONE

`gates/grounding-support` now carries five accepted amendments (`SUP-1..5`) with a certifying mutant each,
all frozen, all independently verified this round via `--apply-all`. `24GROUND-P39` (HIGH) is closed on the
gate side; Status column update is Dave's, not mine.

## The builder's HOLES

- **`24CONF-P17` (MED)** — the builder's report correctly declines to expand scope into it, deferring to
  `REVIEW-r185`'s own routing (ungateable as a `gates/<unit>`: targets an unexported helper in a non-gate
  `_test.go` probe file, unreachable from `gates/`, dormant in production). No new information this round
  changes that routing — it is direct builder work against the probe file, not reviewer-lane gate work.
  Nothing further owed here.
- No stub, no `Built: false` — confirmed; `admitsBlockRelocation` is the only touched function, signature
  unchanged, matching `CONTRACT.md` §14's rule and §15's table exactly.

## What the builder was right about

The isolation run in `REPORT-24GROUND-P39-SUP-5-builder.md` — reverting the one-line fix by hand (not
`git checkout`, correctly avoiding the destructive-ops rule against a working tree that predates this
round's own edits) and re-running `TestP17Cost...` to show the pre-fix state already failed with 65
unexplained spans, not 3 — is exactly the isolation discipline this role asks of ITS OWN mutants (§3: "a
mutant must delete the thing the gate guards, not something adjacent"). The builder applied the same
standard to its own diagnostic claim before making it. Worth naming: that is the right instinct and this
round's mutant borrows the same isolation shape (revert one condition, prove the OTHER conditions are
unmoved) rather than asserting it from reading the diff.

## Next actionable

Per `REVIEW-r185`, `24CONF-P17` (MED) is the only remaining open reviewer-lane item on this thread, already
routed as builder work (no gate owed). No other unit is mid-build; nothing else queued ahead of it in
`BUILD-QUEUE.md`. No HIGH finding is sitting unworked — the severity-first rule (conductor addendum §4) is
satisfied: the one HIGH that was actionable (`24GROUND-P39`) is what this round closed.
