#!/usr/bin/env sh
# MUTANT (G0.3e, half 1) — the created-path arm unstages the path the mutation created and LEAVES THE
# FILE IN THE WORKTREE, while still printing `removed <path> — created by this mutation`.
#
# The other half of "the tree is what it was": half 1 asserts that the moved SOURCE comes back AND that
# the move DESTINATION goes away. The first mutant in this pair deletes the source's restoration; this
# one deletes the destination's removal. One applying sibling certifies its own half and nothing else
# (24RUN-P5, and the reason `does EVERY recorded mutant still apply` is now the question both coverage
# routes ask).
#
# A REAL BUG SOMEONE COULD SHIP, and the reason it would survive review: the message still says the path
# was removed. That is docs/04 A04 — a repair path that reports success having repaired nothing — and
# restore_tree's own history contains two of them.
#
# AND IT IS THE SHAPE THE RUNNER'S OWN ASSERTION CANNOT SEE. `tree_sig` reads
# `git status --porcelain --untracked-files=no` and `git diff HEAD`; a path that has been `git rm
# --cached`ed and left on disk is UNTRACKED, so it is invisible to both. The mutated runner therefore
# restores nothing, detects nothing, and exits 0 with `all 1 recorded mutant(s) still apply` — which is
# precisely the false-clean verdict G0.3e half 1 exists to deny, and precisely the residue OPEN-FINDINGS
# 24RUN-P8 measured. The gate's porcelain observation is taken WITHOUT `--untracked-files=no`, which is
# why the gate sees what the runner's own fingerprint does not.
#
# Verified against CODE: the anchor is the `rm -f` line inside the created-path arm, matched with its
# eight-space indent so no comment line can satisfy the census.
set -eu

before="$(grep -cF '        rm -f "${root}/${rt_p}"' scripts/mutants.sh)"
if [ "${before}" -ne 1 ]; then
    echo "g03e-created-path-is-left-behind: expected exactly 1 created-path removal in" >&2
    echo "                                  scripts/mutants.sh, found ${before}. The created-path arm" >&2
    echo "                                  has been reshaped — re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/        rm -f "\$\{root\}\/\$\{rt_p\}"/        : # MUTANT g03e-created-path-is-left-behind/' scripts/mutants.sh

if grep -qF '        rm -f "${root}/${rt_p}"' scripts/mutants.sh; then
    echo "g03e-created-path-is-left-behind: the created-path removal survived — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF ': # MUTANT g03e-created-path-is-left-behind' scripts/mutants.sh; then
    echo "g03e-created-path-is-left-behind: the replacement is not present — mutation did not apply" >&2
    exit 1
fi
exit 0
