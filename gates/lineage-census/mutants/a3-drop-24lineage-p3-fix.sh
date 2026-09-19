#!/usr/bin/env sh
# MUTANT a3-drop-24lineage-p3-fix (gates/lineage-census, 24LINEAGE-P3 acceptance): revert the round-3 DENY
# widening (ling-flash|ring-flash on the existing ling-mini|ring-1t line; minimax-([a-z]+-)?[0-9]; step-3 /
# step1x) back to the pre-fix DENY: the defect g_lin_a3_sibling_spellings_test.go exists to catch.
#
# Mutates scripts/lineage.sh. Runs from the repo root. The anchor must occur exactly 1 time(s) -- if the script
# was reworded the mutant refuses (RE-DERIVE it, never re-point it) -- and the result is verified against the
# FILE and against `git diff`, never against a comment.
set -eu
f="scripts/lineage.sh"
if [ ! -f "${f}" ]; then
    echo "mutant a3-drop-24lineage-p3-fix: ${f} is missing" >&2
    exit 1
fi
python3 - "${f}" <<'PY'
import sys
p = sys.argv[1]
old = (
    "DENY_LONG=\"${DENY_LONG}|ling-mini|ring-1t|ling-flash|ring-flash\"\n"
    "DENY_SHORT='bge-|gte-|bgem3|(^|[^[:alnum:]])(bge|gte)[_:]|yi[-:][0-9]|(^|[^[:alnum:]])yi[-:][a-z]'\n"
    "DENY_SHORT=\"${DENY_SHORT}|(^|[^[:alnum:]])yi[0-9]|(^|[^[:alnum:]])minimax-m[0-9]\"\n"
    "DENY_SHORT=\"${DENY_SHORT}|(^|[^[:alnum:]])minimax-([a-z]+-)?[0-9]\"\n"
    "DENY_SHORT=\"${DENY_SHORT}|(^|[^[:alnum:]])step-3|(^|[^[:alnum:]])step1x\"\n"
)
new = (
    "DENY_LONG=\"${DENY_LONG}|ling-mini|ring-1t\"\n"
    "DENY_SHORT='bge-|gte-|bgem3|(^|[^[:alnum:]])(bge|gte)[_:]|yi[-:][0-9]|(^|[^[:alnum:]])yi[-:][a-z]'\n"
    "DENY_SHORT=\"${DENY_SHORT}|(^|[^[:alnum:]])yi[0-9]|(^|[^[:alnum:]])minimax-m[0-9]\"\n"
)
want = 1
s = open(p, encoding="utf-8").read()
n = s.count(old)
if n != want:
    sys.exit("mutant a3-drop-24lineage-p3-fix: anchor occurs %d time(s), want %d -- the script was reworded; RE-DERIVE" % (n, want))
t = s.replace(old, new)
if t == s:
    sys.exit("mutant a3-drop-24lineage-p3-fix: replacement is a no-op")
open(p, "w", encoding="utf-8").write(t)
r = open(p, encoding="utf-8").read()
if r != t or old in r:
    sys.exit("mutant a3-drop-24lineage-p3-fix: the mutation did not land in the file")
PY
if git diff --quiet -- "${f}"; then
    echo "mutant a3-drop-24lineage-p3-fix: git sees no change in ${f} -- the mutation did not take (docs/04 #3)" >&2
    exit 1
fi
echo "mutant a3-drop-24lineage-p3-fix applied: ${f}"
