#!/usr/bin/env sh
# MUTANT (G-L05b, the deadliest) — the switch happens REGARDLESS of the health result: a broken slot
# is committed even when the check fails, while an error is STILL returned.
#
# THE defect this unit exists to catch (docs/01 §5.7, docs/03 §4 second half, docs/04 #14): the switch
# committed regardless of health, with no way back — the appliance frozen on a broken version. This
# inserts `m.active = candidate` into the FAILING branch, so a failed deploy promotes the broken
# candidate AND returns its error. That is precisely the "error-but-switched impostor" #14 names: a
# refusal that lies, because the EFFECT (Active moved) contradicts the returned error. G-L05b asserts
# the EFFECT (SlotA still serves), not the error, so it reddens where an error-only check would not.
# G-L05b must go RED; a/d (healthy path untouched) stay green.
#
# Verified against CODE, explicit if/then.
set -eu

perl -0pi -e 's|\tif !health\(\) \{\n|\tif !health() {\n\t\tm.active = candidate // MUTANT: switch on failure too (silent-effect lie, docs/04 #14)\n|' core/updater/slots.go

# Verify against CODE: the failing branch must now contain the forbidden promote.
if ! grep -qF 'm.active = candidate // MUTANT: switch on failure too (silent-effect lie, docs/04 #14)' core/updater/slots.go; then
    echo "g-l05b: the failing branch was not made to switch — mutation did not apply" >&2
    exit 1
fi
exit 0
