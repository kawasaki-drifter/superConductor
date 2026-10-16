#!/usr/bin/env sh
# MUTANT (RSC-3 of CONTRACT.md §6, item 3) -- build wireSection.Lines directly from grounding.Claim,
# bypassing toWireClaims' own citation-info resolution step. Citations keep their chunk_id but lose
# doc_id (and section/store) entirely -- the same "cheaper citation shape" defect CONTRACT.md §2 names
# by name. RSC-3 must go RED.
set -eu
f=cmd/scd/verbs.go

n="$(grep -c 'return wireSection{Heading: sec.Heading, Lines: toWireClaims(rep.Lines, infoByID)},' "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-rsc-3-bypass-towireclaims: expected exactly one draftSection return line in ${f}; found ${n}." >&2
    echo "                             draftSection has been reshaped -- re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\treturn wireSection\{Heading: sec\.Heading, Lines: toWireClaims\(rep\.Lines, infoByID\)\},\n\t\trep\.Lines, proposed, admitted, infoByID, nil\n/\tbypassLines := make([]wireClaim, len(rep.Lines))\n\tfor bi, c := range rep.Lines {\n\t\tcites := make([]wireCitation, len(c.Citations))\n\t\tfor bj, id := range c.Citations {\n\t\t\tcites[bj] = wireCitation{ChunkID: id}\n\t\t}\n\t\tbypassLines[bi] = wireClaim{Text: c.Text, Citations: cites, Class: string(c.Class)}\n\t}\n\treturn wireSection{Heading: sec.Heading, Lines: bypassLines},\n\t\trep.Lines, proposed, admitted, infoByID, nil\n/' "${f}"

if grep -qF 'Lines: toWireClaims(rep.Lines, infoByID)' "${f}"; then
    echo "g-rsc-3-bypass-towireclaims: the toWireClaims call survived -- mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'bypassLines[bi] = wireClaim{Text: c.Text, Citations: cites, Class: string(c.Class)}' "${f}"; then
    echo "g-rsc-3-bypass-towireclaims: the bypass construction did not land -- mutation did not apply" >&2
    exit 1
fi
exit 0
