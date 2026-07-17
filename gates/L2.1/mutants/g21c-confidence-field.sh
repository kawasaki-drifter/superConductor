#!/usr/bin/env sh
# MUTANT (G2.1c) — a confidence float appears beside the Class.
#
# The Class carries the epistemic status. A float launders it: "inferred, 0.91" reads as
# measured to a tired operator at 0300 — the exact failure the class system exists to prevent.
# This adds `Confidence float64` to the Envelope, the shippable defect the moment someone wants
# to "surface how sure the model was."
#
# Verified against CODE: grep for the injected field, explicit if/then.
set -eu

perl -0pi -e 's/\tDomain\s+map\[string\]json\.RawMessage/\tConfidence float64 `json:"confidence"`\n\tDomain   map[string]json.RawMessage/' api/envelope/envelope.go

if ! grep -qE '^\s*Confidence float64' api/envelope/envelope.go; then
    echo "g21c: the Confidence field was not injected — mutation did not apply" >&2
    exit 1
fi
exit 0
