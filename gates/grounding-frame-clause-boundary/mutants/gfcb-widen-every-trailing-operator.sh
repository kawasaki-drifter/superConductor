#!/usr/bin/env sh
# MUTANT (G-FCB-widen-every-trailing-operator) — CONTRACT §6 item 5 (FCB-3/FCB-4, 24GROUND-P56). Widens
# the CONDITION-class carve-in so EVERY trailing operator in a no-overlap sub-clause is required
# unconditionally, regardless of class — not just conditionClassOperators members. This is "require every
# trailing operator" wearing FCB-3's narrower disguise: it would also green G-FCB-trailing-condition, but
# for the wrong reason (no class discrimination at all), and CONTRACT §1's own corollary (FCB-1) names the
# failure mode this must reopen: an ATTRIBUTION/EVIDENTIALITY-class trailing hedge ("expected") now
# required of a claim stating only the OTHER sub-clause's fact.
#
# RE-ANCHORED 2026-10-14 (FCB-5/FCB-6, 24GROUND-P53 group A): the prior anchor (`restOps`, one level of
# indentation) no longer exists — c858e8a7e nested the carve-in one level deeper, inside the per-sub-clause
# loop, renamed to `subOps`. MEASURED before re-authoring: `sh scripts/mutants.sh --apply-all
# gates/grounding-frame-clause-boundary` reported this mutant FAILED TO APPLY against the amended tree —
# rotted by the restructuring, not by a product regression. Re-anchored against the current block
# verbatim (git show c858e8a7e -- api/grounding/support.go); same predicted effect as before, since
# widening the carve-in's class discrimination away is the same mutation regardless of nesting level.
#
# Verified against CODE, never comments.
#
# PREDICTED EFFECT: G-FCB-first-fact goes RED (wrongly refused again — the claim correctly omits
# "expected", which hedges only the OTHER sub-fact and shares no token with the first_fact claim, but this
# mutation now requires it unconditionally regardless of class, reopening FCB-1's own original finding).
# G-FCB-trailing-condition stays green: "provided" is still required unconditionally under this mutation,
# same observable result as the real fix for that one row. G-FCB-ctl-leading-condition stays green:
# untouched, handled entirely by frameClauseSplit's `lead` half. MEASURED, not merely predicted from the
# amendment's own sibling-item pattern: G-FCB-rest-subclause-variants (restSubclauseRows, a separate test
# function) is ALSO observed to flip RED under this mutant — its own hedge ("likely") has no overlap with
# the claim either, so the widened, class-blind carve-in now requires it too. CONTRACT §6 item 5 only
# names `rows`' own arms as its certification; this additional flip is recorded here as an observed side
# effect of widening a function both test functions share, not a mutant bug.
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
    echo "gfcb-widen-every-trailing-operator: expected exactly one conditionClassOperators call site in" >&2
    echo "        ${s}; found ${n}. The fix has been reshaped — re-author this mutant." >&2
    exit 1
fi

replacement='		for op := range subOps {
			// MUTANT gfcb-widen-every-trailing-operator: carve-in widened to ALL trailing operators
			// regardless of class, not just conditionClassOperators members.
			required[op] = true
		}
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
