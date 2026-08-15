#!/usr/bin/env bash
# drive.sh — nobody is in this loop.
#
# Alternates two claude sessions: the reviewer writes the exam, the builder sits it.
# Neither invokes the other. This shell has no opinions, which is the point: it is what
# keeps "the builder never lands the exam" true without a human holding the pen.
#
#   docs/03-METHOD.md is the protocol. This script only sequences it.
#
# Usage:  ./drive.sh            run until HEAD leaves main, or a hard stop
#         ./drive.sh 1          one round, then exit (watch it first)
set -uo pipefail
cd "$(dirname "$0")"

ROUNDS="${1:-0}"   # 0 = forever

# 2026-08-02: the loop is RETIRED to SCHEDULED-ONLY (docs/03 §7). It no longer runs forever or
# unattended. A bounded round count is now REQUIRED and capped; `0`/forever is refused. To run a
# scheduled falsification burst: ./drive.sh <N>  (N in 1..12). Override only with eyes open:
# SC_ALLOW_FOREVER=1 restores the old behaviour and is deliberately awkward.
if [ "${SC_ALLOW_FOREVER:-0}" != "1" ]; then
  if [ "$ROUNDS" -eq 0 ] || [ "$ROUNDS" -gt 12 ]; then
    echo "drive: loop is scheduled-only (docs/03 §7). Pass a bounded round count 1..12, e.g. ./drive.sh 6." >&2
    echo "drive: refusing forever/unbounded run. (SC_ALLOW_FOREVER=1 overrides, intentionally awkward.)" >&2
    exit 3
  fi
fi

# 24RUN-P10: the operator's run log lives OUTSIDE the repo, beyond the reach of any
# snapshot/restore of untracked files. On 2026-07-30 11:55 a restore resurrected a stale
# copy of the tee'd log over the live path, severing tee's inode — the loop ran correctly
# for ~26h while every on-path read of the log showed a fossil frozen mid-round-7. The
# operator's observation channel must not be an untracked file inside the tree the
# machinery snapshots. drive.sh now owns its log; an external `| tee` is redundant.
SC_LOGDIR="${SC_LOGDIR:-$HOME/logs/superconductor}"
mkdir -p "$SC_LOGDIR"
SC_LOG="$SC_LOGDIR/drive-$(date +%Y%m%d-%H%M).log"
exec > >(tee -a "$SC_LOG") 2>&1
echo "drive: logging to $SC_LOG (24RUN-P10 — outside the repo, beyond snapshot reach)"
n=0

# Convergence stop. A round that lands NO source (only docs / review logs / reports) is idle:
# the frontier did not move. CONVERGE_AFTER consecutive idle rounds is a fixed point — the loop
# has proven it cannot advance without an EXTERNAL decision (a docs/ spec change or hardware).
# Without this, drive.sh re-derived the same block ~25 times after the frontier drained, at full
# model cost per round. Tune with CONVERGE_AFTER=1 for an eager stop, or a larger K to be sure.
CONVERGE_AFTER="${CONVERGE_AFTER:-2}"

# --- run_agent: an agent that never ran is NOT an idle round -------------------------
#
# [MEASURED 2026-07-23] Both roles printed "You've hit your session limit · resets 11pm"
# and produced nothing. The loop counted that as a round that "landed no source", hit
# CONVERGE_AFTER, and announced "CONVERGED — the frontier is a fixed point." It was not a
# fixed point; it was an outage. The convergence check reads a PROXY (did source change?)
# for an EFFECT (did an agent consider the work and find none) — and the two come apart
# exactly when the agent does not run. That is antipattern #1 in docs/04, in the driver
# that enforces the rest.
#
# So: a failed or refused session ABORTS (exit 2). It never feeds the idle counter.
run_agent() {
  _prompt="$1"; _label="$2"; _log="$(mktemp -t drive-agent)"
  cat "$_prompt" | claude -p --model sonnet --dangerously-skip-permissions 2>&1 | tee "$_log"
  _rc="${PIPESTATUS[1]}"

  if [ "$_rc" -ne 0 ]; then
    echo "drive: $_label session exited $_rc — ABORTING (this is not an idle round)." >&2
    rm -f "$_log"; exit 2
  fi
  # Usage/session refusals exit 0 with a one-line notice, so exit code alone is not enough.
  if grep -qiE "hit your (session|usage) limit|usage limit reached|rate limit" "$_log"; then
    echo "drive: $_label hit a usage/session limit and did not run — ABORTING." >&2
    echo "       This is an outage, not convergence. Re-run after the limit resets." >&2
    rm -f "$_log"; exit 2
  fi
  # A silent session is a failed session: every real pass writes SOMETHING.
  if [ ! -s "$_log" ]; then
    echo "drive: $_label produced no output at all — ABORTING (silent failure, not idle)." >&2
    rm -f "$_log"; exit 2
  fi
  rm -f "$_log"
}


idle=0

# --- the exam-protection rule: ONE implementation, asked three times -----------------
#
# OPEN-FINDINGS 24EXAM-P1. This driver decided "does this path set touch gates/" in three separate
# places, each with its own `grep '^gates/'` over a git RENDERING — and git ESCAPES that rendering.
# So a FILENAME decided whether the exam was protected. MEASURED at 7d3c9544: a builder landing
# `gates/D0/café_test.go` walked straight past the guard below, and the round that landed it was
# additionally classified "landed no source".
#
# The comparison is therefore not re-derived here. scripts/check-gates-protected.sh owns it — its
# header records why, and why -z rather than a wider grep — and this asks it.
#
# 24EXAM-P2 — and the PROVER's other prohibition, "may not write code", is asked through the same
# helper (`gates_touched --code`), because it was the same defect: the same rendering, the same
# blindness to `??`, eleven lines below the half that had just been fixed. The helper's NAME is the
# gates/ half's and is deliberately left that way — three certified mutants anchor on it, and
# renaming a gated function rots its mutants for a caption.
#
# Exit 1 = the set is in the asker's forbidden zone (return 0, "yes"). Exit 0 = it is not (return 1).
# ANYTHING ELSE IS THE RULE FAILING TO ANSWER, and is never read as "no": a guard that cannot run is
# not a guard, and the quiet version of that is the one this project keeps paying for.
gates_touched() {
  gates_touched_out="$(sh scripts/check-gates-protected.sh "$@" 2>&1)"
  _gt_rc=$?
  case "$_gt_rc" in
    0) return 1 ;;
    1) return 0 ;;
    *)
      echo "drive: the docs/03 §2 lane rule could not answer (exit $_gt_rc) for: $*" >&2
      printf '%s\n' "$gates_touched_out" >&2
      echo "       Refusing to guess. Stopping." >&2
      exit 1
      ;;
  esac
}

# Round 1 died here: PROMPT-BUILD.md did not exist, `cat` failed, claude errored on empty
# stdin, and the loop sailed on. `set -uo pipefail` does not catch a failing `cat` in a pipe.
# A driver that silently runs a no-op builder forever is a fake control (docs/03-METHOD.md).
for f in PROMPT-REVIEW.md PROMPT-BUILD.md; do
  [ -r "$f" ] || { echo "drive: $f missing or unreadable — refusing to start." >&2; exit 1; }
done

# The lock has bitten this repo three times, once walking a branch back five commits.
# It is left behind by a crashed or sandboxed git. Clear it deliberately, never silently:
# if a REAL git process is running, we want to know rather than race it.
clear_stale_lock() {
  [ -f .git/index.lock ] || return 0
  if pgrep -x git >/dev/null 2>&1; then
    echo "drive: a git process is running and .git/index.lock exists — refusing to race it." >&2
    exit 1
  fi
  echo "drive: clearing stale .git/index.lock"
  rm -f .git/index.lock
}

# Land a role's work, and if the residue guard (scripts/git-hooks/pre-commit, 24EXAM-P1) REFUSES the
# commit — a role stranded an interrupted exam's temp-mutant this round and this commit would bury it —
# STOP IMMEDIATELY with a pointed message, rather than letting the next round-start check surface it a
# round later. A commit that fails for any OTHER reason is also a stop: an uncommitted role result is
# not a state to continue from. The exam machinery's own temp-commits use --no-verify and never reach
# the hook, so this only ever fires on honest work landing on a residue.
drive_commit() {
  dc_msg="$1"
  if git commit -q -m "${dc_msg}"; then
    return 0
  fi
  # The commit failed. If it was the residue guard, its listing is already ABOVE (the hook printed it
  # when git commit ran). Detect quietly and add drive-level framing; do not re-dump the listing.
  echo "" >&2
  if ! sh scripts/mutants.sh --exam-residue >/dev/null 2>&1; then
    echo "drive: STOPPING — the residue guard (24EXAM-P1) refused to land \"${dc_msg}\"." >&2
    echo "       A role stranded an interrupted exam's temp-mutant this round; this commit would have" >&2
    echo "       BURIED it under an honest message with a clean git status. The strand is unburied and" >&2
    echo "       repairable — see the guard's listing above for the sha, then:" >&2
    echo "         git show <sha>; restore the file to pre-mutation; git commit --no-verify" >&2
    echo "         sh scripts/mutants.sh --exam-clear --dismiss <sha>" >&2
  else
    echo "drive: STOPPING — git commit failed while landing \"${dc_msg}\" for a reason OTHER than the" >&2
    echo "       residue guard (--exam-residue is clean). An uncommitted role result is not a state to" >&2
    echo "       continue from." >&2
  fi
  exit 1
}

# 24EXAM-P1 enforcement — make the residue check RUN, not be remembered. scripts/git-hooks/pre-commit
# runs --exam-residue on every HONEST commit and refuses to bury a residue; the mutant machinery's own
# temp-commits use --no-verify and bypass it, and a deliberate repair does the same. core.hooksPath is
# per-clone config, so set it here every run — idempotent, and it makes a fresh clone safe too.
if [ "$(git config --get core.hooksPath)" != "scripts/git-hooks" ]; then
  git config core.hooksPath scripts/git-hooks
  echo "drive: installed the exam-residue commit guard (core.hooksPath -> scripts/git-hooks)"
fi

while :; do
  n=$((n + 1))
  [ "$ROUNDS" -ne 0 ] && [ "$n" -gt "$ROUNDS" ] && { echo "drive: $ROUNDS round(s) done."; exit 0; }

  branch="$(git symbolic-ref --short HEAD)"
  if [ "$branch" != "main" ]; then
    echo "drive: HEAD left main ($branch). Stopping — something happened that nobody understands yet." >&2
    exit 1
  fi

  # 24RUN-P11 — the guard above with its question asked one level finer. A mutant commit on main is
  # still on main. scripts/mutants.sh commits the mutation (`temp-mutant <name>`, --no-verify) and
  # resets afterwards; anything between the two — ^C, a CI timeout, two runs racing — leaves a commit
  # AUTHORED TO MAKE A GATE RED as HEAD, with a CLEAN worktree. 24RUN-P3's recorded mitigation
  # ("check `git status` after any interrupted pass") names the one channel that cannot see it. It
  # happened here on 2026-07-31. Whatever this round produced would land ON TOP of that mutation,
  # under an honest message, and the reflog would be the only place it survived.
  residue_out="$(sh scripts/mutants.sh --exam-residue 2>&1)"
  residue_rc=$?
  if [ "$residue_rc" -eq 1 ]; then
    echo "drive: HEAD IS AN INTERRUPTED EXAM'S RESIDUE — refusing to start a round on it." >&2
    printf '%s\n' "$residue_out" >&2
    echo "       The mutation is in HEAD, not in the worktree, so \`git status\` is clean and says" >&2
    echo "       nothing. Repair it deliberately before resuming." >&2
    exit 1
  elif [ "$residue_rc" -ne 0 ]; then
    # Fail OPEN for ABSENCE, and loudly. A runner that cannot answer is a broken repository, not a
    # residue — and a driver that refuses to start over a tooling error is the defect recorded at the
    # builder guard below, which fired on round 1, falsely, unconditionally.
    echo "drive: WARNING — \`mutants.sh --exam-residue\` answered $residue_rc, so NOTHING checked" >&2
    echo "       whether HEAD is a temp-mutant commit (24RUN-P11). Continuing." >&2
    printf '%s\n' "$residue_out" >&2
  fi

  # HEAD before either role runs — the baseline for the idle/convergence check at round end.
  round_start="$(git rev-parse HEAD)"

  echo "=== round $n · REVIEWER ==============================================="
  clear_stale_lock
  run_agent PROMPT-REVIEW.md "reviewer"

  # The shell lands the exam. Not the builder (it must never), not the reviewer
  # (it cannot commit reliably). A thing with no opinions does it.
  clear_stale_lock
  git add gates/ REVIEW-*.md 2>/dev/null
  if ! git diff --cached --quiet; then
    drive_commit "gates: reviewer pass (round $n)"
    echo "drive: landed the reviewer's gates"
  else
    echo "drive: reviewer added nothing — see REVIEW-*.md"
  fi

  echo "=== round $n · BUILDER ==============================================="
  clear_stale_lock

  # Record HEAD so the guard below can observe what the BUILDER did, rather than
  # a proxy for it. See the comment on that guard.
  before="$(git rev-parse HEAD)"

  run_agent PROMPT-BUILD.md "builder"

  # The builder commits its own work. If it ever lands a gates/ path, that is the one
  # failure this whole arrangement exists to prevent — stop, loudly.
  #
  # THE FIRST VERSION OF THIS GUARD WAS A PROXY AND IT FIRED ON ROUND 1, FALSELY.
  # It asked "did the LAST COMMIT touch gates/" — but the last commit is the one the SHELL
  # itself just made three lines above, landing the reviewer's gates. So it accused the
  # builder of the shell's own act, every round, unconditionally.
  #
  # That is the same defect as an import check over a stringly-typed dependency, a regex over
  # registration, and a path rule defeated by a directory named `gate/`: MEASURING SOMETHING
  # NEAR THE EFFECT INSTEAD OF THE EFFECT. The effect is "commits authored by the builder
  # touched gates/", so that is what this now observes.
  #
  # AND THE COMPARISON IS NOT MADE HERE. It was, with `grep '^gates/'` over git's rendering of the
  # diff, and that is the fourth proxy this one rule has been defeated by: an escaping filename
  # leaves the prefix off column zero and the guard reads the commit as ordinary work. See
  # gates_touched above and 24EXAM-P1.
  after="$(git rev-parse HEAD)"
  if [ "$before" != "$after" ] && gates_touched --range "$before" "$after"; then
    echo "drive: THE BUILDER LANDED A gates/ PATH between $before and $after. Stopping." >&2
    printf '%s\n' "$gates_touched_out" >&2
    exit 1
  fi

  # === PROVER — the out-of-loop falsifier (docs/03 §4 convergence requires it idle) ===============
  # The reviewer and builder try to make GREEN; the prover tries to prove GREEN is a lie. Every
  # substantive defect this project produced was found by an out-of-loop pass measuring an effect a
  # gate only asserted — that role is now IN the loop, not a human interrupt. It writes findings
  # (OPEN-FINDINGS.md + AUDIT-*.md), never code and never gates/.
  echo "=== round $n · PROVER ==============================================="
  clear_stale_lock
  prove_before="$(git rev-parse HEAD)"
  findings_before="$(git rev-parse HEAD:OPEN-FINDINGS.md 2>/dev/null || echo none)"
  # 24EXAM-P5 part 3: was code/gates ALREADY dirty BEFORE the prover ran? The guards below use this to
  # tell "the prover wrote code" (its own violation) from "the tree was dirty at round start" — an
  # un-restored exam mutant or a strand — which is a REPAIR, not a prover fault. The round-start
  # --exam-residue guard already halts on MARKER-carrying worktree residue; this names the marker-less
  # dirty-code case instead of accusing the one role that demonstrably did not cause it (the 24EXAM-P5
  # misdiagnosis: `core/` dirty at round start, the prover blamed, the investigation ended wrong).
  if gates_touched;        then prove_gates_dirty_before=1; else prove_gates_dirty_before=0; fi
  if gates_touched --code; then prove_code_dirty_before=1;  else prove_code_dirty_before=0;  fi
  run_agent PROMPT-PROVE.md "prover"

  # The shell lands the prover's findings — like the reviewer, it appends and cannot commit reliably.
  # It may touch ONLY findings/audit artefacts; a prover that lands code or gates/ is the same
  # violation as a builder landing gates/, and stops the loop loudly.
  clear_stale_lock
  # The gates/ half asks the rule, in WORKTREE mode — staged, unstaged AND untracked. The old test
  # was `^\s*[AM] +…`, which is blind twice: to the rendering (as everywhere else), and to `??`.
  # MEASURED at 7d3c9544: a prover that writes gates/D0/plain_test.go — plain ASCII — and simply
  # does not stage it walks past, and the NEXT round's `git add gates/` three stages up lands it as
  # the REVIEWER's own work. Fixing the comparison does not fix that; the question was wrong too.
  if gates_touched; then
    if [ "${prove_gates_dirty_before}" -eq 1 ]; then
      echo "drive: gates/ OR code WAS ALREADY DIRTY BEFORE THE PROVER RAN this round — this is NOT the" >&2
      echo "       prover's doing (24EXAM-P5). Most likely an un-restored exam mutant or a builder strand," >&2
      echo "       carried into the prover stage. Run \`sh scripts/mutants.sh --exam-residue\`: if it names a" >&2
      echo "       worktree mutant, restore it (\`git checkout -- <file>\`); otherwise inspect the paths" >&2
      echo "       below. Stopping to REPAIR, not to accuse the prover." >&2
    else
      echo "drive: THE PROVER TOUCHED CODE OR gates/. It may only write findings. Stopping." >&2
    fi
    printf '%s\n' "$gates_touched_out" >&2
    echo "       (this is the working tree at the prover stage; the builder's own commits are" >&2
    echo "        checked separately, above)" >&2
    exit 1
  fi
  # 24EXAM-P2 — the code half now asks the SAME question the gates/ half asks, of the same rule.
  # It used to ask `^\s*[AM] +(core/|services/|api/|cmd/|ingestion/)` over git's rendering, which is
  # word for word the question the comment eleven lines above says was wrong: blind to the rendering,
  # and blind to `??`. MEASURED at 4be26bf8 — an unstaged core/probe/leak.go walked straight past, and
  # the NEXT round's `git add` lands the prover's code as somebody else's work.
  #
  # The five prefixes did not change; only what asks about them. The capture-rather-than-`grep -q`
  # note that used to live here has moved WITH the comparison, into the rule: under `set -o pipefail`
  # a `-q` that exits on the first match can SIGPIPE the producer and the pipeline's status then reads
  # as NO MATCH — a guard that silently declines to fire.
  if gates_touched --code; then
    if [ "${prove_code_dirty_before}" -eq 1 ]; then
      echo "drive: CODE WAS ALREADY DIRTY BEFORE THE PROVER RAN this round — this is NOT the prover's" >&2
      echo "       doing (24EXAM-P5). Most likely an un-restored exam mutant carried into the prover stage." >&2
      echo "       Run \`sh scripts/mutants.sh --exam-residue\`: if it names a worktree mutant, restore it" >&2
      echo "       (\`git checkout -- <file>\`). Stopping to REPAIR, not to accuse the prover." >&2
    else
      echo "drive: THE PROVER TOUCHED CODE OR gates/. It may only write findings. Stopping." >&2
    fi
    printf '%s\n' "$gates_touched_out" >&2
    exit 1
  fi
  git add OPEN-FINDINGS.md AUDIT-*.md 2>/dev/null
  if ! git diff --cached --quiet; then
    drive_commit "prover: out-of-loop pass (round $n)"
    echo "drive: landed the prover's findings"
  else
    echo "drive: prover reopened nothing this round"
  fi
  findings_after="$(git rev-parse HEAD:OPEN-FINDINGS.md 2>/dev/null || echo none)"

  # Convergence stop. Did this round land any SOURCE (not just docs/review/report churn)? If the
  # tree is identical to round-start, or the only changes are markdown/docs, the frontier did not
  # move. Count consecutive idle rounds; a real gate (gates/) or code (core/ services/ …) resets it.
  round_end="$(git rev-parse HEAD)"
  # A round is idle only if it landed no source AND the prover reopened nothing. The prover
  # appending an OPEN finding (OPEN-FINDINGS.md changed) resets convergence exactly like code:
  # "the builders are out of ideas" is NOT "GREEN is true" until the falsifier is also idle
  # (docs/03 §4). This is the whole reason the loop can run unmanned.
  prover_reopened=false
  [ "$findings_before" != "$findings_after" ] && prover_reopened=true

  # The gates/ half asks the rule, and gates/ has LEFT the alternation below — one implementation,
  # not two. This is a CONVERGENCE lie rather than an enforcement one, and it is not subsumed by the
  # builder guard: the REVIEWER is ALLOWED to land gates/, so that guard never inspects the commit.
  # MEASURED at 7d3c9544 — a reviewer round landing `gates/D0/café_test.go` reads "landed no source",
  # and CONVERGE_AFTER of those print "CONVERGED — the frontier is a fixed point" about a filename.
  # (The non-gates half is still derived here; recorded as H-24EXAM-3, deliberately not gated.)
  landed_source=false
  if [ "$round_start" != "$round_end" ]; then
    if gates_touched --range "$round_start" "$round_end"; then
      landed_source=true
    else
      # Captured, not `grep -q`'d, for the SIGPIPE-under-pipefail reason recorded at the prover guard.
      round_src="$(git diff --name-only "$round_start" "$round_end" \
        | grep -E '^(core/|services/|api/|cmd/|ingestion/|app/|eval/|scripts/|justfile|go\.(mod|sum))')"
      [ -n "$round_src" ] && landed_source=true
    fi
  fi
  if [ "$landed_source" = false ] && [ "$prover_reopened" = false ]; then
    idle=$((idle + 1))
    echo "drive: round $n landed no source ($idle/$CONVERGE_AFTER idle)."
    if [ "$idle" -ge "$CONVERGE_AFTER" ]; then
      echo "drive: CONVERGED — $idle consecutive rounds changed no source. The frontier is a fixed point;" >&2
      echo "       the unblock is an external docs/ or hardware decision, not another pass. Stopping." >&2
      echo "       Resume by committing the unblock (e.g. a docs/ spec change), then re-run ./drive.sh." >&2
      exit 0
    fi
  else
    idle=0
  fi

  echo "=== round $n done ==================================================="
done
