#!/usr/bin/env sh
# MUTANT (G-SUPERD-b) — the daemon IGNORES thermal telemetry when building the Signal: in observe(),
# `thermal = p.Thermal` becomes `thermal = false`. The probe still reports thermal pressure; superd
# throws it away. Now a live-but-degenerate-under-thermal target classifies Down instead of
# DegenerateByThrottle (Classify reads ThermalPressure), Select returns Restart, and superd RE-SPAWNS a
# live, throttled process. This is the safety-critical invariant inverted (docs/02 L0.2 / docs/01 §5.2):
# restarting a throttled model does not cool the chip — it burns the breaker budget against a problem a
# restart cannot solve. The wire from telemetry into the Signal is the ONLY thing that keeps a throttle
# a throttle; dropping it is a real, shippable defect (forget to plumb one field).
#
# `p` stays used (p.Canary feeds supervisor.Canary), so cmd/superd STILL BUILDS. G-SUPERD-b must go RED:
# no `thermal-govern` firing appears (its first assertion times out), and — its killer clauses — a
# `restart` fires and the incarnation count grows for a live target.
set -eu

perl -pi -e 's#thermal = p\.Thermal#thermal = false#' cmd/superd/main.go

# Verify against CODE: thermal telemetry must no longer reach the Signal.
if grep -qF 'thermal = p.Thermal' cmd/superd/main.go; then
    echo "gsb-thermal-signal-dropped: mutation did not apply — 'thermal = p.Thermal' still present" >&2
    exit 1
fi
exit 0
