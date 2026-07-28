#!/usr/bin/env sh
# MUTANT (G-DEPLOY-a, the THROUGH-THE-BROKER / allow-list clause) — slot-swap is dropped from the broker's
# allow-list. `repair.New(playbooks, []repair.PlaybookID{repair.Restart, repair.ThermalGovern, slotSwap})`
# loses its trailing `slotSwap`, so slotSwap remains in the playbook MAP (capability) but is no longer on
# the allow-list (permission). broker.Execute(slotSwap) is now REFUSED before its Run (docs/01 §5.4: the
# allow-list is the second line of defence; presence is capability, the allow-list is permission).
#
# So even a HEALTHY deploy never swaps: Execute returns the not-allow-listed error, processDeploy takes
# the revert branch, and served stays `a`. G-DEPLOY-a goes RED because the served slot never reaches `b`.
# This is the mutant that gives the "through the allow-listed broker" property real TEETH: it proves the
# deploy path's swap genuinely depends on the broker's allow-list, not a free-form direct Deploy call.
# (The literal Execute->direct-Deploy bypass is NOT observable here — see REVIEW-Q1-L0.5-deploy-accept.md:
# the `slot-swap` firing is written by the daemon on swap success, not by the broker, and slotSwap is
# unconditionally allow-listed, so bypassing Execute changes nothing black-box. This allow-list-drop is
# the honest, redding form of the same concern.)
#
# slotSwap stays used (playbook map key + Execute call), so cmd/superd STILL BUILDS.
set -eu

perl -pi -e 's#, slotSwap\}\)#})#' cmd/superd/main.go

# Verify against CODE: slot-swap must no longer be in the broker allow-list slice.
if grep -qF ', slotSwap})' cmd/superd/main.go; then
    echo "gdeploy-a-slotswap-not-allowlisted: mutation did not apply — ', slotSwap})' still present" >&2
    exit 1
fi
# Sanity: slotSwap must still exist as a capability (the playbook map key) — we removed PERMISSION, not
# the playbook. If this vanished too, the mutant is testing the wrong thing.
if ! grep -qF 'slotSwap:' cmd/superd/main.go; then
    echo "gdeploy-a-slotswap-not-allowlisted: unexpected — slotSwap playbook map entry also gone" >&2
    exit 1
fi
exit 0
