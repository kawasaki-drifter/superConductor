#!/usr/bin/env sh
# MUTANT (G-L02a) — Classify collapses a throttle into Down: it ignores thermal pressure.
#
# Delete the ThermalPressure branch. Now a canary failure that coincides with thermal pressure —
# CanaryOK=false, ThermalPressure=true — falls through to `return Down` instead of
# DegenerateByThrottle. This is the defect on the CLASSIFIER side (docs/01 §5.2): the distinction
# is never MADE, so a downstream selector — however correct — sees "Down", picks Restart, and
# restarts a throttled model. Restarting does not cool the chip; it burns the circuit-breaker's
# budget against a problem restart structurally cannot solve. G-L02a must go RED.
#
# Verified against CODE: the `if s.ThermalPressure` branch is gone, explicit if/then.
set -eu

perl -0pi -e 's/\tif s\.ThermalPressure \{\n\t\treturn DegenerateByThrottle\n\t\}\n//' core/supervisor/supervisor.go

if grep -qF 'if s.ThermalPressure {' core/supervisor/supervisor.go; then
    echo "g-l02a: the ThermalPressure branch is still present — mutation did not apply" >&2
    exit 1
fi
exit 0
