#!/usr/bin/env sh
# MUTANT (G-ABSCAP-j, 24GROUND-P64 continued) -- make absenceClauses stop splitting on comma/semicolon and
# return the claim's WHOLE TEXT as its one and only "clause", the same mutation G-ABSCAP-f's own mutant
# applies. Under this mutant, "The appliance's installation guide does not mention a warranty period,
# among the documents provided." has its self-reference phrase ("the documents provided") visible to the
# SAME clause as the absence verb ("does not mention"), so the claim is wrongly capped even though the
# absence is predicated of the installation guide, not of the corpus's own silence -- the direct mirror of
# G-ABSCAP-f's own failure, with the self-reference clause trailing instead of leading. (a)-(i) stay green
# under this mutant for the same reason they stay green under G-ABSCAP-f's own mutant: (a)-(c)/(g)-(i)
# carry no unrelated self-reference clause at all, and (d) carries none anywhere in its text -- (f) and (j)
# are the two shapes that distinguish "clause-scoped" from "whole-string" axis-2 containment when a
# sub-artifact absence sits beside an unrelated self-reference clause, on opposite sides of it. Shares its
# product-code target with gates/grounding-absence-scope's own G-ABSSCO-j mutant and with this unit's own
# sibling G-ABSCAP-f mutant.
set -eu
f=cmd/scd/attribute.go

n="$(grep -c "return strings.FieldsFunc(claim, func(r rune) bool { return r == ',' || r == ';' })" "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-abscap-j-collapse-clause-split: expected exactly one absenceClauses body line in ${f}; found" >&2
    echo "                                  ${n}. absenceClauses has been reshaped -- re-author this" >&2
    echo "                                  mutant." >&2
    exit 1
fi

perl -0pi -e "s/return strings\\.FieldsFunc\\(claim, func\\(r rune\\) bool \\{ return r == ',' \\|\\| r == ';' \\}\\)/return []string{claim}/" "${f}"

if grep -qF "strings.FieldsFunc(claim, func(r rune) bool { return r == ',' || r == ';' })" "${f}"; then
    echo "g-abscap-j-collapse-clause-split: the FieldsFunc split survived -- mutation did not apply" >&2
    exit 1
fi
if ! grep -qF "return []string{claim}" "${f}"; then
    echo "g-abscap-j-collapse-clause-split: no 'return []string{claim}' line found -- mutation did not" >&2
    echo "                                  apply as expected." >&2
    exit 1
fi
exit 0
