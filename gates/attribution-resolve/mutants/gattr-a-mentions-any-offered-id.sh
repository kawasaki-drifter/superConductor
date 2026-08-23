#!/usr/bin/env sh
# MUTANT (G-ATTR-a) — attributeOne stops RESOLVING the reply through the one acceptance rule and goes back
# to MENTIONS-matching a second, private copy of it: iterate the OFFERED ids and take the first one that
# appears anywhere in the reply text. This is the code as it shipped, and it is the tidy-looking move —
# three cheap string tests inline, no import of the grounding perimeter, "and it accepts more replies".
#
# It accepts more replies by ceasing to ask WHO chose the id. A reply that quotes the fenced context back
# contains EVERY offered id, so the loop returns ids[0] — decided by retrieval order, not by the model.
# Hand that product-chosen id to the veto with a claim the chunk genuinely backs and the citation attaches
# and the class becomes `measured`: provenance nobody asserted (24GROUND-P28, docs/00-PRODUCT.md:47/:50).
#
# G-ATTR-a must go RED: under SC_GATE_ATTRIBUTE_REPLY=echo the door-2 claims come back cited.
# G-ATTR-b must stay GREEN: a compliant bare-id reply resolves the same either way, which is what makes
# this mutant a test of the ECHO axis and not of attribution in general.
set -eu

perl -0pi -e 's{\tknown := make\(grounding\.KnownSet, len\(ids\)\).*?\treturn grounding\.ResolveCitation\(ans, known\)}{\tfor _, id := range ids \{\n\t\tif ans == id || ans == grounding.CiteLabel(id) || strings.Contains(ans, id) \{\n\t\t\treturn id, true\n\t\t\}\n\t\}\n\treturn "", false}s' \
    cmd/scd/attribute.go

# Verify against CODE: the one-home call must be gone and the mentions-match in its place.
if grep -qF 'grounding.ResolveCitation(ans, known)' cmd/scd/attribute.go; then
    echo "gattr-a-mentions-any-offered-id: mutation did not apply — ResolveCitation is still called" >&2
    exit 1
fi
if ! grep -qF 'strings.Contains(ans, id)' cmd/scd/attribute.go; then
    echo "gattr-a-mentions-any-offered-id: mutation did not apply — no mentions-match found" >&2
    exit 1
fi
exit 0
