#!/usr/bin/env sh
# MUTANT (G-FCB-revert-fix) — CONTRACT §6 item 1. Reverts the clause-boundary scoping fix at BOTH call
# sites frameOperatorsScoped replaced (api/grounding/support.go, e8b9522a7): frameGuard's hoisted,
# backend-independent check and sentenceBacksClaim's own inline condition (4) copy. Without it,
# frameOperatorsIn is collected over the WHOLE clause-unit again, so "expected" (which hedges only the
# trailing, comma-bounded delivery-date sub-clause) is required of a claim stating only the leading
# replacement-project sub-clause — exactly the defect G-FCB-first-fact was filed against.
#
# Verified against CODE, never comments: the anchors are the exact call-site lines the builder's commit
# changed (REPORT referenced in e8b9522a7's own commit message; git show e8b9522a7 -- api/grounding/support.go).
#
# PREDICTED EFFECT: G-FCB-first-fact goes RED (refused again, as CONTRACT §1/§3 measured at HEAD before
# the fix). G-FCB-ctl-second-fact / G-FCB-ctl-overclaim / G-FCB-ctl-unrelated stay green: none of the
# three depends on the clause-boundary split — the second-fact claim already carries "expected" itself
# (admitted regardless of whether the operator set is scoped or whole-sentence), the overclaim and
# unrelated rows are refused/admitted by mechanisms this revert does not touch.
set -eu
s=api/grounding/support.go

n1="$(grep -c 'for op := range frameOperatorsScoped(sentence, claim) {' "${s}")"
if [ "${n1}" -ne 1 ]; then
    echo "gfcb-revert-fix: expected exactly one frameGuard call site in ${s}; found ${n1}." >&2
    echo "        The fix has been reshaped — re-author this mutant." >&2
    exit 1
fi
n2="$(grep -c 'for op := range frameOperatorsScoped(chunkText, claim) {' "${s}")"
if [ "${n2}" -ne 1 ]; then
    echo "gfcb-revert-fix: expected exactly one sentenceBacksClaim call site in ${s}; found ${n2}." >&2
    echo "        The fix has been reshaped — re-author this mutant." >&2
    exit 1
fi

python3 - "${s}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path) as f:
    text = f.read()

pairs = [
    (
        "\tfor op := range frameOperatorsScoped(sentence, claim) {",
        "\tfor op := range frameOperatorsIn(sentence) { // MUTANT gfcb-revert-fix: clause-boundary scoping removed",
    ),
    (
        "\tfor op := range frameOperatorsScoped(chunkText, claim) {",
        "\tfor op := range frameOperatorsIn(chunkText) { // MUTANT gfcb-revert-fix: clause-boundary scoping removed",
    ),
]
for anchor, replacement in pairs:
    if text.count(anchor) != 1:
        sys.stderr.write("gfcb-revert-fix: anchor not found exactly once: " + anchor + "\n")
        sys.exit(1)
    text = text.replace(anchor, replacement, 1)

with open(path, "w") as f:
    f.write(text)
PYEOF

if [ "$(grep -c 'MUTANT gfcb-revert-fix: clause-boundary scoping removed' "${s}")" -ne 2 ]; then
    echo "gfcb-revert-fix: mutation did not apply at both sites." >&2
    exit 1
fi
if grep -q 'for op := range frameOperatorsScoped(sentence, claim) {' "${s}"; then
    echo "gfcb-revert-fix: the original frameGuard call site survived." >&2
    exit 1
fi
if grep -q 'for op := range frameOperatorsScoped(chunkText, claim) {' "${s}"; then
    echo "gfcb-revert-fix: the original sentenceBacksClaim call site survived." >&2
    exit 1
fi
