#!/usr/bin/env sh
# MUTANT e-find-status-discarded (gates/lineage-census, 24LINEAGE-P2 acceptance): find's own exit status is ignored again: an unreadable dir is certified violations=0.
#
# Mutates scripts/lineage.sh. Runs from the repo root. The anchor must occur exactly 1 time(s) -- if the script was
# reworded the mutant refuses (RE-DERIVE it, never re-point it) -- and the result is verified against the FILE
# and against `git diff`, never against a comment.
set -eu
f="scripts/lineage.sh"
if [ ! -f "${f}" ]; then
    echo "mutant e-find-status-discarded: ${f} is missing" >&2
    exit 1
fi
python3 - "${f}" <<'PY'
import sys
p = sys.argv[1]
old = "if [ \"${find_rc}\" -ne 0 ]; then"
new = "if [ \"${find_rc}\" -lt 0 ]; then"
want = 1
s = open(p, encoding="utf-8").read()
n = s.count(old)
if n != want:
    sys.exit("mutant e-find-status-discarded: anchor occurs %d time(s), want %d -- the script was reworded; RE-DERIVE" % (n, want))
t = s.replace(old, new)
if t == s:
    sys.exit("mutant e-find-status-discarded: replacement is a no-op")
open(p, "w", encoding="utf-8").write(t)
r = open(p, encoding="utf-8").read()
if r != t or new not in r:
    sys.exit("mutant e-find-status-discarded: the mutation did not land in the file")
PY
if git diff --quiet -- "${f}"; then
    echo "mutant e-find-status-discarded: git sees no change in ${f} -- the mutation did not take (docs/04 #3)" >&2
    exit 1
fi
echo "mutant e-find-status-discarded applied: ${f}"
