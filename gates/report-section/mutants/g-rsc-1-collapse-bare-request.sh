#!/usr/bin/env sh
# MUTANT (RSC-1 of CONTRACT.md §6, item 1) -- collapse draftSection's per-heading query back to the bare
# `request`, dropping sec.Heading/sec.Description entirely. Every heading's retrieval+draft now runs over
# the SAME bare request, replicated across every heading in the outline loop -- neither
# "reportsectionalpha" nor "reportsectionbeta" ever appears in any section's own query, so neither
# fixture-triggered chunk is ever reachable and the sections become identical (no citations) rather than
# differentiated. RSC-1 must go RED.
set -eu
f=cmd/scd/verbs.go

n="$(grep -c 'sectionQuery := sec.Heading + " " + sec.Description + " " + request' "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-rsc-1-collapse-bare-request: expected exactly one sectionQuery construction line in ${f};" >&2
    echo "                                found ${n}. draftSection has been reshaped -- re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\tsectionQuery := sec\.Heading \+ " " \+ sec\.Description \+ " " \+ request\n/\tsectionQuery := request\n/' "${f}"

if grep -qF 'sectionQuery := sec.Heading + " " + sec.Description + " " + request' "${f}"; then
    echo "g-rsc-1-collapse-bare-request: the per-heading query construction survived -- mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'sectionQuery := request' "${f}"; then
    echo "g-rsc-1-collapse-bare-request: the bare-request fallback did not land -- mutation did not apply" >&2
    exit 1
fi
exit 0
