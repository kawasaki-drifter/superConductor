#!/usr/bin/env sh
# MUTANT i-prefix-credit (gates/lineage-census, G-LIN-i, CONTRACT.md §9): the attestation lookup becomes a
# substring match instead of an exact-line match. An `ATTESTED: gpt-oss:20b` row now silently also attests
# `gpt-oss:120b` (and anything else containing `gpt-oss:20b` as a substring) -- exactly the "no prefix
# credit" property §9 names, and a real bug a careless `-Fxq` -> `-Fq` edit would ship.
#
# Mutates scripts/lineage.sh. Runs from the repo root. The anchor must occur exactly 1 time(s) -- if the
# script was reworded the mutant refuses (RE-DERIVE it, never re-point it) -- and the result is verified
# against the FILE and against `git diff`, never against a comment.
set -eu
f="scripts/lineage.sh"
if [ ! -f "${f}" ]; then
    echo "mutant i-prefix-credit: ${f} is missing" >&2
    exit 1
fi
python3 - "${f}" <<'PY'
import sys
p = sys.argv[1]
old = 'if [ -s "${attested}" ] && grep -Fxq "${lname}" "${attested}"; then'
new = 'if [ -s "${attested}" ] && grep -Fq "${lname}" "${attested}"; then'
want = 1
s = open(p, encoding="utf-8").read()
n = s.count(old)
if n != want:
    sys.exit("mutant i-prefix-credit: anchor occurs %d time(s), want %d -- the script was reworded; RE-DERIVE" % (n, want))
t = s.replace(old, new)
if t == s:
    sys.exit("mutant i-prefix-credit: replacement is a no-op")
open(p, "w", encoding="utf-8").write(t)
r = open(p, encoding="utf-8").read()
if r != t or old in r:
    sys.exit("mutant i-prefix-credit: the mutation did not land in the file")
PY
if git diff --quiet -- "${f}"; then
    echo "mutant i-prefix-credit: git sees no change in ${f} -- the mutation did not take (docs/04 #3)" >&2
    exit 1
fi
echo "mutant i-prefix-credit applied: ${f}"
