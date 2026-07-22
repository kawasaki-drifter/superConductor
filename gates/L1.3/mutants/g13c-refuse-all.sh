#!/usr/bin/env sh
# MUTANT (G1.3c) — LIVE. Make Serve refuse EVERYTHING (even the genuine, attested model).
#
# G1.3b (swap refused) passes vacuously against a Serve that refuses all. G1.3c (the genuine
# model must SERVE) is the both-half that rules that out — so a refuse-all mutation must turn
# G1.3c RED.
#
# Target: `if got != e.Digest {`  ->  `if true || got != e.Digest {`  (always refuse).
set -eu

perl -0pi -e 's/\tif got != e\.Digest \{/\tif true || got != e.Digest {/' services/router/router.go

if ! grep -q 'if true || got != e\.Digest {' services/router/router.go; then
    echo "g13c: the check was not forced-true — mutation did not apply" >&2
    exit 1
fi
exit 0
