#!/usr/bin/env sh
# MUTANT (G0.3u, half 3) — THE CHEAPEST GREEN FOR HALVES 1-2, AND THE ONE THAT MAKES THEM MEAN SOMETHING.
# The mark stays; the CLEAR is deleted, so the marker outlives its mutation.
#
# ao_restore is the one choke point where apply_one's seven post-mutation exits are verified, and it is
# where the worktree marker is cleared iff restore_tree said the tree came back. Delete that line and the
# runner marks on entry and never unmarks: halves 1 and 2 still pass (a marker IS present while the
# mutation is live), and every commit made after any completed mutant pass is refused by the pre-commit
# hook over a tree that is byte-clean. A detector that flags legitimate work is worth less than nothing —
# everyone learns to ignore it, which is the failure 24EXAM-P5's clean half and G0.3t's clean half both
# exist to prevent, and it is how the fix for 24EXAM-P6 could be shipped while making the loop worse.
#
# A REAL BUG SOMEONE COULD SHIP: this is the omission direction of the very asymmetry the fix's own header
# warns about, and it is a one-line deletion in a function whose remaining body (restore, rm -rf the
# snapshot, return the code) still reads complete. The mark and the clear are written in two different
# functions 260 lines apart, so nothing local to either shows the pair is broken.
#
# It must NOT red halves 1-2: the mark is untouched, so a live mutation is still marked on both routes.
#
# NOT the same as making the clear UNCONDITIONAL (clearing even when restore_tree FAILED). That direction
# is 24EXAM-P6-with-extra-steps and REPORT-24EXAM-P6-builder.md HOLE 1 measures it leaving this unit 3/3
# GREEN — no arm observes it, so no admissible mutant can be written for it here. Recorded in
# REVIEW-r130, not smuggled in as a mutant that certifies nothing.
#
# Verified against CODE: ao_restore's conditional clear, exactly one occurrence (grep -Fx).
set -eu

f=scripts/mutants.sh
before='  [ "${aor_rc}" -eq 0 ] && exam_worktree_unmark'
n="$(grep -cFx "${before}" "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g03u-leave-the-marker-behind: expected exactly 1 conditional clear in ao_restore," >&2
    echo "                              found ${n} in ${f}. Re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 'BEGIN{$b=qq{\n  [ "\${aor_rc}" -eq 0 ] && exam_worktree_unmark\n}; $a=qq{\n  : # MUTANT g03u-leave-the-marker-behind\n}} s/\Q$b\E/$a/' "${f}"

if grep -qFx "${before}" "${f}"; then
    echo "g03u-leave-the-marker-behind: the conditional clear survived — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF '# MUTANT g03u-leave-the-marker-behind' "${f}"; then
    echo "g03u-leave-the-marker-behind: the replacement is not present — mutation did not apply" >&2
    exit 1
fi
exit 0
