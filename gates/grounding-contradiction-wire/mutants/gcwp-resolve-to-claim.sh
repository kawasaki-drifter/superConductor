#!/usr/bin/env sh
# MUTANT (G-CWP) -- CONTRACT.md §5 item 6 (CWP-4). Resolves every bare pronoun subject to the CLAIM's own
# topical subject -- the naive mechanism CWP-4 names as insufficient -- in place of resolving to the
# chunk's own immediately preceding sentence. Implemented as the narrowest change that embodies the naive
# mechanism: the fallback compares the claim against itself (trivially true whenever the claim carries
# any non-generic content token) instead of comparing precedingSentence against the claim, so EVERY bare
# pronoun subject is treated as though it already denotes whatever the claim is about, regardless of what
# precedingSentence actually says.
#
# Verified against CODE, never comments: the anchor is sharesTopicalContentResolved's own final return
# statement, matched literally.
#
# PREDICTED EFFECT: G-CWP-ctl-pronoun-wrongantecedent goes RED -- the mounting-bracket chunk's trailing
# pronoun sentence ("It cracked during the stress test.") has a direct sharesTopicalContent(sentence,
# claim) of false, so the mutated fallback fires and unconditionally returns true (sharesTopicalContent on
# the claim against itself), wrongly treating the pronoun as resolved to the claim's own subject ("the
# seal") rather than its true antecedent ("the mounting bracket") -- the overlap precondition wrongly
# passes and the Entailer is consulted on ("It cracked during the stress test.", "The seal holds under
# load."), which this reviewer measured directly (disposable scratch, api/grounding/zzdebugcwp54b/,
# deleted after, same §0 discipline) argmaxes Contradiction at prob=0.9931, so the chunk flips to wrongly
# REFUSED. G-CWP-pronoun stays green -- both its rows' trailing pronoun sentences ALSO wrongly resolve to
# the claim under this mutant, but the claim-against-itself comparison is still true (the naive mechanism
# doesn't change whether the precondition passes, only what it wrongly resolves to), so the Entailer is
# still consulted on the same (sentence, claim) pair the shipped fix already sends it, with the same
# Contradiction verdict either way -- the required REFUSED outcome is unchanged.
set -eu
s=api/grounding/support.go

needle='	return sharesTopicalContent(precedingSentence, claim)
}'
n="$(grep -c 'return sharesTopicalContent(precedingSentence, claim)' "${s}")"
if [ "${n}" -ne 1 ]; then
    echo "gcwp-resolve-to-claim: expected exactly one precedingSentence fallback return in ${s};" >&2
    echo "        found ${n}. The function has been reshaped -- re-author this mutant." >&2
    exit 1
fi

python3 - "${s}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path) as f:
    text = f.read()
needle = "\treturn sharesTopicalContent(precedingSentence, claim)\n}"
if text.count(needle) != 1:
    sys.stderr.write("gcwp-resolve-to-claim: the fallback return statement is not in the expected shape -- re-author.\n")
    sys.exit(1)
replacement = (
    "\t// MUTANT gcwp-resolve-to-claim: resolves every bare pronoun subject to the CLAIM's own topical\n"
    "\t// subject (compares the claim against itself) instead of to precedingSentence.\n"
    "\treturn sharesTopicalContent(claim, claim)\n}"
)
text = text.replace(needle, replacement, 1)
with open(path, "w") as f:
    f.write(text)
PYEOF

if ! grep -q 'MUTANT gcwp-resolve-to-claim' "${s}"; then
    echo "gcwp-resolve-to-claim: mutation did not apply." >&2
    exit 1
fi
if grep -q 'return sharesTopicalContent(precedingSentence, claim)' "${s}"; then
    echo "gcwp-resolve-to-claim: the original fallback return survived." >&2
    exit 1
fi
if ! grep -q 'if precedingSentence == "" || !containsPronounSubject(sentence) {' "${s}"; then
    echo "gcwp-resolve-to-claim: the pronoun-subject precondition guard must SURVIVE unchanged -- re-author." >&2
    exit 1
fi
