#!/usr/bin/env sh
# MUTANT for G-L3.3g ARM 5, THE OTHER TOLERANCE CLAUSE (obligation L3.3-7): whitespace is no longer
# tolerated INSIDE the label.
#
# THE DEFECT: the model quotes the product's own label but spaces the inside of it — `"[ <id> ]"`, which is
# what a model does when it is formatting for a human reader. The unwrap yields `" <id> "`, that is not an
# admitted id, and with the inner trim gone nothing else looks at it: the citation dangles and a fully
# grounded claim downgrades. Same consequence as the outer tolerance, one clause over.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: two trims in five lines is the exact shape a reader deletes as duplicated
# work — and the two are NOT duplicates, which is the whole point. The outer one is about the citation as the
# model emitted it; this one is about the id inside a label the model re-rendered. A round tightening this
# function keeps whichever one it happens to read first.
#
# WHY IT IS A SEPARATE MUTANT FROM `g-l33g-drop-the-outer-trim`: `N perturbable clauses need N mutants`. The
# clauses are independently deletable and they fail on DIFFERENT inputs — measured, not argued: dropping the
# outer trim leaves `"[ <id> ]"` resolving, and dropping this one leaves `" <id> "` resolving. A single mutant
# over both would have certified the pair while either one alone stayed ungated.
#
# EFFECT (measured, `--apply-all gates/L3/l33`): G-L3.3g arm 5 fails on its THIRD form — the label with
# padding inside it — while its first two forms still resolve through the outer trim. Arms 1-4 pass: arm 1
# cites the label exactly, so the unwrapped id needs no trimming. G-L3.3f stays green in all four arms; this
# mutant removes a tolerance, not the injectivity.
set -eu

f="api/grounding/grounding.go"
[ -f "${f}" ] || { echo "g-l33g-inner-trim: ${f} missing" >&2; exit 1; }

# RE-ANCHORED AND RE-DERIVED 2026-08-02 (REVIEW r57). `24GROUND-P5` moved the candidate enumeration out of
# `resolutionCandidates` into `citationForms` and renamed the accumulator; every `consider(…)` anchor in
# this unit reported ROTTED. RE-DERIVE, NEVER RE-POINT: the property removed here is *whitespace is tolerated
# INSIDE the label*, and it is enumerated at exactly one place — the `add` of the trimmed unwrapped form.
# The two trims are still independently deletable and still fail on different inputs, which is the whole
# reason this is a separate mutant from its outer sibling.
inner='		add(strings.TrimSpace(inner))'
if [ "$(grep -cF "${inner}" "${f}")" != "1" ]; then
    echo "g-l33g-inner-trim: the inner-trim form is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
# `inner` must remain USED after the deletion or the tree stops compiling — the sibling form consumes it.
if [ "$(grep -cF '		add(inner)' "${f}")" != "1" ]; then
    echo "g-l33g-inner-trim: nothing else consumes \`inner\`, so removing this line leaves an unused" >&2
    echo "  variable and the tree will not build — re-author the mutation" >&2
    exit 1
fi
# And the file must still use `strings` elsewhere, or removing this call leaves an unused import.
if [ "$(grep -c 'strings\.' "${f}")" -lt "2" ]; then
    echo "g-l33g-inner-trim: this was the file's last use of strings, so the import must be dropped with" >&2
    echo "  it or the tree will not build — re-author it" >&2
    exit 1
fi

BEFORE="${inner}" AFTER='		// MUTANT g-l33g-inner-trim: whitespace inside the label is no longer tolerated' \
    perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
grep -qF 'MUTANT g-l33g-inner-trim' "${f}" || {
    echo "g-l33g-inner-trim: marker absent — the mutation applied to nothing" >&2; exit 1; }
if grep -qF 'add(strings.TrimSpace(inner))' "${f}"; then
    echo "g-l33g-inner-trim: the inner trim is still enumerated — the mutation did not land" >&2
    exit 1
fi

# Over-application: every other form survives, so the RED localises to the inner tolerance. The verbatim
# form is the slice SEED rather than a call — enumerated by construction — so it is asserted in that shape.
for clause in '	forms := []string{cite}' '	add(trimmed)' '		add(inner)'; do
    if ! grep -qF "${clause}" "${f}"; then
        echo "g-l33g-inner-trim: over-applied — the enumerated form '${clause}' was disturbed too" >&2
        exit 1
    fi
done
if ! grep -qF 'if len(candidates) != 1 {' "${f}"; then
    echo "g-l33g-inner-trim: over-applied — the uniqueness test was disturbed, so G-L3.3f would red and" >&2
    echo "  the RED would stop being about the tolerance" >&2
    exit 1
fi
# The unwrap must still derive from the ONE delimiter declaration: disturbing it is a different mutant
# (g-l33g-unwrap-with-its-own-delimiters) and would red arms 1 and 3 as well.
if ! grep -qF 'if !strings.HasPrefix(s, citeOpen) || !strings.HasSuffix(s, citeClose) {' "${f}"; then
    echo "g-l33g-inner-trim: over-applied — the unwrap's delimiter test was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: one line out, one in, in ONE product file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "g-l33g-inner-trim: the diff against HEAD is -${removed}/+${added} lines; the intended mutation" >&2
    echo "  replaces exactly the inner-trim candidate with a comment (-1/+1):" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- api services cmd | grep -v "^${f}$" || true)" ]; then
    echo "g-l33g-inner-trim: it touched a product file other than ${f}:" >&2
    git diff --name-only HEAD -- api services cmd >&2
    exit 1
fi

if ! buildout=$(go build ./api/grounding/ ./services/agent/ ./services/guard/ ./cmd/scd/ 2>&1); then
    echo "g-l33g-inner-trim: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "g-l33g-inner-trim applied: a label with whitespace inside it no longer resolves"
