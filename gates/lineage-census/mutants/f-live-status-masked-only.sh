#!/usr/bin/env sh
# MUTANT f-live-status-masked-only (gates/lineage-census, 24LINEAGE-P2 acceptance): ollama's own exit status is masked, the empty-listing check stays: a listing cut off after some output is judged as if it were complete.
#
# Found at acceptance: the first version of this mutant (f-live-list-masked, as first written) claimed to disarm both
# checks but disarmed one, and it SURVIVED every gate -- the empty-listing check backed the status check up, so no
# G-LIN-f case could tell them apart. G-LIN-h.2 exists to make the status check load-bearing on its own.
#
# Mutates scripts/lineage.sh. Runs from the repo root. The anchor must occur exactly 1 time(s) -- if the script was
# reworded the mutant refuses (RE-DERIVE it, never re-point it) -- and the result is verified against the FILE
# and against `git diff`, never against a comment.
set -eu
f="scripts/lineage.sh"
if [ ! -f "${f}" ]; then
    echo "mutant f-live-status-masked-only: ${f} is missing" >&2
    exit 1
fi
python3 - "${f}" <<'PY'
import sys
p = sys.argv[1]
old = "listing=$(ollama list 2> /dev/null) || cannot "
new = "listing=$(ollama list 2> /dev/null || true) || cannot "
want = 1
s = open(p, encoding="utf-8").read()
n = s.count(old)
if n != want:
    sys.exit("mutant f-live-status-masked-only: anchor occurs %d time(s), want %d -- the script was reworded; RE-DERIVE" % (n, want))
t = s.replace(old, new)
if t == s:
    sys.exit("mutant f-live-status-masked-only: replacement is a no-op")
open(p, "w", encoding="utf-8").write(t)
r = open(p, encoding="utf-8").read()
if r != t or new not in r:
    sys.exit("mutant f-live-status-masked-only: the mutation did not land in the file")
PY
if git diff --quiet -- "${f}"; then
    echo "mutant f-live-status-masked-only: git sees no change in ${f} -- the mutation did not take (docs/04 #3)" >&2
    exit 1
fi
echo "mutant f-live-status-masked-only applied: ${f}"
