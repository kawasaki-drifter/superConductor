#!/usr/bin/env sh
# MUTANT (G-FCB-widen-whole-sentence) — CONTRACT §6 item 2. Deletes frameOperatorsScoped's entire trailing
# (`rest`) handling, so the function returns only the LEADING segment's own operators and NEVER requires
# anything found in `rest` of any claim, regardless of overlap, sub-clause, or operator class. CONTRACT
# §1's corollary (FCB-2) names this exact failure mode: "a fix that satisfies the admit row below by
# disabling frameGuard's operator check for the whole clause-unit, rather than scoping it to the correct
# sub-clause."
#
# RE-ANCHORED 2026-10-14 (FCB-5/FCB-6, 24GROUND-P53 group A, second time — first at FCB-3/FCB-4): the
# prior anchor (the un-split `if frameClauseOverlapsClaim(rest, claim) {` branch) no longer exists —
# c858e8a7e replaced the whole-`rest` overlap test with a loop over `frameRestSubclauses(rest)`. MEASURED
# before re-authoring: `sh scripts/mutants.sh --apply-all gates/grounding-frame-clause-boundary` reported
# this mutant FAILED TO APPLY against the amended tree — rotted by the restructuring, not by a product
# regression. Re-anchored against the CURRENT block verbatim (git show c858e8a7e -- api/grounding/
# support.go), from `restOps := frameOperatorsIn(rest)` (the one remaining line this amendment left
# untouched) through the function's closing brace — the full trailing-handling block, one piece now
# rather than two.
#
# NAMED, NOT HIDDEN: on the current tree this produces the IDENTICAL mutated function to
# gfcb-widen-rest-drop-overlap.sh (CONTRACT §6 item 7) — deleting "the whole-sentence/whole-rest axis"
# (item 2, pre-amendment) and deleting "the overlap requirement for rest entirely... regardless of
# sub-clause" (item 7, post-amendment) collapse to the same code once the sub-clause split is the only
# place `rest`'s operators are ever gathered. This is not a bug in either mutant; it is CONTRACT §6's own
# "item 7 proves the same shape one level deeper" made literal by the amendment removing the level that
# used to separate them. Recorded in REVIEW, not silently left as an apparent duplicate.
#
# Verified against CODE, never comments.
#
# CONTRACT change-log #2 (acceptance): the row originally named for this mutant, G-FCB-ctl-overclaim, is
# refused by condition (1) COVERAGE independently of this mechanism ("will" matches nothing in the chunk)
# — MEASURED by applying this exact mutation directly before writing this script: ctl-overclaim stays
# refused under it. It does not certify anything here and is not the predicted-RED row below.
#
# PREDICTED EFFECT: G-FCB-ctl-overclaim-isolated goes RED (wrongly admitted — "Project Grayburn is
# delivered in 2026." drops "expected" from the sub-fact it DOES scope, keeps every token the chunk
# already has, and with the whole trailing handling gone nothing requires that operator of any claim).
# G-FCB-trailing-condition ALSO goes RED (wrongly admitted — "provided" is a trailing operator too, and
# with the whole trailing half gone nothing requires it either, the same failure mode FCB-3 fixed,
# reopened by a wider deletion). G-FCB-first-fact / G-FCB-ctl-second-fact / G-FCB-ctl-overclaim /
# G-FCB-ctl-unrelated / G-FCB-ctl-leading-condition stay green, for the same reasons already measured at
# authoring. MEASURED, additionally: G-FCB-rest-subclause-variants (restSubclauseRows, a separate test
# function) stays green (already admitted without needing "likely" required at all); G-FCB-ctl-rest-
# subclause-layout goes RED too (wrongly admitted, dropping "likely" from the sub-clause it DOES hedge) —
# the same pair gfcb-widen-rest-drop-overlap.sh certifies, by the duplication named above.
set -eu
s=api/grounding/support.go

anchor='	restOps := frameOperatorsIn(rest)
	if len(restOps) == 0 {
		return required
	}
	// FCB-5/FCB-6 (24GROUND-P53 group A): test overlap per sub-clause of rest, not against the whole of
	// rest — a later sub-clause'"'"'s own fact must not drag in an earlier sub-clause'"'"'s own hedge just
	// because BOTH sit on the trailing side of the sentence'"'"'s first comma.
	for _, sub := range frameRestSubclauses(rest) {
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

n="$(grep -c 'restOps := frameOperatorsIn(rest)' "${s}")"
if [ "${n}" -ne 1 ]; then
    echo "gfcb-widen-whole-sentence: expected exactly one restOps call site in ${s}; found ${n}." >&2
    echo "        The fix has been reshaped — re-author this mutant." >&2
    exit 1
fi

replacement='	// MUTANT gfcb-widen-whole-sentence: the whole trailing-rest handling deleted — no operator found
	// anywhere in rest is ever required, regardless of overlap, sub-clause, or operator class.
	return required
}'

python3 - "${s}" "${anchor}" "${replacement}" <<'PYEOF'
import sys
path, anchor, replacement = sys.argv[1], sys.argv[2], sys.argv[3]
with open(path) as f:
    text = f.read()
if text.count(anchor) != 1:
    sys.stderr.write("gfcb-widen-whole-sentence: anchor not found exactly once in " + path + "\n")
    sys.exit(1)
text = text.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(text)
PYEOF

if ! grep -q 'MUTANT gfcb-widen-whole-sentence: the whole trailing-rest handling deleted' "${s}"; then
    echo "gfcb-widen-whole-sentence: mutation did not apply." >&2
    exit 1
fi
if grep -q 'restOps := frameOperatorsIn(rest)' "${s}"; then
    echo "gfcb-widen-whole-sentence: the original trailing-rest handling survived." >&2
    exit 1
fi
