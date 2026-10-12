#!/usr/bin/env sh
# MUTANT (G-FRA-revert-rename) — CONTRACT §6 item 1. Reverts dropsFrontedAdjunct's main-clause-renaming
# carve-out: a dropped fronted appositive NP whose referent the main clause independently renames a
# second time ("A shortened carbine variant, the L22A2, is used primarily by ...") is deliberately NOT
# recognised as redundant once this line is gone, exactly the gap G-FRA-bare/G-FRA-the-bare were filed
# against.
#
# Verified against CODE, never comments: the anchor is the exact `if` block the builder added
# (REPORT-grounding-fronted-redundancy-builder.md, api/grounding/support.go, 517fa0193).
#
# PREDICTED EFFECT: G-FRA-bare / G-FRA-the-bare go RED (refused again, as CONTRACT §1/§3 measured at HEAD
# before the fix). G-FRA-ctl-relocated / G-FRA-ctl-dropped / G-FRA-ctl-no-referent stay green: all three
# are refused by mechanisms CONTRACT §0 (and this unit's own acceptance-pass remeasurement, change-log #2)
# already measured as independent of this carve-out — removing it can only narrow what the function
# admits, never widen it, so a correct refusal cannot turn into a wrong admission from this deletion alone.
set -eu
s=api/grounding/support.go

anchor='	if mainClauseRenamesLead(sentence[i+1:], lead, claimSet) {
		return false
	}'

n="$(grep -c 'if mainClauseRenamesLead(sentence\[i+1:\], lead, claimSet) {' "${s}")"
if [ "${n}" -ne 1 ]; then
    echo "gfra-revert-rename: expected exactly one mainClauseRenamesLead call site in ${s};" >&2
    echo "        found ${n}. The fix has been reshaped — re-author this mutant." >&2
    exit 1
fi

replacement='	// MUTANT gfra-revert-rename: main-clause-renaming carve-out removed.'

python3 - "${s}" "${anchor}" "${replacement}" <<'PYEOF'
import sys
path, anchor, replacement = sys.argv[1], sys.argv[2], sys.argv[3]
with open(path) as f:
    text = f.read()
if text.count(anchor) != 1:
    sys.stderr.write("gfra-revert-rename: anchor not found exactly once in " + path + "\n")
    sys.exit(1)
text = text.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(text)
PYEOF

if ! grep -q 'MUTANT gfra-revert-rename: main-clause-renaming carve-out removed' "${s}"; then
    echo "gfra-revert-rename: mutation did not apply." >&2
    exit 1
fi
if grep -q 'if mainClauseRenamesLead(sentence\[i+1:\], lead, claimSet) {' "${s}"; then
    echo "gfra-revert-rename: the original call site survived." >&2
    exit 1
fi
