#!/usr/bin/env sh
# MUTANT (G0.3r, `buried` arm) — the detector answers about HEAD alone again, even though a clean
# point HAS been recorded. This is 24RUN-P12 exactly: the bound is present and ignored.
#
# THE DEFECT IT RESTORES. `--exam-residue`'s HEAD-only question was justified on the ground that its
# consumer is a guard that refuses to START a round — which assumes the residue survives to the next
# round start. It does not: drive.sh commits at the reviewer stage and again at the prover stage, IN
# THE SAME ROUND, so HEAD moves off the residue before the guard can ever be asked again. The
# guard's precondition is destroyed by its own caller.
#
# A REAL BUG SOMEONE COULD SHIP — AND IT SHIPPED: cf0d1d0a, a temp-mutant of scripts/mutants.sh
# itself that stopped the per-gate walk at the first applying mutant (so rot UNDER-reported silently,
# tree-wide), was buried by 9591c320 in this repository, in the very round that filed the row. The
# detector as it then stood answered CLEAN about it, permanently.
#
# WHICH ARM AND WHY IT IS THE DISCRIMINATING ONE. This perturbs the BOUNDED branch only. The
# never-cleared arm takes the unbounded branch and is untouched, so it stays GREEN — which is what
# makes this mutant's red mean "the bound is ignored" rather than "the detector broke". Verified one
# arm at a time.
#
# Distinct from g03q-residue-reads-the-worktree.sh: that perturbs the REPOSITORY-vs-worktree axis of
# the same read; this perturbs the RANGE-vs-HEAD axis. X∧Y is not proved by an arm for X.
#
# Verified against CODE: the bounded range assignment, exactly one occurrence.
set -eu

f=scripts/mutants.sh
before='    er_range="${er_bound}..HEAD"'
after='    er_range="HEAD~1..HEAD" # MUTANT g03r-residue-asks-head-only'

n="$(grep -cF "${before}" "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g03r-residue-asks-head-only: expected exactly 1 bounded-range assignment in exam_residue," >&2
    echo "                             found ${n} in ${f}. Re-author this mutant." >&2
    exit 1
fi

BEFORE="${before}" AFTER="${after}" perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

if grep -qF "${before}" "${f}"; then
    echo "g03r-residue-asks-head-only: the bounded range survived — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF '# MUTANT g03r-residue-asks-head-only' "${f}"; then
    echo "g03r-residue-asks-head-only: the HEAD-only range is not present — mutation did not apply" >&2
    exit 1
fi
exit 0
