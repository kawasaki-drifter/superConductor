#!/usr/bin/env sh
# MUTANT — G0.13: the backstop script runs a DIFFERENT meta-gate than membership.
#
# `scripts/tripwire-membership.sh`'s `-run 'TestG10_EverySection3TripwireHasALine'` (the membership
# meta-gate) is repointed at `TestG06_ParkedTripwiresAreGenuinelyUnreachable` (a real, green meta-gate that
# says nothing about membership). The verdict faithfully calls the script, the script faithfully runs a
# meta-gate, it passes — and the membership invariant is unchecked. This is the `--run` repoint 24TRIP-P10
# opened, moved to the verdict backstop: same count, wrong referent.
#
# WHICH GATE CATCHES IT. G0.13's backstopProblems requires the script to select the membership test by
# name; with TestG10 gone it reds "does not select TestG10_EverySection3TripwireHasALine — it runs some
# other test".
#
# FAITHFUL, NOT ADJACENT. The script still runs `go test` against `./gates/D0/`; only the selected test
# changes, which is exactly the defect — a plausible-looking backstop that observes the wrong thing.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/scripts/tripwire-membership.sh"

old="TestG10_EverySection3TripwireHasALine"
new="TestG06_ParkedTripwiresAreGenuinelyUnreachable"

if ! grep -qF -- "${old}" "${f}"; then
  echo "mutant g13-backstop-wrong-test: ${old} was not found in ${f} — the mutant misread the script" >&2
  exit 1
fi

A="${old}" B="${new}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|g' "${f}"

if grep -qF -- "${old}" "${f}"; then
  echo "mutant g13-backstop-wrong-test: the membership test is STILL selected — nothing was mutated" >&2
  exit 1
fi
if ! grep -qF -- 'go test' "${f}"; then
  echo "mutant g13-backstop-wrong-test: the go test invocation was lost — the mutation is not the defect" >&2
  exit 1
fi
echo "mutant applied: the backstop runs a meta-gate that is not membership (24TRIP-P18 re-opened)"
