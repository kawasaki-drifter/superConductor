#!/usr/bin/env sh
# MUTANT (G-CIT-l — THE FIX UNDONE, REPRODUCED, `24CONF-P11`). Drops the single line that hands the
# commit-time citing walk its snapshot root (`walk_root="${citations_snapdir}"`), while leaving the loop
# that BUILDS the snapshot (`git -C "${root}" ls-files | while ... git show ":${relpath}" >"${destfile}"
# ... done`) fully intact and still running.
#
# THE STORY. This is the same shape as `gcit-k-commit-time-reverts-to-disk`'s own mutant: nothing looks
# deleted. The snapshot directory is still created, still populated file-by-file from the git INDEX, still
# cleaned up by the `trap` on exit — a future reader diffing the block sees the git-aware machinery present
# and assumes it is wired in. But `walk_root` never advances past its initial `"${root}"` (set two lines
# above the loop), so the very next `if [ "${is_git_worktree}" = "1" ]; then find "${walk_root}" -type f
# -print` reads the REAL working tree, unfiltered, instead of the index-only snapshot — exactly the
# plain-disk read `G-CIT-l` exists to replace. The `else` branch (non-git-worktree fallback, `G-CIT-a`
# through `G-CIT-k`'s own fixtures, none of which call `gitCommitAll`) is untouched, so those arms cannot
# see this mutation at all.
#
# MEASURED, NOT PREDICTED (tree pinned to 14c74261f, `git diff` non-empty after applying):
#   TestGCITl_TheCitingWalkMustTrackTheIndexNotTheDisk/control_committed_clean_keeps_working — GREEN,
#     unaffected: an unfiltered walk over the real root still finds `REPORT-committed-control.md`, which is
#     on disk and in HEAD alike.
#   TestGCITl_TheCitingWalkMustTrackTheIndexNotTheDisk/direction_a_untracked_scratch_file_is_not_a_violation
#     — RED: the untracked `build/prover-tmp/PROVER-CITSCAN-PROBE.md`, never `git add`ed, is now visible to
#     the disk walk and reported as an `UNROUTED` violation the arm requires to stay invisible.
#   TestGCITl_TheCitingWalkMustTrackTheIndexNotTheDisk/direction_b_staged_citation_survives_a_disk_revert —
#     RED: the working-tree copy of `REPORT-about-to-land.md` (reverted to remove the citation, with the
#     citation surviving only in the INDEX) is what the disk walk reads, so the required `UNROUTED`
#     violation never appears and the census exits 0 where the arm requires 1.
#   TestGCITa through TestGCITk (the unit's other ten arms) — unaffected: none construct a git worktree
#     (`is_git_worktree` is 0 throughout their fixtures), so the branch this mutation touches never runs
#     for them.
#
# Verified against CODE, never comments: the anchor is the exact `walk_root="${citations_snapdir}"`
# assignment, the only place that variable is set to anything other than `"${root}"`.
set -eu
s=scripts/citations.sh

nold="$(grep -c -F -- '    walk_root="${citations_snapdir}"' "${s}" || true)"
if [ "${nold}" -ne 1 ]; then
    echo "gcit-l-citing-walk-reverts-to-disk: expected exactly one '    walk_root=\"\${citations_snapdir}\"'" >&2
    echo "        line in ${s}; found ${nold}. Re-author this mutant." >&2
    exit 1
fi

python3 - "${s}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path, encoding="utf-8") as f:
    s = f.read()

old = (
    '        git -C "${root}" show ":${relpath}" >"${destfile}" 2>/dev/null\n'
    '    done\n'
    '    walk_root="${citations_snapdir}"\n'
    'fi\n'
)
new = (
    '        git -C "${root}" show ":${relpath}" >"${destfile}" 2>/dev/null\n'
    '    done\n'
    'fi\n'
)
assert s.count(old) == 1, "walk_root reassignment anchor not found exactly once"
s = s.replace(old, new, 1)

with open(path, "w", encoding="utf-8") as f:
    f.write(s)
PYEOF

if grep -q -F -- 'walk_root="${citations_snapdir}"' "${s}"; then
    echo "gcit-l-citing-walk-reverts-to-disk: the snapshot walk_root reassignment survived — mutation did" >&2
    echo "        not apply." >&2
    exit 1
fi
if ! grep -q -F -- 'git -C "${root}" show ":${relpath}" >"${destfile}"' "${s}"; then
    echo "gcit-l-citing-walk-reverts-to-disk: the snapshot-building loop itself was removed as well. It" >&2
    echo "        must SURVIVE unused — the RED must attribute to walk_root never advancing past" >&2
    echo "        \"\${root}\", not to a missing loop." >&2
    exit 1
fi
if ! grep -q -F -- 'walk_root="${root}"' "${s}"; then
    echo "gcit-l-citing-walk-reverts-to-disk: the initial 'walk_root=\"\${root}\"' line is gone — the" >&2
    echo "        anchor this mutant relies on to prove walk_root stays at its initial value moved." >&2
    exit 1
fi
sh -n "${s}"
