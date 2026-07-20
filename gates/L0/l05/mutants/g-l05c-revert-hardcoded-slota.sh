#!/usr/bin/env sh
# MUTANT (G-L05c) — auto-revert is hardcoded to SlotA instead of "keep the current known-good".
#
# THE subtle downgrade (docs/01 §5.7, CONTRACT §L0.5): "failure auto-reverts" means "keep the slot
# serving NOW", not "reset to slot A". This inserts `m.active = SlotA` into the FAILING branch, so a
# failed deploy always snaps the serving slot back to SlotA. When the appliance was healthily promoted
# to SlotB and a LATER update fails, this silently downgrades it to the stale SlotA — a healthy
# appliance made stale by an unrelated failed update. This is the failure a/b CANNOT see: from an
# initial SlotA a failing deploy "reverting" to SlotA looks identical to keeping it, so G-L05b stays
# GREEN — only G-L05c, which first promotes to SlotB, exposes it. G-L05c must go RED; a/b/d stay green.
#
# Verified against CODE, explicit if/then.
set -eu

perl -0pi -e 's|\tif !health\(\) \{\n|\tif !health() {\n\t\tm.active = SlotA // MUTANT: hardcoded revert to SlotA (not keep-current)\n|' core/updater/slots.go

# Verify against CODE: the failing branch must now contain the hardcoded reset.
if ! grep -qF 'm.active = SlotA // MUTANT: hardcoded revert to SlotA (not keep-current)' core/updater/slots.go; then
    echo "g-l05c: the failing branch was not made to reset to SlotA — mutation did not apply" >&2
    exit 1
fi
exit 0
