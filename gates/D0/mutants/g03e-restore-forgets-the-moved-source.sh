#!/usr/bin/env sh
# MUTANT (G0.3e, half 1) — the restore's dirty set goes back to asking git for a SIMILARITY-COLLAPSED
# list of paths. OPEN-FINDINGS 24RUN-P4, reproduced exactly.
#
# `git diff HEAD --name-only` PERFORMS RENAME DETECTION AND PRINTS ONLY THE DESTINATION (git 2.50.1,
# `diff.renames` unset, which defaults to on). So for a mutation that MOVES a tracked file the SOURCE is
# never in `rt_c`, is never checked out, and stays deleted in the worktree AND the index; the
# DESTINATION, absent at base, is deleted by the created-path arm. Both paths leave the tree and the
# sweep prints `all 1 recorded mutant(s) … still apply` and exits 0. A TRACKED FILE DESTROYED BY THE
# EXAM, shipping on the next `git commit -a`.
#
# WHY THIS SITE AND NOT THE ASSERTION. The builder measured both halves of its own fix against this gate
# (REPORT-r17 H-r17-1) and the reviewer re-measured it at acceptance: deleting the `tree_sig` comparison
# leaves G0.3e GREEN, because once the dirty set is complete the restore succeeds and the assertion never
# fires. A mutant against the assertion would be recorded as coverage and would be VACUOUS. This gate
# observes the dirty-set half; the assertion half is named as uncertified in REVIEW-r17-accept.md rather
# than papered over with a mutant that cannot red.
#
# ONE SITE, not all four. `--no-renames` was added at four dirty-set reads; this is the one whose removal
# G0.3e can OBSERVE (the other three are mutant_applies' self-mutation set, apply_one's temp-commit set,
# and snapshot_dirty — none of which this gate's fixtures exercise). See the REVIEW.
#
# Verified against CODE: the census anchors on the `rt_c=` assignment, which is code — the string
# `--no-renames` appears fifteen times in this file's PROSE and a bare count of it would be defeated by a
# doc comment (24COST-P7, and g03b's own re-authoring).
set -eu

before="$(grep -cF 'rt_c="$(cd "${root}" && git diff HEAD --name-only --no-renames)"' scripts/mutants.sh)"
if [ "${before}" -ne 1 ]; then
    echo "g03e-restore-forgets-the-moved-source: expected exactly 1 rt_c dirty-set read with" >&2
    echo "                                       --no-renames in scripts/mutants.sh, found ${before}." >&2
    echo "                                       restore_tree has been reshaped — re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/(rt_c="\$\(cd "\$\{root\}" && git diff HEAD --name-only) --no-renames/$1/' scripts/mutants.sh

if ! perl -0ne 'exit(/rt_c="\$\(cd "\$\{root\}" && git diff HEAD --name-only\)"/ ? 0 : 1)' scripts/mutants.sh; then
    echo "g03e-restore-forgets-the-moved-source: the mutation did not land — rt_c still reads its dirty" >&2
    echo "                                       set with --no-renames." >&2
    exit 1
fi
exit 0
