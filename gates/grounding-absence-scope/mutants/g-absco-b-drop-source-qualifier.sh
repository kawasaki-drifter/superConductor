#!/usr/bin/env sh
# MUTANT (G-ABSSCO-b) -- drop the "source" qualifier from absenceScopeNounRE's optional qualifier group,
# leaving "provided"/"supplied"/"given" standing. "A successor to the appliance is not mentioned in the
# source material." (G-ABSSCO-b's own claim) no longer matches: "source" is neither a surviving qualifier
# nor one of the noun alternatives (materials?/sources/etc — "source" singular, no trailing s, is not
# "sources"), so the regex cannot bridge "the" to "material" at all. assertsAbsence returns false, the cap
# never fires, and the claim ships class=measured. G-ABSSCO-a ("these documents", no qualifier) and
# G-ABSSCO-c ("the supplied documents", "supplied" qualifier) are untouched.
set -eu
f=cmd/scd/attribute.go

n="$(grep -cF 'provided\s+|supplied\s+|given\s+|source\s+' "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-absco-b-drop-source-qualifier: expected exactly one qualifier alternation in ${f}; found" >&2
    echo "                                 ${n}. absenceScopeNounRE has been reshaped -- re-author this" >&2
    echo "                                 mutant." >&2
    exit 1
fi

perl -0pi -e 's/provided\\s\+\|supplied\\s\+\|given\\s\+\|source\\s\+/provided\\s+|supplied\\s+|given\\s+/' "${f}"

if grep -qF 'source\s+' "${f}"; then
    echo "g-absco-b-drop-source-qualifier: the source qualifier survived -- mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'provided\s+|supplied\s+|given\s+' "${f}"; then
    echo "g-absco-b-drop-source-qualifier: the other three qualifiers did not survive -- this mutant must" >&2
    echo "                                 isolate the source qualifier alone." >&2
    exit 1
fi
exit 0
