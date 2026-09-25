# TODO — conductor-rails (`24CONF-P1`, gate `gates/conductor-rails`, REVIEW r157)

Builder memory for this unit. Read `REPORT-conductor-rails.md` for the result; this file is the state.

## Update 2026-09-25 — `24CONF-P29`/`G-RAIL-h` fixed

`scripts/hooks/guard-bash.sh`'s `cd_seen` is now fail-safe-by-default (any non-`git` verb sets it,
not an enumerated list) — see `REPORT-24CONF-P29-G-RAIL-h.md`. `gates/conductor-rails` is 24/24 green.
Mutant pass still owed at acceptance (reviewer lane). `24CONF-P28`/`G0.3v` (`scripts/mutants.sh`,
reviewer-owned) is a separate, still-open HIGH — unrelated code path, not touched here.

## State at the end of this pass (2026-09-19)

- **BUILT (hook scripts + driver):** `scripts/hooks/guard-paths.sh` (rewritten), `scripts/hooks/guard-bash.sh` (new),
  `conduct.sh` (`unset CONDUCTOR_OVERRIDE`), `ops/CONDUCTOR-RUNBOOK.md` (rails section).
- **BLOCKED — needs the operator (D-7):** `.claude/settings.json`. The harness refuses a builder `Write` to it, in any
  location. The complete file is staged at `ops/conductor/prepared-diffs/24CONF-P1-claude-settings.json`.
  **The real `go test -tags gate ./gates/conductor-rails/` is therefore still RED in the real tree** (settings unwired);
  it is 14/14 GREEN against a scratch copy that differs from the real gate only in reading the staged settings.
- **DO NOT `git rm scripts/hooks/guard-commit.sh` until the settings are applied** — the live wiring still names it;
  deleting it first makes the live commit gate exit 127 (fail-open).

## Next, in order

1. Operator applies D-7 (option 1): `cp` the prepared settings over `.claude/settings.json`; `git rm
   scripts/hooks/guard-commit.sh`; run `go test -tags gate -count=1 ./gates/conductor-rails/` (expect 14/14, ~175 s).
2. Reviewer: mutants per rail (owed at acceptance; CONTRACT §7), `--apply-all` foreground; wire the exam into
   `just tripwire` if wanted (cost ≈ 175 s — REVIEW r157 hole 8).
3. If the operator rules D-6 option (2)/(3): protect `scripts/hooks/**` and `conduct.sh` from builder/prover/
   adjudicator/auditor — that is a reviewer-authored gate + a `guard-paths.sh` change, not a builder decision.

## HOLES (parked, none blocks)

- **H1 — settings.json is not builder-writable (D-7).** See above. Also evidence against D-6's premise.
- **H2 — new untracked files in a protected zone are not deleted.** Post restores only tracked files that were clean
  when the command started; a NEW file (`cp x gates/g/new_test.go`, `sed -i.bak`, `git mv` target) stays on disk. It
  cannot reach history (the commit check refuses to land it) but it sits in the working tree and `go test` will
  compile a new `_test.go` in `gates/`. Deleting it would risk deleting output of a process that is not this session
  (`ops/24RETR-P20-evidence/` is being written by one right now). Needs an attribution mechanism to close.
- **H3 — an already-dirty forbidden file that changes again is not restored** (only clean→dirty transitions). Same
  reason: no pre-image of an uncommitted file. The commit check still refuses to land it.
- **H4 — `git commit -a` / `git add -A` now refuse while a frozen-evidence file is dirty in the tree** (today:
  `ops/24RETR-P20-evidence/judge-probe/{judge-results-olmo3-think-32b.jsonl,probe-olmo.log}`, modified by a non-lane
  process). Explicit `git add <paths>` works. Intended (CLAUDE.md: "add paths explicitly"), but it changes the
  operator's interactive habit too — the evidence rail covers every role, operator included, without
  `CONDUCTOR_OVERRIDE=1`.
- **H5 — zone check applies to `git commit` only**, not to cherry-pick/revert/merge/rebase/am/pull (those are gated on
  the two checks, which is what the contract asserts). A cherry-pick that lands a forbidden path is not refused.
- **H6 — HEAD-movers widened beyond the contract's four** to include `rebase`, `am`, `pull` (same property: HEAD does
  not advance past a red check). `--abort`/`--quit`/`--dry-run` are exempt so a stuck state can always be backed out.
- **H7 — `git reset --hard <sha>` / `git checkout <sha>` move HEAD ungated.** Not in the contract; CLAUDE.md already
  forbids them on needed files.
- **H8 — modelled deny rules split on every newline, heredoc bodies included**, so `python3 - <<EOF … pkill … EOF`
  is blocked by the exam's modelled `Bash(pkill*)` rule though guard-bash itself allows it. Real Claude Code's engine
  may or may not do the same; left, because the prefix denies are the first-line native rail.
- **H9 — `ops/conductor/logs/` (the driver's own session logs) is not exempted**, because the restore only touches
  TRACKED files and the logs are untracked. If logs are ever tracked, adjudicator/auditor (markdown-only) would have
  the driver's live log "restored" under it — exempt that path first.
- **H10 — Post restore trusts a whole-repo `git diff HEAD`.** Unmeasured cost per Bash call on a much larger repo;
  on this tree it returns promptly. A `--no-optional-locks` read can re-hash stat-stale files each call.
- **H11 — fail-closed on internal error (Pre).** A crashed/undecidable Pre hook exits 2, not 1, because 1 is
  non-blocking (fail-open). A bug in `guard-bash.sh` therefore stops every Bash call in a lane loudly instead of
  silently dropping the rails; `CONDUCTOR_OVERRIDE=1` is the operator's way out. Post fails open (it cannot block).
- **H12 — `python3 -c "$PROG"`.** The Python is inline in the `.sh` (no `.py` — A05 zoning) and read with a `while
  read` loop, because /bin/sh here is bash 3.2 and dies on backticks inside `$(cat <<'EOF' …)`.
