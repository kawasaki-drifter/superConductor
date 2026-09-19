#!/usr/bin/env sh
# MUTANT a-drop-inclusionai-org (gates/lineage-census, 24LINEAGE-P2 acceptance): delete the inclusionAI org token, so Ling/Ring published under it are no longer a family member.
#
# Mutates scripts/lineage.sh. Runs from the repo root. The anchor must occur exactly 1 time(s) -- if the script was
# reworded the mutant refuses (RE-DERIVE it, never re-point it) -- and the result is verified against the FILE
# and against `git diff`, never against a comment.
set -eu
f="scripts/lineage.sh"
if [ ! -f "${f}" ]; then
    echo "mutant a-drop-inclusionai-org: ${f} is missing" >&2
    exit 1
fi
python3 - "${f}" <<'PY'
import sys
p = sys.argv[1]
old = "seed-oss|inclusionai|rednote"
new = "seed-oss|rednote"
want = 1
s = open(p, encoding="utf-8").read()
n = s.count(old)
if n != want:
    sys.exit("mutant a-drop-inclusionai-org: anchor occurs %d time(s), want %d -- the script was reworded; RE-DERIVE" % (n, want))
t = s.replace(old, new)
if t == s:
    sys.exit("mutant a-drop-inclusionai-org: replacement is a no-op")
open(p, "w", encoding="utf-8").write(t)
r = open(p, encoding="utf-8").read()
if r != t or new not in r:
    sys.exit("mutant a-drop-inclusionai-org: the mutation did not land in the file")
PY
if git diff --quiet -- "${f}"; then
    echo "mutant a-drop-inclusionai-org: git sees no change in ${f} -- the mutation did not take (docs/04 #3)" >&2
    exit 1
fi
echo "mutant a-drop-inclusionai-org applied: ${f}"
