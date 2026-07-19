#!/usr/bin/env sh
# MUTANT (G-L04a) — Escalated can never say "yes": the escalation return is neutered to false.
#
# THE v1 defect (docs/01 §5.6, docs/04 #8): a self-heal loop that thrashes green-amber-green forever
# because the predicate that must be able to say "yes, escalate" never does. This flips the one
# `return true` — the sole path that trips escalation — to `return false`, so Escalated is constant
# false regardless of history: it buckets, sorts, finds the oscillation, and then declines to escalate.
# A real, shippable one-line inversion. The gate observes the EFFECT (an oscillation is NOT escalated),
# not a proxy. G-L04a must go RED; b/c/d (which assert false) are untouched.
#
# Verified against CODE, explicit if/then.
set -eu

perl -0pi -e 's/\n\t\t\t\treturn true\n/\n\t\t\t\treturn false \/\/ MUTANT: escalation neutered\n/' core/repair-broker/flightrecorder.go

if ! grep -qF 'return false // MUTANT: escalation neutered' core/repair-broker/flightrecorder.go; then
    echo "g-l04a: the escalation return was not neutered — mutation did not apply" >&2
    exit 1
fi
exit 0
