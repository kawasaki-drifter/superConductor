#!/usr/bin/env sh
# MUTANT for G-CITE-c (ANTI-VACUITY, and CONTRACT.md §2 calls it load-bearing: whatever treats an identifier
# as untrusted CONTENT must not become a policy on its FORM).
#
# THE DEFECT: the cheapest green for 24CITE-P1 is a format policy. `ingestion/ingest.py:144` writes
# sha256(chunk_text), so every id the sanctioned ingester produces is 64 hex characters; refusing anything
# else makes the forged-bracket id and the instruction-override id both impossible in one line, and every
# assertion about CONTENT is then satisfied by an assertion about SHAPE.
#
# WHY IT IS A REAL SHIPPABLE DEFECT — AND WHY IT IS THE ONE TO GUARD AGAINST: it undoes a decision
# 24GROUND-P1 made ON PURPOSE. Its CitableID forwards non-blank ids of ANY scheme because a corpus the
# product did not write may legitimately use `planted.txt#3` or `0`, and an appliance that can never cite a
# corpus it did not write itself has no reason to hold one (docs/00 §2, docs/01 §7's over-refusal). It is
# also the exact shape 24STAGE-P4 named as refusal-used-as-an-excuse, one axis over. The builder's own
# anti-vacuity tests were the guard FOR the hole in this family once already; this is the reverse direction.
#
# EFFECT: `planted.txt#3` and `0` are refused -> G-CITE-c RED on its admission arm. G-CITE-a stays green
# (the hostile payload is not 64 hex either, so it is still dropped — for the wrong reason, which is exactly
# what an anti-vacuity control exists to expose) and G-CITE-b stays green (the forged id is dropped, which
# its header names as one of the two sound outcomes).
set -eu

f="services/guard/citation.go"
[ -f "${f}" ] || { echo "mutant g-cite-c-format-policy: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'if !grounding.CitableID(id) {' "${f}")" != "1" ]; then
    echo "mutant g-cite-c-format-policy: the CitableID call is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	if !grounding.CitableID(id) {\E#\tif !grounding.CitableID(id) || len(id) != 64 { // MUTANT g-cite-c-format-policy: an id is a sha256 or it is nothing#' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
grep -qF 'MUTANT g-cite-c-format-policy' "${f}" || { echo "mutant g-cite-c-format-policy: marker absent" >&2; exit 1; }
if [ "$(grep -cF 'len(id) != 64' "${f}")" != "1" ]; then
    echo "mutant g-cite-c-format-policy: the format policy was not installed exactly once — the mutation" >&2
    echo "  did not land" >&2
    exit 1
fi

# Over-application, in both directions.
#  - the CONTENT decisions must both survive: this mutant's whole claim is that a policy on FORM can pass a
#    suite written about CONTENT, and it cannot make that claim if it also deleted the content checks.
if ! grep -qF 'if Screen(id).Tainted || Screen(text).Tainted {' "${f}"; then
    echo "mutant g-cite-c-format-policy: over-applied — the two-field screen was disturbed" >&2
    exit 1
fi
if ! grep -qF 'return id, Spotlight(citationLine(id, text)), true' "${f}"; then
    echo "mutant g-cite-c-format-policy: over-applied — the compose-then-fence order was disturbed" >&2
    exit 1
fi
#  - api/grounding must be untouched. The rule has ONE home (obligation L3.3-5) and a mutant that tightened
#    it THERE would red G-L3.3e in another unit instead of this control here.
if ! git diff --quiet HEAD -- api/grounding/; then
    echo "mutant g-cite-c-format-policy: over-applied — api/grounding was modified; the well-formedness rule" >&2
    echo "  has one home and this mutant must not touch it" >&2
    exit 1
fi

# GUARD THE DIFF: one line out, one in, nothing else in the file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant g-cite-c-format-policy: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation adds exactly a length policy to the admission decision:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/guard/ 2>&1); then
    echo "mutant g-cite-c-format-policy: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-cite-c-format-policy applied: an id is admitted only if it is 64 characters long"
