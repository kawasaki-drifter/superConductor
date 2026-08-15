#!/usr/bin/env sh
# MUTANT (CONTRACT §5 mutant 1, BY THE OTHER ANCHOR — the two-line diff the product's own comment predicts).
# `isLoneLetter` is narrowed back to "a single CAPITAL", and the row `"a": true` goes back into
# `structuralStopwords`. Two lines. Measured, the arm column is IDENTICAL to the thirteen-line revert in
# `gcas-a-restore-the-typographic-classifier`, and that is the point of recording both.
#
# WHY IT IS A SEPARATE FILE AND NOT PADDING, said plainly: it is ONE discrimination with TWO anchors, not two
# discriminations. `gcas-a`'s anchors are six executable lines spread across four functions, every one of
# which a future refactor of this file will move — and a mutant whose anchor moves stops applying, which is
# the rot `scripts/mutants.sh --verify-applies` exists to catch. This one anchors on `isLoneLetter`'s single
# return and on one table row. If the arc keeps working in this file, the two will not rot together.
#
# AND IT IS THE DIFF THE CODE ITSELF PREDICTS. `structuralStopwords`' comment at HEAD says the row for `a` is
# removed rather than left shadowed so that "if a later change ever narrows or deletes the isLoneLetter
# branch, the article becomes a content token everywhere and the arc's admit floors fail loudly, instead of
# this row silently restoring the behaviour that shipped 24GROUND-P21." THAT CLAIM IS TESTED HERE AND IT
# HOLDS, in a form the comment does not name: the narrowing ALONE reds `G-CAS-c` (measured, REVIEW-r138 §2 —
# it fails loudly at the WITNESS arm, not at the admit floor the comment names), and it takes the stopword
# row going back with it to restore the full shipped defect. Both halves, or it is not the defect.
#
# NARROWING TO ASCII UPPERCASE REACHES BOTH CONSUMERS AT ONCE, which is why two lines do what thirteen did:
# `contentTokenOf` sees the RAW field, so a capital is content and a lowercase letter falls through to the
# stopword table (restored by the second line); `assertedTokens` and `assertedSet` see the ALREADY-LOWERCASED
# token, so an uppercase-only predicate never fires there and the adjunct bound counts lone letters again,
# exactly as it did at fe009932b.
#
# MEASURED, NOT PREDICTED (REVIEW-r138 §2; worktree pinned to f2a64f2e7, `git diff` non-empty, builds):
#   -a RED · -b RED · -c RED · -d green · -e RED · -f green — the same column as `gcas-a`.
#
# Verified against CODE, never comments: both anchors are executable lines.
set -eu
s=api/grounding/support.go

nlone="$(grep -c -F "	return len(s) == 1 && (('a' <= s[0] && s[0] <= 'z') || ('A' <= s[0] && s[0] <= 'Z'))" "${s}")"
nstop="$(grep -c -F '	"the": true, "an": true,' "${s}" || true)"
ncall="$(grep -c -F '	if isLoneLetter(trimmed) {' "${s}" || true)"
nasserted="$(grep -c -F '		if isLoneLetter(t) {' "${s}" || true)"
if [ "${nlone}" -ne 1 ] || [ "${nstop}" -ne 1 ] || [ "${ncall}" -ne 1 ] || [ "${nasserted}" -ne 2 ]; then
    echo "gcas-b-narrow-the-lone-letter-to-a-capital: expected exactly one case-blind isLoneLetter body, one" >&2
    echo "        stopword row without \`a\`, one contentTokenOf call site and TWO isLoneLetter filters (in" >&2
    echo "        assertedSet and assertedTokens) in ${s}; found ${nlone}, ${nstop}, ${ncall}, ${nasserted}." >&2
    echo "        Re-author this mutant." >&2
    exit 1
fi

# (1) a lone letter is a letter only if it is a CAPITAL — the typographic classifier, in one predicate
perl -0pi -e "s/\treturn len\(s\) == 1 && \(\('a' <= s\[0\] && s\[0\] <= 'z'\) \|\| \('A' <= s\[0\] && s\[0\] <= 'Z'\)\)/\treturn len(s) == 1 && 'A' <= s[0] && s[0] <= 'Z'/" "${s}"
# (2) and the article goes back into the table the lowercase letter now falls through to
perl -0pi -e 's/\t"the": true, "an": true,/\t"the": true, "a": true, "an": true,/' "${s}"

if ! grep -q -F "	return len(s) == 1 && 'A' <= s[0] && s[0] <= 'Z'" "${s}"; then
    echo "gcas-b-narrow-the-lone-letter-to-a-capital: isLoneLetter is not uppercase-only — edit (1) did not" >&2
    echo "        apply." >&2
    exit 1
fi
if ! grep -q -F '	"the": true, "a": true, "an": true,' "${s}"; then
    echo "gcas-b-narrow-the-lone-letter-to-a-capital: \`a\` is not back in structuralStopwords — edit (2)" >&2
    echo "        did not apply, and edit (1) alone is a DIFFERENT and weaker mutant (it reds -c only)." >&2
    exit 1
fi
if ! grep -q -F '	if isLoneLetter(trimmed) {' "${s}"; then
    echo "gcas-b-narrow-the-lone-letter-to-a-capital: contentTokenOf no longer calls isLoneLetter. The call" >&2
    echo "        site must SURVIVE — this mutant narrows the PREDICATE, it does not delete the branch (that" >&2
    echo "        is gcas-d-no-lone-letter-names-anything, and it reds a different arm)." >&2
    exit 1
fi
if [ "$(grep -c -F '		if isLoneLetter(t) {' "${s}" || true)" -ne 2 ]; then
    echo "gcas-b-narrow-the-lone-letter-to-a-capital: the assertedSet/assertedTokens filters were changed as" >&2
    echo "        well. They must SURVIVE untouched — the whole point is that the narrowed predicate reaches" >&2
    echo "        them, and neutering them directly is gcas-e." >&2
    exit 1
fi
