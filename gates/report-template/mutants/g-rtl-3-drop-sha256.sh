#!/usr/bin/env sh
# MUTANT (RTL-2 of CONTRACT.md §6, item 3) -- drop the SHA-256 computation in templateProvenanceOf,
# always returning nil even when the request carried a template. RTL-2 must go RED: the response can no
# longer carry the provenance stamp docs/07 §3 rev 5 requires.
set -eu
f=cmd/scd/verbs.go

n="$(grep -c 'sum := sha256.Sum256(\[\]byte(t.Text))' "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-rtl-3-drop-sha256: expected exactly one sha256.Sum256 call in ${f}; found ${n}." >&2
    echo "                     templateProvenanceOf has been reshaped -- re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\tsum := sha256\.Sum256\(\[\]byte\(t\.Text\)\)\n\treturn &wireTemplateProvenance\{Name: t\.Name, SHA256: hex\.EncodeToString\(sum\[:\]\)\}\n/\t_ = sha256.Sum256([]byte(t.Text))\n\treturn nil\n/' "${f}"

if grep -qF 'return &wireTemplateProvenance{Name: t.Name, SHA256: hex.EncodeToString(sum[:])}' "${f}"; then
    echo "g-rtl-3-drop-sha256: the provenance construction survived -- mutation did not apply" >&2
    exit 1
fi
if ! grep -qF '_ = sha256.Sum256([]byte(t.Text))' "${f}"; then
    echo "g-rtl-3-drop-sha256: the always-nil replacement did not land -- mutation did not apply" >&2
    exit 1
fi
exit 0
