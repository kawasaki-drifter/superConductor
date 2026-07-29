#!/usr/bin/env sh
# MUTANT — G0.11: a tripwire names teeth that live in another unit.
#
# OPEN-FINDINGS 24TRIP-P10 fix property (3). The recipe's own comment says a bracketed name "is the
# mutant that proves the line has teeth", and G0.8 holds every name to resolving to a runnable
# `<name>.sh` + `<name>.gate` pair — TREE-WIDE. So `record-append-only (EFFECT)`, which runs
# `./gates/L2.2/`, can name `g12g-launder-measured`, which lives in `gates/L1.2/mutants/`, and G0.8 is
# satisfied: the name resolves, the pair exists, nothing is marked NO RUNNABLE MUTANT.
#
# It is a real defect and not a tidiness rule: `--apply gates/L1.2 g12g-launder-measured` cannot make
# THIS line's gate red. The claim "this tripwire has teeth" is then about a different tripwire, and the
# day the append-only record regresses, the named certification is for a property in another unit. The
# prover measured the same state arriving as a side effect of a cross-package repoint, where the teeth
# name simply stayed behind.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/justfile"

anchor="        --teeth 'g22g-drop-triggers'"
broken="        --teeth 'g12g-launder-measured'"

if ! grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g11-teeth-unit: the §3 #4 EFFECT teeth marking was not found in ${f}" >&2
  exit 1
fi

A="${anchor}" B="${broken}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

if grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g11-teeth-unit: the teeth marking is unchanged — nothing was mutated" >&2
  exit 1
fi
# The name must RESOLVE, or G0.8 reds and this mutant certifies the wrong gate. The whole point is that
# it resolves — in the wrong unit.
if [ ! -f "${root}/gates/L1.2/mutants/g12g-launder-measured.sh" ]; then
  echo "mutant g11-teeth-unit: g12g-launder-measured is not a runnable mutant anywhere — this would red G0.8, not G0.11" >&2
  exit 1
fi
if ! grep -qF -- "        --run 'TestG22g_RecordRefusesRawDML' --pkg ./gates/L2.2/ \\" "${f}"; then
  echo "mutant g11-teeth-unit: the selection changed too — that is a different mutant" >&2
  exit 1
fi
echo "mutant applied: the §3 #4 EFFECT tripwire names teeth that live in gates/L1.2"
