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
- guard-paths hook (Write · Edit · MultiEdit · NotebookEdit): frozen evidence read-only for all; constitution
  docs (00/02/03/04) operator-pen only under conductor roles; builder/prover denied `gates/**`;
  adjudicator/auditor markdown-only. The path is resolved to the file it names first (`..`, `//`, symlink,
  case-folded spelling all reach the same file).
- guard-bash hook (`pre` and `post`; replaces guard-commit, `24CONF-P1`): the six verbs below are refused in
  command position however they are wrapped (`env`, `sh -c`, `( )`, `$( )`, absolute path, `git -C . push`) but
  a command that only mentions one is free; `ollama run <model>` of a non-resident model is refused (it
  pulls); anything that moves HEAD (commit · cherry-pick · revert · merge · rebase · am · pull) is blocked
  unless `scripts/lineage.sh --check` + `just tripwire` are green; a `git commit` that would land a path the
  role may not write is refused; and after every Bash command a forbidden tracked file it changed is
  restored from HEAD. `git commit -a` with an uncommitted frozen-evidence edit in the tree is therefore
  refused — add your own paths explicitly.
- settings deny: codesign · notarytool · launchctl · pkill · ollama pull/push/rm · git push.
- `CONDUCTOR_OVERRIDE=1` is YOUR interactive bypass for surgery. conduct.sh strips it from every session it
  spawns, so an export left in your shell cannot switch the rails off for an unattended run.
- Obfuscation is the stated boundary: `python3 -c "…subprocess…"`, `eval` of a built string, an HTTP call to the
  ollama daemon get past a lexical rail. These rails stop a lane's ordinary accidents, not a session trying to
  evade them; that would be a sandbox (`gates/conductor-rails/CONTRACT.md` §6).

## Interactive use without the driver
The same lanes exist as subagents (`.claude/agents/`): in any Claude Code session, delegate a phase
("run the builder lane on the gated unit") and the runtime gives it a fresh context — the
one-phase-per-fresh-context rule enforced by the platform instead of by copy-paste.

**This substitution is NOT valid for a role-scoped write `scripts/hooks/guard-paths.sh` enforces on
`CONDUCTOR_ROLE`** (today: landing a ruling into `ops/conductor/decisions-log.md`, adjudicator-only per
`D-19`; the same limit applies to any future role-scoped path). `CONDUCTOR_ROLE` is a process environment
variable fixed at session spawn; an Agent-tool subagent inherits its parent session's environment rather
than getting one scoped to the persona it was invoked as — measured twice (`D-21`, 2026-09-23): a subagent
explicitly typed `adjudicator` still reported `CONDUCTOR_ROLE=reviewer` when its parent session was a
reviewer. For a write `guard-paths.sh` gates by role, delegate to a real `conduct.sh`-spawned process (or
the operator) — not an in-session Agent-tool subagent, however it is typed.

## When the loop says it needs you
Only two signals are real: two consecutive failed arcs (inspect `ops/conductor/logs/`), and a queue
drained to nothing but AWAITING-OPERATOR items. Everything else is the machine's to clear.

## Endgame
The Conductor drives until the remaining red is exactly docs/00's completion sentence — the operator
UAT script. Running that script is the dogfood handoff: every friction you hit files as an
OPEN-FINDINGS row, which is the same queue this pipeline consumes. Build loop and improvement loop
are one machine from that day.
