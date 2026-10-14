#!/usr/bin/env sh
# MUTANT (G-FCB-widen-rest-drop-overlap) — CONTRACT §6 item 7 (FCB-5/FCB-6, 24GROUND-P53 group A). Deletes
# `frameOperatorsScoped`'s entire per-sub-clause loop body (both the overlap branch and FCB-3's
# CONDITION-class carve-in), so NO operator found in ANY of `rest`'s own sub-clauses is ever required of
# the claim, regardless of overlap or operator class — "the rest-sub-clause split widened to drop the
# overlap requirement for rest ENTIRELY," literally: the loop still iterates sub-clauses but adds nothing
# to `required` from any of them. This is item 2's whole-sentence deletion and item 5's class-widening
# deletion, both one level deeper, at the sub-clause granularity FCB-5/FCB-6 introduced.
#
# Verified against CODE, never comments: the anchor is the exact loop body added at c858e8a7e (git show
# c858e8a7e -- api/grounding/support.go).
#
# PREDICTED EFFECT: G-FCB-ctl-rest-subclause-layout goes RED (wrongly admitted — "likely" no longer
# required of a claim stating only the sub-clause it DOES hedge). G-FCB-rest-subclause-variants stays
# green (already correctly admitted without needing "likely" required at all — losing a requirement
# cannot newly refuse an already-admitted claim). MEASURED, not merely predicted from the amendment's own
# sibling-item pattern: because this mutation also deletes the CONDITION-class carve-in (the SAME shared
# loop, not a second copy of it), `G-FCB-trailing-condition` (TestGroundingFrameClauseBoundary, a separate
# test function/row set) is ALSO observed to flip RED under this mutant — "provided" stops being required
# unconditionally. CONTRACT §6 item 7 only names the two restSubclauseRows arms as its certification;
# this additional flip is consistent with "no operator in rest is ever required" taken literally and is
# recorded here as an observed, not assumed, side effect — not a mutant bug.
set -eu
s=api/grounding/support.go

anchor='	for _, sub := range frameRestSubclauses(rest) {
		subOps := frameOperatorsIn(sub)
		if len(subOps) == 0 {
			continue
		}
		if frameClauseOverlapsClaim(sub, claim) {
			for op := range subOps {
				required[op] = true
			}
			continue
		}
		// FCB-3 (24GROUND-P56): the no-overlap exemption above is correct for an ATTRIBUTION/
		// EVIDENTIALITY-class trailing hedge (it qualifies only the sub-clause it sits in, so a claim
		// stating a DIFFERENT sub-clause'"'"'s fact never had anything to carry it forward from), but a
		// CONDITION-class operator conditions the WHOLE preceding clause regardless of which side of the
		// comma it is written on — the same way `lead`'"'"'s own operators above are required unconditionally.
		// A trailing condition with no token overlap is not exempt; it is scoped the same as `lead`.
		for op := range subOps {
			if conditionClassOperators[op] {
				required[op] = true
			}
		}
	}
	return required
}'

n="$(grep -c 'for _, sub := range frameRestSubclauses(rest) {' "${s}")"
if [ "${n}" -ne 1 ]; then
    echo "gfcb-widen-rest-drop-overlap: expected exactly one rest-sub-clause loop in ${s}; found ${n}." >&2
    echo "        The fix has been reshaped — re-author this mutant." >&2
    exit 1
fi

replacement='	// MUTANT gfcb-widen-rest-drop-overlap: rest'"'"'s own overlap requirement dropped entirely — no
	// operator in any of rest'"'"'s sub-clauses is ever required, regardless of overlap or class.
	return required
}'

python3 - "${s}" "${anchor}" "${replacement}" <<'PYEOF'
import sys
path, anchor, replacement = sys.argv[1], sys.argv[2], sys.argv[3]
with open(path) as f:
    text = f.read()
if text.count(anchor) != 1:
    sys.stderr.write("gfcb-widen-rest-drop-overlap: anchor not found exactly once in " + path + "\n")
    sys.exit(1)
text = text.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(text)
PYEOF

if ! grep -q 'MUTANT gfcb-widen-rest-drop-overlap: rest' "${s}"; then
    echo "gfcb-widen-rest-drop-overlap: mutation did not apply." >&2
    exit 1
fi
if grep -q 'if conditionClassOperators\[op\] {' "${s}"; then
    echo "gfcb-widen-rest-drop-overlap: the original carve-in survived." >&2
    exit 1
fi
if grep -q 'if frameClauseOverlapsClaim(sub, claim) {' "${s}"; then
    echo "gfcb-widen-rest-drop-overlap: the original overlap branch survived." >&2
    exit 1
fi
