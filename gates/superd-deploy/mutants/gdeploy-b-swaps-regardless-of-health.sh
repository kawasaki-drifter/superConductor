#!/usr/bin/env sh
# MUTANT (G-DEPLOY-b) — THE deadliest defect this unit exists to catch: a broken build ships. The deploy
# path's health gate `return d.pending` (the injected verdict of the freshly-staged candidate) becomes
# `return true`, so updater.SlotManager.Deploy ALWAYS sees a passing check and ALWAYS promotes. An
# UNHEALTHY deploy (deploy.json {"healthy":false}) now switches the served slot to the broken candidate
# instead of auto-reverting — a broken slot goes live with no revert (docs/01 §5.7, docs/04 #14
# silent-effect lie). This is exactly the builder's throwaway teeth-check, recorded.
#
# The loop still processes the deploy and, because Deploy returns nil, records a `slot-swap` firing — so a
# gate that only checked "was the deploy processed?" would stay GREEN. G-DEPLOY-b must observe the EFFECT:
# the served slot MOVED on an unhealthy deploy, and there is a `slot-swap` firing where a
# `slot-swap-reverted` was mandated. `d.pending` stays assigned (d.pending = dp.Healthy), a struct field
# is allowed unused, so cmd/superd STILL BUILDS — the gate reds by the wrong effect, not a build break.
set -eu

perl -pi -e 's#return d\.pending#return true#' cmd/superd/main.go

# Verify against CODE (comments are not evidence): the deploy health gate must no longer read the verdict.
if grep -qF 'return d.pending' cmd/superd/main.go; then
    echo "gdeploy-b-swaps-regardless-of-health: mutation did not apply — 'return d.pending' still present" >&2
    exit 1
fi
if ! grep -qF 'return true' cmd/superd/main.go; then
    echo "gdeploy-b-swaps-regardless-of-health: mutation did not apply — 'return true' not present" >&2
    exit 1
fi
exit 0
