#!/usr/bin/env sh
# MUTANT (RSC-4 of CONTRACT.md §6, item 5) -- always populate the outline with at least one default
# heading when none was parsed, regardless of whether a template was given at all -- so the per-section
# path always runs and `sections` is always present (and non-empty) on the wire, even for a
# template-less request. RSC-4 must go RED: a request carrying NO `template` field now carries a
# non-null `sections` key.
set -eu
f=cmd/scd/verbs.go

n="$(grep -c 'var outline \[\]reportOutlineSection' "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-rsc-5-always-populate-sections: expected exactly one outline declaration in ${f}; found ${n}." >&2
    echo "                                  streamReport has been reshaped -- re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/(\tvar outline \[\]reportOutlineSection\n\tif template != nil \{\n\t\toutline = parseOutline\(template\.Text\)\n\t\}\n)/$1\tif len(outline) == 0 {\n\t\toutline = append(outline, reportOutlineSection{Heading: "default"})\n\t}\n/' "${f}"

if ! grep -qF 'outline = append(outline, reportOutlineSection{Heading: "default"})' "${f}"; then
    echo "g-rsc-5-always-populate-sections: the default-outline fallback did not land -- mutation did not apply" >&2
    exit 1
fi
exit 0
