#!/usr/bin/env sh
# MUTANT (G-FCB-widen-whole-sentence) — CONTRACT §6 item 2. Deletes frameOperatorsScoped's trailing-clause
# half (the frameClauseOverlapsClaim check and the loop that folds restOps into `required`), so the
# function returns only the LEADING segment's own operators and NEVER requires a trailing sub-clause's
# hedge of any claim, regardless of what the claim states. CONTRACT §1's corollary (FCB-2) names this
# exact failure mode: "a fix that satisfies the admit row below by disabling frameGuard's operator check
# for the whole clause-unit, rather than scoping it to the correct sub-clause."
#
# Verified against CODE, never comments: the anchor is the exact trailing-half block the builder's fix
# added (git show e8b9522a7 -- api/grounding/support.go).
#
# CONTRACT change-log #2 (acceptance): the row originally named for this mutant, G-FCB-ctl-overclaim, is
# refused by condition (1) COVERAGE independently of this mechanism ("will" matches nothing in the chunk)
# — MEASURED by applying this exact mutation directly before writing this script: ctl-overclaim stays
# refused under it. It does not certify anything here and is not the predicted-RED row below.
#
# PREDICTED EFFECT: G-FCB-ctl-overclaim-isolated goes RED (wrongly admitted — "Project Grayburn is
# delivered in 2026." drops "expected" from the sub-fact it DOES scope, keeps every token the chunk
# already has, and with the trailing half gone nothing requires that operator of any claim).
# G-FCB-first-fact / G-FCB-ctl-second-fact / G-FCB-ctl-overclaim / G-FCB-ctl-unrelated stay green: the
# first because it carries no leading-segment operator and was already admitted by the real fix for the
# same reason; the second because its own claim already carries "expected" so losing the requirement
# cannot newly refuse it; ctl-overclaim because condition (1) refuses it regardless, measured above; the
# last because it is untouched by any frame operator either side.
set -eu
s=api/grounding/support.go

anchor='	restOps := frameOperatorsIn(rest)
	if len(restOps) == 0 {
		return required
	}
	if !frameClauseOverlapsClaim(rest, claim) {
		return required // the trailing sub-clause'"'"'s own operator does not scope a claim that never states it
	}
	for op := range restOps {
		required[op] = true
	}
	return required
}'

n="$(grep -c 'if !frameClauseOverlapsClaim(rest, claim) {' "${s}")"
if [ "${n}" -ne 1 ]; then
    echo "gfcb-widen-whole-sentence: expected exactly one frameClauseOverlapsClaim call site in ${s};" >&2
    echo "        found ${n}. The fix has been reshaped — re-author this mutant." >&2
    exit 1
fi

replacement='	// MUTANT gfcb-widen-whole-sentence: trailing sub-clause operator requirement removed, unconditional.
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

if ! grep -q 'MUTANT gfcb-widen-whole-sentence: trailing sub-clause operator requirement removed' "${s}"; then
    echo "gfcb-widen-whole-sentence: mutation did not apply." >&2
    exit 1
fi
if grep -q 'if !frameClauseOverlapsClaim(rest, claim) {' "${s}"; then
    echo "gfcb-widen-whole-sentence: the original overlap check survived." >&2
    exit 1
fi
