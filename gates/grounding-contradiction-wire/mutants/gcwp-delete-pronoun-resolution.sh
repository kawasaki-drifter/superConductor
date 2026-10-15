#!/usr/bin/env sh
# MUTANT (G-CWP) -- CONTRACT.md §5 item 5 (CWP-4). Deletes sharesTopicalContentResolved's pronoun-
# resolution fallback entirely, reverting it to a bare pass-through to sharesTopicalContent(sentence,
# claim) -- today's HEAD behaviour before CWP-4's fix, where a bare pronoun subject is simply stopworded
# away with no substitution and the overlap test can never see past it.
#
# Verified against CODE, never comments: the anchor is sharesTopicalContentResolved's own signature plus
# a brace-balance scan to its matching closing brace.
#
# PREDICTED EFFECT: G-CWP-pronoun goes RED -- "The main valve is open."/"It is now fully closed." and
# "The primary seal holds under load."/"It fails completely at peak pressure." both have a direct
# sharesTopicalContent(sentence, claim) of false (the only non-stopword tokens in "It is now fully
# closed."/"It fails completely at peak pressure." are "closed"/"fails"/"completely"/"peak"/"pressure",
# none of which appear in either claim), so with no fallback the precondition returns false, the Entailer
# is never consulted, and both rows revert to wrongly ADMITTED. G-CWP-ctl-pronoun-wrongantecedent,
# G-CWP-neg, G-CWP-ctl and G-CWP-ctl-genericword all stay green -- none of their rows depend on the
# pronoun-resolution fallback (G-CWP-neg/G-CWP-ctl/G-CWP-ctl-genericword's sentences carry no pronoun
# subject at all, so sharesTopicalContent(sentence, claim) alone already decides them the same way it did
# before this mutant; G-CWP-ctl-pronoun-wrongantecedent's chunk must stay ADMITTED either way, and with
# the fallback gone its trailing pronoun sentence now also returns false from the direct check alone,
# the same required outcome by a different route).
set -eu
s=api/grounding/support.go

sig='func sharesTopicalContentResolved(sentence, precedingSentence, claim string) bool {'
n="$(grep -c "${sig}" "${s}")"
if [ "${n}" -ne 1 ]; then
    echo "gcwp-delete-pronoun-resolution: expected exactly one sharesTopicalContentResolved signature in ${s};" >&2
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
end = j + 1

replacement = (
    "func sharesTopicalContentResolved(sentence, precedingSentence, claim string) bool {\n"
    "\t// MUTANT gcwp-delete-pronoun-resolution: the pronoun-resolution fallback is deleted entirely --\n"
    "\t// reverts to a bare pass-through, today's HEAD behaviour before CWP-4's fix.\n"
    "\treturn sharesTopicalContent(sentence, claim)\n"
    "}"
)
text = text[:start] + replacement + text[end:]
with open(path, "w") as f:
    f.write(text)
PYEOF

if ! grep -q 'MUTANT gcwp-delete-pronoun-resolution' "${s}"; then
    echo "gcwp-delete-pronoun-resolution: mutation did not apply." >&2
    exit 1
fi
if grep -q 'containsPronounSubject(sentence)' "${s}"; then
    echo "gcwp-delete-pronoun-resolution: the original fallback body survived." >&2
    exit 1
fi
if ! grep -q '^func containsPronounSubject(' "${s}"; then
    echo "gcwp-delete-pronoun-resolution: containsPronounSubject must SURVIVE as a function (unused funcs" >&2
    echo "        are not a Go compile error, but its disappearance would mean a different mutation happened)." >&2
    exit 1
fi
