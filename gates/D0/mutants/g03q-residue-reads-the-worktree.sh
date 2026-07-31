#!/usr/bin/env sh
# MUTANT (G0.3q) — the residue detector asks `git status` instead of HEAD, which is the entire
# finding restored.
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
# Verified against CODE: exam_residue's subject read, exactly one occurrence.
set -eu

f=scripts/mutants.sh
before='  er_subject="$(cd "${root}" && git log -1 --format=%s 2>/dev/null)"'
n="$(grep -cF "${before}" "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g03q-residue-reads-the-worktree: expected exactly 1 subject read in exam_residue," >&2
    echo "                                 found ${n} in ${f}. Re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's{  er_subject="\$\(cd "\$\{root\}" && git log -1 --format=%s 2>/dev/null\)"}{  er_subject="\$(cd "\$\{root\}" && git status --porcelain 2>/dev/null | head -1)" # MUTANT g03q-residue-reads-the-worktree}' "${f}"

if grep -qF "${before}" "${f}"; then
    echo "g03q-residue-reads-the-worktree: the HEAD subject read survived — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF '# MUTANT g03q-residue-reads-the-worktree' "${f}"; then
    echo "g03q-residue-reads-the-worktree: the worktree read is not present — mutation did not apply" >&2
    exit 1
fi
exit 0
