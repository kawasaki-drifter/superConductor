#!/usr/bin/env sh
# MUTANT for G-FCB-coordinate-clause-months / G-FCB-coordinate-clause-months-the-variant
# (CONTRACT.md §6 item 15, FCB-11/FCB-12, 24GROUND-P53 group A): deletes the comma-less coordinating-"so"
# carve-out `frameOperatorsScoped` added, reverting to requiring every operator the whole sentence
# contains, regardless of which "so"-joined clause it sits in.
#
# THE DEFECT: a sentence with no comma at all but a coordinating "so" ("It can be months before incidents
# are detected so NCSC recommends storing your most important logs for at least 6 months.") has
# frameClauseSplit return rest="" and lead the whole sentence, so frameOperatorsIn(lead) requires every
# operator on EITHER side of "so" of a claim about EITHER side — a claim stating only the clause AFTER
# "so" ("NCSC recommends storing your most important logs for at least 6 months.") is wrongly REFUSED,
# the exact FCB-11 finding this unit exists to catch.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/api/grounding/support.go"

if ! grep -qF 'if rest == "" && frameSentenceHasCoordinatingSo(sentence) {' "${f}"; then
  echo "mutant gfcb-revert-coordinate-clause-so: the carve-out condition not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

python3 - "$f" <<'PYEOF'
import re
import sys
path = sys.argv[1]
src = open(path).read()
pattern = re.compile(
    r'if rest == "" && frameSentenceHasCoordinatingSo\(sentence\) \{'
)
new_src, n = pattern.subn('if false { // mutant gfcb-revert-coordinate-clause-so: carve-out deleted', src, count=1)
if n != 1:
    print("mutant gfcb-revert-coordinate-clause-so: exact carve-out condition not matched — the mutant misread the source", file=sys.stderr)
    sys.exit(1)
open(path, "w").write(new_src)
PYEOF

if ! grep -qF 'if false { // mutant gfcb-revert-coordinate-clause-so' "${f}"; then
  echo "mutant gfcb-revert-coordinate-clause-so: the neutralised condition was not written — the mutation did not apply" >&2
  exit 1
fi
echo "mutant applied: the comma-less coordinating-\"so\" carve-out is now unreachable (if false)"
