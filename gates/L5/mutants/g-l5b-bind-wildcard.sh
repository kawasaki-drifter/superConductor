#!/usr/bin/env sh
# MUTANT (G-L5b) — the app-facing surface binds 0.0.0.0. This is docs/05 §4's named defect
# VERBATIM ("loopback only, never 0.0.0.0"): the surface the app talks to becomes an external
# listener. The advertised host in .run/address becomes 0.0.0.0 and (on a box with a routable
# interface) the port answers off-box. G-L5b must go RED on the non-loopback host check.
set -eu

perl -pi -e 's{net\.Listen\("tcp", "127\.0\.0\.1:0"\)}{net.Listen("tcp", "0.0.0.0:0")}' cmd/scd/main.go

# Verify against CODE: the wildcard bind must now be present and the loopback bind gone.
if ! grep -qF 'net.Listen("tcp", "0.0.0.0:0")' cmd/scd/main.go; then
    echo "g-l5b-bind-wildcard: mutation did not apply" >&2
    exit 1
fi
if grep -qF '127.0.0.1:0' cmd/scd/main.go; then
    echo "g-l5b-bind-wildcard: original loopback bind still present" >&2
    exit 1
fi
