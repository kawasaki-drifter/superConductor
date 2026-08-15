#!/usr/bin/env sh
# MUTANT (the OVER-REFUSAL half, and it is 24GROUND-P19's defect one level in). `assertedTokens` stops
# dropping lone letters; `assertedSet` still drops them. The two sides of the adjunct-survival membership
# test are then cleansed by DIFFERENT rules, so a phrase whose only content is a lone letter — `under a` —
# counts as material the sentence asserts, while the claim's copy of that same letter is not allowed to
# count as having kept it. The phrase is therefore recorded as DROPPED by a claim that contains it, and a
# SELF-CITATION is refused: `valve a closes under a sustained overpressure condition.` cited WHOLE is not
# backed by itself.
#
# THIS IS WHY `G-CAS-d` IS AN ARM. Everything else in this unit grades what a claim DROPS, and a fix can
# satisfy all of it by refusing more. `-d` is the admit floor — six templates in three case forms, including
# the self-citations at both sites — and it is what stops the cheapest green being `docs/01` §7's
# over-refusal wall. This is the only mutant in the set that reds it, and it reds it alone.
#
# IT IS A DEFECT SOMEONE COULD SHIP, AND THE CODE SAYS SO IN TERMS. `assertedSet`'s comment at HEAD: "Both
# sides of a membership test must be built by one rule or it is not a membership test — 24GROUND-P19's law,
# and cleansing only the sentence side would satisfy it by accident rather than by construction." This
# mutant performs exactly the asymmetry that comment forbids, in the direction it names, and it is a
# three-line deletion that looks like removing a redundant filter — the same shape that cost 24GROUND-P19 a
# round, one level in.
#
# MEASURED, NOT PREDICTED (REVIEW-r138 §2; worktree pinned to f2a64f2e7, `git diff` non-empty, builds):
#   -a green · -b green · -c green · -d RED · -e green · -f green.
#
# AND THE CONVERSE ASYMMETRY IS A DIFFERENT MUTANT WITH A DIFFERENT COLUMN, measured beside it: neutering the
# filter in `assertedSet` instead (claim side uncleansed, sentence side cleansed) reds `-c` and leaves `-d`
# green. Neutering BOTH reds `-c` and leaves `-d` green as well. So the arm this reaches depends on WHICH
# side loses the rule, which is the argument that the two sides are not interchangeable and that recording
# the sentence-side half is not arbitrary. Only the sentence-side half reaches the admit floor.
#
# WHAT SURVIVES, ASSERTED AFTER THE MUTATION: `assertedSet`'s filter, `isLoneLetter`, `contentTokenOf`'s
# lone-letter branch and both adjunct guards. The function is left in place with one predicate removed —
# which is what a "simplification" commit looks like.
#
# Verified against CODE, never comments: the anchor is the filter's own three lines.
set -eu
s=api/grounding/support.go

nfilter="$(grep -c -F '		if isLoneLetter(t) {' "${s}" || true)"
nout="$(grep -c -F '		out = append(out, t)' "${s}" || true)"
nset="$(grep -c -F '		set[t] = true' "${s}" || true)"
if [ "${nfilter}" -ne 2 ] || [ "${nout}" -ne 1 ] || [ "${nset}" -ne 1 ]; then
    echo "gcas-e-cleanse-only-the-sentence-side: expected exactly TWO isLoneLetter filters, one" >&2
    echo "        assertedTokens append and one assertedSet insert in ${s}; found ${nfilter}, ${nout}," >&2
    echo "        ${nset}. Re-author this mutant." >&2
    exit 1
fi

# assertedTokens only. assertedSet is left alone, and that asymmetry IS the mutation.
perl -0pi -e 's/\t\tif isLoneLetter\(t\) \{\n\t\t\tcontinue\n\t\t\}\n\t\tout = append\(out, t\)/\t\tout = append(out, t)/' "${s}"

if [ "$(grep -c -F '		if isLoneLetter(t) {' "${s}" || true)" -ne 1 ]; then
    echo "gcas-e-cleanse-only-the-sentence-side: expected exactly ONE isLoneLetter filter to remain (the one" >&2
    echo "        in assertedSet) — the mutation did not apply, or it removed both." >&2
    exit 1
fi
if ! grep -q -F 'func assertedTokens(s string) []string {' "${s}"; then
    echo "gcas-e-cleanse-only-the-sentence-side: assertedTokens was removed. It must SURVIVE with one" >&2
    echo "        predicate gone — the defect is an asymmetric membership test, not a deleted function." >&2
    exit 1
fi
if ! grep -q -F 'func assertedSet(claimToks []string) map[string]bool {' "${s}"; then
    echo "gcas-e-cleanse-only-the-sentence-side: assertedSet was removed as well." >&2
    exit 1
fi
if ! grep -q -F '	lead := assertedTokens(sentence[:i])' "${s}"; then
    echo "gcas-e-cleanse-only-the-sentence-side: the fronted-adjunct bound no longer calls assertedTokens." >&2
    exit 1
fi
if ! grep -q -F '		phraseToks := assertedTokens(strings.Join(fields[i:end], " "))' "${s}"; then
    echo "gcas-e-cleanse-only-the-sentence-side: the scope-adjunct phrase no longer calls assertedTokens." >&2
    exit 1
fi
