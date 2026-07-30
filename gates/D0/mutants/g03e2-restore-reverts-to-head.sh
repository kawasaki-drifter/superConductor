#!/usr/bin/env sh
# MUTANT (G0.3e, half 2) — the snapshot copy-back is deleted, so `restore_tree` restores the tree to
# HEAD instead of to WHAT IT WAS. The operator's uncommitted edit to a tracked file is reverted by the
# exam, and the content exists nowhere else.
#
# This is the half-2 property stated as a defect: a runner can pass half 1 by putting every tracked file
# back — `git checkout -f .`, `git stash`, or, as here, the checkout arm alone — and destroy uncommitted
# work in the same motion. `snapshot_dirty` is the only record of that work; the copy-back is the only
# thing that uses it.
#
# A REAL BUG SOMEONE COULD SHIP: the copy-back loop is three lines with no test that survives without it,
# and restore_tree's first draft did exactly this (see the function header, `git diff` vs `git diff HEAD`).
#
# HOW THE GATE REDS, stated honestly because a RED is not automatically a right-reason RED. Reverting a
# tracked file's content changes `git diff HEAD`, so the `tree_sig` assertion added in r17 CATCHES this
# and `mutant_applies` returns 4 — the sweep does not pass, and G0.3e2 fails on its INCONCLUSIVE guard
# rather than on its `marker` assertion. That is a red for the right OUTCOME on a shadowed LINE: the work
# is destroyed either way (DETECTION IS NOT RESTORATION — 24RUN-P7), and what the gate is observing is
# the half of its property that says a tree which is not what it was must never coexist with a clean
# verdict. The consequence — that no mutation of the restore can reach G0.3e2's content assertions while
# the assertion stands — is recorded in REVIEW-r17-accept.md rather than hidden inside a green mutant.
#
# Verified against CODE: the anchor is the `cp` inside the copy-back loop, with its six-space indent.
set -eu

before="$(grep -cF '      cp "${rt_sd}/${rt_p}" "${root}/${rt_p}"' scripts/mutants.sh)"
if [ "${before}" -ne 1 ]; then
    echo "g03e2-restore-reverts-to-head: expected exactly 1 snapshot copy-back in scripts/mutants.sh," >&2
    echo "                               found ${before}. restore_tree has been reshaped — re-author" >&2
    echo "                               this mutant." >&2
    exit 1
fi

perl -0pi -e 's/      cp "\$\{rt_sd\}\/\$\{rt_p\}" "\$\{root\}\/\$\{rt_p\}"/      : # MUTANT g03e2-restore-reverts-to-head/' scripts/mutants.sh

if grep -qF '      cp "${rt_sd}/${rt_p}" "${root}/${rt_p}"' scripts/mutants.sh; then
    echo "g03e2-restore-reverts-to-head: the copy-back survived — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF ': # MUTANT g03e2-restore-reverts-to-head' scripts/mutants.sh; then
    echo "g03e2-restore-reverts-to-head: the replacement is not present — mutation did not apply" >&2
    exit 1
fi
exit 0
