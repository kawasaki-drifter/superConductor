#!/usr/bin/env sh
# MUTANT (G-ABSSCO-j, 24GROUND-P64 continued) -- make absenceClauses stop splitting on comma/semicolon and
# return the claim's WHOLE TEXT as its one and only "clause", the same mutation G-ABSSCO-f's own mutant
# applies. Under this mutant, "The appliance's warranty card does not mention a service hotline, among
# these documents." has its self-reference phrase ("these documents", absenceScopeNounRE's own structural
# match) visible to the SAME clause as the absence verb ("does not mention"), so the claim is wrongly
# capped even though the absence is predicated of the warranty card, not of the corpus's own silence -- the
# direct mirror of G-ABSSCO-f's own failure, with the self-reference clause trailing instead of leading.
# (a)-(i) stay green under this mutant for the same reason they stay green under G-ABSSCO-f's own mutant.
# Shares its product-code target with gates/grounding-absence-cap's own G-ABSCAP-j mutant and with this
# unit's own sibling G-ABSSCO-f mutant.
set -eu
f=cmd/scd/attribute.go

n="$(grep -c "return strings.FieldsFunc(claim, func(r rune) bool { return r == ',' || r == ';' })" "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-absco-j-collapse-clause-split: expected exactly one absenceClauses body line in ${f}; found" >&2
    echo "                                 ${n}. absenceClauses has been reshaped -- re-author this" >&2
    echo "                                 mutant." >&2
    exit 1
fi

perl -0pi -e "s/return strings\\.FieldsFunc\\(claim, func\\(r rune\\) bool \\{ return r == ',' \\|\\| r == ';' \\}\\)/return []string{claim}/" "${f}"

if grep -qF "strings.FieldsFunc(claim, func(r rune) bool { return r == ',' || r == ';' })" "${f}"; then
    echo "g-absco-j-collapse-clause-split: the FieldsFunc split survived -- mutation did not apply" >&2
    exit 1
fi
if ! grep -qF "return []string{claim}" "${f}"; then
    echo "g-absco-j-collapse-clause-split: no 'return []string{claim}' line found -- mutation did not" >&2
    echo "                                 apply as expected." >&2
    exit 1
fi
exit 0
