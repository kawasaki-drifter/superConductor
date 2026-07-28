#!/usr/bin/env sh
# MUTANT (G-DEPLOY-c) — the daemon REBUILDS a fresh SlotManager per deploy, forgetting the current active
# slot. deploy() gains a `d.mgr = updater.NewSlotManager(updater.SlotID("a"))` at its top, so every deploy
# starts from a hardcoded `a` instead of the memoised manager built once at boot. This is the exact defect
# CONTRACT.md §Mutants names: a manager rebuilt each deploy passes gdeploy-a and gdeploy-b (a first deploy
# from `a` still promotes/reverts correctly) but silently DOWNGRADES a healthy appliance on any LATER
# failed update — auto-revert snaps back to the hardcoded `a` rather than keeping the slot known-good NOW
# (docs/01 §5.7). It lives in the daemon's ownership of the manager's lifetime — the failure gdeploy-a/b
# cannot see, which is why G-DEPLOY-c exists.
#
# G-DEPLOY-c must go RED: after a healthy deploy moves served `a`->`b`, a later UNHEALTHY deploy reverts to
# the fresh manager's `a` (served becomes `a`) instead of holding `b`. updater is already imported and
# SlotID/NewSlotManager are the real signatures, so cmd/superd STILL BUILDS.
set -eu

perl -0pi -e 's#(func \(d \*deployer\) deploy\(\) error \{\n)#$1\td.mgr = updater.NewSlotManager(updater.SlotID("a"))\n#' cmd/superd/main.go

# Verify against CODE: deploy() must now rebuild the manager from a hardcoded slot each call.
if ! grep -qF 'd.mgr = updater.NewSlotManager(updater.SlotID("a"))' cmd/superd/main.go; then
    echo "gdeploy-c-fresh-manager-per-deploy: mutation did not apply — the per-deploy rebuild is absent" >&2
    exit 1
fi
exit 0
