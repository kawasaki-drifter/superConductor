#!/usr/bin/env sh
# MUTANT (G-CIT-j — THE SHIPPED DEFECT, REPRODUCED). Reverts `scripts/citations.sh` to resolve rows against
# exactly one hard-coded file, `OPEN-FINDINGS.md`, and to scan `OPEN-FINDINGS-ARCHIVE.md` as an ordinary
# citing file instead of excluding its own row bodies — 24LEDGER-P3 itself, reintroduced by undoing the fix
# rather than by never having written it.
#
# THE STORY. A future editor "simplifies" the two-file read back to one — `parseLedgerFile` called twice
# looks like duplication once nobody remembers the archive split happened, and collapsing it to the original
# single inline read still compiles (it's awk; nothing type-checks) and still reads as "read the ledger".
#
# RE-DERIVED (not re-pointed) this round: `08c166eb2` (`G-CIT-k`) inserted a git-index read ahead of the
# `-v` argument block and renamed the two disk-path locals to `ledger_src`/`ledgerarchive_src`, which fed the
# same argument names (`ledger`, `ledgerarchive`) this mutant's awk-side anchors were never written against —
# only the shell-side `-v ledgerarchive="${root}/..."` line moved. The BEGIN-block anchors (awk-internal
# variable names `ledger`/`ledgerarchive`, `parseLedgerFile`) are untouched by that fix and unchanged here.
#
# MEASURED, NOT PREDICTED (this pass; tree pinned to cec2f0806, `git diff` non-empty):
#   subtest 1 ("a row that lives only in the archived ledger file still resolves") RED — census exits 1,
#     `UNROUTED` at both the archived file's own row line and the citing site.
#   subtest 2 ("a row-shaped line in an undeclared file does not resolve") green, unaffected — this
#     mutation does not touch how an UNDECLARED file is treated, only the two DECLARED ones.
#   subtest 3 ("the archived ledger's own row bodies are excluded from the citation scan") RED — with the
#     find-exclusion reverted, the archived ledger is scanned as an ordinary file and its own cross-
#     references become fresh UNROUTED violations.
#
# `TestGCITa`-`TestGCITk` (the unit's other nine arms, none of which construct an archived-ledger fixture, and
# `G-CIT-k`'s own fixture never diverges on the ARCHIVE file) are unaffected — verified separately, not by
# this script (they share no anchor with this mutation).
#
# Verified against CODE, never comments: the anchors are the find exclusion list, the `-v` argument block,
# and the BEGIN block's ledger-read logic — all three, or the census would still resolve the archive by
# accident. The post-conditions check the SPECIFIC argument line and BEGIN-block call, not a blanket
# substring match on `ledgerarchive` — `ledgerarchive_src`, the git-index read local `G-CIT-k` introduced,
# legitimately survives this mutation (dead, unconsumed, same as `gcit-k`'s own mutant leaves `ledger_src`).
set -eu
s=scripts/citations.sh

nfind="$(grep -c -F -- "! -name 'OPEN-FINDINGS.md' ! -name 'OPEN-FINDINGS-ARCHIVE.md' \\" "${s}" || true)"
narg="$(grep -c -F -- '-v ledgerarchive="${ledgerarchive_src}" \' "${s}" || true)"
nparse="$(grep -c -F -- 'nfound += parseLedgerFile(ledgerarchive)' "${s}" || true)"
if [ "${nfind}" -ne 1 ] || [ "${narg}" -ne 1 ] || [ "${nparse}" -ne 1 ]; then
    echo "gcit-j-1-hardcoded-single-ledger-file: expected exactly one find-exclusion line, one -v argument" >&2
    echo "        line and one parseLedgerFile(ledgerarchive) call in ${s}; found ${nfind}, ${narg}," >&2
    echo "        ${nparse}. Re-author this mutant." >&2
    exit 1
fi

python3 - "${s}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path, encoding="utf-8") as f:
    s = f.read()

old_find = "! -name 'OPEN-FINDINGS.md' ! -name 'OPEN-FINDINGS-ARCHIVE.md' \\\n"
new_find = "! -name 'OPEN-FINDINGS.md' \\\n"
assert s.count(old_find) == 1, "find-exclusion anchor not found exactly once"
s = s.replace(old_find, new_find, 1)

old_arg = (
    '        -v ledger="${ledger_src}" \\\n'
    '        -v ledgerarchive="${ledgerarchive_src}" \\\n'
    '        -v control="${root}/gates/D0/g09_finding_routing_test.go" \'\n'
)
new_arg = (
    '        -v ledger="${ledger_src}" \\\n'
    '        -v control="${root}/gates/D0/g09_finding_routing_test.go" \'\n'
)
assert s.count(old_arg) == 1, "-v argument block anchor not found exactly once"
s = s.replace(old_arg, new_arg, 1)

old_begin = (
    '    nfound = 0\n'
    '    nfound += parseLedgerFile(ledger)\n'
    '    nfound += parseLedgerFile(ledgerarchive)\n'
    '    if (nfound == 0) {\n'
    '        bad = "neither OPEN-FINDINGS.md nor OPEN-FINDINGS-ARCHIVE.md is readable under this root '
    '— one of them is the only thing that routes a finding to a lane, and their combined absence is '
    'not `everything is fine`"\n'
    '    }\n'
)
new_begin = (
    '    r = (getline line < ledger)\n'
    '    if (r < 0) {\n'
    '        bad = "the ledger OPEN-FINDINGS.md is unreadable or absent under this root '
    '— it is the only thing that routes a finding to a lane, and its absence is not '
    '`everything is fine`"\n'
    '    }\n'
    '    while (r > 0) {\n'
    '        if (substr(line, 1, 1) == "|") {\n'
    '            s = substr(line, 2)\n'
    '            p = index(s, "|")\n'
    '            if (p > 0) s = substr(s, 1, p - 1)\n'
    '            gsub(/[ \\t`*]/, "", s)\n'
    '            if (s ~ ("^" IDRE "$") && !(s in rows)) {\n'
    '                rows[s] = 1\n'
    '                nrows++\n'
    '            }\n'
    '        }\n'
    '        r = (getline line < ledger)\n'
    '    }\n'
    '    close(ledger)\n'
)
assert s.count(old_begin) == 1, "BEGIN-block ledger-read anchor not found exactly once"
s = s.replace(old_begin, new_begin, 1)

with open(path, "w", encoding="utf-8") as f:
    f.write(s)
PYEOF

if grep -q -F -- "! -name 'OPEN-FINDINGS.md' ! -name 'OPEN-FINDINGS-ARCHIVE.md' \\" "${s}"; then
    echo "gcit-j-1-hardcoded-single-ledger-file: the find-exclusion survived — mutation did not apply." >&2
    exit 1
fi
if grep -q -F -- '-v ledgerarchive=' "${s}"; then
    echo "gcit-j-1-hardcoded-single-ledger-file: the -v ledgerarchive= argument survived — mutation did" >&2
    echo "        not apply." >&2
    exit 1
fi
if grep -q -F -- 'parseLedgerFile(ledgerarchive)' "${s}"; then
    echo "gcit-j-1-hardcoded-single-ledger-file: the BEGIN block still calls parseLedgerFile(ledgerarchive)" >&2
    echo "        — mutation did not fully apply." >&2
    exit 1
fi
if ! grep -q -F -- '    r = (getline line < ledger)' "${s}"; then
    echo "gcit-j-1-hardcoded-single-ledger-file: the reverted single-file read is not present — mutation" >&2
    echo "        did not apply." >&2
    exit 1
fi
if ! grep -q -F -- 'function parseLedgerFile(file,   line, r, s, p) {' "${s}"; then
    echo "gcit-j-1-hardcoded-single-ledger-file: parseLedgerFile itself was removed as well. It must" >&2
    echo "        SURVIVE unused — the RED must attribute to the BEGIN block no longer CALLING it, not to" >&2
    echo "        a missing function." >&2
    exit 1
fi
sh -n "${s}"
