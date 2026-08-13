#!/usr/bin/env sh
# MUTANT — G0.14: the backstop's run-count guard is LOWERED so a count of zero passes.
#
# `[ "${ran}" -lt 1 ]` becomes `[ "${ran}" -lt 0 ]`. The guard is still there, still reads like a check,
# still prints its refusal text in the branch nothing can now enter. This is the escape hatch 24TRIP-P6
# named by name — "do NOT lower the declared count to make this green" — taken one file over, on the count
# the verdict's own backstop keeps. It is the edit someone makes when the round fails and the failure looks
# spurious, and it re-opens 24TRIP-P19 while leaving every text-scanning check green.
#
# WHICH GATE CATCHES IT. G0.14's probe — a copy of the script selecting a name that resolves to nothing —
# gets `ran=0`, which no longer trips the guard, so the copy exits 0 and G0.14 reds. G0.13 is blind to it
# (the script's text still names the membership test and still runs `go test` against ./gates/D0/).
#
# FAITHFUL, NOT ADJACENT. One comparison changes. The run, the selection, the package, the exit-code check
# and the guard's own body all survive — the mutation is precisely the removal of the guard's teeth.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/scripts/tripwire-membership.sh"

old='if [ "${ran}" -lt 1 ]; then'
new='if [ "${ran}" -lt 0 ]; then'

if ! grep -qF -- "${old}" "${f}"; then
  echo "mutant g14-guard-accepts-zero: the run-count guard was not found in ${f} — the mutant misread the script" >&2
  exit 1
fi

A="${old}" B="${new}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

if grep -qF -- "${old}" "${f}"; then
  echo "mutant g14-guard-accepts-zero: the threshold is STILL 1 — nothing was mutated" >&2
  exit 1
fi
if ! grep -qF -- "${new}" "${f}"; then
  echo "mutant g14-guard-accepts-zero: the lowered threshold was not written — the mutation did not take" >&2
  exit 1
fi
echo "mutant applied: the backstop's run-count guard accepts a count of zero (24TRIP-P19 re-opened)"
