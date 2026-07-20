#!/usr/bin/env sh
# MUTANT (G-WIRE-a) — the tokenless liveness carve-out is put BEHIND auth. /v1/status is switched
# from `withWireVersion` (stamps the version, no token) to `product` (requires the token), so the
# health dot and recovery shell — which must answer BEFORE the app has read a token (CONTRACT.md
# §amendment, docs/07 §2) — get a 401. G-WIRE-a must go RED on the "/v1/status must not be behind
# auth" check (it asserts status is never 401/403). The binary still builds and serves.
#
# NOTE (recorded in REVIEW-wire.md): CONTRACT.md §Mutants named G-L5a for this defect, but G-L5a
# lives in a DIFFERENT gate package (gates/L5) and apply_one derives the gate package from the
# mutant's own path (gates/wire) — a `-run TestGL5a` here matches zero tests and exits 0 (green).
# G-WIRE-a is this unit's gate and asserts the SAME carve-out (test lines 85-96), so it is the
# correct, mechanically-sound target within gates/wire.
set -eu

perl -pi -e 's{s\.withWireVersion\(s\.handleStatus\)}{s.product(s.handleStatus)}' cmd/scd/main.go

# Verify against CODE: /v1/status must now be wrapped in the token-requiring middleware.
if ! grep -qF '"/v1/status", s.product(s.handleStatus)' cmd/scd/main.go; then
    echo "g-wire-a-status-behind-auth: mutation did not apply" >&2
    exit 1
fi
exit 0
