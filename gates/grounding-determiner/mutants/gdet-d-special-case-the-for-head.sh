#!/usr/bin/env sh
# MUTANT (CONTRACT §5 mutant 6 — ONE HEAD SPECIAL-CASED). The collision is closed for `under` and left open
# for `for`: the bound keeps its same-tokeniser reading everywhere except under a phrase headed by `for`,
# where it falls back to the pre-fix raw lowercased field. `Pump A is rated for a continuous duty cycle.`
# backs `Pump A is rated.` again; `Valve A closes under a …` does not.
#
# THE STORY, AND IT IS THE MOST LIKELY REAL ONE OF THE SIX. Every worked example in the finding row, in the
# contract's §1 tables and in the builder's own report is headed by `under`. A fix written against the
# example rather than against the class closes the example. The two heads that flip are the two that are
# THEMSELVES structural stopwords, and nothing about `under` says so out loud — so "the `under` case" reads
# like the whole case, and a scoped fallback reads like caution.
#
# WHY THIS IS NOT A THIRD COPY OF `G-DET-a`/`-b`. Both of those tables hold the head at `under`: `G-DET-a`
# varies the label, `G-DET-b` varies the determiner, and neither can see a defect that lives on a different
# head. `G-DET-e` holds the label and the determiner fixed and varies the head, fourteen ways, graded
# independently so the seven heads whose direction is another unit's open ceiling cannot mask this one. This
# mutant is the arm's whole justification, and it also reaches `G-DET-c` through the one witness the prover
# drew from a `for` sentence (w2) — which is why the `.gate` names both.
#
# WHAT SURVIVES, ASSERTED AFTER THE MUTATION: `contentTokenOf`, the coordinator bound, the empty-phrase
# skip, the survival test, and both condition guards. The `under` half of the fix is deliberately intact —
# that is the whole shape of the defect.
#
# PREDICTED (a hypothesis; the measurement is REVIEW-r137 §3): `G-DET-c` and `G-DET-e` RED; `G-DET-a`,
# `-b`, `-d` and `-f` GREEN.
#
# Verified against CODE, never comments: the anchor is the bound's `if` line itself.
set -eu
s=api/grounding/support.go

nbound="$(grep -c -F '				if tok, isContent := contentTokenOf(fields[j]); isContent && claimSet[tok] {' "${s}")"
nhead="$(grep -c -F '	"for": true, "excluding": true, "except for": true, "other than": true,' "${s}")"
ncoord="$(grep -c -F '			if clauseCoordinators[clean[j]] {' "${s}")"
nempty="$(grep -c -F '		if len(phraseToks) == 0 {' "${s}")"
nsurv="$(grep -c -F '		dropped := true' "${s}")"
nscope="$(grep -c -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}")"
if [ "${nbound}" -ne 1 ] || [ "${nhead}" -ne 1 ] || [ "${ncoord}" -ne 1 ] || [ "${nempty}" -ne 1 ] \
   || [ "${nsurv}" -ne 1 ] || [ "${nscope}" -ne 1 ]; then
    echo "gdet-d-special-case-the-for-head: expected exactly one same-tokeniser bound, one RESTRICTION" >&2
    echo "        head row carrying \`for\`, one coordinator bound, one empty-phrase skip, one survival" >&2
    echo "        test and one condition-(6) guard in ${s}; found ${nbound}, ${nhead}, ${ncoord}," >&2
    echo "        ${nempty}, ${nsurv}, ${nscope}. Re-author this mutant." >&2
    exit 1
fi

# The fix, scoped to every head except `for`.
perl -0pi -e 's/\t\t\t\tif tok, isContent := contentTokenOf\(fields\[j\]\); isContent && claimSet\[tok\] \{/\t\t\t\ttok, isContent := contentTokenOf(fields[j])\n\t\t\t\tif !isContent && clean[i] == "for" {\n\t\t\t\t\ttok, isContent = clean[j], true \/\/ the `for` head keeps the pre-fix raw reading\n\t\t\t\t}\n\t\t\t\tif isContent \&\& claimSet[tok] {/' "${s}"

if ! grep -q -F '				if !isContent && clean[i] == "for" {' "${s}"; then
    echo "gdet-d-special-case-the-for-head: the scoped fallback is not present — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F '				tok, isContent := contentTokenOf(fields[j])' "${s}"; then
    echo "gdet-d-special-case-the-for-head: contentTokenOf is no longer consulted at the bound at all," >&2
    echo "        which is gdet-a-restore-the-two-tokenisers on every head, not a special case on one." >&2
    exit 1
fi
if ! grep -q -F '	"for": true, "excluding": true, "except for": true, "other than": true,' "${s}"; then
    echo "gdet-d-special-case-the-for-head: the \`for\` head was removed from the table as well. It must" >&2
    echo "        SURVIVE — a head that is not in the table forms no phrase and the special case is dead." >&2
    exit 1
fi
if ! grep -q -F '			if clauseCoordinators[clean[j]] {' "${s}"; then
    echo "gdet-d-special-case-the-for-head: the coordinator bound was removed as well." >&2
    exit 1
fi
if ! grep -q -F '		if len(phraseToks) == 0 {' "${s}"; then
    echo "gdet-d-special-case-the-for-head: the empty-phrase skip was removed as well." >&2
    exit 1
fi
if ! grep -q -F '		dropped := true' "${s}"; then
    echo "gdet-d-special-case-the-for-head: the survival test was removed as well." >&2
    exit 1
fi
if ! grep -q -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gdet-d-special-case-the-for-head: the condition-(6) guard was removed as well." >&2
    exit 1
fi
