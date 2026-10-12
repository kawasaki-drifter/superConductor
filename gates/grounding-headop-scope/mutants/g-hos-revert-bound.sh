#!/usr/bin/env sh
# MUTANT (G-HOS-revert-bound) — CONTRACT §6 item 1. Deletes the governsForDirectly guard the builder added
# to copulaPrecedesThroughDeterminer, reverting the backward scan to fully unbounded — exactly the state
# 24GROUND-P49 (prover pass 208) measured as over-admitting.
#
# Verified against CODE, never comments: the anchor is the exact guard block the builder added
# (REPORT-24GROUND-P49-builder.md, api/grounding/support.go).
#
# PREDICTED EFFECT: G-HOS-find-1 / G-HOS-find-2 go RED (wrongly admitted again, as CONTRACT §1/§4 measured
# at HEAD before the fix). G-HOS-admit-1 / G-HOS-admit-2 / G-HOS-ctl stay green: none of the three ever
# reach the deleted guard differently than before (admit_1/admit_2 have no participle before "for" at all;
# ctl has no determiner before its copula, so sawDeterminer never sets regardless of the guard).
set -eu
s=api/grounding/support.go

anchor='	if forIdx > 0 && governsForDirectly(clean[forIdx-1]) {
		return false
	}'

n="$(grep -c 'if forIdx > 0 && governsForDirectly(clean\[forIdx-1\]) {' "${s}")"
if [ "${n}" -ne 1 ]; then
    echo "g-hos-revert-bound: expected exactly one governsForDirectly guard in ${s}; found ${n}." >&2
    echo "        The fix has been reshaped — re-author this mutant." >&2
    exit 1
fi

replacement='	// MUTANT g-hos-revert-bound: governsForDirectly guard removed, scan is unbounded again.'

python3 - "${s}" "${anchor}" "${replacement}" <<'PYEOF'
import sys
path, anchor, replacement = sys.argv[1], sys.argv[2], sys.argv[3]
with open(path) as f:
    text = f.read()
if text.count(anchor) != 1:
    sys.stderr.write("g-hos-revert-bound: anchor not found exactly once in " + path + "\n")
    sys.exit(1)
text = text.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(text)
PYEOF

if ! grep -q 'MUTANT g-hos-revert-bound: governsForDirectly guard removed' "${s}"; then
    echo "g-hos-revert-bound: mutation did not apply." >&2
    exit 1
fi
if grep -q 'if forIdx > 0 && governsForDirectly(clean\[forIdx-1\]) {' "${s}"; then
    echo "g-hos-revert-bound: the original guard survived." >&2
    exit 1
fi
