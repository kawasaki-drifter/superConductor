#!/usr/bin/env sh
# MUTANT for G-L3.3g (the product must accept the citation form it itself renders — obligation L3.3-7,
# OPEN-FINDINGS 24GROUND-P2). THE DEFECT EXACTLY AS IT SHIPPED, for the whole engagement until `beae5378`:
# the assembly site stops consulting the resolver and goes back to the membership-and-identifier predicate.
#
# THE DEFECT: services/guard renders each retrieved chunk into the model's context as `[<id>] <text>` and
# api/grounding accepted only `<id>`. Two renderings of one name, in two packages that never referred to
# each other, compared as if they were one OBJECT — docs/04's check-then-use shape on a citation. A model
# that copied the id EXACTLY AS THE PRODUCT DISPLAYED IT was told its citation named nothing.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: it is not hypothetical and it is not adversarial. MEASURED
# (REPORT-24GROUND-P2-builder.md §2): olmo3-instruct:7b returned four citations in one reply, every id
# correct to the character, every one wrapped in the product's own label — and all four were DROPPED as
# dangling, downgrading the answer to `ungrounded` against a corpus that contained it. The operator is
# taught the appliance does not know something it does know, which is `docs/00` §2's ANSWER verb failing.
#
# IT IS NOT g-l33e-membership, and the difference is the point of having both. That mutant installs the
# bare map index `known[cite]` and drops the IDENTIFIER half (reds G-L3.3e, 24GROUND-P1). This one KEEPS
# the identifier half and drops the LABEL half (reds G-L3.3g, 24GROUND-P2). Two obligations, two defects,
# two mutants — a single mutant that reds both would tell you which line was mutated and not which property
# was lost.
#
# EFFECT: G-L3.3g arm 1 (`a_citation_quoted_as_the_rendered_label_grounds_a_measured_claim`) fails — the
# claim downgrades to Ungrounded and the citation is dropped — while arm 2 (the bare form), arm 3 (the
# api/grounding round trip, which does not go through services/agent) and arm 4 (the refusal set) still
# pass. So the RED localises to the ASSEMBLY SITE's acceptance, which is what this mutant names.
set -eu

f="services/agent/answer.go"
[ -f "${f}" ] || { echo "g-l33g-drop-the-resolver: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'if id, ok := grounding.ResolveCitation(cite, known); ok {' "${f}")" != "1" ]; then
    echo "g-l33g-drop-the-resolver: the resolver call is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF 'kept = append(kept, id)' "${f}")" != "1" ]; then
    echo "g-l33g-drop-the-resolver: the resolved-id append is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

perl -pi -e 's/if id, ok := grounding\.ResolveCitation\(cite, known\); ok \{/if grounding.Citable(cite, known) { \/\/ MUTANT g-l33g-drop-the-resolver: the label the product renders is refused/' "${f}"
perl -pi -e 's/kept = append\(kept, id\)/kept = append(kept, cite)/' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
grep -qF 'MUTANT g-l33g-drop-the-resolver' "${f}" || {
    echo "g-l33g-drop-the-resolver: marker absent — the mutation applied to nothing" >&2; exit 1; }
if grep -qF 'grounding.ResolveCitation(cite, known)' "${f}"; then
    echo "g-l33g-drop-the-resolver: the resolver is still consulted — the mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'if grounding.Citable(cite, known) {' "${f}")" != "1" ]; then
    echo "g-l33g-drop-the-resolver: the pre-fix predicate was not installed exactly once" >&2
    exit 1
fi

# Over-application, and both directions matter here.
# (1) The DOWNGRADE must survive: this mutant's whole claim is that a correct citation is dropped and the
#     claim then falls to Ungrounded for being uncited-and-measured. Disturb the downgrade and the RED is
#     about G-L3.3b instead.
if ! grep -qF 'if class == envelope.Measured && len(kept) == 0 {' "${f}"; then
    echo "g-l33g-drop-the-resolver: over-applied — the uncited-measured downgrade was disturbed" >&2
    exit 1
fi
# (2) api/grounding must be UNTOUCHED. CiteLabel and ResolveCitation still exist and still agree; what is
#     mutated is that the assembly no longer asks. If the resolver itself were removed, arm 3 would red too
#     and the mutant would stop localising anything.
if ! grep -qF 'func ResolveCitation(cite string, known KnownSet) (string, bool) {' api/grounding/grounding.go; then
    echo "g-l33g-drop-the-resolver: over-applied — api/grounding's resolver was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: two lines out, two in, in ONE product file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "2" ] || [ "${added}" != "2" ]; then
    echo "g-l33g-drop-the-resolver: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation replaces the resolver call and the append it feeds (-2/+2):" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
# Scoped to the PRODUCT trees: a root-level document another process left dirty is not this mutant.
if [ -n "$(git diff --name-only HEAD -- api services cmd | grep -v "^${f}$" || true)" ]; then
    echo "g-l33g-drop-the-resolver: it touched a product file other than ${f}:" >&2
    git diff --name-only HEAD -- api services cmd >&2
    exit 1
fi

if ! buildout=$(go build ./services/agent/ 2>&1); then
    echo "g-l33g-drop-the-resolver: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "g-l33g-drop-the-resolver applied: a citation quoted as the product's own label dangles again"
