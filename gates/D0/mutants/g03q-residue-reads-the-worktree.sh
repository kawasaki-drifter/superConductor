#!/usr/bin/env sh
# MUTANT (G0.3q) — the residue detector asks `git status` instead of the REPOSITORY, which is the
# entire 24RUN-P11 finding restored.
#
# 24RUN-P11 IS PRECISELY THAT `git status` IS THE WRONG OBSERVABLE. The runner does not leave the
# mutation dirty — it COMMITS it (`temp-mutant <name>`, --no-verify) and moves main, so an
# interruption between the commit and the reset leaves a mutation on main WITH A CLEAN WORKTREE.
# 24RUN-P3's recorded mitigation — "check `git status` after any interrupted pass" — names the one
# channel that cannot see it. A detector that asks the worktree reproduces that blindness exactly and
# reports CLEAN over a parked temp-mutant HEAD.
#
# A REAL BUG SOMEONE COULD SHIP — AND DID, IN THIS REPOSITORY, TWICE: on 2026-07-31 main sat on a
# temp-mutant of the justfile so `just tripwire` could not carry a failure and printed
# "deterministic subset GREEN" while mutated; and again the same day on a temp-mutant of mutants.sh
# itself, which the next commit buried in permanent history. `git status` was clean throughout both.
#
# It must NOT red the clean half: a quiescent repository still has an empty `git status`, so the
# detector still returns 0 there. A detector that accuses every tree stops the loop permanently and
# teaches everyone to ignore it, which is worse than not having it.
#
# ------------------------------------------------------------------------------------------------
# RE-AIMED 2026-08-01, AT ACCEPTANCE OF 24RUN-P12, AND THE RE-AIM IS THE POINT.
#
# The original anchored `exam_residue`'s `er_subject` read — the HEAD-only question. 24RUN-P12
# widened the detector to a BOUNDED RANGE, and the fix has exactly one decision path (the builder
# deliberately did not keep a HEAD-first fast path alive merely so this mutant kept applying — dead
# logic written for the exam is worse than a rot). So the anchor left the file and this mutant
# ROTTED. gates/D0/CONTRACT.md predicted the rot in writing, one round early, and stated the
# obligation: re-aim it at whatever line then carries the HEAD-vs-history decision, so 24RUN-P11's
# property keeps a tooth of its own.
#
# THAT LINE IS `er_log=`. It is the ONLY read of the repository in the detector, and it carries BOTH
# semantics at once: the REPOSITORY rather than the worktree (24RUN-P11) and a RANGE rather than
# HEAD alone (24RUN-P12). This mutant perturbs the first axis; g03r-residue-asks-head-only.sh
# perturbs the second at the same site. Two axes, one line, two mutants — verified separately,
# one at a time, because a .gate pattern names a TEST and not an arm.
#
# NOT redundant with g03r-residue-asks-head-only.sh: that one proves the NEW reach exists; this one
# proves the OLD reach did not silently disappear while the new one was being added.
#
# Verified against CODE: the history read, exactly one occurrence.
set -eu

f=scripts/mutants.sh
before='  er_log="$(cd "${root}" && git log --format='\''%H %s'\'' "${er_range}" 2>&1)"'
after='  er_log="$(cd "${root}" && git status --porcelain 2>&1)" # MUTANT g03q-residue-reads-the-worktree'

# `|| true` is load-bearing: `grep -c` EXITS 1 WHEN THE COUNT IS ZERO, so under `set -e` the bare
# form dies at this assignment and the diagnostic below — the one that names which anchor moved —
# never prints in the rot case it exists for. Measured on this very file, 2026-08-01.
n="$(grep -cF "${before}" "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g03q-residue-reads-the-worktree: expected exactly 1 history read in exam_residue," >&2
    echo "                                 found ${n} in ${f}. Re-author this mutant." >&2
    exit 1
fi

BEFORE="${before}" AFTER="${after}" perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

if grep -qF "${before}" "${f}"; then
    echo "g03q-residue-reads-the-worktree: the history read survived — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF '# MUTANT g03q-residue-reads-the-worktree' "${f}"; then
    echo "g03q-residue-reads-the-worktree: the worktree read is not present — mutation did not apply" >&2
    exit 1
fi
exit 0
