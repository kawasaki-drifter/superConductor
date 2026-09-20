#!/usr/bin/env sh
# MUTANT e-grep-status-ignored (gates/lineage-census, 24LINEAGE-P2 acceptance): a grep that could not read a file is treated as no match.
#
# Mutates scripts/lineage.sh. Runs from the repo root. The anchor must occur exactly 4 time(s) -- if the script was
# reworded the mutant refuses (RE-DERIVE it, never re-point it) -- and the result is verified against the FILE
# and against `git diff`, never against a comment.
#
# RE-DERIVED 2026-09-20 (D-8 grammar-anchor landing, 21955173e): anchor count was 3, is now 4 -- D-8 added a
# new `allow_filter()` helper (the ling/ring ALLOW_SHORT line-granular judge) with its own `grep`+rc-check
# call site, same shape as the three this mutant already covered. Widened to 4 so all call sites stay
# mutated together; a grep-status check left unmutated at any site would make this mutant partial, not wrong,
# but the effect (a read failure treated as no-match) is the same defect at every site so there is no reason
# to leave one uncovered. Verified via --apply-all this round (build/sweep-r160.out: "anchor occurs 4
# time(s), want 3").
#
# RE-DERIVED again 2026-09-20 (G-LIN-i attestation arm, `24LINEAGE-P5` item 5, landed 9ff82d6ae): anchor
# count was 4, is now 6 -- the attestation arm added two more `grep`+rc-check call sites of the identical
# shape: the manifest's own `ATTESTED:` read (scripts/lineage.sh ~line 164) and the clean-bindings isolation
# read (`grep -vFxf`, ~line 236). Same reasoning as the prior re-derivation: all six sites are the same
# defect class and stay mutated together. Found live by the reviewer's routine `--apply-all` acceptance
# sweep for G-LIN-i (build/sweep-review-round.out: "anchor occurs 6 time(s), want 4").
set -eu
f="scripts/lineage.sh"
if [ ! -f "${f}" ]; then
    echo "mutant e-grep-status-ignored: ${f} is missing" >&2
    exit 1
fi
python3 - "${f}" <<'PY'
import sys
p = sys.argv[1]
old = "if [ \"${rc}\" -gt 1 ]; then"
new = "if [ \"${rc}\" -gt 99 ]; then"
want = 6
s = open(p, encoding="utf-8").read()
n = s.count(old)
if n != want:
    sys.exit("mutant e-grep-status-ignored: anchor occurs %d time(s), want %d -- the script was reworded; RE-DERIVE" % (n, want))
t = s.replace(old, new)
if t == s:
    sys.exit("mutant e-grep-status-ignored: replacement is a no-op")
open(p, "w", encoding="utf-8").write(t)
r = open(p, encoding="utf-8").read()
if r != t or new not in r:
    sys.exit("mutant e-grep-status-ignored: the mutation did not land in the file")
PY
if git diff --quiet -- "${f}"; then
    echo "mutant e-grep-status-ignored: git sees no change in ${f} -- the mutation did not take (docs/04 #3)" >&2
    exit 1
fi
echo "mutant e-grep-status-ignored applied: ${f}"
