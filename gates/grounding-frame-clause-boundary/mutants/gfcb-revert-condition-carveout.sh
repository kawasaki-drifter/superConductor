#!/usr/bin/env sh
# MUTANT (G-FCB-revert-condition-carveout) — CONTRACT §6 item 4 (FCB-3/FCB-4, 24GROUND-P56). Deletes the
# CONDITION-class carve-in frameOperatorsScoped's no-overlap branch adds (api/grounding/support.go,
# 61f7c340e): the trailing for-loop that folds restOps into `required` when conditionClassOperators[op] is
# true. Without it, the no-overlap branch returns the LEADING segment's own operators only — the exact
# pre-amendment behaviour §0b measured: a trailing CONDITION operator ("provided") with no token overlap
# is exempted by the SAME rule that correctly exempts a trailing ATTRIBUTION/EVIDENTIALITY hedge.
#
# Verified against CODE, never comments: the anchor is the exact carve-in block the amendment added
# (REPORT-24GROUND-P56-builder.md; git show 61f7c340e -- api/grounding/support.go).
#
# PREDICTED EFFECT: G-FCB-trailing-condition goes RED (wrongly admitted again — "provided" no longer
# required of a claim stating the main clause only, reopening FCB-3's own finding). G-FCB-ctl-leading-
# condition stays green: the fronted condition is handled entirely by frameClauseSplit's `lead` half,
# untouched by this mutation. Every pre-existing arm (G-FCB-first-fact, ctl-second-fact, ctl-overclaim,
# ctl-overclaim-isolated, ctl-unrelated) stays green: none of them has any trailing CONDITION-class
# operator to lose — this mutation only removes the carve-in's EFFECT on CONDITION-class operators,
# the no-overlap branch's prior behaviour for every other class (and for no-rest-operator sentences) is
# unchanged.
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
    echo "gfcb-revert-condition-carveout: expected exactly one conditionClassOperators call site in ${s};" >&2
    echo "        found ${n}. The fix has been reshaped — re-author this mutant." >&2
    exit 1
fi

replacement='	// MUTANT gfcb-revert-condition-carveout: FCB-3 CONDITION-class carve-in deleted, no-overlap branch
	// reverted to returning the leading segment'"'"'s own operators only.
	return required
}'

python3 - "${s}" "${anchor}" "${replacement}" <<'PYEOF'
import sys
path, anchor, replacement = sys.argv[1], sys.argv[2], sys.argv[3]
with open(path) as f:
    text = f.read()
if text.count(anchor) != 1:
    sys.stderr.write("gfcb-revert-condition-carveout: anchor not found exactly once in " + path + "\n")
    sys.exit(1)
text = text.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(text)
PYEOF

if ! grep -q 'MUTANT gfcb-revert-condition-carveout: FCB-3 CONDITION-class carve-in deleted' "${s}"; then
    echo "gfcb-revert-condition-carveout: mutation did not apply." >&2
    exit 1
fi
if grep -q 'if conditionClassOperators\[op\] {' "${s}"; then
    echo "gfcb-revert-condition-carveout: the original carve-in survived." >&2
    exit 1
fi
