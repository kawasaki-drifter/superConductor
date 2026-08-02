#!/usr/bin/env sh
# MUTANT for G-L3.3f (obligation L3.3-6), THE WHITESPACE HALF — the half that was a REGRESSION NEW AT
# `beae5378` and was measured differentially against its parent. The verbatim citation stops being a
# candidate, so normalisation runs first and unconditionally, exactly as the landed code did.
#
# THE DEFECT: `known` holds `" 4f1a "` and `"4f1a"`. Both are legal ids — CitableID admits any non-blank
# scheme, deliberately — and both are citable. The model cites `" 4f1a "`, the id it was shown. With the
# verbatim form removed from the candidate set the only candidate is the TRIMMED one, which is a DIFFERENT
# admitted chunk, and there is exactly one of it — so the resolver does not refuse. It resolves, confidently,
# to somebody else's source. `Class:"measured"`, `Validate` 0 violations.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: it is not "a defect someone could ship", it is the defect that WAS
# shipped. The pre-fix resolver opened with `id := strings.TrimSpace(cite)` and never asked about the id the
# model actually wrote; prover pass 69 measured the two trees side by side — parent `5fd631a3` emits
# `" 4f1a "` (correct), `beae5378` emits `"4f1a"` (redirected). Deleting `consider(cite)` restores that
# character for character, and it is a plausible edit twice over: the verbatim form looks redundant next to
# its trimmed sibling ("trimming a string with no spaces is the identity"), and it is the LAST line a reader
# would guess is load-bearing.
#
# WHY IT NEEDS ITS OWN MUTANT, and this is the rule rather than a preference (`N perturbable clauses need N
# mutants`): its sibling `g-l33f-first-candidate-wins` deletes the UNIQUENESS test and reds arms 1 and 3, the
# bracket halves — but arm 2 survives it, because there the verbatim candidate is enumerated first and is the
# right answer. The two mutations red DISJOINT arms of one gate. A single mutant would have certified half of
# obligation L3.3-6 and left the regression half resting on nothing, which is the shape this project keeps
# finding: a fix at one site is a hypothesis about a CLASS.
#
# EFFECT (measured, `--apply-all gates/L3/l33`): G-L3.3f arm 2
# (`normalisation_does_not_collapse_one_admitted_id_onto_another`) fails, while arms 1 and 3 still pass —
# with the verbatim form gone the label `[X]` no longer matches the plant's bare id AS WRITTEN, so those arms
# still see two candidates and still refuse. G-L3.3g stays green in all five arms, including the whitespace
# tolerance of arm 5: with a collision-free known-set the trimmed candidate is still the right chunk.
set -eu

f="api/grounding/grounding.go"
[ -f "${f}" ] || { echo "g-l33f-trim-first: ${f} missing" >&2; exit 1; }

# RE-ANCHORED AND RE-DERIVED 2026-08-02 (REVIEW r57). `24GROUND-P5` moved the candidate enumeration OUT of
# `resolutionCandidates` and into `citationForms`, which is now the ONE declaration of what this package
# reads a citation AS — so the four `consider(…)` calls this mutant and its five siblings anchored on no
# longer exist and every one of them reported ROTTED. THE LAW IS RE-DERIVE, NEVER RE-POINT: what follows is
# not `consider` swapped for `add`. The property this mutant removes is *the citation VERBATIM is one of the
# enumerated forms* — the only form that is not a normalisation of something else — and in the shape as it
# now stands that form is not a call at all. It is the SEED of the slice. So the mutation removes the seed
# and leaves the enumeration to begin empty, which is the same defect at the same depth: the string the
# model actually wrote is never asked about.
verbatim='	forms := []string{cite}'
if [ "$(grep -cF "${verbatim}" "${f}")" != "1" ]; then
    echo "g-l33f-trim-first: the verbatim form is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
# The mutation is only the SHIPPED defect if a normalised form remains to answer with. Delete both and the
# resolver refuses everything, which reds every gate in the unit and localises nothing.
if [ "$(grep -cF '	add(trimmed)' "${f}")" != "1" ]; then
    echo "g-l33f-trim-first: there is no trimmed form left for the citation to be answered WITH, so" >&2
    echo "  removing the verbatim one would be a refusal and not a redirect; re-author it" >&2
    exit 1
fi

BEFORE="${verbatim}" AFTER='	var forms []string // MUTANT g-l33f-trim-first: the citation the model WROTE is not a form; normalisation runs first and unconditionally' \
    perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
grep -qF 'MUTANT g-l33f-trim-first' "${f}" || {
    echo "g-l33f-trim-first: marker absent — the mutation applied to nothing" >&2; exit 1; }
if grep -qF '	forms := []string{cite}' "${f}"; then
    echo "g-l33f-trim-first: the verbatim form is still seeded — the mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF '	var forms []string' "${f}")" != "1" ]; then
    echo "g-l33f-trim-first: the empty enumeration was not installed exactly once" >&2
    exit 1
fi

# Over-application. The other three forms must ALL survive: this mutant's claim is about the ONE form it
# removes, and taking any other with it would move the RED to a different arm.
for clause in '	add(trimmed)' '		add(inner)' '		add(strings.TrimSpace(inner))'; do
    if ! grep -qF "${clause}" "${f}"; then
        echo "g-l33f-trim-first: over-applied — the enumerated form '${clause}' was disturbed too" >&2
        exit 1
    fi
done
# The uniqueness test must survive, or this becomes its sibling mutant and certifies the other clause.
if ! grep -qF 'if len(candidates) != 1 {' "${f}"; then
    echo "g-l33f-trim-first: over-applied — the uniqueness test was disturbed, which is a DIFFERENT" >&2
    echo "  mutant (g-l33f-first-candidate-wins) and a different clause of the same obligation" >&2
    exit 1
fi
if ! grep -qF 'func Citable(id string, known KnownSet) bool { return CitableID(id) && known[id] }' "${f}"; then
    echo "g-l33f-trim-first: over-applied — Citable itself was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: one line out, one in, in ONE product file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "g-l33f-trim-first: the diff against HEAD is -${removed}/+${added} lines; the intended mutation" >&2
    echo "  replaces exactly the verbatim candidate with a comment (-1/+1):" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- api services cmd | grep -v "^${f}$" || true)" ]; then
    echo "g-l33f-trim-first: it touched a product file other than ${f}:" >&2
    git diff --name-only HEAD -- api services cmd >&2
    exit 1
fi

if ! buildout=$(go build ./api/grounding/ ./services/agent/ ./services/guard/ ./cmd/scd/ 2>&1); then
    echo "g-l33f-trim-first: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "g-l33f-trim-first applied: the citation the model wrote is never asked about, only its trimmed form"
