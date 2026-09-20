#!/usr/bin/env sh
# MUTANT a2-drop-24conf-p7-fix (gates/lineage-census, 24CONF-P7 acceptance): revert the r158 DENY widening
# (ling-mini|ring-1t; (bge|gte)_ -> (bge|gte)[_:]; yi[0-9]; minimax-m[0-9]) back to the pre-fix DENY: the
# defect g_lin_a2_missed_spellings_test.go exists to catch.
#
# Mutates scripts/lineage.sh. Runs from the repo root. The anchor must occur exactly 1 time(s) -- if the script
# was reworded the mutant refuses (RE-DERIVE it, never re-point it) -- and the result is verified against the
# FILE and against `git diff`, never against a comment.
#
# RE-DERIVED 2026-09-20 (D-8 grammar-anchor landing, 21955173e): the original anchor no longer occurs --
# `24LINEAGE-P3`'s D-8 fix restructured the same DENY_SHORT block onto four lines (yi[0-9]; a widened
# `minimax-[a-z-]*[0-9]`; a grammar-anchored `(ling|ring)-[[:alnum:]][[:alnum:].-]*` replacing the
# ling-mini/ring-1t enumeration that used to live in DENY_LONG; step) instead of the three this mutant was
# written against. Re-derived to revert the SAME four lines back to the single pre-24CONF-P7 DENY_SHORT
# line, leaving the (separately-owed) step line untouched -- this unit's own gate is 24CONF-P7's six
# original bare tags, not the step family 24LINEAGE-P3 added later. Verified via --apply-all this round
# (build/sweep-r160.out showed this mutant, alongside `a`/`a3`, FAILED TO APPLY against the landed code).
set -eu
f="scripts/lineage.sh"
if [ ! -f "${f}" ]; then
    echo "mutant a2-drop-24conf-p7-fix: ${f} is missing" >&2
    exit 1
fi
python3 - "${f}" <<'PY'
import sys
p = sys.argv[1]
old = (
    "DENY_SHORT='bge-|gte-|bgem3|(^|[^[:alnum:]])(bge|gte)[_:]|yi[-:][0-9]|(^|[^[:alnum:]])yi[-:][a-z]'\n"
    "DENY_SHORT=\"${DENY_SHORT}|(^|[^[:alnum:]])yi[0-9]\"\n"
    "DENY_SHORT=\"${DENY_SHORT}|(^|[^[:alnum:]])minimax-[a-z-]*[0-9]\"\n"
    "DENY_SHORT=\"${DENY_SHORT}|(^|[^[:alnum:]])(ling|ring)-[[:alnum:]][[:alnum:].-]*\"\n"
)
new = "DENY_SHORT='bge-|gte-|bgem3|(^|[^[:alnum:]])(bge|gte)_|yi[-:][0-9]|(^|[^[:alnum:]])yi[-:][a-z]'\n"
want = 1
s = open(p, encoding="utf-8").read()
n = s.count(old)
if n != want:
    sys.exit("mutant a2-drop-24conf-p7-fix: anchor occurs %d time(s), want %d -- the script was reworded; RE-DERIVE" % (n, want))
t = s.replace(old, new)
if t == s:
    sys.exit("mutant a2-drop-24conf-p7-fix: replacement is a no-op")
open(p, "w", encoding="utf-8").write(t)
r = open(p, encoding="utf-8").read()
if r != t or old in r:
    sys.exit("mutant a2-drop-24conf-p7-fix: the mutation did not land in the file")
PY
if git diff --quiet -- "${f}"; then
    echo "mutant a2-drop-24conf-p7-fix: git sees no change in ${f} -- the mutation did not take (docs/04 #3)" >&2
    exit 1
fi
echo "mutant a2-drop-24conf-p7-fix applied: ${f}"
