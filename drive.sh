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
n=0

# Convergence stop. A round that lands NO source (only docs / review logs / reports) is idle:
# the frontier did not move. CONVERGE_AFTER consecutive idle rounds is a fixed point — the loop
# has proven it cannot advance without an EXTERNAL decision (a docs/ spec change or hardware).
# Without this, drive.sh re-derived the same block ~25 times after the frontier drained, at full
# model cost per round. Tune with CONVERGE_AFTER=1 for an eager stop, or a larger K to be sure.
CONVERGE_AFTER="${CONVERGE_AFTER:-2}"
idle=0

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

while :; do
  n=$((n + 1))
  [ "$ROUNDS" -ne 0 ] && [ "$n" -gt "$ROUNDS" ] && { echo "drive: $ROUNDS round(s) done."; exit 0; }

  branch="$(git symbolic-ref --short HEAD)"
  if [ "$branch" != "main" ]; then
    echo "drive: HEAD left main ($branch). Stopping — something happened that nobody understands yet." >&2
    exit 1
  fi

  # HEAD before either role runs — the baseline for the idle/convergence check at round end.
  round_start="$(git rev-parse HEAD)"

  echo "=== round $n · REVIEWER ==============================================="
  clear_stale_lock
  cat PROMPT-REVIEW.md | claude -p --dangerously-skip-permissions

  # The shell lands the exam. Not the builder (it must never), not the reviewer
  # (it cannot commit reliably). A thing with no opinions does it.
  clear_stale_lock
  git add gates/ REVIEW-*.md 2>/dev/null
  if ! git diff --cached --quiet; then
    git commit -q -m "gates: reviewer pass (round $n)"
    echo "drive: landed the reviewer's gates"
  else
    echo "drive: reviewer added nothing — see REVIEW-*.md"
  fi

  echo "=== round $n · BUILDER ==============================================="
  clear_stale_lock

  # Record HEAD so the guard below can observe what the BUILDER did, rather than
  # a proxy for it. See the comment on that guard.
  before="$(git rev-parse HEAD)"

  cat PROMPT-BUILD.md | claude -p --dangerously-skip-permissions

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
  after="$(git rev-parse HEAD)"
  if [ "$before" != "$after" ] && git diff --name-only "$before" "$after" | grep -q '^gates/'; then
    echo "drive: THE BUILDER LANDED A gates/ PATH between $before and $after. Stopping." >&2
    exit 1
  fi

  # Convergence stop. Did this round land any SOURCE (not just docs/review/report churn)? If the
  # tree is identical to round-start, or the only changes are markdown/docs, the frontier did not
  # move. Count consecutive idle rounds; a real gate (gates/) or code (core/ services/ …) resets it.
  round_end="$(git rev-parse HEAD)"
  if [ "$round_start" = "$round_end" ] || \
     ! git diff --name-only "$round_start" "$round_end" \
       | grep -qE '^(core/|services/|api/|cmd/|gates/|ingestion/|app/|eval/|scripts/|justfile|go\.(mod|sum))'; then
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
