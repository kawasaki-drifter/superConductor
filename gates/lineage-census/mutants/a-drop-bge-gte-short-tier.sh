#!/usr/bin/env sh
# MUTANT a-drop-bge-gte-short-tier (gates/lineage-census, 24LINEAGE-P2 acceptance): delete the short tier's bge-/gte-/bgem3/bge[_:]/gte[_:] arms (the embedder/reranker families).
#
# Mutates scripts/lineage.sh. Runs from the repo root. The anchor must occur exactly 1 time(s) -- if the script was
# reworded the mutant refuses (RE-DERIVE it, never re-point it) -- and the result is verified against the FILE
# and against `git diff`, never against a comment.
#
# RE-DERIVED 2026-09-19 (r158/24CONF-P7): the anchor was `(bge|gte)_`; the fix widened it to `(bge|gte)[_:]`
# (catches the colon-tag form, e.g. `bge:large`) so the literal substring this mutant matched stopped
# occurring. Re-pointed at the new text, same defect (drop the whole short-tier bge/gte arm).
set -eu
f="scripts/lineage.sh"
if [ ! -f "${f}" ]; then
    echo "mutant a-drop-bge-gte-short-tier: ${f} is missing" >&2
    exit 1
fi
python3 - "${f}" <<'PY'
import sys
p = sys.argv[1]
old = "DENY_SHORT='bge-|gte-|bgem3|(^|[^[:alnum:]])(bge|gte)[_:]|"
new = "DENY_SHORT='"
want = 1
s = open(p, encoding="utf-8").read()
n = s.count(old)
if n != want:
    sys.exit("mutant a-drop-bge-gte-short-tier: anchor occurs %d time(s), want %d -- the script was reworded; RE-DERIVE" % (n, want))
t = s.replace(old, new)
if t == s:
    sys.exit("mutant a-drop-bge-gte-short-tier: replacement is a no-op")
open(p, "w", encoding="utf-8").write(t)
r = open(p, encoding="utf-8").read()
if r != t or new not in r:
    sys.exit("mutant a-drop-bge-gte-short-tier: the mutation did not land in the file")
PY
if git diff --quiet -- "${f}"; then
    echo "mutant a-drop-bge-gte-short-tier: git sees no change in ${f} -- the mutation did not take (docs/04 #3)" >&2
    exit 1
fi
echo "mutant a-drop-bge-gte-short-tier applied: ${f}"
