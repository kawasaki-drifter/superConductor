#!/usr/bin/env sh
# MUTANT — G0.9: a finding id is cited in a script with no row in the ledger.
#
# OPEN-FINDINGS 24LEDGER-P1, reproduced in the same KIND of file where it actually happened:
# `scripts/mutants.sh` (in `apply_one`) says "Recorded as 24RUN-P3 ... to be built deliberately", and it has no
# row. The word "recorded" was satisfied by writing the string somewhere, and the finding — an
# interrupted mutant pass that LEAVES THE PRODUCT MUTATED — sits in no lane to this day.
#
# The synthetic id is ASSEMBLED at run time, never written as one token in this file. G0.9 scans the
# tree including `gates/*/mutants/*.sh`, so a literal id here would be a real dangling citation and this
# mutant would red the gate merely by existing — a mutant that mutates nothing and reports success,
# which is docs/04 #3 and the exact thing the regime was built to catch. Measured: the gate caught its
# own negative-control literal on the first run.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/scripts/run.sh"

ghost="24GHO"'ST-P9'
anchor='#!/usr/bin/env bash'
added="${anchor}
# Deferred to the next round; recorded as ${ghost}."

if ! grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g09-dangling-citation: ${f} does not start with the expected shebang — the mutant misread it" >&2
  exit 1
fi
if grep -qF -- "${ghost}" "${root}/OPEN-FINDINGS.md"; then
  echo "mutant g09-dangling-citation: the synthetic id HAS a row — it would route, and nothing is wrong" >&2
  exit 1
fi

A="${anchor}" B="${added}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

if ! grep -qF -- "recorded as ${ghost}" "${f}"; then
  echo "mutant g09-dangling-citation: the citation was NOT inserted" >&2
  exit 1
fi
echo "mutant applied: a script cites a finding id that has no row in OPEN-FINDINGS.md"
