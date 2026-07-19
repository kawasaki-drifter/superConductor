#!/usr/bin/env sh
# MUTANT (G-L04b, the other half) — Escalated escalates EVERYTHING: the non-oscillating default flips
# from false to true.
#
# G-L04a (an oscillation escalates) is passed vacuously by a predicate that escalates every history —
# constant-true looks identical to a correct escalate when you only test the escalate direction
# (docs/03 §4, "both halves, always"). This mutant IS that predicate: the final `return false` — the
# path taken when NO single playbook oscillates — is forced to `return true`, so a below-threshold
# history (two firings) reads as an oscillation and takes a healthy service red, healing nothing. A
# predicate that cannot say "no" is not a predicate (docs/04 #8). G-L04b must go RED, which is what
# makes G-L04a's escalation mean something rather than being true by universal escalation.
#
# The `\n}` anchor pins this to the FINAL return false (one-tab, function tail), not the `if r.n <= 0`
# guard's return (two-tab). Verified against CODE, explicit if/then.
set -eu

perl -0pi -e 's/\n\treturn false\n\}/\n\treturn true \/\/ MUTANT: escalate everything (default flipped)\n}/' core/repair-broker/flightrecorder.go

if ! grep -qF 'return true // MUTANT: escalate everything (default flipped)' core/repair-broker/flightrecorder.go; then
    echo "g-l04b: the non-oscillating default was not flipped to true — mutation did not apply" >&2
    exit 1
fi
exit 0
