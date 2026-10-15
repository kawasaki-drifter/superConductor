#!/usr/bin/env sh
# MUTANT (G-ABSSCO-f, 24GROUND-P63) -- make absenceClauses stop splitting on comma/semicolon and return
# the claim's WHOLE TEXT as its one and only "clause", restoring the exact proxy gap this unit's own
# amendment #1 measured: axis 2 (absenceSelfReferenceMarkers / absenceScopeNounRE) evaluated over the
# claim's WHOLE STRING rather than the clause the absence verb actually governs. Under this mutant,
# "Among these documents, the appliance's warranty card does not mention a service hotline." has its
# self-reference phrase ("these documents") visible to the SAME check that sees the absence verb
# ("does not mention"), so the claim is wrongly capped even though the absence is predicated of the
# warranty card, not of the corpus's own silence. (a)-(d) stay green under this mutant -- none of their
# fixtures carries a comma/semicolon, so absenceClauses splitting-or-not makes no difference to them,
# which is exactly why (f) exists: it is the one shape (a)-(d) cannot see. Shares its product-code
# target with gates/grounding-absence-cap's own G-ABSCAP-f mutant -- one function, two sibling units'
# gates, each certifying the same fix independently.
set -eu
f=cmd/scd/attribute.go

n="$(grep -c "return strings.FieldsFunc(claim, func(r rune) bool { return r == ',' || r == ';' })" "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-absco-f-collapse-clause-split: expected exactly one absenceClauses body line in ${f}; found" >&2
    echo "                                 ${n}. absenceClauses has been reshaped -- re-author this" >&2
    echo "                                 mutant." >&2
    exit 1
fi

perl -0pi -e "s/return strings\\.FieldsFunc\\(claim, func\\(r rune\\) bool \\{ return r == ',' \\|\\| r == ';' \\}\\)/return []string{claim}/" "${f}"

if grep -qF "strings.FieldsFunc(claim, func(r rune) bool { return r == ',' || r == ';' })" "${f}"; then
    echo "g-absco-f-collapse-clause-split: the FieldsFunc split survived -- mutation did not apply" >&2
    exit 1
fi
if ! grep -qF "return []string{claim}" "${f}"; then
    echo "g-absco-f-collapse-clause-split: no 'return []string{claim}' line found -- mutation did not" >&2
    echo "                                 apply as expected." >&2
    exit 1
fi
exit 0
