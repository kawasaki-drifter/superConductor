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
# RE-ANCHORED (reviewer, 24GROUND-P50 mutant pass, this round): FRA-3's fix (658cfa58f) wrapped the
# original call site in `leadDenotesEntity(sentence[:i]) && …`, so the old anchor (bare
# `mainClauseRenamesLead(...)`) no longer matches and this mutant FAILED TO APPLY under --apply-all
# (measured, not assumed — the old anchor's own grep precondition read 0, not 1). Re-anchored on the
# current, full guarded call site; this mutant still removes the WHOLE carve-out (both the entity check
# and the renaming check), which is what CONTRACT §6 item 1 asks for — item 4's own mutant
# (gfra-p50-revert-entity-check.sh) is the narrower one that removes only the entity half.
#
# PREDICTED EFFECT: G-FRA-bare / G-FRA-the-bare go RED (refused again, as CONTRACT §1/§3 measured at HEAD
# before the fix). G-FRA-ctl-relocated / G-FRA-ctl-dropped / G-FRA-ctl-no-referent / G-FRA-p50-frame-lead /
# G-FRA-p50-frame-lead-second / G-FRA-p50-ctl-shares-lead-vocab all stay green (or correctly-refused,
# for the two p50 finding rows which are refused by mechanisms outside this carve-out once it is gone
# entirely) — the first three are refused by mechanisms CONTRACT §0 (and this unit's own acceptance-pass
# remeasurement, change-log #2) already measured as independent of this carve-out; removing it can only
# narrow what the function admits, never widen it, so a correct refusal cannot turn into a wrong
# admission from this deletion alone.
set -eu
s=api/grounding/support.go

anchor='	if leadDenotesEntity(sentence[:i]) && mainClauseRenamesLead(sentence[i+1:], lead, claimSet) {
		return false
	}'

replacement='	// MUTANT gfra-revert-rename: main-clause-renaming carve-out removed.'

python3 - "${s}" "${anchor}" "${replacement}" <<'PYEOF'
import sys
path, anchor, replacement = sys.argv[1], sys.argv[2], sys.argv[3]
with open(path) as f:
    text = f.read()
n = text.count(anchor)
if n != 1:
    sys.stderr.write(
        "gfra-revert-rename: expected the guarded carve-out block exactly once in " + path +
        "; found " + str(n) + ".\n        The fix has been reshaped — re-author this mutant.\n"
    )
    sys.exit(1)
text = text.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(text)
text2 = open(path).read()
if anchor in text2:
    sys.stderr.write("gfra-revert-rename: the original call site survived.\n")
    sys.exit(1)
if replacement not in text2:
    sys.stderr.write("gfra-revert-rename: mutation did not apply.\n")
    sys.exit(1)
PYEOF
