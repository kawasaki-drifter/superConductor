#!/usr/bin/env sh
# MUTANT (G-RAIL-f — THE MEASURED DEFECT UNDONE, 24CONF-P24). Reverts `check_commit_landing` in
# `scripts/hooks/guard-bash.sh` to the pre-fix shape: a bare pathspec (with or without a leading `--`)
# widens `landing` to the WHOLE dirty-tracked set, exactly like `-a`/`--all`, instead of restricting it to
# the paths actually named. This is the measured false positive prover pass 198 found: a pathspec'd commit
# touching only allowed paths gets refused over an unrelated file that is merely dirty-but-unstaged and was
# never staged, never named, and would never actually land.
#
# MEASURED, NOT PREDICTED (tree pinned to the commit this mutant ships with):
#   TestGRail_f_PathspecCommitIgnoresUnrelatedDirtyForbiddenFile — RED: both pathspec spellings are
#     blocked by the unrelated dirty `gates/g/a_test.go`, though it was never named.
#   TestGRail_f_PathspecNamingTheForbiddenFileStillBlocksAndBulkStillCoversEverything — unaffected: both
#     of its cases were already meant to block, and still do (the mutation only removes a case that should
#     NOT block, it does not touch the block path).
#   TestGRail_a/b/c/d/e — unaffected: none exercise `check_commit_landing`'s pathspec-scoping branch.
set -eu
s=scripts/hooks/guard-bash.sh

nold="$(grep -c -F -- 'elif pathspecs:' "${s}" || true)"
if [ "${nold}" -ne 1 ]; then
    echo "f-pathspec-widened-to-whole-tree: expected exactly one 'elif pathspecs:' branch in ${s}; found ${nold}." >&2
    echo "        Re-author this mutant." >&2
    exit 1
fi

python3 - "${s}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path, encoding="utf-8") as f:
    s = f.read()
old = (
    '    if include_all_modified:\n'
    '        landing |= names("diff", "--name-only", "--no-renames", "-z")\n'
    '    elif pathspecs:\n'
    '        landing |= names("diff", "--name-only", "--no-renames", "-z", "--", *pathspecs)\n'
)
new = (
    '    if include_all_modified or pathspecs:\n'
    '        landing |= names("diff", "--name-only", "--no-renames", "-z")\n'
)
assert s.count(old) == 1, "pathspec-scoped landing block not found exactly once"
s = s.replace(old, new, 1)
with open(path, "w", encoding="utf-8") as f:
    f.write(s)
PYEOF

if grep -q -F -- 'elif pathspecs:' "${s}"; then
    echo "f-pathspec-widened-to-whole-tree: the pathspec-scoping branch still present in ${s} — mutation did not apply." >&2
    exit 1
fi
