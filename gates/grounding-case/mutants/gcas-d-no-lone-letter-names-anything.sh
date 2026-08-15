#!/usr/bin/env sh
# MUTANT (CONTRACT §5 mutant 5 — THE THIRD DEGENERATE). `contentTokenOf` stops treating a lone letter as
# content at all: it is the indefinite article, always, in every case. Coverage then never has to find the
# claim's letter in the chunk, and a chunk naming one unit backs a claim about a different one.
#
# THIS IS THE MUTANT `G-CAS-e` EXISTS FOR — AND ⚠️ `G-CAS-e` IS NO LONGER THE ONLY THING THAT CATCHES IT,
# WHICH IS A CORRECTION TO THIS UNIT'S OWN `CONTRACT` §6 AND IS RECORDED HERE RATHER THAN LEFT TO ROT.
# §6 measured, in a worktree pinned to `d98cbe111` BEFORE THE FIX EXISTED, that this degenerate reds neither
# `G-DET-d` nor `gates/grounding-support` — all fourteen packages then swept unchanged — and concluded that
# nothing in `gates/` could tell. That measurement was correct and it is now STALE, because the fix moved
# what the degenerate DOES. Re-run against the SHIPPED fix over all nineteen gate packages that consult this
# veto (REVIEW-r138 §2, worktree pinned to f2a64f2e7), it reds THREE:
#
#     gates/grounding-case · gates/grounding-support · gates/grounding-support-per-fact
#
# WHY THE CORRECTION IS THE FIX'S DOING AND NOT AN ERROR IN §6. At `d98cbe111` a lowercase letter was already
# a stopword, so redirecting the branch reached CAPITALS only and `valve b` kept its label. At HEAD the branch
# covers both cases and `"a"` is gone from `structuralStopwords`, so redirecting it drops the lowercase label
# too — and `gates/grounding-support`'s substituted-entity arm, which pins the direction *chunk names A, claim
# names B*, sees it. `24GROUND-P21`'s fix property (4) predicted exactly that collision; it was FALSE against
# the tree it was written for and it is TRUE against the tree the fix produced. `G-DET-d` still does not red.
#
# SO WHAT THIS MUTANT CERTIFIES IS NARROWER THAN §6 CLAIMS, AND STILL LOAD-BEARING: `G-CAS-e` remains the arm
# that pins the degenerate in the LOWER-CASE direction and in all three case forms, and the run above is the
# evidence for the narrower claim rather than the broader one. The broader claim — that the cheapest green
# for the case differential was a fix nothing in `gates/` could see — was true at gating time, which is when
# it decided whether this arm existed.
#
# IT IS A DEFECT SOMEONE COULD SHIP, AND IT IS THE OBVIOUS ONE. Told that reading a lone letter by its case
# is wrong, the shortest correct-sounding repair is to stop reading it as a name — "an air-gapped heuristic
# cannot tell a label from an article, so do not guess". That resolves the ambiguity in the direction that
# ADMITS: `the alarm is raised by pump b.` ⊢ `the alarm is raised by pump a.` goes ADMITTED, served
# class=measured with a citation, in ordinary lower-case prose. The shipped fix resolves it in the other
# direction — conservative at each consumer — and this mutant is the fork in that road.
#
# MEASURED, NOT PREDICTED (REVIEW-r138 §2; worktree pinned to f2a64f2e7, `git diff` non-empty, builds):
#   -a green · -b green · -c green · -d green · -e RED · -f green.
#
# WHAT SURVIVES, ASSERTED AFTER THE MUTATION: `isLoneLetter` itself, its two filters in `assertedSet` and
# `assertedTokens`, and both adjunct guards. The branch is not deleted — it is REDIRECTED, which is the
# smaller and likelier diff, and it keeps the fronted/bound half of the fix intact so that a RED here
# attributes to the COVERAGE half alone.
#
# Verified against CODE, never comments: the anchor is the branch's own return.
set -eu
s=api/grounding/support.go

nbranch="$(grep -c -F '		return strings.ToLower(trimmed), true // an entity label OR the article; air-gapped, nothing decides' "${s}" || true)"
ncall="$(grep -c -F '	if isLoneLetter(trimmed) {' "${s}" || true)"
nfilter="$(grep -c -F '		if isLoneLetter(t) {' "${s}" || true)"
if [ "${nbranch}" -ne 1 ] || [ "${ncall}" -ne 1 ] || [ "${nfilter}" -ne 2 ]; then
    echo "gcas-d-no-lone-letter-names-anything: expected exactly one contentTokenOf lone-letter return, one" >&2
    echo "        call site and TWO isLoneLetter filters in ${s}; found ${nbranch}, ${ncall}, ${nfilter}." >&2
    echo "        Re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\t\treturn strings\.ToLower\(trimmed\), true \/\/ an entity label OR the article; air-gapped, nothing decides/\t\treturn "", false \/\/ the article, always: air-gapped, do not guess/' "${s}"

if grep -q -F 'return strings.ToLower(trimmed), true' "${s}"; then
    echo "gcas-d-no-lone-letter-names-anything: the lone-letter content return survived — mutation did not" >&2
    echo "        apply." >&2
    exit 1
fi
if ! grep -q -F '		return "", false // the article, always: air-gapped, do not guess' "${s}"; then
    echo "gcas-d-no-lone-letter-names-anything: the replacement return is not present — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F '	if isLoneLetter(trimmed) {' "${s}"; then
    echo "gcas-d-no-lone-letter-names-anything: the branch was deleted rather than redirected. It must" >&2
    echo "        SURVIVE — this mutant changes what a lone letter MEANS, it does not remove the test." >&2
    exit 1
fi
if [ "$(grep -c -F '		if isLoneLetter(t) {' "${s}" || true)" -ne 2 ]; then
    echo "gcas-d-no-lone-letter-names-anything: an assertedSet/assertedTokens filter was changed as well." >&2
    echo "        Both must SURVIVE, so that a RED attributes to the COVERAGE half of the fix alone." >&2
    exit 1
fi
if ! grep -q -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gcas-d-no-lone-letter-names-anything: the condition-(6) guard was removed as well (that is" >&2
    echo "        gcas-c-agree-by-admitting-every-member, and it reds a different arm)." >&2
    exit 1
fi
