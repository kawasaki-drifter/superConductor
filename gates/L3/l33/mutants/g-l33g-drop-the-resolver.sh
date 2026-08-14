#!/usr/bin/env sh
# MUTANT for G-L3.3g (the product must accept the citation form it itself renders — obligation L3.3-7,
# OPEN-FINDINGS 24GROUND-P2). THE DEFECT EXACTLY AS IT SHIPPED, for the whole engagement until `beae5378`:
# the assembly stops consulting the resolver and goes back to the membership-and-identifier predicate.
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
# the identifier half — `grounding.Citable` is `CitableID(id) && known[id]` — and drops the LABEL half
# (reds G-L3.3g, 24GROUND-P2). Two obligations, two defects, two mutants — a single mutant that reds both
# would tell you which line was mutated and not which property was lost.
#
# EFFECT: G-L3.3g arm 1 (`a_citation_quoted_as_the_rendered_label_grounds_a_measured_claim`) fails — the
# claim downgrades to Ungrounded and the citation is dropped — while arm 2 (the bare form), arm 3 (the
# api/grounding round trip, which does not go through services/agent) and arm 4 (the refusal set) still
# pass. So the RED localises to the ASSEMBLY SITE's acceptance, which is what this mutant names.
#
# RE-DERIVED 2026-08-14 at r131, and the file it targets CHANGED. `24GROUND-P12` (`b3d81302`) consolidated
# the citation-survival loop out of both assemblers into `keptCitations` (services/agent/backing.go);
# `answer.go` retains only prose about the departed call, so the old anchor matched nothing and this mutant
# ROTTED. Re-DERIVED, not re-pointed: same defect, at the one site that now decides it.
set -eu

f="services/agent/backing.go"
[ -f "${f}" ] || { echo "g-l33g-drop-the-resolver: ${f} missing" >&2; exit 1; }

# PRE-COUNT: prove the line unique before a byte is written, so the narrow anchor below is safe (r130).
if [ "$(grep -cF 'id, ok := grounding.ResolveCitation(cite, known)' "${f}")" != "1" ]; then
    echo "g-l33g-drop-the-resolver: the resolver call is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's/\t\tid, ok := grounding\.ResolveCitation\(cite, known\)\n/\t\t\/\/ MUTANT g-l33g-drop-the-resolver: the identifier half is KEPT and the LABEL half dropped — the\n\t\t\/\/ product refuses the citation form it renders into the model'"'"'s own context.\n\t\tid, ok := cite, grounding.Citable(cite, known)\n/' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
grep -qF 'MUTANT g-l33g-drop-the-resolver' "${f}" || {
    echo "g-l33g-drop-the-resolver: marker absent — the mutation applied to nothing" >&2; exit 1; }
if grep -qF 'grounding.ResolveCitation(cite, known)' "${f}"; then
    echo "g-l33g-drop-the-resolver: the resolver is still consulted — the mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'id, ok := cite, grounding.Citable(cite, known)' "${f}")" != "1" ]; then
    echo "g-l33g-drop-the-resolver: the pre-fix predicate was not installed exactly once" >&2
    exit 1
fi

# Over-application, and every direction matters here.
# (1) api/grounding must be UNTOUCHED. CiteLabel and ResolveCitation still exist and still agree; what is
#     mutated is that the assembly no longer asks. If the resolver itself were removed, arm 3 would red too
#     and the mutant would stop localising anything.
if ! grep -qF 'func ResolveCitation(cite string, known KnownSet) (string, bool) {' api/grounding/grounding.go; then
    echo "g-l33g-drop-the-resolver: over-applied — api/grounding's resolver was disturbed" >&2
    exit 1
fi
# (2) The class-closure skip (24GROUND-P13, G-PCC) must survive.
if ! grep -qF 'if !c.Class.Known() {' "${f}"; then
    echo "g-l33g-drop-the-resolver: over-applied — the unrecognised-class skip (G-PCC) was disturbed" >&2
    exit 1
fi
# (3) The support veto (24GROUND-P12, G-VCV) must survive — inert in this gate (no Backing is supplied),
#     and left standing so the RED attributes to the LABEL question and not to the veto.
if ! grep -qF 'if c.Class == envelope.Measured && !b.backs(id, c.Text) {' "${f}"; then
    echo "g-l33g-drop-the-resolver: over-applied — the support veto (G-VCV) was disturbed" >&2
    exit 1
fi
# (4) The uncited-measured DOWNGRADE lives in answer.go and belongs to G-L3.3b. Byte-identical is the
#     strongest available guard now that this mutant does not touch that file.
if ! git diff --quiet HEAD -- services/agent/answer.go services/agent/report.go; then
    echo "g-l33g-drop-the-resolver: over-applied — an assembler file is modified; this mutant edits the" >&2
    echo "  shared predicate only" >&2
    exit 1
fi

# GUARD THE DIFF: one line out, three in, in ONE product file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "3" ]; then
    echo "g-l33g-drop-the-resolver: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation replaces the resolver call and adds a two-line marker comment (-1/+3):" >&2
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
