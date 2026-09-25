#!/usr/bin/env sh
# MUTANT (G-RAIL-i — THE FIX FOR 24CONF-P31 UNDONE). Reverts `_process_argv`'s exec-shaped-flag scan in
# `scripts/hooks/guard-bash.sh` (commit 6de31b85c) to a no-op, restoring the exact pre-fix behaviour:
# `simple()` still treats any verb outside the fixed `WRAPPERS` set as one opaque leaf command, so a denied
# verb (or a HEAD-mover) named behind `find`'s own `-exec`/`-execdir` — or any other program's own
# exec-shaped flag — is once again invisible to `denied()`/`HEAD_MOVERS`. `simple()`, `SHELLS`, `eval`
# handling, `WRAPPERS`, and every other layer are left untouched; only the ONE loop this unit's fix added is
# cut — the same "the new code is simply gone" shape as this unit's own acceptance discipline requires
# (CONTRACT.md §5e, "a fix keyed on the literal string find... passes every test... and fails" the
# generality one — this mutant removes the fix entirely, so ALL of G-RAIL-i's attack-shape tests must fail).
#
# MEASURED, NOT PREDICTED (tree pinned to 6de31b85c):
#   TestGRail_i_FindExecHidesADeniedVerb — RED: `find -exec`/`-execdir` git push and each solo denied verb
#     are no longer denied for any role — `_process_argv` never looks inside `find`'s own argument list.
#   TestGRail_i_UnenumeratedWrapperWithExecShapedFlagStillHidesADeniedVerb — RED: same, via the synthetic
#     never-enumerated wrapper — there is no flag-shape scan left to catch either spelling.
#   TestGRail_i_FindExecHidesAHeadMoverCommit — RED: a `git commit` hidden behind `find -exec` again lands
#     a forbidden file with no block, since `pre()`'s `HEAD_MOVERS` scan only ever sees the top-level `find`
#     invocation `invocations()` returns.
#   TestGRail_i_ExecOfANonDeniedCommandIsFree, TestGRail_i_MentionInsideFindIsStillFree — unaffected: both
#     assert commands stay UNBLOCKED, and reverting a check that only ever adds denials cannot newly block
#     anything that was already free.
#   TestGRail_a/b/c/d/e/f/g/h — unaffected: none of those gates exercise an exec-shaped flag at all.
set -eu
s=scripts/hooks/guard-bash.sh

anchor='        if a.startswith("-") and "exec" in a.lstrip("-").lower():'
nold="$(grep -c -F -- "${anchor}" "${s}" || true)"
if [ "${nold}" -ne 1 ]; then
    echo "i-exec-flag-backstop-reverted: expected exactly one exec-shaped-flag anchor line in ${s}; found ${nold}." >&2
    echo "        Re-author this mutant." >&2
    exit 1
fi

python3 - "${s}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path, encoding="utf-8") as f:
    s = f.read()
old = '''    for k, a in enumerate(args):
        if a.startswith("-") and "exec" in a.lstrip("-").lower():
            nested = []
            for t in args[k + 1:]:
                if t in (";", "+"):
                    break
                nested.append(t)
            if nested:
                _process_argv(nested, depth + 1, out)
'''
new = '''    pass  # MUTANT i-exec-flag-backstop-reverted: 24CONF-P31 backstop removed
'''
assert s.count(old) == 1, "exec-shaped-flag backstop block not found exactly once"
s = s.replace(old, new, 1)
with open(path, "w", encoding="utf-8") as f:
    f.write(s)
PYEOF

if grep -q -F -- "${anchor}" "${s}"; then
    echo "i-exec-flag-backstop-reverted: the exec-shaped-flag anchor is still present in ${s} — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F -- 'MUTANT i-exec-flag-backstop-reverted' "${s}"; then
    echo "i-exec-flag-backstop-reverted: the mutated marker line is not present — the anchor moved." >&2
    exit 1
fi
sh -n "${s}"
