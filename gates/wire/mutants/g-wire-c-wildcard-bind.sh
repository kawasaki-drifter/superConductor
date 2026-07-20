#!/usr/bin/env sh
# MUTANT (G-WIRE-c) — the app-facing surface binds 0.0.0.0. docs/05 §4's named defect VERBATIM
# ("loopback only, never 0.0.0.0"): the surface the app talks to becomes an external listener, and
# .run/address advertises the wildcard host. G-WIRE-c must go RED on the advertised-host loopback
# check (0.0.0.0 is unspecified, not loopback) — no routable interface is required for the red.
set -eu

perl -pi -e 's{net\.Listen\("tcp", "127\.0\.0\.1:0"\)}{net.Listen("tcp", "0.0.0.0:0")}' cmd/scd/main.go

# Verify against CODE: the wildcard bind must now be present and the loopback bind gone.
if ! grep -qF 'net.Listen("tcp", "0.0.0.0:0")' cmd/scd/main.go; then
    echo "g-wire-c-wildcard-bind: mutation did not apply" >&2
    exit 1
fi
if grep -qF '127.0.0.1:0' cmd/scd/main.go; then
    echo "g-wire-c-wildcard-bind: original loopback bind still present" >&2
    exit 1
fi
exit 0
