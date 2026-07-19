#!/usr/bin/env sh
# MUTANT (G-L01a) — the semantic canary always says "healthy".
#
# docs/04 #8 reproduced exactly: an exported predicate whose body is a constant is not a
# predicate. A tired dev "temporarily" forces the canary green ("the model's fine, stop the
# restart loop") and ships `return true`. The loaded-but-degenerate model — port answers, text is
# garbage — now reads healthy, which is the one state the semantic canary exists to catch that a
# liveness ping misses (docs/01 §5.1). G-L01a must go RED.
#
# Verified against CODE (not the comment): the Canary return expression is now the constant `true`,
# explicit if/then.
set -eu

perl -0pi -e 's/\treturn response == Golden && latency <= LatencyBound/\treturn true \/\/ MUTANT: canary always healthy/' core/supervisor/supervisor.go

if ! grep -qF 'return true // MUTANT: canary always healthy' core/supervisor/supervisor.go; then
    echo "g-l01a: Canary was not forced always-true — mutation did not apply" >&2
    exit 1
fi
exit 0
