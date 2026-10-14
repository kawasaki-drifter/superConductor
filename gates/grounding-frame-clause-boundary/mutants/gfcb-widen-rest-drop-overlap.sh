#!/usr/bin/env sh
# MUTANT (G-FCB-widen-rest-drop-overlap) — CONTRACT §6 item 7 (FCB-5/FCB-6, 24GROUND-P53 group A). Deletes
# `frameOperatorsScoped`'s entire per-sub-clause loop over `rest`, so NO operator found in ANY of `rest`'s
# own sub-clauses is ever required of the claim, regardless of overlap, operator class, or the FCB-7/FCB-8
# shared-hedge coordinated-complement discriminator — "the rest-sub-clause split widened to drop the
# overlap requirement for rest ENTIRELY," literally.
#
# RE-ANCHORED 2026-10-14 (FCB-7/FCB-8, 24GROUND-P60): the prior anchor (`for _, sub := range
# frameRestSubclauses(rest) {`) no longer exists — this amendment renamed the loop to `for i, sub := range
# subs {` (a separate `subs := frameRestSubclauses(rest)` line above it) to support the shared-hedge
# discriminator's own `i == 1 && len(subs) == 2` lookahead. MEASURED before re-authoring:
# `sh scripts/mutants.sh --apply-all gates/grounding-frame-clause-boundary` reported this mutant FAILED TO
# APPLY against the amended tree — rotted by the restructuring, not by a product regression. Re-anchored
# against the CURRENT block verbatim, from `subs := frameRestSubclauses(rest)` through the function's own
# closing brace (the match is anchored on the closing `return required` + UNINDENTED `}` so the function's
# own end is matched, not the earlier `if len(restOps) == 0 { return required }` early exit).
#
# MEASURED, not merely predicted from the pre-amendment comment above (which is kept for the item-7
# property it still names): this deletion ALSO removes the FCB-7/FCB-8 shared-hedge forward-carry, since
# that mechanism lives inside the SAME loop this mutant deletes wholesale. `G-FCB-ctl-rest-subclause-
# shared-hedge-sibling` (the row that needs "expected" carried forward onto its own literal sub-clause)
# is UNAFFECTED (it states the hedge's own sub-clause directly, which the per-sub-clause `frameOperatorsIn`
# call still finds with no forwarding needed) — confirmed by running this mutation and reading the
# transcript, named here rather than silently assumed.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
s="${root}/api/grounding/support.go"

if ! grep -qF 'subs := frameRestSubclauses(rest)' "${s}"; then
  echo "gfcb-widen-rest-drop-overlap: the rest-sub-clause loop header not found in ${s} — the mutant misread the source" >&2
  exit 1
fi

python3 - "$s" <<'PYEOF'
import re
import sys
path = sys.argv[1]
src = open(path).read()
pattern = re.compile(r'\tsubs := frameRestSubclauses\(rest\)\n(?:.*\n)*?\treturn required\n\}')
matches = pattern.findall(src)
if len(matches) != 1:
    print(f"gfcb-widen-rest-drop-overlap: expected exactly one matching block, found {len(matches)} — the mutant misread the source", file=sys.stderr)
    sys.exit(1)
replacement = (
    "\t// MUTANT gfcb-widen-rest-drop-overlap: rest's own overlap requirement dropped entirely — no\n"
    "\t// operator in any of rest's sub-clauses is ever required, regardless of overlap, sub-clause, or\n"
    "\t// coordinated-complement class.\n"
    "\treturn required\n}"
)
src = pattern.sub(replacement, src, count=1)
open(path, "w").write(src)
PYEOF

if ! grep -qF "MUTANT gfcb-widen-rest-drop-overlap: rest's own overlap requirement dropped entirely" "${s}"; then
  echo "gfcb-widen-rest-drop-overlap: mutation did not apply." >&2
  exit 1
fi
if grep -qF 'subs := frameRestSubclauses(rest)' "${s}"; then
  echo "gfcb-widen-rest-drop-overlap: the original rest-sub-clause loop survived." >&2
  exit 1
fi
echo "mutant applied: no operator in any of rest's sub-clauses is ever required (whole loop deleted)"
