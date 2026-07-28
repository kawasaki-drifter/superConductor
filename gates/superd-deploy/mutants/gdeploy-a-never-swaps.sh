#!/usr/bin/env sh
# MUTANT (G-DEPLOY-a, the switch clause) — a healthy build is NEVER promoted. The deploy path's health
# gate `return d.pending` becomes `return false`, so updater.SlotManager.Deploy ALWAYS sees a failing
# check and NEVER promotes — every deploy auto-reverts. A HEALTHY deploy (deploy.json {"healthy":true})
# leaves the appliance frozen on the old slot forever: the update mechanism is dead (docs/03 §4, first
# half — a deploy that never switches). This is the mirror of gdeploy-b: there the verdict is hardwired
# true, here false; both are real ways a broken health-probe wiring ships.
#
# G-DEPLOY-a must go RED on its switch clause: after a healthy deploy the served slot stays `a` and never
# reaches the validated candidate `b`. `d.pending` stays assigned (struct field, unused-read is allowed),
# so cmd/superd STILL BUILDS — the gate reds by the missing switch, not a build break.
set -eu

perl -pi -e 's#return d\.pending#return false#' cmd/superd/main.go

# Verify against CODE: the deploy health gate must no longer read the injected verdict (it now hardwires
# a failing check). `return false` also appears in processDeploy's absent/malformed paths, so the
# load-bearing check is that `return d.pending` is GONE.
if grep -qF 'return d.pending' cmd/superd/main.go; then
    echo "gdeploy-a-never-swaps: mutation did not apply — 'return d.pending' still present" >&2
    exit 1
fi
exit 0
