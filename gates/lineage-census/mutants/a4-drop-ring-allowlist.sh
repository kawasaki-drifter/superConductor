#!/usr/bin/env sh
# MUTANT a4-drop-ring-allowlist (gates/lineage-census, 24LINEAGE-P4 / G-LIN-a4): drop the ALLOW_SHORT
# widening line that backstops ordinary technical-English ring- compounds (ring-0, ring-3,
# ring-signature, ring-shaped, ring-around, ring-topology, ring-oscillator, ring-terminal) against
# D-8's grammar-anchored DENY_SHORT catching more than model tags. This is the exact false-positive
# regression G-LIN-a4 exists to catch: without this line each of the eight compounds matches
# DENY_SHORT and matches no ALLOW_SHORT entry, so the census reports them as violations again.
# g_lin_a4_ring_allowlist_gap_test.go's eight subtests must go RED under this mutant; every OTHER
# gate in this unit (the collision fixtures the original ten-entry ALLOW_SHORT line covers, the
# a2/a3/a5 DENY_SHORT tables) must stay GREEN -- this drops only the second line, not the first.
#
# Mutates scripts/lineage.sh. Runs from the repo root. The anchor must occur exactly 1 time(s) -- if
# the script was reworded the mutant refuses (RE-DERIVE it, never re-point it) -- and the result is
# verified against the FILE and against `git diff`, never against a comment.
set -eu
f="scripts/lineage.sh"
if [ ! -f "${f}" ]; then
    echo "mutant a4-drop-ring-allowlist: ${f} is missing" >&2
    exit 1
fi
python3 - "${f}" <<'PY'
import sys
p = sys.argv[1]
old = 'ALLOW_SHORT="${ALLOW_SHORT}|ring-0|ring-3|ring-signature|ring-shaped|ring-around|ring-topology|ring-oscillator|ring-terminal"\n'
want = 1
s = open(p, encoding="utf-8").read()
n = s.count(old)
if n != want:
    sys.exit("mutant a4-drop-ring-allowlist: anchor occurs %d time(s), want %d -- the script was reworded; RE-DERIVE" % (n, want))
t = s.replace(old, "", 1)
if t == s:
    sys.exit("mutant a4-drop-ring-allowlist: replacement is a no-op")
open(p, "w", encoding="utf-8").write(t)
r = open(p, encoding="utf-8").read()
if r != t or old in r:
    sys.exit("mutant a4-drop-ring-allowlist: the mutation did not land in the file")
PY
if git diff --quiet -- "${f}"; then
    echo "mutant a4-drop-ring-allowlist: git sees no change in ${f} -- the mutation did not take (docs/04 #3)" >&2
    exit 1
fi
echo "mutant a4-drop-ring-allowlist applied: ${f}"
