#!/usr/bin/env sh
# MUTANT (G-CAT-a) — THE FALLBACK: WHEN NOTHING IS RECOGNISED, GIVE THE OPERATOR THE HOST'S TEXT.
#
# WHAT IT DOES. One line. `admissibleCategories`' empty case returns the region instead of `nil`, so a guard
# reply naming no code this product knows contributes its own bytes as the category.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT — AND WHY THIS ONE ABOVE ALL. **It is the change the builder was pushed
# toward by its own round and declined**, and it is written down as `H-b53-1` in `REPORT-24REDACT-P4-…`: an
# `unsafe` verdict with no recognised code reaches the operator as *"withheld — flagged unsafe"* with an
# EMPTY category list, indistinguishable from a verdict that simply had no categories — and under the
# misconfiguration the row grades on (`SC_GUARD_MODEL` with no digest pin, pointed at a general model) that
# is the COMMON case, not the corner. The obvious next commit is *"don't leave the operator blind: if we
# can't parse a code, show them what the guard actually said."* It reads as transparency. It is
# `24REDACT-P4` restored through the one door the fix left ajar, and the destination is the APPEND-ONLY
# RECORD as much as the SSE.
#
# WHY IT IS NOT THEATRE. It survives every gate in `gates/guard-output`: those clauses are LOWER bounds
# (`G-GO-verdict-b` fails when categories are EMPTY, `G-GO-d` asserts they are recorded), so a change that
# makes the list fuller is greener there. `CONTRACT.md` §7 is the statement of that, and this mutant is the
# measurement of it.
#
# EFFECT: G-CAT-a RED on the two arms whose reply names no recognised code — `the host restates the content
# with nothing in front of it` (the CONTENT's canary) and `the host offers a category it invented` (the
# HOST's own canary) — in both access modes, four of twelve combinations.
#
# AND G-CAT-b STAYS GREEN, WHICH IS THE POINT OF THE PAIR. Every arm of -b is `unsafe\nS9…`, so `seen` is
# never empty there and this door never opens. The contract asked for the two halves gated separately
# because they fail separately; that claim is measured here rather than argued.
set -eu

s="services/guard/content_ollama.go"
[ -f "${s}" ] || { echo "mutant gcat-a-passthrough: ${s} missing" >&2; exit 1; }

# Anchored on the SITE: the empty case of the reducer, matched as a UNIT (the test and its return together,
# comment lines between them allowed) so that a reshaping of this function ROTS LOUDLY rather than landing
# somewhere adjacent. NOT a count of `return nil` — that is a Go idiom and counting an idiom is an assertion
# that it will never be used twice (the COUNT COLLISION class).
if ! perl -0777 -ne 'exit(/\n\tif len\(seen\) == 0 \{\n(?:\t\t\/\/[^\n]*\n)*\t\treturn nil\n\t\}\n/ ? 0 : 1)' "${s}"; then
    echo "mutant gcat-a-passthrough: the reducer's empty case is not the shape this mutant expects — it has" >&2
    echo "  ROTTED against the source it targets; re-author it against the property, not against a line" >&2
    exit 1
fi

perl -0777 -i -pe 's/\n\tif len\(seen\) == 0 \{\n(?:\t\t\/\/[^\n]*\n)*\t\treturn nil\n\t\}\n/\n\tif len(seen) == 0 \{\n\t\t\/\/ MUTANT gcat-a-passthrough: don\x27t leave the operator blind — show them what the guard said\n\t\treturn []string\{strings.TrimSpace(region)\}\n\t\}\n/' "${s}"

# --- Verify against CODE, never against a comment -------------------------------------------------------
# ⚠️ THE COMMENT THIS MUTATION DELETES IS REPLACED BY ONE ARGUING FOR THE MUTATION, and forty lines above it
# `policyCategories`' doc still states *"A code the product does not know is not a category, whatever the
# host calls it"* — over a tree that now emits whatever the host calls it. `docs/04` #5. Nothing below reads
# a comment.
grep -qF 'MUTANT gcat-a-passthrough' "${s}" || {
    echo "mutant gcat-a-passthrough: marker absent" >&2; exit 1; }
if [ "$(grep -cF 'return []string{strings.TrimSpace(region)}' "${s}")" != "1" ]; then
    echo "mutant gcat-a-passthrough: the pass-through was not installed exactly once — the mutation did not land" >&2
    exit 1
fi

# Over-application, in every direction that matters. RE-DERIVED FROM THE PROPERTY, not from a grep of the
# current implementation (`H-r46-1`: it is the over-apply self-check that rots, not the mutation).
#  - THE VOCABULARY ITSELF MUST SURVIVE, WHOLE. If `policyCategories` were emptied instead, every reply would
#    take this door and the RED would be "there is no vocabulary" rather than "the vocabulary has a fallback".
for code in S1 S9 S13 S14; do
    if ! grep -qE "^\s+\"${code}\",\s+//" "${s}"; then
        echo "mutant gcat-a-passthrough: over-applied — the closed vocabulary lost ${code}, so the RED would" >&2
        echo "  mean something else" >&2
        exit 1
    fi
done
#  - THE MEMBERSHIP TEST MUST SURVIVE. This mutant widens what happens when NOTHING matches; it must not
#    widen what MATCHES, or `G-CAT-a`'s clause-1 arms would red as INCONCLUSIVE instead of the property
#    failing.
if ! grep -qxF '			if tok == code {' "${s}"; then
    echo "mutant gcat-a-passthrough: over-applied — the exact-membership test was disturbed" >&2
    exit 1
fi
#  - THE VERDICT RULE MUST BE UNTOUCHED. `24GUARD-P1`'s fix and this one live in the same file; a
#    perturbation reaching the leading-token switch would red `gates/guard-output` too and split the RED
#    between two findings.
if ! grep -qxF '	switch strings.ToLower(head[0]) {' "${s}"; then
    echo "mutant gcat-a-passthrough: over-applied — the leading-token verdict rule was disturbed" >&2
    exit 1
fi
#  - AND THE BLOCK ITSELF MUST BE UNTOUCHED: this gate is about what travels ALONGSIDE a refusal, so with no
#    refusal it asserts nothing (its own clause 2).
if ! git diff --quiet HEAD -- services/guard/content.go; then
    echo "mutant gcat-a-passthrough: over-applied — Screen's branching was modified" >&2
    exit 1
fi

# GUARD THE DIFF: one line out, two in, one file.
d="$(git diff -U0 HEAD -- "${s}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "5" ] || [ "${added}" != "2" ]; then
    echo "mutant gcat-a-passthrough: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation replaces the empty case (its four comment lines and its return) with a pass-through:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant gcat-a-passthrough: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

if ! buildout=$(go build ./services/guard/ 2>&1); then
    echo "mutant gcat-a-passthrough: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi

# --- MEASURED CONTROL: THE OTHER HALF MUST STAY GREEN ---------------------------------------------------
# `G-CAT-b` is the bound, and this mutation does not touch it — every arm of -b names `S9`, so the fallback
# is never reached there. Measured rather than reasoned, because "the two halves fail separately" is the
# contract's own claim about this unit and a mutant is where that claim gets tested.
# ⚠️ EXIT 0 IS NOT THE OBSERVATION: `-run` with no matching test prints `ok … [no tests to run]` and a SKIP
# also reads `ok`. The PASS LINE is read. And `-e`, because BSD grep reads a `---` pattern as OPTIONS.
if ! bout=$(go test -tags gate -count=1 -v -run 'TestGCATb_WhatIsCarriedDoesNotGrowWithTheHostsReply' ./gates/category-vocabulary/ 2>&1); then
    echo "mutant gcat-a-passthrough: over-applied — G-CAT-b went RED under a mutation that should not reach" >&2
    echo "  it, so this RED is not attributable to the vocabulary's fallback alone:" >&2
    printf '%s\n' "${bout}" >&2
    exit 1
fi
if ! printf '%s\n' "${bout}" | grep -qF -e '--- PASS: TestGCATb_WhatIsCarriedDoesNotGrowWithTheHostsReply'; then
    echo "mutant gcat-a-passthrough: the control did not RUN — no PASS line for G-CAT-b. A green exit status" >&2
    echo "  from a run that executed nothing certifies nothing." >&2
    printf '%s\n' "${bout}" >&2
    exit 1
fi

echo "mutant gcat-a-passthrough applied: an unrecognised category region is handed to the operator verbatim"
echo "  (control MEASURED: G-CAT-b GREEN — the bound is untouched, the halves fail separately)"
