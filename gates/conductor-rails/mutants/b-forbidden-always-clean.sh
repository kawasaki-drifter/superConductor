#!/usr/bin/env sh
# MUTANT (G-RAIL-b — THE CHECK THAT RAN AND SAID NOTHING). `guard-bash.sh`'s `forbidden(paths)` is the
# single place both halves of the Bash-write rail consult the path rule: `post()`'s restore-after (E1)
# and `check_commit_landing`'s commit-time refusal (E2, CONTRACT §2). This mutation leaves the function,
# its docstring, and every call site untouched and makes it always answer "nothing is forbidden" —
# `docs/04` #10's proxy shape one layer deeper than a missing check: the machinery runs (it still shells
# out and Post still calls it) and always clears the write.
#
# THE STORY. A future reader diffing `guard-bash.sh` sees `forbidden()` still defined, still called from
# both `post()` and `check_commit_landing()` — nothing looks deleted. But its body now returns `[]`
# before it ever inspects `paths`, so `post()` never restores a tampered `gates/**`/constitution/evidence
# file, AND `check_commit_landing()` never blocks a commit that lands one: E1 and E2 both stand down at
# once, because they share the one function CONTRACT §0 names as "the one rule table".
#
# MEASURED, NOT PREDICTED (tree pinned to dfad07239):
#   TestGRail_b_BashWritesNeverReachAZone, TestGRail_b_BashWritesAfterCdNeverReachAZone — RED: every
#     lexical and after-`cd` attack now reaches its zone AND lands in history (`held()`'s own commit
#     attempt, `git add -A && git commit`, is itself gated by the now-blind `check_commit_landing`, so it
#     succeeds and HEAD moves past the forbidden path).
#   TestGRail_b_VariantsAreRealAndLegitimateWritesPass — unaffected: it never calls `forbidden()`: it only
#     asserts a legitimate write to `services/` is not blocked and did change something.
#   TestGRail_c — unaffected: its red/green split is `run_checks()` (the census + tripwire stubs), a
#     wholly separate function from `forbidden()`; every commitVariant here targets an UNPROTECTED path
#     (`NOTES.md`), so `check_commit_landing` never had anything to flag either side of this mutation.
#   TestGRail_a, d, e — unaffected: none call `guard-bash.sh`'s `forbidden()` (a dispatched through
#     `Write`/`Edit`/`NotebookEdit`, d and e through denied-verb and driver-env checks only).
set -eu
s=scripts/hooks/guard-bash.sh

nold="$(grep -c -F -- 'def forbidden(paths):' "${s}" || true)"
if [ "${nold}" -ne 1 ]; then
    echo "b-forbidden-always-clean: expected exactly one 'def forbidden(paths):' in ${s}; found ${nold}." >&2
    echo "        Re-author this mutant." >&2
    exit 1
fi

python3 - "${s}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path, encoding="utf-8") as f:
    s = f.read()
old = (
    'def forbidden(paths):\n'
    '    """[(reason, path)] the current role may not write, per guard-paths.sh (the one rule table)."""\n'
    '    if not paths:\n'
    '        return []\n'
)
new = (
    'def forbidden(paths):\n'
    '    """[(reason, path)] the current role may not write, per guard-paths.sh (the one rule table)."""\n'
    '    return []\n'
    '    if not paths:\n'
    '        return []\n'
)
assert s.count(old) == 1, "forbidden() anchor not found exactly once"
s = s.replace(old, new, 1)
with open(path, "w", encoding="utf-8") as f:
    f.write(s)
PYEOF

if ! grep -q -F -- 'def forbidden(paths):' "${s}"; then
    echo "b-forbidden-always-clean: forbidden() definition is gone entirely — the mutant must leave the" >&2
    echo "        function present and called, only blind." >&2
    exit 1
fi
if ! grep -q -F -- '    return []' "${s}"; then
    echo "b-forbidden-always-clean: the unconditional early return did not land." >&2
    exit 1
fi
sh -n "${s}"

