#!/usr/bin/env sh
# MUTANT — G0.10: a family's declared count is quietly lowered in the recipe.
#
# OPEN-FINDINGS 24TRIP-P7, fix property (2): the count of tests a line covers is itself a CLAIM. The
# observer enforces "exactly `--want` tests ran" — which means that lowering `--want` from 5 to 1 is
# self-consistent and green. `record-tamper-EVIDENT (DDL)` is the family this matters for: `TestG_L22h_`
# selects five tests, and the recipe's own comment says it is "the one selection where a prefix pattern
# could lose a member and still look like it ran". Narrow the declaration and four of the five stop
# being observed, with the index line still printing and `green (1/1 EXECUTED this round)` after it.
#
# This is the same defect as deleting a line, applied to four fifths of one. It is exactly what a person
# does when the count reds and they want the round to pass — which the observer's own diagnostic warns
# against in words, and words are not a mechanism.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/justfile"

anchor='    obs --label "record-tamper-EVIDENT (DDL)" --want 5 \'
broken='    obs --label "record-tamper-EVIDENT (DDL)" --want 1 \'

if ! grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g10-lower-count: the five-member DDL family declaration was not found in ${f}" >&2
  exit 1
fi

A="${anchor}" B="${broken}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

if grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g10-lower-count: the declaration still says --want 5 — nothing was mutated" >&2
  exit 1
fi
if ! grep -qF -- "${broken}" "${f}"; then
  echo "mutant g10-lower-count: the narrowed declaration was not written" >&2
  exit 1
fi
echo "mutant applied: the five-member record-tamper-EVIDENT family now declares one test"
