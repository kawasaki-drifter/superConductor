#!/usr/bin/env sh
# MUTANT (G-RAIL-g — THE MEASURED DEFECT UNDONE, 24CONF-P26). Reverts `check_commit_landing`'s
# `include_all_modified` seed in `scripts/hooks/guard-bash.sh` from `relocated` back to the pre-fix
# constant `False` — the exact regression prover pass 199 found: a commit relocated by `git -C <dir>` or a
# preceding `cd <dir> &&` no longer falls back to the whole-dirty-tracked-set safety net, so its pathspec
# is trusted and resolved against the hardcoded `-C root`, which sees nothing for a file that exists only
# under `<dir>` — a forbidden file lands with no block. `git_sub`'s detection and `pre()`'s `cd_seen`
# tracking are left untouched; only the ONE seam where the detected flag is actually consumed is cut, the
# same "the sensor works, the actuator is disconnected" shape as the other mutants in this unit.
#
# MEASURED, NOT PREDICTED (tree pinned to the commit this mutant ships with):
#   TestGRail_g_DashCRelocatedPathspecCommitStillBlocksForbiddenFile — RED: `git -C gates/g commit` lands
#     `gates/g/a_test.go` with no block, `relocated` computed True by `git_sub` but never reaching
#     `include_all_modified`.
#   TestGRail_g_CdRelocatedPathspecCommitStillBlocksForbiddenFile — RED: same, via `cd gates/g && git
#     commit`; `cd_seen` is computed True by `pre()` but likewise never reaching `include_all_modified`.
#   TestGRail_g_DashCRelocatedCommitByOwningRoleStillWorks — unaffected: an owning-role commit was never
#     blocked by either code path, mutated or not.
#   TestGRail_a/b/c/d/e/f — unaffected: none exercise the relocated/`cd`-tracking branch this cuts.
set -eu
s=scripts/hooks/guard-bash.sh

nold="$(grep -c -F -- 'include_all_modified, pathspecs, i = relocated, [], 0' "${s}" || true)"
if [ "${nold}" -ne 1 ]; then
    echo "g-relocated-fallback-disabled: expected exactly one relocated-seeded include_all_modified line in ${s}; found ${nold}." >&2
    echo "        Re-author this mutant." >&2
    exit 1
fi

python3 - "${s}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path, encoding="utf-8") as f:
    s = f.read()
old = '    include_all_modified, pathspecs, i = relocated, [], 0\n'
new = '    include_all_modified, pathspecs, i = False, [], 0\n'
assert s.count(old) == 1, "relocated-seeded include_all_modified line not found exactly once"
s = s.replace(old, new, 1)
with open(path, "w", encoding="utf-8") as f:
    f.write(s)
PYEOF

if grep -q -F -- 'include_all_modified, pathspecs, i = relocated, [], 0' "${s}"; then
    echo "g-relocated-fallback-disabled: the relocated-seeded line is still present in ${s} — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F -- 'include_all_modified, pathspecs, i = False, [], 0' "${s}"; then
    echo "g-relocated-fallback-disabled: the mutated (False-seeded) line is not present — the anchor moved." >&2
    exit 1
fi
sh -n "${s}"
