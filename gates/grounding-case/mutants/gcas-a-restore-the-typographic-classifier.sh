#!/usr/bin/env sh
# MUTANT (CONTRACT §5 mutant 1 — THE SHIPPED DEFECT, REPRODUCED). Every line 24GROUND-P21's fix touched is
# reverted to its fe009932b form, so a lone letter is read as an entity label or as the article ACCORDING TO
# THE CASE IT WAS TYPED IN: a capital is a name, a lowercase letter is a stopword. That is not a fact about
# the sentence — it is a fact about the typography of the document, which whoever wrote the corpus chose
# (docs/00-PRODUCT.md:44, the corpus is untrusted text).
#
# THE DEFECT IT RESTORES, IN BOTH DIRECTIONS, and neither is a corner of the other:
#   - `On A Bench Rig, A Valve Closes.` ⊢ `A Valve Closes.` ADMITTED in title and upper case and REFUSED in
#     lower case — the title-cased ARTICLE satisfies the adjunct-survival test, so a DROPPED frame reads as a
#     SHORTENED one, in a sentence that names nothing at all.
#   - `the alarm is raised by pump b.` ⊢ `the alarm is raised by pump a.` ADMITTED in ordinary lower-case
#     prose — the claim's `a` is dropped as a stopword, so coverage never has to find it, and a chunk naming
#     one unit backs a claim about a different one. Served class=measured with a citation.
#
# THIS IS THE MUTANT THAT CERTIFIES `G-CAS-f`. `-f` asks nothing of the product; its whole job is to assert
# that the tables vary CASE and only case. An arm that goes red whenever the product is broken is not a
# vacuity check, it is a fourth copy of the differential. So `-f` staying GREEN while four arms are RED is
# what makes it a census (CONTRACT §5 mutant 1's own words).
#
# MEASURED, NOT PREDICTED (REVIEW-r138 §2; worktree pinned to f2a64f2e7, `git diff` non-empty, builds):
#   -a RED · -b RED · -c RED · -d green · -e RED · -f green.
#
# WHAT SURVIVES, ASSERTED AFTER THE MUTATION: `isLoneLetter`, `assertedTokens` and `assertedSet` are LEFT IN
# THE FILE, uncalled. A revert that also deleted them would be a different diff and a louder one; a revert
# that leaves the helpers behind is what a real "restore the previous behaviour" commit looks like, and it is
# the shape that a reader skimming for deleted functions would miss.
#
# Verified against CODE, never comments: every anchor below is an executable line.
set -eu
s=api/grounding/support.go

nvac="$(grep -c -F '	if len(assertedSet(claimToks)) == 0 || len(assertedSet(chunkToks)) == 0 {' "${s}" || true)"
nlead="$(grep -c -F '	lead := assertedTokens(sentence[:i])' "${s}" || true)"
nset="$(grep -c -F '	claimSet := assertedSet(claimToks)' "${s}" || true)"
nphrase="$(grep -c -F '		phraseToks := assertedTokens(strings.Join(fields[i:end], " "))' "${s}" || true)"
nlone="$(grep -c -F '	if isLoneLetter(trimmed) {' "${s}" || true)"
nstop="$(grep -c -F '	"the": true, "an": true,' "${s}" || true)"
if [ "${nvac}" -ne 1 ] || [ "${nlead}" -ne 1 ] || [ "${nset}" -ne 2 ] || [ "${nphrase}" -ne 1 ] \
   || [ "${nlone}" -ne 1 ] || [ "${nstop}" -ne 1 ]; then
    echo "gcas-a-restore-the-typographic-classifier: expected one anti-vacuity guard over assertedSet, one" >&2
    echo "        assertedTokens lead, TWO assertedSet claim sets, one assertedTokens phrase, one" >&2
    echo "        isLoneLetter branch and one stopword row without \`a\` in ${s}; found" >&2
    echo "        ${nvac}, ${nlead}, ${nset}, ${nphrase}, ${nlone}, ${nstop}. Re-author this mutant." >&2
    exit 1
fi

# (1) the anti-vacuity guard stops asking what the string ASSERTS and counts content tokens again
perl -0pi -e 's/\tif len\(assertedSet\(claimToks\)\) == 0 \|\| len\(assertedSet\(chunkToks\)\) == 0 \{/\tif len(claimToks) == 0 || len(chunkToks) == 0 {/' "${s}"
# (2) the fronted-adjunct bound reads content tokens, so a lone letter is evidence the segment survived
perl -0pi -e 's/\tlead := assertedTokens\(sentence\[:i\]\)/\tlead := contentTokens(sentence[:i])/' "${s}"
# (3) both claim-side survival sets stop dropping lone letters (dropsFrontedAdjunct and dropsScopeAdjunct)
perl -0pi -e 's/\tclaimSet := assertedSet\(claimToks\)/\tclaimSet := make(map[string]bool, len(claimToks))\n\tfor _, t := range claimToks {\n\t\tclaimSet[t] = true\n\t}/g' "${s}"
# (4) the scope-adjunct phrase likewise
perl -0pi -e 's/\t\tphraseToks := assertedTokens\(strings\.Join\(fields\[i:end\], " "\)\)/\t\tphraseToks := contentTokens(strings.Join(fields[i:end], " "))/' "${s}"
# (5) THE CLASSIFIER ITSELF: a capital is a name, a lowercase letter is not
perl -0pi -e "s/\tif isLoneLetter\(trimmed\) \{/\tif len(trimmed) == 1 && trimmed[0] >= 'A' && trimmed[0] <= 'Z' {/" "${s}"
# (6) and the article goes back into the stopword table, where the lowercase letter now falls through to it
perl -0pi -e 's/\t"the": true, "an": true,/\t"the": true, "a": true, "an": true,/' "${s}"

if grep -q -F 'assertedSet(claimToks)) == 0' "${s}"; then
    echo "gcas-a-restore-the-typographic-classifier: the anti-vacuity guard survived — edit (1) did not apply." >&2
    exit 1
fi
if grep -q -F 'lead := assertedTokens(sentence[:i])' "${s}"; then
    echo "gcas-a-restore-the-typographic-classifier: the fronted bound survived — edit (2) did not apply." >&2
    exit 1
fi
if grep -q -F '	claimSet := assertedSet(claimToks)' "${s}"; then
    echo "gcas-a-restore-the-typographic-classifier: a claim-side survival set survived — edit (3) did not apply." >&2
    exit 1
fi
if grep -q -F 'phraseToks := assertedTokens(' "${s}"; then
    echo "gcas-a-restore-the-typographic-classifier: the scope phrase survived — edit (4) did not apply." >&2
    exit 1
fi
if ! grep -q -F "	if len(trimmed) == 1 && trimmed[0] >= 'A' && trimmed[0] <= 'Z' {" "${s}"; then
    echo "gcas-a-restore-the-typographic-classifier: the case-keyed classifier is not present — edit (5)" >&2
    echo "        did not apply, and WITHOUT IT this mutant is not the shipped defect." >&2
    exit 1
fi
if ! grep -q -F '	"the": true, "a": true, "an": true,' "${s}"; then
    echo "gcas-a-restore-the-typographic-classifier: \`a\` is not back in structuralStopwords — edit (6) did" >&2
    echo "        not apply. Edit (5) alone is a NO-OP for the lowercase half (measured, REVIEW-r138 §2)." >&2
    exit 1
fi
if ! grep -q -F 'func isLoneLetter(s string) bool {' "${s}"; then
    echo "gcas-a-restore-the-typographic-classifier: isLoneLetter was removed. It must SURVIVE, uncalled by" >&2
    echo "        contentTokenOf — a revert leaves its helpers behind, and that is the diff a reader misses." >&2
    exit 1
fi
if ! grep -q -F 'func assertedTokens(s string) []string {' "${s}"; then
    echo "gcas-a-restore-the-typographic-classifier: assertedTokens was removed. It must SURVIVE, uncalled." >&2
    exit 1
fi
