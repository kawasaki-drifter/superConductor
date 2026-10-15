#!/usr/bin/env sh
# MUTANT (G-PCX-headop) — CONTRACT §6 item 1. Reverts dropsScopeAdjunct's copula-through-determiner
# carve-out: a fronted "for X" reached from a copula through nothing but a determiner (e.g. "is THE
# replacement project FOR the SA80") is the predicate noun's own complement, not a droppable condition.
# Deleting it makes dropsScopeAdjunct read "for X" as an ordinary dropped scope adjunct again, exactly the
# shape G-PCX-headop was filed against.
#
# Verified against CODE, never comments: the anchor is the exact `if` block the builder added
# (REPORT-24GROUND-P45-builder-post-r262.md item 2).
#
# PREDICTED EFFECT: G-PCX-headop goes RED (refused again, as CONTRACT §3 measured at HEAD before the
# fix). G-PCX-foot/G-PCX-ctl/G-PCX-ctl-isolated stay green: none of their fixtures contain a copula-led
# "for X" phrase, so copulaPrecedesThroughDeterminer never engages for them (MEASURED, not assumed: this
# mutant does not touch admitsBlockRelocation at all).
set -eu
s=api/grounding/support.go

anchor='		if clean[i] == "for" && copulaPrecedesThroughDeterminer(fields, clean, i) {
			continue
		}'

n="$(grep -c 'if clean\[i\] == "for" && copulaPrecedesThroughDeterminer(fields, clean, i) {' "${s}")"
if [ "${n}" -ne 1 ]; then
    echo "gpcx-revert-headop: expected exactly one copulaPrecedesThroughDeterminer call site in" >&2
    echo "        ${s}; found ${n}. The fix has been reshaped — re-author this mutant." >&2
    exit 1
fi

replacement='		// MUTANT gpcx-revert-headop: copula-through-determiner carve-out removed.'

python3 - "${s}" "${anchor}" "${replacement}" <<'PYEOF'
import sys
path, anchor, replacement = sys.argv[1], sys.argv[2], sys.argv[3]
with open(path) as f:
    text = f.read()
if text.count(anchor) != 1:
    sys.stderr.write("gpcx-revert-headop: anchor not found exactly once in " + path + "\n")
    sys.exit(1)
text = text.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(text)
PYEOF

if ! grep -q 'MUTANT gpcx-revert-headop: copula-through-determiner carve-out removed' "${s}"; then
    echo "gpcx-revert-headop: mutation did not apply." >&2
    exit 1
fi
if grep -q 'copulaPrecedesThroughDeterminer(fields, clean, i) {' "${s}"; then
    echo "gpcx-revert-headop: the original call site survived." >&2
    exit 1
fi
if ! grep -q '^func copulaPrecedesThroughDeterminer(' "${s}"; then
    echo "gpcx-revert-headop: copulaPrecedesThroughDeterminer must SURVIVE as a function (unused-func is" >&2
    echo "        not a Go compile error, but it must still exist so the RED is the veto's behaviour," >&2
    echo "        not a build failure)." >&2
    exit 1
fi
