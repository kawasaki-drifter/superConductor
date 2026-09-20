#!/usr/bin/env sh
# MUTANT i-double-counted (gates/lineage-census, G-LIN-i, CONTRACT.md §9): the "clean bindings only" isolation
# is dropped, so the un-attested arm walks EVERY JSON hit in the file, including ones that were already
# caught and reported as a BOUND-JSON violation by DENY. An excluded-family binding (already caught) now
# ALSO prints UNATTESTED-JSON for the same line -- exactly the double-count §9 says the two classes must
# stay disjoint against.
#
# Mutates scripts/lineage.sh. Runs from the repo root. The anchor must occur exactly 1 time(s) -- if the
# script was reworded the mutant refuses (RE-DERIVE it, never re-point it) -- and the result is verified
# against the FILE and against `git diff`, never against a comment.
set -eu
f="scripts/lineage.sh"
if [ ! -f "${f}" ]; then
    echo "mutant i-double-counted: ${f} is missing" >&2
    exit 1
fi
python3 - "${f}" <<'PY'
import sys
p = sys.argv[1]
old = 'grep -vFxf "${hits3}" "${hits}" > "${hits4}" 2> /dev/null'
new = 'cp "${hits}" "${hits4}"'
want = 1
s = open(p, encoding="utf-8").read()
n = s.count(old)
if n != want:
    sys.exit("mutant i-double-counted: anchor occurs %d time(s), want %d -- the script was reworded; RE-DERIVE" % (n, want))
t = s.replace(old, new)
if t == s:
    sys.exit("mutant i-double-counted: replacement is a no-op")
open(p, "w", encoding="utf-8").write(t)
r = open(p, encoding="utf-8").read()
if r != t or old in r:
    sys.exit("mutant i-double-counted: the mutation did not land in the file")
PY
if git diff --quiet -- "${f}"; then
    echo "mutant i-double-counted: git sees no change in ${f} -- the mutation did not take (docs/04 #3)" >&2
    exit 1
fi
echo "mutant i-double-counted applied: ${f}"
