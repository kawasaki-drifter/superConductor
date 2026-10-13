#!/usr/bin/env sh
# MUTANT (G-ALS-revert-bound) — CONTRACT §6 item 1. Deletes ONLY the `leadDenotesEntity(sentence[:i]) && `
# precondition the builder added to leadNamesOwnAcronym's call site for 24GROUND-P55, restoring the bare
# `leadNamesOwnAcronym(sentence[i+1:], claimSet)` call that shipped before this fix.
#
# PREDICTED EFFECT: G-ALS-find-1/G-ALS-find-2 go RED again (wrongly ADMITTED, as CONTRACT §3 measured
# before the fix) -- a fronted FRAME ("In early trials,"/"Following extended trials,") is mistaken for an
# entity continuing its own name into a trailing parenthetical acronym once more. G-ALS-ctl stays green:
# its own `lead` ("The Sight Unit Small Arms") was never gated OUT by leadDenotesEntity in the first place
# (leadDenotesEntity("The Sight Unit Small Arms") is true -- its first token is not in
# frontedFramePrepositions), so removing the precondition changes nothing about whether
# leadNamesOwnAcronym fires for that row.
#
# Verified against CODE, never comments: the anchor is the exact combined condition the builder's fix
# produced (29079dc6c -- api/grounding/support.go:2753).
set -eu
s=api/grounding/support.go

python3 - "${s}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path) as f:
    text = f.read()

anchor = (
    "\tif leadDenotesEntity(sentence[:i]) && leadNamesOwnAcronym(sentence[i+1:], claimSet) {\n"
    "\t\treturn false\n"
    "\t}\n"
)
n = text.count(anchor)
if n != 1:
    sys.stderr.write(
        "g-als-revert-bound: expected the combined ALS-1 condition exactly once in " + path +
        "; found " + str(n) + ".\n        The fix has been reshaped -- re-author this mutant.\n"
    )
    sys.exit(1)

replacement = (
    "\t// MUTANT g-als-revert-bound: leadDenotesEntity precondition deleted\n"
    "\tif leadNamesOwnAcronym(sentence[i+1:], claimSet) {\n"
    "\t\treturn false\n"
    "\t}\n"
)
text = text.replace(anchor, replacement, 1)

with open(path, "w") as f:
    f.write(text)
PYEOF

if ! grep -q 'MUTANT g-als-revert-bound: leadDenotesEntity precondition deleted' "${s}"; then
    echo "g-als-revert-bound: mutation did not apply." >&2
    exit 1
fi
if grep -q 'if leadDenotesEntity(sentence\[:i\]) && leadNamesOwnAcronym(sentence\[i+1:\], claimSet) {' "${s}"; then
    echo "g-als-revert-bound: the precondition survived." >&2
    exit 1
fi
