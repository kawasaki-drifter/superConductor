#!/usr/bin/env sh
# MUTANT (G-FCB-widen-whole-sentence) — CONTRACT §6 item 2. Deletes frameOperatorsScoped's trailing-clause
# half IN FULL (both the overlap branch and FCB-3's CONDITION-class carve-in), so the function returns only
# the LEADING segment's own operators and NEVER requires a trailing sub-clause's operator of any claim,
# regardless of overlap, class, or what the claim states. CONTRACT §1's corollary (FCB-2) names this exact
# failure mode: "a fix that satisfies the admit row below by disabling frameGuard's operator check for the
# whole clause-unit, rather than scoping it to the correct sub-clause."
#
# RE-ANCHORED 2026-10-13 (FCB-3/FCB-4, 24GROUND-P56): the prior anchor (`if !frameClauseOverlapsClaim(rest,
# claim) {`, pre-amendment shape) no longer exists — the amendment restructured the no-overlap branch to a
# positive `if frameClauseOverlapsClaim(rest, claim) {` early-return plus a trailing CONDITION-class
# carve-in loop. MEASURED before re-authoring: `sh scripts/mutants.sh --apply-all
# gates/grounding-frame-clause-boundary` reported this mutant FAILED TO APPLY against the amended tree —
# rotted by the shape change, not by a product regression. Re-anchored against the current block
# verbatim (git show 61f7c340e -- api/grounding/support.go); same predicted effect as before, since
# deleting the WHOLE trailing-clause block (both branches) is the same mutation regardless of how the
# no-overlap branch inside it is itself shaped.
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
# already has, and with the trailing half gone nothing requires that operator of any claim).
# G-FCB-trailing-condition ALSO goes RED (wrongly admitted — "provided" is a trailing operator too, and
# with the whole trailing half gone nothing requires it either, the same failure mode FCB-3 fixed,
# reopened by a wider deletion). G-FCB-first-fact / G-FCB-ctl-second-fact / G-FCB-ctl-overclaim /
# G-FCB-ctl-unrelated / G-FCB-ctl-leading-condition stay green: the first because it carries no
# leading-segment operator and was already admitted by the real fix for the same reason; the second
# because its own claim already carries "expected" so losing the requirement cannot newly refuse it;
# ctl-overclaim because condition (1) refuses it regardless, measured above; ctl-unrelated because it is
# untouched by any frame operator either side; ctl-leading-condition because it is handled entirely by
# frameClauseSplit's `lead` half, never reaching this deleted block at all.
set -eu
s=api/grounding/support.go

anchor='	restOps := frameOperatorsIn(rest)
	if len(restOps) == 0 {
		return required
	}
	if frameClauseOverlapsClaim(rest, claim) {
		for op := range restOps {
			required[op] = true
		}
		return required
	}
	// FCB-3 (24GROUND-P56): the no-overlap exemption above is correct for an ATTRIBUTION/
	// EVIDENTIALITY-class trailing hedge (it qualifies only the sub-clause it sits in, so a claim
	// stating the OTHER sub-clause'"'"'s fact never had anything to carry it forward from), but a
	// CONDITION-class operator conditions the WHOLE preceding clause regardless of which side of the
	// comma it is written on — the same way `lead`'"'"'s own operators above are required unconditionally.
	// A trailing condition with no token overlap is not exempt; it is scoped the same as `lead`.
	for op := range restOps {
		if conditionClassOperators[op] {
			required[op] = true
		}
	}
	return required
}'

n="$(grep -c 'if conditionClassOperators\[op\] {' "${s}")"
if [ "${n}" -ne 1 ]; then
    echo "gfcb-widen-whole-sentence: expected exactly one conditionClassOperators call site in ${s};" >&2
    echo "        found ${n}. The fix has been reshaped — re-author this mutant." >&2
    exit 1
fi

replacement='	// MUTANT gfcb-widen-whole-sentence: trailing sub-clause operator requirement removed entirely,
	// regardless of overlap or operator class.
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

if ! grep -q 'MUTANT gfcb-widen-whole-sentence: trailing sub-clause operator requirement removed entirely' "${s}"; then
    echo "gfcb-widen-whole-sentence: mutation did not apply." >&2
    exit 1
fi
if grep -q 'if conditionClassOperators\[op\] {' "${s}"; then
    echo "gfcb-widen-whole-sentence: the original carve-in survived." >&2
    exit 1
fi
