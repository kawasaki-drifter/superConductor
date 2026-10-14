#!/usr/bin/env sh
# MUTANT for G-FCB-rest-subclause-variants (CONTRACT.md §6 item 10, the mirror of item 9): widens the
# shared-hedge discriminator to carry an earlier piece's hedge forward UNCONDITIONALLY onto any later
# "with"-led piece of a two-piece `rest`, regardless of whether the earlier piece's own operator takes an
# infinitival complement — i.e. "coordinated complement" collapses into "any later with-piece."
#
# THE DEFECT: FCB-5's own finding ("The new weapon system will have up to four variants.", where "likely"
# — a purely ATTRIBUTIVE hedge with no infinitival complement — governs the EARLIER piece only) is now
# wrongly REFUSED again: the widened discriminator carries "likely" forward onto the later "with up to
# four variants" piece even though "likely" never governs it, exactly the FCB-5/FCB-6 regression this
# unit's own change-log #4 fixed.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/api/grounding/support.go"

if ! grep -qF 'frameHedgeTakesInfinitive(subs[0])' "${f}"; then
  echo "mutant gfcb-widen-shared-hedge-to-every-with-piece: the discriminator condition not found in ${f} — the mutant misread the source" >&2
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
new_src, n = pattern.subn(
    'if len(firstOps) > 0 && strings.HasPrefix(strings.TrimSpace(sub), "with ") { '
    '// mutant gfcb-widen-shared-hedge-to-every-with-piece: infinitive discriminator dropped',
    src, count=1,
)
if n != 1:
    print("mutant gfcb-widen-shared-hedge-to-every-with-piece: exact discriminator condition not matched — the mutant misread the source", file=sys.stderr)
    sys.exit(1)
open(path, "w").write(new_src)
PYEOF

if ! grep -qF 'mutant gfcb-widen-shared-hedge-to-every-with-piece' "${f}"; then
  echo "mutant gfcb-widen-shared-hedge-to-every-with-piece: the widened condition was not written — the mutation did not apply" >&2
  exit 1
fi
if grep -qF 'frameHedgeTakesInfinitive(subs[0])' "${f}"; then
  echo "mutant gfcb-widen-shared-hedge-to-every-with-piece: the infinitive discriminator call is still present — the mutation did not apply" >&2
  exit 1
fi
echo "mutant applied: any later with-piece now inherits the earlier piece's hedge unconditionally, dropping the infinitival-complement discriminator"
