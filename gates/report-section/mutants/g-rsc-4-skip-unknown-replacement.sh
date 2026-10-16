#!/usr/bin/env sh
# MUTANT (RSC-2 of CONTRACT.md §6, item 4) -- skip AssembleReport's literal-UNKNOWN replacement for a
# section whose own draft came back empty: return the refusal claim's drafted text verbatim instead of
# running it through AssembleReport. RSC-2 must go RED: the "Gamma" section's one line keeps
# emptyDraftRefusalText and Class "unverified", not the literal "UNKNOWN" sentinel with Class
# "ungrounded" that services/agent/report.go's own mechanism produces.
set -eu
f=cmd/scd/verbs.go

n="$(grep -c 'proposed, _ := e.attribute(ctx, model, claims, admitted, contextText, sectionQuery, screened)' "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-rsc-4-skip-unknown-replacement: expected exactly one draftSection attribute call in ${f}; found ${n}." >&2
    echo "                                  draftSection has been reshaped -- re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/(\tif err != nil \{\n\t\treturn wireSection\{\}, nil, nil, nil, nil, err\n\t\}\n\n)(\tproposed, _ := e\.attribute\(ctx, model, claims, admitted, contextText, sectionQuery, screened\)\n)/$1\tif len(claims) == 1 \&\& claims[0].Text == emptyDraftRefusalText {\n\t\treturn wireSection{Heading: sec.Heading, Lines: []wireClaim{{Text: claims[0].Text, Class: "unverified"}}},\n\t\t\tnil, nil, nil, nil, nil\n\t}\n\n$2/' "${f}"

if ! grep -qF 'claims[0].Text == emptyDraftRefusalText' "${f}"; then
    echo "g-rsc-4-skip-unknown-replacement: the empty-draft bypass did not land -- mutation did not apply" >&2
    exit 1
fi
exit 0
