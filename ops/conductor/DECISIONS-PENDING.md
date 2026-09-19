# DECISIONS-PENDING — questions filed by conductor lanes, cleared by the adjudicator

Form per item (under OPEN): `### D-<n> — <question>` · **Options:** · **Recommendation:** · **Proposer:** role, date.
Proposer never equals decider. Reserved-set items still get filed here; the adjudicator PARKS them.

## OPEN

(D-4 and D-5 parked to AWAITING-OPERATOR.md 2026-09-19, see DECISIONS-LOG.md)

(D-3 ruled 2026-09-19, see DECISIONS-LOG.md)

### D-6 — Must the conductor's rails protect THEMSELVES from the roles they bind?
`gates/conductor-rails` (`24CONF-P1`, r157) holds the rails' *behaviour*. It cannot hold their *existence*: the files
that ARE the rails (`.claude/settings.json`, `scripts/hooks/*.sh`, `conduct.sh`) are writable by the builder and prover
today — `guard-paths.sh` protects only `gates/**` (builder/prover), `docs/00|02|03|04` and `ops/*-evidence/`. A builder
that adds `exit 0` to `guard-paths.sh`, or `Bash(*)` to the allow list, disables every rail for every later session,
and no gate notices except the ones this unit adds after the fact. The builder MUST edit the hooks to green
`24CONF-P1` at all, so blanket protection would deadlock this unit; protecting them from every role except the
operator only after it is built is a different rail from any `docs/00` §6 names.
**Options:** (1) leave writable; the exam (`gates/conductor-rails`, run in `just tripwire` and on the commit hook) is the
tamper-evidence — a weakened rail reds it. (2) Add `.claude/settings.json`, `scripts/hooks/**`, `conduct.sh` to the
paths denied to builder/prover/adjudicator/auditor (reviewer keeps them, as it owns the exam) — but the builder cannot
then green `24CONF-P1`, so the reviewer lane (or the operator) would author the hook fix. (3) As (1) now, and adopt (2)
once `24CONF-P1` is accepted.
**Recommendation:** (3). `docs/00` §6 says the dual hand "becomes structure, not discipline"; a rail the guarded role can
edit is discipline one level up. But it is a new rail, not a stated one, and it changes who may write hook code, so the
first step is the exam (option 1) and the tightening follows acceptance. Not reserved-set: no §3 invariant, no
constitution doc, no distribution act — the adjudicator can rule it.
**Proposer:** reviewer, 2026-09-19 (r157).

### D-7 — Who applies the `.claude/settings.json` half of `24CONF-P1`, given a builder session cannot write it?
`24CONF-P1`'s fix is two halves: the hook scripts (`scripts/hooks/guard-paths.sh`, new `guard-bash.sh`) and the wiring
in `.claude/settings.json` (a `NotebookEdit` matcher; the Bash hook repointed at `guard-bash.sh`; a `PostToolUse` Bash
group; hook commands anchored on `$CLAUDE_PROJECT_DIR` — a session that has `cd`'d fails `sh scripts/hooks/…` with 127,
which Claude Code treats as NON-blocking, so today every rail is off after any `cd`; `"timeout": 1800` on the commit
gate — the default is 60 s and a tripwire longer than that fails open; `Bash(*notarytool*)` narrowed to `xcrun
notarytool*`/`notarytool*` so a `grep notarytool` is not denied). **The harness refused the builder's `Write` to
`.claude/settings.json`** ("requested permissions … but you haven't granted it"), and `.claude/` is refused in any
location, including a scratch copy — so the unit cannot go green in the real tree until someone with that permission
applies the file. The builder did not route around the refusal (no Bash `cp`/`sed`/`python3` write to that path).
The complete, tested file is staged at `ops/conductor/prepared-diffs/24CONF-P1-claude-settings.json`; the same JSON drove
all 14 `gates/conductor-rails` tests green in a scratch copy (see `REPORT-conductor-rails.md`).
Consequence until applied: the live wiring still names `guard-commit.sh` (kept in place, unchanged) and the old
`Write|Edit|MultiEdit` matcher; the upgraded `guard-paths.sh` is already live for those three tools and is compatible.
**Options:** (1) Operator applies it: `cp ops/conductor/prepared-diffs/24CONF-P1-claude-settings.json
.claude/settings.json`, then `git rm scripts/hooks/guard-commit.sh` (superseded; deleting it before the wiring changes
would make the live commit gate exit 127 = fail-open), run `go test -tags gate ./gates/conductor-rails/`. (2) Grant the
builder lane a scoped write permission to `.claude/settings.json` for this unit only, then revoke. (3) Reviewer applies
it at acceptance (it owns the exam; same permission problem unless the operator grants it).
**Recommendation:** (1). It is one file, the operator is the only party the platform permits, and it is exactly the
tamper-evidence D-6 wants: a settings change the operator makes on purpose. Also **evidence for D-6**: the premise that
`.claude/settings.json` is "writable by the builder" is false on this platform — the harness protects it — so D-6's
option (1) already holds for that one file and only `scripts/hooks/**` and `conduct.sh` are actually exposed. Not
reserved-set: no §3 invariant, no constitution doc, no distribution act.
**Proposer:** builder, 2026-09-19 (24CONF-P1).
