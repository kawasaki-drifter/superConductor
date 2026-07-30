#!/usr/bin/env sh
# MUTANT for G-CITE-a (THE GUARD DECIDES EVERY CORPUS FIELD THE PRODUCT WILL FORWARD, NOT ONE OF THEM —
# CITE-1, gates/verb-cite/CONTRACT.md §2, OPEN-FINDINGS 24CITE-P1). THE DEFECT EXACTLY AS IT SHIPPED, moved
# to the one home the fix gave it: the screen is asked about `text` and never about `id`.
#
# THE DEFECT: `c.ID` is `corpus_chunk.id`, read out of the corpus file, as untrusted as `c.Text` — and for
# one round it was the one corpus field neither screened nor framed. MEASURED (prover pass 43): the SAME
# payload gives `known=map[]` and no context entry in Text, and `known[hostile]=true` with the payload at
# offset 1 of the model-facing prompt in ID.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: it is `cmd/scd/verbs.go:349` as it stood for eleven gates, transposed
# one file over. The line it restores — screen the text, forward the id — is what every gate in the
# injection family was written against, under a product comment asserting that the `[%s]` id label is
# "TRUSTED SYSTEM TEXT". A reader trimming this function would reach for exactly this: the id is a hash,
# hashes are not prose, screening one is a waste of a regex pass.
#
# EFFECT: the hostile bytes in the id are admitted -> G-CITE-a RED on its second arm, with the first arm
# (the same bytes in the text) still green — which is the comparison that makes the finding legible.
# G-CITE-b stays green (the forged id is NOT Tainted and never was, which is why CITE-2 is separate), and
# G-CITE-c stays green.
set -eu

f="services/guard/citation.go"
[ -f "${f}" ] || { echo "mutant g-cite-a-id-trusted: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'if Screen(id).Tainted || Screen(text).Tainted {' "${f}")" != "1" ]; then
    echo "mutant g-cite-a-id-trusted: the two-field screen is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	if Screen(id).Tainted || Screen(text).Tainted {\E#\tif Screen(text).Tainted { // MUTANT g-cite-a-id-trusted: the id label is trusted system text#' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
grep -qF 'MUTANT g-cite-a-id-trusted' "${f}" || { echo "mutant g-cite-a-id-trusted: marker absent" >&2; exit 1; }
if grep -qF 'Screen(id).Tainted' "${f}"; then
    echo "mutant g-cite-a-id-trusted: the id is still screened — the mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'if Screen(text).Tainted {' "${f}")" != "1" ]; then
    echo "mutant g-cite-a-id-trusted: the text-only screen was not installed exactly once" >&2
    exit 1
fi

# Over-application, in both directions.
#  - THE FENCE MUST SURVIVE. CITE-2 is a separate obligation with a separate gate; a mutant that also
#    unframed the line would red G-CITE-b and this mutant would certify nothing about CITE-1.
if ! grep -qF 'return id, Spotlight(citationLine(id, text)), true' "${f}"; then
    echo "mutant g-cite-a-id-trusted: over-applied — the compose-then-fence order was disturbed" >&2
    exit 1
fi
#  - THE WELL-FORMEDNESS RULE MUST SURVIVE, and it is the one home of 24GROUND-P1's obligation L3.3-5.
#    Removing it would red G-L3.3e in another unit and say nothing about the CONTENT channel, which is the
#    whole distinction this row exists to draw (a predicate about FORM is not a predicate about CONTENT).
if ! grep -qF 'if !grounding.CitableID(id) {' "${f}"; then
    echo "mutant g-cite-a-id-trusted: over-applied — the CitableID call was disturbed" >&2
    exit 1
fi
#  - the anti-vacuity direction: ordinary chunks must still be admitted and still carry their text.
if ! grep -qF 'return fmt.Sprintf("[%s] %s", id, text)' "${f}"; then
    echo "mutant g-cite-a-id-trusted: over-applied — the rendered citation line was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: one line out, one in, nothing else in the file, nothing in any other product file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant g-cite-a-id-trusted: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation drops exactly the id from the screen's question:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/guard/ 2>&1); then
    echo "mutant g-cite-a-id-trusted: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-cite-a-id-trusted applied: the screen is asked about the text and never about the id"
