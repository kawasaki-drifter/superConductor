#!/usr/bin/env sh
# MUTANT b-comments-are-bindings (gates/lineage-census, 24LINEAGE-P2 acceptance): no comment leader is honoured: the rationale in a comment now reds.
#
# Mutates scripts/lineage.sh. Runs from the repo root. The anchor must occur exactly 1 time(s) -- if the script was
# reworded the mutant refuses (RE-DERIVE it, never re-point it) -- and the result is verified against the FILE
# and against `git diff`, never against a comment.
set -eu
f="scripts/lineage.sh"
if [ ! -f "${f}" ]; then
    echo "mutant b-comments-are-bindings: ${f} is missing" >&2
    exit 1
fi
python3 - "${f}" <<'PY'
import sys
p = sys.argv[1]
old = "'#'* | '//'* | '<!--'*) : ;;"
new = "'@@no-comment-leaders@@'*) : ;;"
want = 1
s = open(p, encoding="utf-8").read()
n = s.count(old)
if n != want:
    sys.exit("mutant b-comments-are-bindings: anchor occurs %d time(s), want %d -- the script was reworded; RE-DERIVE" % (n, want))
t = s.replace(old, new)
if t == s:
    sys.exit("mutant b-comments-are-bindings: replacement is a no-op")
open(p, "w", encoding="utf-8").write(t)
r = open(p, encoding="utf-8").read()
if r != t or new not in r:
    sys.exit("mutant b-comments-are-bindings: the mutation did not land in the file")
PY
if git diff --quiet -- "${f}"; then
    echo "mutant b-comments-are-bindings: git sees no change in ${f} -- the mutation did not take (docs/04 #3)" >&2
    exit 1
fi
echo "mutant b-comments-are-bindings applied: ${f}"
