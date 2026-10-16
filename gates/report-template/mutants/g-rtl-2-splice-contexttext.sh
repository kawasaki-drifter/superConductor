#!/usr/bin/env sh
# MUTANT (RTL-1 of CONTRACT.md §6, item 2) -- splice template.Text into `contextText` instead, on the
# SAME whole-report (no-outline) path -- the harder-to-catch splice point CONTRACT.md §2 names
# explicitly: contextText sits BEFORE the "\nQuestion: " seam a weaker, post-seam-only check would read.
# This unit's own gateTemplateTextLeaked (cmd/scd/verbs_gate.go) scans every message's Content for the
# marker ANYWHERE, so RTL-1 must still go RED here.
set -eu
f=cmd/scd/verbs.go

n="$(grep -c 'known, admittedChunks, contextText, screened := e.retrieveKnown(request, nil, docIDs)' "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-rtl-2-splice-contexttext: expected exactly one matching retrieveKnown call in ${f}; found ${n}." >&2
    echo "                             streamReport's else-branch has been reshaped -- re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/(\t\tknown, admittedChunks, contextText, screened := e\.retrieveKnown\(request, nil, docIDs\)\n\t\tadmitted = admittedChunks\n)/$1\t\tif template != nil {\n\t\t\tcontextText = contextText + " " + template.Text\n\t\t}\n/' "${f}"

if ! grep -qF 'contextText = contextText + " " + template.Text' "${f}"; then
    echo "g-rtl-2-splice-contexttext: the splice line did not land -- mutation did not apply" >&2
    exit 1
fi
exit 0
