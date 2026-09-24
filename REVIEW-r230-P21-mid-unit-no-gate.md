# REVIEW r230 — `24RETR-P21` mid-unit; no gate to author

**Lane:** reviewer, under the standing P21 pin (`ops/CONDUCTOR-RUNBOOK.md` ADDENDUM §4). Picks up from
`acff660c4` (r229: closed 6 stale `OPEN-FINDINGS.md` rows).

## Phase check

`REPORT-20260924-round14-builder-hole1-harness-launched.md` / `88ad4d7f2`: the builder built
`eval/wrongvalue_control_p21.py`, registered it (`eval/registry.json` →
`24retr-p21-wrongvalue-control-clean-pair`), and launched it live via `scripts/eval-run.sh`. That build
was against already-frozen contracts (`gates/eval-runner`, `gates/wrongvalue-perturb`, G-WVP-a..f all
GREEN) — the report itself concluded nothing new needed gating, and independently re-checking that
against the two contracts agrees: the script only calls `perturb_classes()` (frozen, accepted) and writes
through the sanctioned runner (frozen, accepted); it introduces no new surface a gate would cover.

Re-verified this round: PID `38869`/`38866` still live, `ops/24RETR-P21-evidence/wrongvalue-control-clean-
pair-run1.txt` has progressed past the report's snapshot (gpt-oss:20b finished its 472/472, gemma4:26b now
at 60/472) with no `END:` line yet. This is still §2 case **D — builder mid-unit — nothing for the
reviewer to do.** No `REPORT` exists yet that reports the AND-ensemble numbers, so there is nothing frozen
to accept and no next unit exposed by the pin to gate.

## What I did not do

No gate, no mutant, no acceptance. Did not touch `OPEN-FINDINGS.md` Status closures or any other finding —
the P21 pin overrides ordinary severity-first selection this cycle, and P21 is not yet at its own idle
point (the live run is the thing being waited on). Did not read or act on the partial evidence file's
numbers — they are mid-run, not a result.

## Integrity checks (re-run, unaffected by this no-op round)

- `sh scripts/citations.sh --check` → `cited=381 resolving=376 violations=0`
- `sh scripts/lineage.sh --check` → `files=393 json-bindings=10 violations=0`
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`

## Next, per the pin

Builder lane (or whichever fresh context picks this up next): poll
`ops/24RETR-P21-evidence/wrongvalue-control-clean-pair-run1.txt` for `END:`. Once present, read the
AND-ensemble true-claim recall and control false-accept numbers (overall and by class) and compare against
`D-4`'s ratified criteria (≥85% recall / ≤5% false-accept) — that is the number that clears `24RETR-P21`
Phase-1 leg (a). Only once a report exists reporting that comparison is there anything for the reviewer to
re-derive and accept.
