#!/usr/bin/env sh
# MUTANT — G0.13: the VERDICT's membership backstop call is DELETED from the `tripwire` recipe.
#
# This is OPEN-FINDINGS 24TRIP-P18 reproduced exactly. The fix runs the membership meta-gate G0.10 from the
# verdict, as the act inseparable from emitting `deterministic subset GREEN`, so that deleting the
# `meta-gate-membership` obs line can no longer silently retire the membership check. This mutant removes
# that verdict run — the state the finding is about — the way an author deletes a line they think the
# per-round obs line already covers, not realising the obs line is the one thing that cannot cover its own
# deletion.
#
# WHICH GATE CATCHES IT. G0.13 (TestG13_VerdictCarriesMembership) scans the verdict region and reds when no
# unconditional `bash scripts/tripwire-membership.sh … || { …; exit 1; }` call gates the GREEN echo. With
# the call gone, the round could again emit GREEN with the membership line deleted, and G0.13 reds.
#
# FAITHFUL, NOT ADJACENT. Only the verdict call goes; the `$det` verdict check and the GREEN echo it gates
# must survive, or the mutation is a blunt deletion of the whole verdict rather than the defect.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/justfile"

call='    bash scripts/tripwire-membership.sh >/dev/null 2>&1 || { echo "TRIPWIRE FAILED: the membership meta-gate G0.10 red — a declared tripwire has no observation this round (24TRIP-P18). The verdict cannot certify a round it did not fully observe. STOP."; exit 1; }
'

if ! grep -qF -- 'bash scripts/tripwire-membership.sh >/dev/null 2>&1 || {' "${f}"; then
  echo "mutant g13-delete-call: the verdict membership call was not found in ${f} — the mutant misread the recipe" >&2
  exit 1
fi

A="${call}" perl -0pi -e 's|\Q$ENV{A}\E||' "${f}"

if grep -qF -- 'bash scripts/tripwire-membership.sh >/dev/null 2>&1 || {' "${f}"; then
  echo "mutant g13-delete-call: the call is STILL in the recipe — nothing was mutated" >&2
  exit 1
fi
if ! grep -qF -- 'if [ "$det" -ne 0 ]; then' "${f}"; then
  echo "mutant g13-delete-call: the deletion took the \$det verdict with it — the mutation is not the defect" >&2
  exit 1
fi
if ! grep -qF -- 'deterministic subset GREEN' "${f}"; then
  echo "mutant g13-delete-call: the deletion took the GREEN echo with it — the mutation is not the defect" >&2
  exit 1
fi
echo "mutant applied: the tripwire verdict no longer runs the membership meta-gate (24TRIP-P18 re-opened)"
