#!/usr/bin/env sh
# MUTANT (G-FCB-revert-condition-carveout) — CONTRACT §6 item 4 (FCB-3/FCB-4, 24GROUND-P56). Deletes the
# CONDITION-class carve-in frameOperatorsScoped's no-overlap branch adds (api/grounding/support.go,
# 61f7c340e): the trailing for-loop that folds a sub-clause's own operators into `required` when
# conditionClassOperators[op] is true. Without it, the no-overlap branch adds nothing for that
# sub-clause — the exact pre-amendment behaviour §0b measured: a trailing CONDITION operator ("provided")
# with no token overlap is exempted by the SAME rule that correctly exempts a trailing ATTRIBUTION/
# EVIDENTIALITY hedge.
#
# RE-ANCHORED 2026-10-14 (FCB-5/FCB-6, 24GROUND-P53 group A): the prior anchor (`restOps`, one level of
# indentation, directly inside frameOperatorsScoped) no longer exists — c858e8a7e nested the whole carve-in
# one level deeper, inside the per-sub-clause loop, renamed to `subOps`. MEASURED before re-authoring:
# `sh scripts/mutants.sh --apply-all gates/grounding-frame-clause-boundary` reported this mutant FAILED TO
# APPLY against the amended tree — rotted by the restructuring, not by a product regression. Re-anchored
# against the current block verbatim (git show c858e8a7e -- api/grounding/support.go); same predicted
# effect as before, since deleting the carve-in's effect is the same mutation regardless of which loop
# nesting level it executes at.
#
# Verified against CODE, never comments.
#
# PREDICTED EFFECT: G-FCB-trailing-condition goes RED (wrongly admitted again — "provided" no longer
# required of a claim stating the main clause only, reopening FCB-3's own finding). G-FCB-ctl-leading-
# condition stays green: the fronted condition is handled entirely by frameClauseSplit's `lead` half,
# untouched by this mutation. Every pre-existing arm in `rows` stays green: none of them has any trailing
# CONDITION-class operator to lose — this mutation only removes the carve-in's EFFECT on CONDITION-class
# operators, the overlap branch's own behaviour (every other class, and sub-clauses with no rest operator
# at all) is unchanged. G-FCB-rest-subclause-variants/G-FCB-ctl-rest-subclause-layout (restSubclauseRows,
# a separate test function) are ALSO unaffected: neither fixture's hedge ("likely") is CONDITION-class,
# so neither ever reached the carve-in this deletes — MEASURED, not assumed, by re-reading §4's own
# fixture: "likely" sits in frameOperators' ATTRIBUTION/EVIDENTIALITY class, not its CONDITION class.
set -eu
s=api/grounding/support.go

anchor='		for op := range subOps {
			if conditionClassOperators[op] {
				required[op] = true
			}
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

replacement='		// MUTANT gfcb-revert-condition-carveout: FCB-3 CONDITION-class carve-in deleted, the
		// no-overlap branch adds nothing for this sub-clause now.
	}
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
