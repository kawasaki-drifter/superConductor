#!/usr/bin/env sh
# MUTANT (G-CIT-k — THE FIX UNDONE, REPRODUCED). Reverts `scripts/citations.sh`'s census invocation to
# read the two ledger files straight off disk (`${root}/OPEN-FINDINGS.md`, `${root}/OPEN-FINDINGS-ARCHIVE.md`)
# instead of the git-index scratch copies (`${ledger_src}`, `${ledgerarchive_src}`) `08c166eb2` introduced.
#
# THE STORY. A future editor, reading the `-v ledger=` / `-v ledgerarchive=` lines in isolation, "restores"
# them to the obvious-looking `${root}/...` form — the git-index read above still runs and still populates
# `ledger_src`/`ledgerarchive_src`, so nothing looks deleted and no function goes unused; the two variables
# just stop being read by anything. The commit-time verdict is back to tracking the plain working tree.
#
# MEASURED, NOT PREDICTED (tree pinned to 51d444602, `git diff` non-empty):
#   TestGCITk_TheCommitTimeVerdictIgnoresUncommittedDiskState RED — the not-yet-staged row for `g` now
#     resolves off disk, so `violations=0` and the census exits 0 where the arm requires exit 1 / UNROUTED.
#   TestGCITa-TestGCITj (the unit's other nine arms) unaffected — none of their fixtures diverge disk state
#     from the git index (most never `git init` at all; `G-CIT-k` is the only arm this fix's branch is
#     reachable from), so the fallback-vs-index distinction this mutation erases is never exercised by them.
#
# Verified against CODE, never comments: the anchor is the two `-v` argument lines feeding the census awk
# program, the only place `ledger_src`/`ledgerarchive_src` are consumed.
set -eu
s=scripts/citations.sh

nold="$(grep -c -F -- '        -v ledger="${ledger_src}" \' "${s}" || true)"
if [ "${nold}" -ne 1 ]; then
    echo "gcit-k-commit-time-reverts-to-disk: expected exactly one '-v ledger=\"\${ledger_src}\"' line in" >&2
    echo "        ${s}; found ${nold}. Re-author this mutant." >&2
    exit 1
fi

python3 - "${s}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path, encoding="utf-8") as f:
    s = f.read()

old = (
    '        -v ledger="${ledger_src}" \\\n'
    '        -v ledgerarchive="${ledgerarchive_src}" \\\n'
)
new = (
    '        -v ledger="${root}/OPEN-FINDINGS.md" \\\n'
    '        -v ledgerarchive="${root}/OPEN-FINDINGS-ARCHIVE.md" \\\n'
)
assert s.count(old) == 1, "-v argument block anchor not found exactly once"
s = s.replace(old, new, 1)

with open(path, "w", encoding="utf-8") as f:
    f.write(s)
PYEOF

if grep -q -F -- '-v ledger="${ledger_src}"' "${s}"; then
    echo "gcit-k-commit-time-reverts-to-disk: the index-aware -v ledger= line survived — mutation did not" >&2
    echo "        apply." >&2
    exit 1
fi
if ! grep -q -F -- '-v ledger="${root}/OPEN-FINDINGS.md"' "${s}"; then
    echo "gcit-k-commit-time-reverts-to-disk: the reverted plain-disk -v ledger= line is not present —" >&2
    echo "        mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F -- 'ledger_src="${root}/OPEN-FINDINGS.md"' "${s}"; then
    echo "gcit-k-commit-time-reverts-to-disk: the git-index read block itself was removed as well. It must" >&2
    echo "        SURVIVE unused — the RED must attribute to the awk invocation no longer READING it, not" >&2
    echo "        to a missing block." >&2
    exit 1
fi
sh -n "${s}"
