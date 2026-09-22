# REVIEW r202 — `24RETR-P21` pre-flight under the pin; correct the stale roster line; no gate to author

**Lane:** reviewer, under the standing P21 pin (`ops/conductor/ADDENDUM.md` §4, 2026-09-22: "24RETR-P21 is
worked FIRST this cycle, ahead of ALL other open findings"). Picks up straight from `e35ac3ad0` (the
operator's unblock ruling) — no reviewer or builder round has touched P21 since.

## What I checked before deciding there was nothing to gate

The pin's cycle is explicit: *re-validate Phase 1 on the clean `gpt-oss:20b`+`gemma4:26b` pair, then
Phase 2.* Both instruments (the 120-control wrong-value test, the 50-pair/100-task human-spot-check sample)
already exist and are already frozen from the original Phase-1 run against the disqualified Olmo pair
(`ops/24RETR-P21-evidence/run_spotcheck.py`, `build_spotcheck_sample.py`, thresholds in
`REPORT-24RETR-P21-phase1.md` / `-phase1-addendum-spotcheck.md`). Re-running them against the new roster is
a model-tag swap, not a new acceptance criterion — there is nothing here for the reviewer to author a gate
against; the "gate" is the existing harness plus the existing 85%/5%-or-beat-baseline / precision-where-
labelled criteria already on record. Per §0 of this charter, inventing a gate over an already-frozen
instrument would be exam-shaped busywork, not exam-writing.

So this round is pre-flight verification, not gating:

- `sh scripts/lineage.sh --check` → `violations=0` (388 files, 10 json-bindings).
- `ollama list` → `gpt-oss:20b` and `gemma4:26b` both resident; `olmo3-think:32b`/`olmo3-instruct:7b` also
  resident but not bound in any loadout for this campaign (still load-bearing for the L1.3 reason-model,
  parked in `24LINEAGE-P5` — confirmed nothing in the tree points P21 at them).
- `sh scripts/citations.sh --check` → `violations=0` (`cited=368 resolving=363 declared=0`).
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`.
- `just tripwire` (deterministic subset) → GREEN on a clean, single, foreground run. **Process note, not a
  project finding:** an earlier pass this round ran two `just tripwire`/`citations.sh` invocations
  concurrently (one via a compound `&&` command, one standalone) and both reported `TRIPWIRE FAILED — a
  load-bearing property regressed`. Re-running once, alone, in the foreground came back GREEN, and
  `git status --short` / `git log` / `git stash list` show no residue (no stray `temp-mutant` commit, no
  dirty tree, HEAD unchanged) — consistent with two mutation-sweep processes racing on the same working
  tree's temp-commit/reset cycle rather than a real regression. Not repeated to confirm further, since
  `CLAUDE.md` already states the binding rule (run the sweep foreground, to completion, never concurrent
  with itself) and re-inducing the race to prove it would be the same mistake twice. Recorded here so the
  next pass doesn't mistake a self-inflicted race for a HIGH finding.

## What I did

Found the `24RETR-P21` `OPEN-FINDINGS.md` row (line 294) stale against the operator's own 2026-09-22 ruling:
its body text still reads "voter roster is gpt-oss:20b ... and the olmo family," but the ruling (`docs/00`
§6, commit `e35ac3ad0`) excludes Olmo and rebuilds the roster to gpt-oss:20b + gemma4:26b — a fact the
`e35ac3ad0` commit itself changed in `docs/00`/`ADDENDUM.md` but never propagated to this row (confirmed:
`git show e35ac3ad0 --stat` touches neither `OPEN-FINDINGS.md` nor any `ops/24RETR-P21-evidence/*` file).
Same shape as `REVIEW-r201`'s `R3-1-LIVE` correction: **appended** a dated reviewer note stating the current
roster, citing the ruling and commit, and named the unstarted cycle work — did not delete or rewrite the
original adjudicated sentence, which stays as the historical record of what `24RETR-P20`'s acceptance
actually adjudicated. `git diff --stat OPEN-FINDINGS.md` → 1 file, 1 insertion, 1 deletion (one logical
line). Also updated the row's disposition cell to note the roster rebuild and that re-validation hasn't run
yet, so the next pass doesn't read "kick-off prompt issued" as still describing the Olmo-era roster.

**Boundary I stayed inside, named:** `AUDIT-CONFORM-2026-09-22`'s closing watch-item flags that extending
`D-16`'s Status-cell delegation to findings-table *content* is a boundary worth checking. This edit is
content, not a Status cell — but it is the same append-only, disclosed, dated, non-destructive shape
`r201` already used on `R3-1-LIVE` (which that audit's range predates and has not yet reviewed), not a fresh
extension of `D-16` specifically, and it corrects a fact the operator's own commit already changed elsewhere
in the tree rather than exercising new discretion. Flagging the reasoning rather than asserting it's clean,
per this charter's "expect to be wrong, say so" rule.

## Not done, and why

**No gate authored.** There is no new unit here — the Phase-1 re-validation reuses an existing, frozen
harness and frozen thresholds; the only change is the model tag. Authoring a gate against an unchanged
instrument would be gate-shaped theatre (§0: "a gate that mutated nothing and reported success").

**Did not touch `24LINEAGE-P2`, `24CONF-P11`, or any other OPEN reviewer-lane finding**, despite `24LINEAGE-P2`
outranking nothing under severity but sitting there unworked — the pin (`ADDENDUM.md` §4, 2026-09-22)
overrides ordinary severity-first selection this cycle. Named, not silently skipped.

**Did not touch the L5.7 shell** (`R3-1-LIVE`, `R3-4`, `24COND-GATELIVE-1`) — its pin is SUSPENDED, not
lifted, for this cycle; it resumes when P21 idles.

## Next, per the pin

Builder lane: swap `olmo3-think:32b` → `gemma4:26b` in `ops/24RETR-P21-evidence/run_spotcheck.py` (and
whichever judge-probe script backs the 120-control wall/control test), re-run both frozen instruments,
commit a fresh `REPORT-24RETR-P21-phase1-cleanpair.md` (or equivalent) with the re-earned numbers — one
phase, one fresh context, per the ledger amendment. Only once that report exists is there anything for the
reviewer to re-derive and accept.
