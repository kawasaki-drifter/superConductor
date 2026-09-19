#!/usr/bin/env sh
# MUTANT g-count-every-file (gates/lineage-census, 24LINEAGE-P2 acceptance): the count counts every evidence file, bound or not.
#
# Mutates scripts/lineage.sh. Runs from the repo root. The anchor must occur exactly 1 time(s) -- if the script was
# reworded the mutant refuses (RE-DERIVE it, never re-point it) -- and the result is verified against the FILE
# and against `git diff`, never against a comment.
set -eu
f="scripts/lineage.sh"
if [ ! -f "${f}" ]; then
    echo "mutant g-count-every-file: ${f} is missing" >&2
    exit 1
fi
python3 - "${f}" <<'PY'
import sys
p = sys.argv[1]
old = "if [ -s \"${evtmp}\" ]; then nevidence=$((nevidence + 1)); fi"
new = "nevidence=$((nevidence + 1))"
want = 1
s = open(p, encoding="utf-8").read()
n = s.count(old)
if n != want:
    sys.exit("mutant g-count-every-file: anchor occurs %d time(s), want %d -- the script was reworded; RE-DERIVE" % (n, want))
t = s.replace(old, new)
if t == s:
    sys.exit("mutant g-count-every-file: replacement is a no-op")
open(p, "w", encoding="utf-8").write(t)
r = open(p, encoding="utf-8").read()
if r != t or new not in r:
    sys.exit("mutant g-count-every-file: the mutation did not land in the file")
PY
if git diff --quiet -- "${f}"; then
    echo "mutant g-count-every-file: git sees no change in ${f} -- the mutation did not take (docs/04 #3)" >&2
    exit 1
fi
echo "mutant g-count-every-file applied: ${f}"
