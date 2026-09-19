#!/usr/bin/env sh
# MUTANT h-self-skip-removed (gates/lineage-census, 24LINEAGE-P2 acceptance): the census no longer skips ITSELF. It carries the family list on non-comment lines, so it judges its own DENY definition a violation and the real tree reds on the script that enforces it.
#
# Nothing but the post-commit `lineage.sh --check` on the real tree saw this before G-LIN-h.1.
#
# Mutates scripts/lineage.sh. Runs from the repo root. The anchor must occur exactly 1 time(s) -- if the script was
# reworded the mutant refuses (RE-DERIVE it, never re-point it) -- and the result is verified against the FILE
# and against `git diff`, never against a comment.
set -eu
f="scripts/lineage.sh"
if [ ! -f "${f}" ]; then
    echo "mutant h-self-skip-removed: ${f} is missing" >&2
    exit 1
fi
python3 - "${f}" <<'PY'
import sys
p = sys.argv[1]
old = "if [ \"${root}/${rel}\" = \"${selfpath}\" ]; then continue; fi"
new = "true"
want = 1
s = open(p, encoding="utf-8").read()
n = s.count(old)
if n != want:
    sys.exit("mutant h-self-skip-removed: anchor occurs %d time(s), want %d -- the script was reworded; RE-DERIVE" % (n, want))
t = s.replace(old, new)
if t == s:
    sys.exit("mutant h-self-skip-removed: replacement is a no-op")
open(p, "w", encoding="utf-8").write(t)
r = open(p, encoding="utf-8").read()
if r != t or old in r:
    sys.exit("mutant h-self-skip-removed: the mutation did not land in the file")
PY
if git diff --quiet -- "${f}"; then
    echo "mutant h-self-skip-removed: git sees no change in ${f} -- the mutation did not take (docs/04 #3)" >&2
    exit 1
fi
echo "mutant h-self-skip-removed applied: ${f}"
