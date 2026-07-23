#!/usr/bin/env bash
# archive-churn.sh — trim the root orientation surface. Keeps the newest KEEP of each of
# REVIEW-*/REPORT-*/TODO-* at the root (the PROMPTs only ever read "the newest"), and git mv's the
# rest into archive/. Tracked files only — an untracked file is never touched, so nothing the loop
# left uncommitted gets swept (docs/03 warns: never `git add -A`). Everything stays in git history.
#
# Run this with drive.sh STOPPED. It stages the moves; review `git status` and commit yourself.
set -uo pipefail
cd "$(dirname "$0")"

KEEP="${KEEP:-5}"   # how many newest of each prefix to leave at the root

if [ -e .git/index.lock ]; then
  echo "refusing: .git/index.lock exists — a git process (the loop?) is live. Stop drive.sh first." >&2
  exit 1
fi

mkdir -p archive
moved=0
skipped=0

archive_prefix() {
  prefix="$1"
  n=0
  while IFS= read -r f; do
    [ -n "$f" ] || continue
    n=$((n + 1))
    if [ "$n" -le "$KEEP" ]; then
      continue                         # keep the newest KEEP at root
    fi
    if git ls-files --error-unmatch "$f" >/dev/null 2>&1; then
      git mv "$f" "archive/$f" && { echo "archived: $f"; moved=$((moved + 1)); }
    else
      echo "left at root (untracked): $f"
      skipped=$((skipped + 1))
    fi
  done < <(ls -t ${prefix}*.md 2>/dev/null)
}

archive_prefix "REVIEW-"
archive_prefix "REPORT-"
archive_prefix "TODO-"

echo "----"
echo "archived $moved file(s) into archive/ ; left $skipped untracked file(s) at root ; kept newest $KEEP of each prefix."
echo "Review with:  git status --short"
echo "Then commit:  git commit -m 'chore: archive stale REVIEW/REPORT/TODO churn to archive/ (trims per-round orientation surface)'"
