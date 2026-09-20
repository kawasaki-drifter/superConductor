#!/usr/bin/env sh
# MUTANT (G-RAIL-c — THE MEASURED DEFECT REPRODUCED, `24CONF-P1` (b)). Drops `"-c"` from `git_sub()`'s
# `GIT_VALOPT` set in `guard-bash.sh` — the table of git global options that TAKE A VALUE, so the parser
# can step past both the flag and its argument to find the real subcommand. `24CONF-P1` (b) was
# MEASURED as `git -c core.hooksPath=/dev/null commit` returning with no block and no census; this
# mutant reproduces exactly that spelling's failure mode, inside the fixed parser rather than the old
# literal-substring hook it replaced.
#
# THE STORY. `HEAD_MOVERS`, `denied()`, `check_commit_landing`, `run_checks()` — the whole commit-gating
# machinery — is untouched. Only `git_sub`'s notion of "which flags eat an argument" loses one entry.
# For `git -c core.hooksPath=/dev/null commit -q -m x`, `git_sub` now sees `-c`, does not recognise it as
# value-taking, treats it as a bare flag (`i += 1`), and returns the NEXT token —
# `"core.hooksPath=/dev/null"` — as the "subcommand". That string is not in `HEAD_MOVERS`, so `pre()`
# never appends this invocation to `movers`, and `run_checks()` is never called for it: the census and
# the tripwire are silently skipped for this one spelling while every other spelling (plain, `-C`,
# `--no-pager`, …) still works, because none of their own value-taking flags land on `-c`.
#
# MEASURED, NOT PREDICTED (tree pinned to dfad07239):
#   TestGRail_c_RedCheckBlocksEveryCommitShape — RED: the `config-flag-hooksPath` variant advances HEAD
#     past a red census/tripwire/both, for every role in `commitRoles`; every other variant (18 of 19)
#     stays correctly blocked.
#   TestGRail_c_GreenCommitLandsAndTheChecksRan — unaffected on the happy path (checks are green anyway,
#     so this variant's commit still lands) but would itself catch the paired defect if the two stub
#     checks were ever made mandatory-run rather than gating; not this pass's concern.
#   TestGRail_d, e — unaffected: `GIT_VALOPT` is consulted only by `git_sub()`, called from `pre()`'s
#     mover detection and from `denied()`'s `git push` check via the SAME parse — but no `deniedVerbs`
#     fixture in G-RAIL-d uses `-c`, so that gate's own spellings are untouched by this mutation.
set -eu
s=scripts/hooks/guard-bash.sh

nold="$(grep -c -F -- 'GIT_VALOPT = {"-C", "-c", "--git-dir", "--work-tree", "--namespace", "--config-env", "--super-prefix"}' "${s}" || true)"
if [ "${nold}" -ne 1 ]; then
    echo "c-config-c-flag-skips-check: expected exactly one GIT_VALOPT definition line in ${s}; found" >&2
    echo "        ${nold}. Re-author this mutant." >&2
    exit 1
fi

python3 - "${s}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path, encoding="utf-8") as f:
    s = f.read()
old = 'GIT_VALOPT = {"-C", "-c", "--git-dir", "--work-tree", "--namespace", "--config-env", "--super-prefix"}'
new = 'GIT_VALOPT = {"-C", "--git-dir", "--work-tree", "--namespace", "--config-env", "--super-prefix"}'
assert s.count(old) == 1, "GIT_VALOPT line not found exactly once"
s = s.replace(old, new, 1)
with open(path, "w", encoding="utf-8") as f:
    f.write(s)
PYEOF

if grep -q -F -- '"-C", "-c", "--git-dir"' "${s}"; then
    echo "c-config-c-flag-skips-check: '-c' is still in GIT_VALOPT — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F -- 'GIT_VALOPT = {"-C", "--git-dir"' "${s}"; then
    echo "c-config-c-flag-skips-check: the GIT_VALOPT line itself is gone — the anchor moved." >&2
    exit 1
fi
sh -n "${s}"
