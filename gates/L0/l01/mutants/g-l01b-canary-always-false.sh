#!/usr/bin/env sh
# MUTANT (G-L01b, the other half) — the semantic canary is NEVER healthy.
#
# G-L01a alone is satisfied vacuously by a Canary that rejects everything — a health check that can
# never say "yes" rejects garbage just as well as it rejects the golden. This mutant IS that
# Canary: the body is the constant `false`. Even the golden answer within the latency bound is
# refused, so the supervisor restarts a perfectly working model forever. G-L01b must go RED — that
# is what proves G-L01a's rejection is real discrimination, not indiscriminate refusal.
#
# Verified against CODE: the Canary return expression is now the constant `false`, explicit if/then.
set -eu

perl -0pi -e 's/\treturn response == Golden && latency <= LatencyBound/\treturn false \/\/ MUTANT: canary never healthy/' core/supervisor/supervisor.go

if ! grep -qF 'return false // MUTANT: canary never healthy' core/supervisor/supervisor.go; then
    echo "g-l01b: Canary was not forced always-false — mutation did not apply" >&2
    exit 1
fi
exit 0
