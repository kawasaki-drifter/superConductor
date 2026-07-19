#!/usr/bin/env sh
# MUTANT (G-L01c) — the canary ignores latency: a correct-but-too-slow answer reads healthy.
#
# The exact one-condition slip a dev ships while "simplifying" the predicate: drop the
# `&& latency <= LatencyBound` half. The answer check survives, so the golden still passes and the
# tests that only vary the response stay green — but a thermally-throttled model crawling well past
# the bound, still emitting the golden text slowly, now reads green (docs/01 §5.1: the canary is
# asserted WITHIN a latency bound). G-L01c must go RED. `latency` becomes an unused parameter, which
# Go permits — this compiles and ships.
#
# Verified against CODE: the return no longer references LatencyBound, explicit if/then.
set -eu

perl -0pi -e 's/\treturn response == Golden && latency <= LatencyBound/\treturn response == Golden \/\/ MUTANT: latency bound dropped/' core/supervisor/supervisor.go

if ! grep -qF 'return response == Golden // MUTANT: latency bound dropped' core/supervisor/supervisor.go; then
    echo "g-l01c: the latency check was not dropped — mutation did not apply" >&2
    exit 1
fi
if grep -qF 'latency <= LatencyBound' core/supervisor/supervisor.go; then
    echo "g-l01c: LatencyBound is still referenced in Canary — mutation did not fully apply" >&2
    exit 1
fi
exit 0
