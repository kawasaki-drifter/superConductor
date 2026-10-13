#!/usr/bin/env sh
# MUTANT (G-FCB-widen-every-trailing-operator) — CONTRACT §6 item 5 (FCB-3/FCB-4, 24GROUND-P56). Widens
# the CONDITION-class carve-in so EVERY trailing operator is required unconditionally, regardless of
# class — not just conditionClassOperators members. This is "require every trailing operator" wearing
# FCB-3's narrower disguise: it would also green G-FCB-trailing-condition, but for the wrong reason (no
# class discrimination at all), and CONTRACT §1's own corollary (FCB-1) names the failure mode this must
# reopen: an ATTRIBUTION/EVIDENTIALITY-class trailing hedge ("expected") now required of a claim stating
# only the OTHER sub-clause's fact.
#
# Verified against CODE, never comments: the anchor is the exact carve-in block FCB-3 added
# (REPORT-24GROUND-P56-builder.md; git show 61f7c340e -- api/grounding/support.go).
#
# PREDICTED EFFECT: G-FCB-first-fact goes RED (wrongly refused again — the claim correctly omits
# "expected", which hedges only the OTHER, second sub-fact, but this mutation now requires it of every
# claim regardless of class or overlap, reopening FCB-1's own original finding). G-FCB-trailing-condition
# stays green: "provided" is still a trailing operator, still required unconditionally under this
# mutation, same observable result as the real fix for that one row. G-FCB-ctl-leading-condition stays
# green: untouched, handled entirely by frameClauseSplit's `lead` half.
set -eu
s=api/grounding/support.go

anchor='	for op := range restOps {
		if conditionClassOperators[op] {
			required[op] = true
		}
	}
	return required
}'

n="$(grep -c 'if conditionClassOperators\[op\] {' "${s}")"
if [ "${n}" -ne 1 ]; then
    echo "gfcb-widen-every-trailing-operator: expected exactly one conditionClassOperators call site in" >&2
    echo "        ${s}; found ${n}. The fix has been reshaped — re-author this mutant." >&2
    exit 1
fi

replacement='	for op := range restOps {
		// MUTANT gfcb-widen-every-trailing-operator: carve-in widened to ALL trailing operators
		// regardless of class, not just conditionClassOperators members.
		required[op] = true
	}
	return required
}'

python3 - "${s}" "${anchor}" "${replacement}" <<'PYEOF'
import sys
path, anchor, replacement = sys.argv[1], sys.argv[2], sys.argv[3]
with open(path) as f:
    text = f.read()
if text.count(anchor) != 1:
    sys.stderr.write("gfcb-widen-every-trailing-operator: anchor not found exactly once in " + path + "\n")
    sys.exit(1)
text = text.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(text)
PYEOF

if ! grep -q 'MUTANT gfcb-widen-every-trailing-operator: carve-in widened to ALL trailing operators' "${s}"; then
    echo "gfcb-widen-every-trailing-operator: mutation did not apply." >&2
    exit 1
fi
if grep -q 'if conditionClassOperators\[op\] {' "${s}"; then
    echo "gfcb-widen-every-trailing-operator: the original class-scoped carve-in survived." >&2
    exit 1
fi
