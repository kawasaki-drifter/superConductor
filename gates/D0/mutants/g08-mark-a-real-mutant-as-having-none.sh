#!/usr/bin/env sh
# MUTANT — G0.8, the other direction: a line claims it has no runnable mutant while it does.
#
# This is the half that decides whether the honesty marking is worth anything. If the marking were only
# checked one way — "an unmarked name must resolve" — then adding it would be the cheapest way to
# silence this gate forever, and "PROSE ONLY" would spread down the index one line at a time exactly as
# the never-fired label did. Four lines already carry the marking legitimately (24MUT-P3); a fifth that
# carries it while its mutant sits in the tree is a lie that outlived its defect, and it hides a real,
# certified, runnable mutant from anyone reading the index for what still needs writing.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/justfile"

anchor="--teeth 'g22a-add-delete-method'"
broken="--teeth 'g22a-add-delete-method: PROSE ONLY, NO RUNNABLE MUTANT — 24MUT-P3'"

if ! grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g08-stale-marking: the g22a teeth declaration was not found — the mutant misread the recipe" >&2
  exit 1
fi
if [ ! -f "${root}/gates/L2.2/mutants/g22a-add-delete-method.sh" ] || \
   [ ! -f "${root}/gates/L2.2/mutants/g22a-add-delete-method.gate" ]; then
  echo "mutant g08-stale-marking: g22a-add-delete-method is not runnable, so the marking would be TRUE" >&2
  exit 1
fi

A="${anchor}" B="${broken}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

if ! grep -qF -- "${broken}" "${f}"; then
  echo "mutant g08-stale-marking: the false marking was not written" >&2
  exit 1
fi
echo "mutant applied: a line claims NO RUNNABLE MUTANT for a mutant that is runnable and certified"
