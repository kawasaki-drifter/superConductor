#!/usr/bin/env sh
# MUTANT (G-SUPERD-a) — the daemon STOPS folding liveness into the canary verdict: in observe(),
# `CanaryOK: live && canaryMatch` becomes `CanaryOK: canaryMatch`. This is the exact wiring the builder
# flagged as load-bearing (REPORT-superd.md HOLE 1): supervisor.Classify branches on CanaryOK/
# ThermalPressure and NEVER reads Signal.Live, so the observer must not report a good canary for a dead
# process. With the fold removed, a killed child with no probe present (canaryMatch defaults golden,
# thermal false) reports CanaryOK=true -> Classify => Healthy -> nothing is remediated -> the dead child
# is NEVER re-spawned. A dead process silently classified Healthy is a supervisor that cannot see death.
#
# This proves the composition decision the builder handed back is GATED: G-SUPERD-a must go RED (the
# incarnation count never grows past `before`), which is why the daemon is right to fold liveness in.
# `live` stays used (Signal{Live: live}), so cmd/superd STILL BUILDS.
set -eu

perl -pi -e 's#CanaryOK:        live && canaryMatch#CanaryOK:        canaryMatch#' cmd/superd/main.go

# Verify against CODE: liveness must no longer gate the canary verdict.
if grep -qF 'live && canaryMatch' cmd/superd/main.go; then
    echo "gsa-liveness-not-folded: mutation did not apply — 'live && canaryMatch' still present" >&2
    exit 1
fi
exit 0
