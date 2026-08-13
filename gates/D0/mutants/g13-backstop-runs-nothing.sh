#!/usr/bin/env sh
# MUTANT — G0.13: the backstop script the verdict calls RUNS NOTHING.
#
# `scripts/tripwire-membership.sh`'s `go test … TestG10 … ./gates/D0/` run is replaced with a bare
# `exit 0`. The verdict still calls the script and still couples its failure to `exit 1` — the recipe side
# of the fix is intact — but the script it faithfully calls now observes nothing and always succeeds. This
# is the far-end version of A04: a control that runs and cannot fail, one file over from the verdict. The
# membership check is gone and every round goes green.
#
# WHICH GATE CATCHES IT. G0.13's backstopProblems reads the script and reds when it contains no `go test`.
# A verdict that gates GREEN on a script that runs nothing gates GREEN on nothing.
#
# FAITHFUL, NOT ADJACENT. Only the one executing line is neutered; the script's header and set-flags remain,
# so the file is still a valid, callable script — exactly the shape a careless "simplification" would leave.
#
# RE-AUTHORED 2026-08-13 (r122, 24TRIP-P19). This mutant was anchored to the one-line
# `exec go test -tags gate -count=1 -run '…' ./gates/D0/` that the backstop used to be. That line legitimately
# changed — the backstop now counts the meta-gate's run instead of returning its exit code — so the anchor
# rotted, and a rot is a failure, not a warning: a gate certified by a mutant that no longer applies is a
# gate certified by nothing. Re-authored against the source as it now stands (the `mutants` recipe's rule),
# NOT deleted. It neuters the same executing line and asserts the same defect. gates/D0/CONTRACT.md 24TRIP-P19.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/scripts/tripwire-membership.sh"

old='output="$(go test -json -tags gate -count=1 -run "${membership}" ./gates/D0/ 2>&1)"; rc=$?'
new='exit 0'

if ! grep -qF -- "${old}" "${f}"; then
  echo "mutant g13-backstop-runs-nothing: the go test line was not found in ${f} — the mutant misread the script" >&2
  exit 1
fi

A="${old}" B="${new}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

# Verify against the EXECUTING line, not the whole file — the script's comments mention `go test` and a
# whole-file grep would be fooled by them (docs/04 #5), which is the same trap this gate's own
# backstopProblems fell into in its first draft (REVIEW-r120 §errors).
if grep -qF -- "${old}" "${f}"; then
  echo "mutant g13-backstop-runs-nothing: the exec line is STILL present — nothing was mutated" >&2
  exit 1
fi
echo "mutant applied: the membership backstop runs nothing and always succeeds (24TRIP-P18 re-opened)"
