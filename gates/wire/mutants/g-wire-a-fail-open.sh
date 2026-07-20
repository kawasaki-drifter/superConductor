#!/usr/bin/env sh
# MUTANT (G-WIRE-a) — the authenticated surface FAILS OPEN. The token check in `product` is
# short-circuited so the 401 branch never fires: every product read answers 200 with no token.
# This is the L1.1 `available == nil` disease in a new place (CONTRACT.md floor #1) and docs/07 §2's
# named defect — an unauthenticated request reaching the product surface. G-WIRE-a must go RED on
# the unauthed-read-returned-200 check.
#
# Injected as `if false && ...` so tokenOK is still referenced (no unused-method/import) and the
# binary STILL BUILDS, BOOTS and SERVES — the gate must catch the fail-open by observing the wire,
# not by the build breaking (a build break reddens every gate and proves nothing about G-WIRE-a).
set -eu

perl -pi -e 's#if !s\.tokenOK\(r\) \{#if false && !s.tokenOK(r) {#' cmd/scd/main.go

# Verify against CODE (comments are not evidence): the disabled check must now be present.
if ! grep -qF 'if false && !s.tokenOK(r) {' cmd/scd/main.go; then
    echo "g-wire-a-fail-open: mutation did not apply" >&2
    exit 1
fi
exit 0
