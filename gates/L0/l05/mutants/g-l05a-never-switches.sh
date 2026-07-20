#!/usr/bin/env sh
# MUTANT (G-L05a) — a healthy update never takes: the promote is removed.
#
# THE deadly-adjacent defect (docs/01 §5.7, docs/03 §4 first half): a Deploy that never switches
# leaves the appliance frozen on the OLD version — updates silently never apply. This deletes the sole
# promote (`m.active = candidate`, the only place m.active changes), so even a PASSING health check
# leaves the serving slot where it was. `candidate` stays used (the failure-path error string), so it
# still compiles — the redness is the EFFECT (Active() never reaches SlotB), not a build break.
# G-L05a must go RED; b (asserts SlotA after a failing deploy) stays green.
#
# Verified against CODE, explicit if/then.
set -eu

perl -0pi -e 's|\n\tm\.active = candidate\n\treturn nil\n|\n\t// MUTANT: promote removed - healthy update never takes\n\treturn nil\n|' core/updater/slots.go

# Verify against CODE: the promote line must be GONE and the marker PRESENT.
if grep -qF 'm.active = candidate' core/updater/slots.go \
   || ! grep -qF 'MUTANT: promote removed - healthy update never takes' core/updater/slots.go; then
    echo "g-l05a: the promote (m.active = candidate) was not removed — mutation did not apply" >&2
    exit 1
fi
exit 0
