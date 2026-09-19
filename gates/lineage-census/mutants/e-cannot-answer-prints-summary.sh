#!/usr/bin/env sh
# MUTANT e-cannot-answer-prints-summary (gates/lineage-census, 24LINEAGE-P2 acceptance): CANNOT ANSWER also prints a summary line (a claim the census ran).
#
# Mutates scripts/lineage.sh. Runs from the repo root. The anchor must occur exactly 1 time(s) -- if the script was
# reworded the mutant refuses (RE-DERIVE it, never re-point it) -- and the result is verified against the FILE
# and against `git diff`, never against a comment.
set -eu
f="scripts/lineage.sh"
if [ ! -f "${f}" ]; then
    echo "mutant e-cannot-answer-prints-summary: ${f} is missing" >&2
    exit 1
fi
python3 - "${f}" <<'PY'
import sys
p = sys.argv[1]
old = "printf 'LINEAGE: CANNOT ANSWER — %s\\n' \"$1\""
new = "printf 'LINEAGE: CANNOT ANSWER — %s\\n' \"$1\"\n    printf 'LINEAGE: files=0 json-bindings=0 violations=0\\n'"
want = 1
s = open(p, encoding="utf-8").read()
n = s.count(old)
if n != want:
    sys.exit("mutant e-cannot-answer-prints-summary: anchor occurs %d time(s), want %d -- the script was reworded; RE-DERIVE" % (n, want))
t = s.replace(old, new)
if t == s:
    sys.exit("mutant e-cannot-answer-prints-summary: replacement is a no-op")
open(p, "w", encoding="utf-8").write(t)
r = open(p, encoding="utf-8").read()
if r != t or new not in r:
    sys.exit("mutant e-cannot-answer-prints-summary: the mutation did not land in the file")
PY
if git diff --quiet -- "${f}"; then
    echo "mutant e-cannot-answer-prints-summary: git sees no change in ${f} -- the mutation did not take (docs/04 #3)" >&2
    exit 1
fi
echo "mutant e-cannot-answer-prints-summary applied: ${f}"
