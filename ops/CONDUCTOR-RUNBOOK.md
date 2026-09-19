# CONDUCTOR RUNBOOK — running the autonomous build (docs/00 §6, 2026-09-19)

## Start
```sh
tmux new -s conductor 'sh conduct.sh --arcs 12 2>&1 | tee -a ops/conductor/logs/driver.log'
```
Defaults: prover every 3 arcs, auditor every 5. First live run is SCOPED: the 24RETR-P21 verifier
campaign — highest-value queue item, fully deterministic gates, and a shakedown for the adjudication
lane before the pipeline gets the whole tree.

**KNOWN AT DELEGATION (2026-09-19): `just tripwire` is RED — pre-existing, verified two commits
before the delegation landed (LIVE-mutant index marks, not a change from today). guard-commit
fail-closes on it, so ARC 1's FIRST JOB is greening the tripwire; no lane can commit until it is.
This is the gate doing its job on day zero, not a fault in the pipeline.**

## Stop / revoke
```sh
touch ops/conductor/STOP          # halts before the next arc — revocation is one touch
```
Full revocation of the delegation itself is an operator word plus a docs/00 §6 row; the labels make
every delegated decision findable for reopening.

## Your daily read (asynchronous audit replaces synchronous approval)
1. `ops/conductor/DIGEST-<date>.md` — arcs, roles, exits, commits. Silence past this line is consent.
2. `ops/conductor/AWAITING-OPERATOR.md` — the parked reserved-set items; the only queue that needs you.
3. Latest `AUDIT-CONFORM-*.md` — the cold pass over the pipeline, adjudicator included.
Reopen anything by word: any `delegated` ruling, closure, or acceptance is provisional against it.

## The rails (fire inside every Claude Code session, driver or not)
- guard-paths hook: frozen evidence read-only for all; constitution docs (00/02/03/04) operator-pen
  only under conductor roles; builder/prover denied `gates/**`; adjudicator/auditor markdown-only.
- guard-commit hook: `git commit` blocked unless `just tripwire` + `scripts/lineage.sh --check` green.
- settings deny: codesign · notarytool · launchctl · pkill · ollama pull/push/rm · git push.
- `CONDUCTOR_OVERRIDE=1` is YOUR interactive bypass for surgery. conduct.sh never sets it.

## Interactive use without the driver
The same lanes exist as subagents (`.claude/agents/`): in any Claude Code session, delegate a phase
("run the builder lane on the gated unit") and the runtime gives it a fresh context — the
one-phase-per-fresh-context rule enforced by the platform instead of by copy-paste.

## When the loop says it needs you
Only two signals are real: two consecutive failed arcs (inspect `ops/conductor/logs/`), and a queue
drained to nothing but AWAITING-OPERATOR items. Everything else is the machine's to clear.

## Endgame
The Conductor drives until the remaining red is exactly docs/00's completion sentence — the operator
UAT script. Running that script is the dogfood handoff: every friction you hit files as an
OPEN-FINDINGS row, which is the same queue this pipeline consumes. Build loop and improvement loop
are one machine from that day.
