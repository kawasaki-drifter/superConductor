#!/usr/bin/env sh
# MUTANT (G2.1b) — a domain-vocabulary field appears in the Envelope type.
#
# docs/00 §4: position/geo/CoT/sensors are PACK concerns. The moment one lands on the core's
# Envelope, the core is a TAK core with the serial numbers filed off and cannot be reused. This
# adds `Position []float64` to the struct — a real, compiling field someone could ship the day
# a pack author decides "everything has a position anyway."
#
# Verified against CODE: grep for the injected field at struct-field position, explicit if/then.
set -eu

perl -0pi -e 's/\tDomain\s+map\[string\]json\.RawMessage/\tPosition []float64 `json:"position"`\n\tDomain   map[string]json.RawMessage/' api/envelope/envelope.go

if ! grep -qE '^\s*Position \[\]float64' api/envelope/envelope.go; then
    echo "g21b: the Position field was not injected — mutation did not apply" >&2
    exit 1
fi
exit 0
