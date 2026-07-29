#!/usr/bin/env sh
# MUTANT — G0.8: an index line names teeth that are not there.
#
# OPEN-FINDINGS 24MUT-P4, reproduced on a line where it is cheap to see. Seven bracketed names in the
# parked LIVE block were exactly this — `gates/provision/mutants/` held four `.md` notes and no `.sh`,
# and `--apply-live` answered "no mutants", exit 2 — while `just mutants` passed the unit, because
# `--verify-coverage` matches any file starting with the gate id. The name is a claim that the line has
# teeth; a name that resolves to nothing is docs/04 #3, and it lands on the hardware day.
#
# A RENAME rather than a deletion: deleting the teeth is conspicuous, renaming one is what actually
# happens when a mutant file is reorganised and the index is not.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/justfile"

anchor="--teeth 'g22g-drop-triggers'"
broken="--teeth 'g22g-drop-all-of-the-triggers'"

if ! grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g08-missing-teeth: the g22g teeth declaration was not found — the mutant misread the recipe" >&2
  exit 1
fi
if [ -f "${root}/gates/L2.2/mutants/g22g-drop-all-of-the-triggers.sh" ]; then
  echo "mutant g08-missing-teeth: the replacement name EXISTS as a mutant, so nothing would be missing" >&2
  exit 1
fi

A="${anchor}" B="${broken}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

if grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g08-missing-teeth: the original name is still there — nothing was mutated" >&2
  exit 1
fi
if ! grep -qF -- "${broken}" "${f}"; then
  echo "mutant g08-missing-teeth: the dangling name was not written" >&2
  exit 1
fi
echo "mutant applied: the append-only EFFECT tripwire names a mutant that does not exist"
