#!/usr/bin/env sh
# MUTANT (G-FRA-p50-revert-entity-check) — CONTRACT §6 item 4 (change-log #3, 24GROUND-P50). Deletes the
# leadDenotesEntity guard FRA-3 added to dropsFrontedAdjunct's main-clause-renaming carve-out, reverting
# to the exact shape 24GROUND-P50 measured as over-admitting: the carve-out fires on SHAPE alone (a
# short, comma-bounded renaming span sharing no vocabulary with lead), with no check that `lead` itself
# denotes a referent capable of being renamed — a scope-limiting fronted frame ("In early trials,")
# satisfies that shape just as readily as a genuine entity appositive.
#
# Verified against CODE, never comments: the anchor is the exact two-token `&&` the builder's fix added
# (658cfa58f, api/grounding/support.go).
#
# PREDICTED EFFECT: G-FRA-p50-frame-lead / G-FRA-p50-frame-lead-second go RED (wrongly ADMITTED again,
# the exact finding 24GROUND-P50 measured). G-FRA-bare / G-FRA-the-bare / G-FRA-ctl-relocated /
# G-FRA-ctl-dropped / G-FRA-ctl-no-referent / G-FRA-p50-ctl-shares-lead-vocab stay green: every one of
# them either has a genuine entity-denoting lead (bare/the-bare/ctl-relocated/ctl-dropped — "A shortened
# carbine variant,") or is refused/admitted by a mechanism independent of this specific guard
# (ctl-no-referent routes through the claim-usage loop; ctl-shares-lead-vocab is admitted because the
# claim repeats the frame's own vocabulary, unaffected by whether the entity check runs).
set -eu
s=api/grounding/support.go

anchor='	if leadDenotesEntity(sentence[:i]) && mainClauseRenamesLead(sentence[i+1:], lead, claimSet) {
		return false
	}'

replacement='	// MUTANT gfra-p50-revert-entity-check: leadDenotesEntity guard removed, carve-out fires on shape alone.
	if mainClauseRenamesLead(sentence[i+1:], lead, claimSet) {
		return false
	}'

python3 - "${s}" "${anchor}" "${replacement}" <<'PYEOF'
import sys
path, anchor, replacement = sys.argv[1], sys.argv[2], sys.argv[3]
with open(path) as f:
    text = f.read()
n = text.count(anchor)
if n != 1:
    sys.stderr.write(
        "gfra-p50-revert-entity-check: expected the leadDenotesEntity && mainClauseRenamesLead block "
        "exactly once in " + path + "; found " + str(n) + ".\n"
        "        The fix has been reshaped -- re-author this mutant.\n"
    )
    sys.exit(1)
text = text.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(text)
PYEOF

if ! grep -q 'MUTANT gfra-p50-revert-entity-check: leadDenotesEntity guard removed' "${s}"; then
    echo "gfra-p50-revert-entity-check: mutation did not apply." >&2
    exit 1
fi
if grep -q 'if leadDenotesEntity(sentence\[:i\]) && mainClauseRenamesLead' "${s}"; then
    echo "gfra-p50-revert-entity-check: the original guarded call site survived." >&2
    exit 1
fi
