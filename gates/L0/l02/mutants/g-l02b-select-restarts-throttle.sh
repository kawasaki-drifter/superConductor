#!/usr/bin/env sh
# MUTANT (G-L02b) — the selector "helpfully" restarts a throttle.
#
# docs/02 L0.2 verbatim: "a throttle-classified failure must not be able to select restart." Delete
# the DegenerateByThrottle branch in Select; every class, throttle included, now falls through to
# `return Restart`. Even a perfectly-classified throttle is handed a restart — the §5.2 prohibition
# broken on the SELECTOR side (the twin of G-L02a, which breaks it on the classifier side). This is
# the "restart never hurts" instinct a dev codes when they don't know a restart cannot cool a chip.
# G-L02b must go RED.
#
# Verified against CODE: the throttle branch is gone from Select, explicit if/then.
set -eu

perl -0pi -e 's/\tif c == supervisor\.DegenerateByThrottle \{\n\t\treturn ThermalGovern\n\t\}\n//' core/repair-broker/broker.go

if grep -qF 'if c == supervisor.DegenerateByThrottle {' core/repair-broker/broker.go; then
    echo "g-l02b: the throttle branch is still present in Select — mutation did not apply" >&2
    exit 1
fi
exit 0
