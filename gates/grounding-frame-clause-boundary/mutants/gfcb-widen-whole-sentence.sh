#!/usr/bin/env sh
# MUTANT (G-FCB-widen-whole-sentence) — CONTRACT §6 item 2. Deletes frameOperatorsScoped's entire trailing
# (`rest`) handling, so the function returns only the LEADING segment's own operators and NEVER requires
# anything found in `rest` of any claim, regardless of overlap, sub-clause, or operator class.
#
# RE-ANCHORED 2026-10-14 (FCB-7/FCB-8, 24GROUND-P60, third time — first at FCB-3/FCB-4, second at
# FCB-5/FCB-6): the prior anchor (`for _, sub := range frameRestSubclauses(rest) {`) no longer exists —
# this amendment renamed the loop header to `subs := frameRestSubclauses(rest)` / `for i, sub := range
# subs {` to support the shared-hedge discriminator's own lookahead. MEASURED before re-authoring:
# `sh scripts/mutants.sh --apply-all gates/grounding-frame-clause-boundary` reported this mutant FAILED TO
# APPLY against the amended tree — rotted by the restructuring, not by a product regression. Re-anchored
# against the CURRENT block verbatim, from `restOps := frameOperatorsIn(rest)` (the one remaining line
# this amendment left untouched) through the function's own closing brace.
#
# NAMED, NOT HIDDEN, same as the prior re-anchoring note: on the current tree this produces the IDENTICAL
# mutated function to gfcb-widen-rest-drop-overlap.sh (CONTRACT §6 item 7) once again — the amendment did
# not reintroduce a level that would separate them.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
s="${root}/api/grounding/support.go"

if ! grep -qF 'restOps := frameOperatorsIn(rest)' "${s}"; then
  echo "gfcb-widen-whole-sentence: restOps call site not found in ${s} — the mutant misread the source" >&2
  exit 1
fi

python3 - "$s" <<'PYEOF'
import re
import sys
path = sys.argv[1]
src = open(path).read()
pattern = re.compile(r'\trestOps := frameOperatorsIn\(rest\)\n(?:.*\n)*?\treturn required\n\}')
matches = pattern.findall(src)
if len(matches) != 1:
    print(f"gfcb-widen-whole-sentence: expected exactly one matching block, found {len(matches)} — the mutant misread the source", file=sys.stderr)
    sys.exit(1)
replacement = (
    "\t// MUTANT gfcb-widen-whole-sentence: the whole trailing-rest handling deleted — no operator found\n"
    "\t// anywhere in rest is ever required, regardless of overlap, sub-clause, or operator class.\n"
    "\treturn required\n}"
)
src = pattern.sub(replacement, src, count=1)
open(path, "w").write(src)
PYEOF

if ! grep -qF 'MUTANT gfcb-widen-whole-sentence: the whole trailing-rest handling deleted' "${s}"; then
  echo "gfcb-widen-whole-sentence: mutation did not apply." >&2
  exit 1
fi
if grep -qF 'restOps := frameOperatorsIn(rest)' "${s}"; then
  echo "gfcb-widen-whole-sentence: the original trailing-rest handling survived." >&2
  exit 1
fi
echo "mutant applied: no operator found anywhere in rest is ever required (whole trailing handling deleted)"
