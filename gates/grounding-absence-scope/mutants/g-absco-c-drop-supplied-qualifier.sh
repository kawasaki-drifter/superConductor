#!/usr/bin/env sh
# MUTANT (G-ABSSCO-c) -- drop the "supplied" qualifier from absenceScopeNounRE's optional qualifier
# group, leaving "provided"/"given"/"source" standing. "There is no mention of a successor to the
# appliance in the supplied documents." (G-ABSSCO-c's own claim) no longer matches: "supplied" is neither
# a surviving qualifier nor a noun alternative, so the regex cannot bridge "the" to "documents".
# assertsAbsence returns false, the cap never fires, and the claim ships class=measured. G-ABSSCO-a
# ("these documents", no qualifier) and G-ABSSCO-b ("the source material", "source" qualifier) are
# untouched.
set -eu
f=cmd/scd/attribute.go

n="$(grep -cF 'provided\s+|supplied\s+|given\s+|source\s+' "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-absco-c-drop-supplied-qualifier: expected exactly one qualifier alternation in ${f}; found" >&2
    echo "                                   ${n}. absenceScopeNounRE has been reshaped -- re-author" >&2
    echo "                                   this mutant." >&2
    exit 1
fi

perl -0pi -e 's/provided\\s\+\|supplied\\s\+\|given\\s\+\|source\\s\+/provided\\s+|given\\s+|source\\s+/' "${f}"

if grep -qF 'supplied\s+' "${f}"; then
    echo "g-absco-c-drop-supplied-qualifier: the supplied qualifier survived -- mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'provided\s+|given\s+|source\s+' "${f}"; then
    echo "g-absco-c-drop-supplied-qualifier: the other three qualifiers did not survive -- this mutant" >&2
    echo "                                   must isolate the supplied qualifier alone." >&2
    exit 1
fi
exit 0
