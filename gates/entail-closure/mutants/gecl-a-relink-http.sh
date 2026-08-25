#!/usr/bin/env sh
# MUTANT (G-ECL-a) — put an HTTP client back into the entail runner's closure.
#
# This restores 24ENTAIL-P3 in the shape it actually shipped in: not a call, just a LINK. The file
# added below imports net/http from a vendored package cmd/scd-entail already depends on, and never
# calls it — exactly as github.com/sugarme/tokenizer/file-util.go did for nine days while every
# behavioural check passed.
#
# G-ECL-a must go RED. G-ECL-b must stay GREEN (its subject, cmd/scd, is untouched), which is what
# makes this a test of the entail runner's closure and not of the instrument in general.
set -eu

target="vendor/github.com/sugarme/tokenizer/zz_mutant_http.go"

cat > "$target" <<'GO'
package tokenizer

// MUTANT (gates/entail-closure): an unused HTTP client, linked but never called — the exact shape of
// 24ENTAIL-P3, which sat in this package's file-util.go for nine days without any behavioural test
// noticing, because the capability existed and the call did not.
import "net/http"

var _ = http.DefaultClient
GO

# Verify the mutation landed AND actually reached the closure — a mutant that does not change what the
# linker sees would leave G-ECL-a green for the right reason and be recorded as a false negative.
if ! grep -qF '"net/http"' "$target"; then
    echo "gecl-a-relink-http: mutation did not apply — the import is not present" >&2
    exit 1
fi
if ! go list -deps ./cmd/scd-entail 2>/dev/null | grep -qx "net/http"; then
    echo "gecl-a-relink-http: mutation applied but net/http is NOT in cmd/scd-entail's closure —" >&2
    echo "  the vendored package may no longer be reachable from the runner. Fix the mutant, not the gate." >&2
    exit 1
fi
exit 0
