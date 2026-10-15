#!/usr/bin/env sh
# REPAIRED 2026-10-13 (this reviewer, CWP-4 acceptance round): the builder's CWP-4 fix added a third
# parameter (precedingSentence) to sentenceContradicts's signature, which rotted this mutant's anchor
# (--apply-all reported "FAILED TO APPLY", not a false green -- the sweep caught its own rot). Signature
# updated to match; no other change. Recorded per the "run the tree-wide rot check every round" rule.
#
# MUTANT (G-CWP) -- CONTRACT.md §5 item 2. Replaces sentenceContradicts's whole body -- the topicality
# precondition (CWP-3), the Entailer call, and the threshold comparison -- with an unconditional `return
# true`: every chunk sentence poisons, regardless of whether it actually contradicts the claim. This is
# CWP-2's own named failure mode ("the guard must not become 'refuse on any second sentence'"), reproduced
# directly rather than asserted.
#
# Verified against CODE, never comments: the anchor is the function's own signature line plus a brace-
# balance scan from there to its matching closing brace, so the mutation does not depend on hand-copying
# the function's comment prose verbatim (which would be the fragile, drift-prone anchor).
#
# PREDICTED EFFECT: G-CWP-ctl and G-CWP-ctl-genericword go RED (their one-sentence-elsewhere chunks are
# now wrongly poisoned/REFUSED) while G-CWP-neg stays green (its rows were already, correctly, poisoned).
# G-CWP-sanity is unaffected -- it calls client.Entails directly, never sentenceContradicts.
set -eu
s=api/grounding/support.go

sig='func (v Veto) sentenceContradicts(ctx context.Context, sentence, precedingSentence, claim string) bool {'
n="$(grep -c "${sig}" "${s}")"
if [ "${n}" -ne 1 ]; then
    echo "gcwp-poison-unconditionally: expected exactly one sentenceContradicts signature in ${s};" >&2
    echo "        found ${n}. The function has been reshaped -- re-author this mutant." >&2
    exit 1
fi

python3 - "${s}" "${sig}" <<'PYEOF'
import sys
path, sig = sys.argv[1], sys.argv[2]
with open(path) as f:
    text = f.read()
start = text.index(sig)
i = text.index("{", start)
depth = 0
j = i
while True:
    c = text[j]
    if c == "{":
        depth += 1
    elif c == "}":
        depth -= 1
        if depth == 0:
            break
    j += 1
end = j + 1  # one past the matching closing brace

replacement = (
    "func (v Veto) sentenceContradicts(ctx context.Context, sentence, precedingSentence, claim string) bool {\n"
    "\treturn true // MUTANT gcwp-poison-unconditionally: topicality precondition, Entailer call and\n"
    "\t// threshold comparison all removed -- every chunk sentence poisons unconditionally.\n"
    "}"
)
text = text[:start] + replacement + text[end:]
with open(path, "w") as f:
    f.write(text)
PYEOF

if ! grep -q 'MUTANT gcwp-poison-unconditionally' "${s}"; then
    echo "gcwp-poison-unconditionally: mutation did not apply." >&2
    exit 1
fi
if grep -q 'poisoned := lab == LabelContradiction && prob >= v.Threshold' "${s}"; then
    echo "gcwp-poison-unconditionally: the original threshold comparison survived." >&2
    exit 1
fi
