#!/usr/bin/env sh
# MUTANT (G-FRL-revert-concessive-check) — CONTRACT §6 ("the mutant should widen dropsFrontedAdjunct's
# fix"), applied as the direct form: deletes the FRL-1 carve-out entirely, reverting dropsFrontedAdjunct
# to its pre-fix behaviour (CONTRACT §4's own measured FAIL at HEAD, before leadIsConcessive existed).
#
# Verified against CODE, never comments: the anchor is the exact `if leadIsConcessive(sentence[:i])`
# block this reviewer's own fronted-lead fix added (staged, uncommitted at authoring time, api/grounding/
# support.go).
#
# PREDICTED EFFECT: G-FRL-admit-34 / G-FRL-admit-62 go RED (REFUSED again, the exact gap 24GROUND-P53
# group D rows 34/62 were filed against). G-FRL-ctl-c12-causal-inversion / G-FRL-ctl-causal-inversion-62
# stay green (REFUSED, correctly) — CONTRACT §0 measured both of those refused independent of
# dropsFrontedAdjunct entirely (they stay refused even with the function's own final survival loop
# forced unconditional), so removing only the concessive carve-out cannot move them.
set -eu
s=api/grounding/support.go

anchor='	if leadIsConcessive(sentence[:i]) {
		return false
	}'

replacement='	// MUTANT g-frl-revert-concessive-check: FRL-1 concessive carve-out removed.'

python3 - "${s}" "${anchor}" "${replacement}" <<'PYEOF'
import sys
path, anchor, replacement = sys.argv[1], sys.argv[2], sys.argv[3]
with open(path) as f:
    text = f.read()
n = text.count(anchor)
if n != 1:
    sys.stderr.write(
        "g-frl-revert-concessive-check: expected the leadIsConcessive carve-out exactly once in "
        + path + "; found " + str(n) + ".\n"
        "        The fix has been reshaped -- re-author this mutant.\n"
    )
    sys.exit(1)
text = text.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(text)
PYEOF

if ! grep -q 'MUTANT g-frl-revert-concessive-check: FRL-1 concessive carve-out removed' "${s}"; then
    echo "g-frl-revert-concessive-check: mutation did not apply." >&2
    exit 1
fi
if grep -q 'if leadIsConcessive(sentence\[:i\])' "${s}"; then
    echo "g-frl-revert-concessive-check: the original guarded call site survived." >&2
    exit 1
fi
