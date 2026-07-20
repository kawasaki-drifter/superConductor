#!/usr/bin/env sh
# MUTANT (G26a) — the "exceeds" boundary is off by one: charge == ceiling is REFUSED.
#
# The frozen rule (docs/01 §1 "exceeds", gates/L2.6/CONTRACT.md) is strict: charge > ceiling ⇒ error;
# charge == ceiling ⇒ nil (a set that exactly fills the ceiling FITS). Flipping the comparator to `>=`
# is the canonical off-by-one — a loadout provisioned to exactly the RAM ceiling is wrongly refused,
# and the always-resident tier is forced to leave headroom the docs never asked for. It compiles and
# behaves identically for every set that is strictly over or strictly under; only the exact-boundary
# manifest reveals it. G26a builds a resident set summing to EXACTLY 6 GiB and asserts a 6 GiB ceiling
# FITS — that assertion is the one this mutant breaks, so G26a must go RED.
#
# Verified against CODE: keyed on the `if charge > ceiling {` overflow-refusal line in router.go, not
# on any comment (docs/04 #5). The guard confirms the strict `>` header is gone and `>=` is present.
set -eu

perl -pi -e 's/\tif charge > ceiling \{/\tif charge >= ceiling { \/\/ MUTANT g26a: off-by-one; charge==ceiling wrongly refused/' services/router/router.go

if grep -qF 'if charge > ceiling {' services/router/router.go; then
    echo "g26a: the strict '>' overflow boundary is still present — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'if charge >= ceiling { // MUTANT g26a' services/router/router.go; then
    echo "g26a: the '>=' boundary was not injected — mutation did not apply" >&2
    exit 1
fi
exit 0
