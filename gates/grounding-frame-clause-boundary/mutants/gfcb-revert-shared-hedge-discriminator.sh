#!/usr/bin/env sh
# MUTANT for G-FCB-rest-subclause-shared-hedge (CONTRACT.md §6 item 9, FCB-7/FCB-8, 24GROUND-P60):
# deletes the shared-hedge/coordinated-complement discriminator `frameOperatorsScoped` added, reverting
# to treating every piece of `rest` after a split as independently scoped, with no forward-hedge-carry.
#
# THE DEFECT: a bare, operator-less second piece of a two-piece `rest` (e.g. "...expected to enter
# trials in 2027, with full production in 2029.") never inherits the first piece's hedge again — a claim
# stating only the coordinated complement ("Project Grayburn will have full production in 2029.") is
# wrongly ADMITTED, the exact FCB-7 finding this unit exists to catch.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/api/grounding/support.go"

if ! grep -qF 'frameHedgeTakesInfinitive(subs[0])' "${f}"; then
  echo "mutant gfcb-revert-shared-hedge-discriminator: the discriminator condition not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

python3 - "$f" <<'PYEOF'
import re
import sys
path = sys.argv[1]
src = open(path).read()
pattern = re.compile(
    r'if len\(firstOps\) > 0 && frameHedgeTakesInfinitive\(subs\[0\]\) &&\s*'
    r'strings\.HasPrefix\(strings\.TrimSpace\(sub\), "with "\) \{'
)
new_src, n = pattern.subn('if false { // mutant gfcb-revert-shared-hedge-discriminator: discriminator deleted', src, count=1)
if n != 1:
    print("mutant gfcb-revert-shared-hedge-discriminator: exact discriminator condition not matched — the mutant misread the source", file=sys.stderr)
    sys.exit(1)
open(path, "w").write(new_src)
PYEOF

if ! grep -qF 'if false { // mutant gfcb-revert-shared-hedge-discriminator' "${f}"; then
  echo "mutant gfcb-revert-shared-hedge-discriminator: the neutralised condition was not written — the mutation did not apply" >&2
  exit 1
fi
echo "mutant applied: the shared-hedge coordinated-complement discriminator is now unreachable (if false)"
