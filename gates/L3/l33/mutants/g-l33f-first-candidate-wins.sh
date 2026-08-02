#!/usr/bin/env sh
# MUTANT for G-L3.3f (obligation L3.3-6 — resolution is injective over the admitted id space, or it
# REFUSES; OPEN-FINDINGS 24GROUND-P3). THE DEFECT EXACTLY AS IT SHIPPED AT `beae5378`, restored in one
# character pair: the resolver stops requiring a UNIQUE candidate and hands back the first one it found.
#
# THE DEFECT: `known` holds both a chunk `X` and a chunk whose bare id is the literal `CiteLabel(X)` — legal,
# because this package polices no id FORM on purpose (CitableID, amendment 1). The model quotes the label the
# product SHOWED IT for `X`. Two candidates fire on that one string; with the uniqueness test gone the
# enumeration order decides, and the citation is silently REDIRECTED to a known chunk the model never named.
# The record ships `Class:"measured"` and `grounding.Validate` returns ZERO violations, because a hijacked
# citation is well-formed, known and non-dangling. Measured end to end by prover pass 69: a 47.3-bar claim
# footnoted to the chunk that says 3.0.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: it is not a hypothetical — IT IS WHAT `beae5378` SHIPPED, at both
# assembly sites, for five commits. The pre-fix code was a preference order that returned the first hit, and
# `len(candidates) == 0` is exactly that code with the candidate set left in place. It is also the single most
# likely edit a future round makes here: the refusal costs the product a citation it "obviously" could have
# resolved, and "there is a candidate, use it" reads like a simplification rather than a regression. The
# builder recorded the same trap from the other side — *"prefer the exact match"* — and refused it.
#
# THE ARGUMENT THIS MUTANT SETTLES, and it is why the mutation is the UNIQUENESS TEST and not the whole
# function: a fix that merely reordered the candidates would leave this mutation applying cleanly, so what is
# certified here is that the gate observes the REFUSAL and not the ordering. A preference order cannot be made
# right — the model emitted one string and that string genuinely denotes two sources.
#
# EFFECT (measured, `--apply-all gates/L3/l33`): G-L3.3f arms 1 and 3 fail — the ANSWER site and the REPORT
# site, the same predicate at both, which is the CLASS the row named — while arm 2 (the whitespace half)
# still passes, because there the verbatim candidate is enumerated first and happens to be the right answer.
# THAT IS PRECISELY WHY THIS MUTANT HAS A SIBLING: `g-l33f-trim-first-and-unconditionally` deletes the
# verbatim candidate and reds arm 2. Two perturbable clauses, two mutants. G-L3.3e and G-L3.3g stay green
# (their known-sets hold one id, so no citation in them has two candidates to choose between).
set -eu

f="api/grounding/grounding.go"
[ -f "${f}" ] || { echo "g-l33f-first-wins: ${f} missing" >&2; exit 1; }

test_line='	if len(candidates) != 1 {'
if [ "$(grep -cF "${test_line}" "${f}")" != "1" ]; then
    echo "g-l33f-first-wins: the uniqueness test is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
# The mutation is only a defect if there is still a SET to pick a first element from: against a resolver
# that had gone back to returning one form at a time, `len(candidates) == 0` would be a no-op restatement.
if [ "$(grep -cF 'return candidates[0], true' "${f}")" != "1" ]; then
    echo "g-l33f-first-wins: the resolver no longer returns an element of a candidate set, so this" >&2
    echo "  mutation would not restore a preference order; re-author it against the shape as it stands" >&2
    exit 1
fi

BEFORE="${test_line}" AFTER='	if len(candidates) == 0 { // MUTANT g-l33f-first-wins: ambiguity is resolved by enumeration order' \
    perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
grep -qF 'MUTANT g-l33f-first-wins' "${f}" || {
    echo "g-l33f-first-wins: marker absent — the mutation applied to nothing" >&2; exit 1; }
if grep -qF 'if len(candidates) != 1 {' "${f}"; then
    echo "g-l33f-first-wins: the uniqueness test is still there — the mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'if len(candidates) == 0 {' "${f}")" != "1" ]; then
    echo "g-l33f-first-wins: the zero test was not installed exactly once" >&2
    exit 1
fi

# Over-application, and every one of these is what keeps the RED attributable to the REFUSAL.
#  - the candidate set must still be BUILT the same way, or the mutant is changing what resolves as well as
#    how ambiguity is decided, and the RED stops being about uniqueness.
if ! grep -qF 'candidates := resolutionCandidates(cite, known)' "${f}"; then
    echo "g-l33f-first-wins: over-applied — the candidate set is no longer built by resolutionCandidates" >&2
    exit 1
fi
#    RE-DERIVED 2026-08-02 (REVIEW r57): `24GROUND-P5` moved the enumeration into `citationForms`, so the
#    four `consider(…)` anchors reported ROTTED. The property this guard measures is unchanged — ALL FOUR
#    FORMS ARE STILL ENUMERATED, so the mutant changes only how ambiguity is DECIDED and not what resolves —
#    and it is stated against the enumeration as it now stands. The verbatim form is the slice SEED rather
#    than a call, which is why the first entry is a declaration and not an `add`.
for clause in '	forms := []string{cite}' '	add(trimmed)' '		add(inner)' '		add(strings.TrimSpace(inner))'; do
    if ! grep -qF "${clause}" "${f}"; then
        echo "g-l33f-first-wins: over-applied — the enumerated form '${clause}' was disturbed, so this" >&2
        echo "  mutant would change WHICH forms resolve and G-L3.3g would red as well" >&2
        exit 1
    fi
done
#  - the DEDUPE must survive. Without it every ordinary citation has two identical candidates, `len != 1`
#    everywhere, and the mutant would look like it fixed the gate while breaking the whole product.
if ! grep -qF 'if seen == candidate {' "${f}"; then
    echo "g-l33f-first-wins: over-applied — the agreement/dedupe test was disturbed" >&2
    exit 1
fi
#  - the codomain guard must survive: every candidate still filtered through Citable, or a RED here would be
#    about invention rather than about ambiguity.
if ! grep -qF 'if !Citable(candidate, known) {' "${f}"; then
    echo "g-l33f-first-wins: over-applied — candidates are no longer filtered through Citable" >&2
    exit 1
fi

# GUARD THE DIFF: exactly the uniqueness test, one line out, one in, in ONE product file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "g-l33f-first-wins: the diff against HEAD is -${removed}/+${added} lines; the intended mutation" >&2
    echo "  replaces exactly the uniqueness test (-1/+1):" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- api services cmd | grep -v "^${f}$" || true)" ]; then
    echo "g-l33f-first-wins: it touched a product file other than ${f}:" >&2
    git diff --name-only HEAD -- api services cmd >&2
    exit 1
fi

if ! buildout=$(go build ./api/grounding/ ./services/agent/ ./services/guard/ ./cmd/scd/ 2>&1); then
    echo "g-l33f-first-wins: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "g-l33f-first-wins applied: an ambiguous citation resolves to whichever candidate came first"
