#!/usr/bin/env sh
# MUTANT (G-RAIL-j — THE CONTENT-SNAPSHOT FIX FOR 24CONF-P44 UNDONE). Removes the one call in `pre()` that
# invokes `snapshot_protected_dirty`, so no snapshot directory is ever created for a dirty-and-forbidden
# path at command start. `post()`'s own revert-detection loop (`if os.path.isdir(sd): ...`) then finds no
# snapshot directory, `reverted` stays `[]` unconditionally, and behaviour is identical to the hook as
# shipped before this unit: a revert-to-HEAD only ever REMOVES a path from `post()`'s set-membership delta
# (`new = dirty() - before`), it never adds to it, so the loss is invisible. `snapshot_protected_dirty`'s
# own definition, `snap_dir`, and every other line the fix added are left untouched; only the ONE call
# site that wires it into `pre()` is cut — the same "the new code is simply gone" shape every other mutant
# in this unit uses.
#
# MEASURED, NOT PREDICTED (tree pinned to e2951aa09):
#   TestGRail_j_DirtyProtectedPathSurvivesRevertToHead — RED: all three revert shapes (`git checkout --`,
#     `git restore`, show/cp), across every zone and every forbidden role, lose the dirty content back to
#     HEAD bytes with no block and no restoration.
#   TestGRail_j_DirtyProtectedPathSurvivesRevertToHeadAfterCd — RED: same, after `cd <dir> &&` — the path
#     is not in the command text at all, so a lexical check could never catch this either, but this mutant
#     removes an effect-based check, not a lexical one.
#   TestGRail_j_PermittedWriterMayRevertItsOwnDirtyEdit — unaffected: this control asserts nothing is
#     BLOCKED for a permitted role reverting its own draft; removing a check that only ever restores
#     forbidden content cannot newly block anything that was already free.
#   TestGRail_a/b/c/d/e/f/g/h/i — unaffected: none of those gates exercise a revert-to-HEAD shape at all.
set -eu
s=scripts/hooks/guard-bash.sh

anchor='    snapshot_protected_dirty(payload, before)'
nold="$(grep -c -F -- "${anchor}" "${s}" || true)"
if [ "${nold}" -ne 1 ]; then
    echo "j-content-snapshot-call-removed: expected exactly one call-site line in ${s}; found ${nold}." >&2
    echo "        Re-author this mutant." >&2
    exit 1
fi

python3 - "${s}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path, encoding="utf-8") as f:
    s = f.read()
old = '    snapshot_protected_dirty(payload, before)\n'
new = '    pass  # MUTANT j-content-snapshot-call-removed: 24CONF-P44 snapshot call removed\n'
assert s.count(old) == 1, "snapshot_protected_dirty call site not found exactly once"
s = s.replace(old, new, 1)
with open(path, "w", encoding="utf-8") as f:
    f.write(s)
PYEOF

if grep -q -F -- "${anchor}" "${s}"; then
    echo "j-content-snapshot-call-removed: the call-site anchor is still present in ${s} — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F -- 'MUTANT j-content-snapshot-call-removed' "${s}"; then
    echo "j-content-snapshot-call-removed: the mutated marker line is not present — the anchor moved." >&2
    exit 1
fi
sh -n "${s}"
