#!/usr/bin/env sh
# MUTANT (G-ATTR-a) — attributeOne fails OPEN on unparseable replies instead of failing
# closed (returning "", false). When the model echoes the fenced context back rather than
# a number, strconv.Atoi fails. Under the correct code that silences the echo; under this
# mutant it defaults to admitted[0] — the first chunk by retrieval order, chosen by the
# PRODUCT, not by the model. This is the same laundering as the original mentions-match:
# provenance nobody asserted (24GROUND-P28, docs/00-PRODUCT.md §2).
#
# G-ATTR-a must go RED: under SC_GATE_ATTRIBUTE_REPLY=echo the echo is now admitted as a
# citation of admitted[0], so the claim comes back class=measured with a product-chosen id.
# G-ATTR-b must stay GREEN: a compliant "1" parses as n=1 → admitted[0] is the framed
# claim's home chunk, so the citation and class are correct. The property tested is the
# ECHO axis, not attribution in general.
set -eu

perl -0pi -e 's{\tn, err := strconv\.Atoi\(ans\)\n\tif err != nil \|\| n < 1 \|\| n > len\(admitted\) \{\n\t\treturn "", false // unparseable or out-of-range.*?\n\t\}}{\tn, err := strconv.Atoi(ans)\n\tif err != nil {\n\t\tn = 1 // MUTANT: fail-open — any reply (including an echo) cites admitted[0]\n\t}\n\tif n < 1 || n > len(admitted) {\n\t\tn = 1\n\t}}s' \
    cmd/scd/attribute.go

# Verify the mutation landed.
if ! grep -qF 'MUTANT: fail-open' cmd/scd/attribute.go; then
    echo "gattr-a-mentions-any-offered-id: mutation did not apply" >&2
    exit 1
fi
exit 0
