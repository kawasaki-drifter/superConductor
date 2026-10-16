#!/usr/bin/env sh
# MUTANT (RTL-3 of CONTRACT.md §6, item 4) -- stamp `Template` unconditionally from a zero-value
# template even when the request carried none: substitute a zero-value *reportTemplate for the nil
# check in templateProvenanceOf instead of returning nil. RTL-3 must go RED: a request with NO
# `template` field now gets back a non-null `template` key (name "", sha256 of the empty string).
set -eu
f=cmd/scd/verbs.go

n="$(grep -c 'func templateProvenanceOf(t \*reportTemplate) \*wireTemplateProvenance {' "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-rtl-4-stamp-unconditional: expected exactly one templateProvenanceOf signature in ${f}; found ${n}." >&2
    echo "                             templateProvenanceOf has been reshaped -- re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/(func templateProvenanceOf\(t \*reportTemplate\) \*wireTemplateProvenance \{\n\tif t == nil \{\n)\t\treturn nil\n(\t\}\n)/$1\t\tt = &reportTemplate{}\n$2/' "${f}"

if ! grep -qF 't = &reportTemplate{}' "${f}"; then
    echo "g-rtl-4-stamp-unconditional: the zero-value substitution did not land -- mutation did not apply" >&2
    exit 1
fi
exit 0
