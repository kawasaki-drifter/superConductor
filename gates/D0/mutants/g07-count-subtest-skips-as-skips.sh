#!/usr/bin/env sh
# MUTANT — G0.7: the skip counter counts SUBTEST skips again.
#
# OPEN-FINDINGS 24TRIP-P8, the secondary half. `ran` was counted with an ANCHORED grep (`^--- PASS`) and
# `skipped` with an unanchored one (`--- SKIP`), while `go test -v` indents subtest results — so a single
# skipped subtest anywhere in a selection disarmed the top-level declaration. On the seal family that
# meant a fully-executed round could print UNREACHABLE; under the default policy it means a real
# observation reds for a reason that is not true.
#
# An asymmetry between two counters that are then compared against each other is a defect in its own
# right, which is why it gets its own mutant rather than riding along with the ordering one.
#
# The mutation is surgical and in the modern idiom: the structural constraint that makes an event
# TOP-LEVEL is dropped from the skip pattern only. A subtest's event carries a `Test` name containing
# `/`; `[^"/]+` is the whole of what excludes it. This is the smallest edit that puts the asymmetry
# back, and it is one a person makes by copying the pass pattern and "simplifying" it.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/scripts/tripwire-observe.sh"

anchor='skipped="$(printf '"'"'%s\n'"'"' "${output}" | grep -cE '"'"'"Action":"skip",[^}]*"Test":"[^"/]+"'"'"')"'
broken='skipped="$(printf '"'"'%s\n'"'"' "${output}" | grep -cE '"'"'"Action":"skip",[^}]*"Test":"'"'"')"'

if ! grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g07-subtest-skips: the top-level skip counter was not found in ${f} — the mutant misread the observer" >&2
  exit 1
fi

A="${anchor}" B="${broken}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

if grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g07-subtest-skips: the counter is unchanged — nothing was mutated" >&2
  exit 1
fi
if ! grep -qF -- "${broken}" "${f}"; then
  echo "mutant g07-subtest-skips: the widened counter was not written" >&2
  exit 1
fi
# The PASS counter must be left alone: the defect is the ASYMMETRY, and mutating both would be a
# different, symmetrical, less interesting bug.
if ! grep -qF -- '"Action":"pass",[^}]*"Test":"[^"/]+"' "${f}"; then
  echo "mutant g07-subtest-skips: the pass counter was mutated too — the defect is the asymmetry between them" >&2
  exit 1
fi
echo "mutant applied: a skipped SUBTEST now disarms its parent's top-level declaration"
