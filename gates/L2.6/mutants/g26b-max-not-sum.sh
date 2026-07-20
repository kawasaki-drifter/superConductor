#!/usr/bin/env sh
# MUTANT (G26b) — the charge is the MAX resident entry, not the SUM of the resident set.
#
# This is the docs/04 "reads one entry, not the whole set" defect (CONTRACT Forbidden: "the budget is
# the SUM ... not the max single entry"). A resident tier of many models each individually under the
# ceiling can still overflow it in aggregate; charging only the largest silently admits that overflow,
# which is exactly discovering it in the field (docs/01 §1). Replacing `charge += e.ResidentBytes` with
# a running max compiles, passes any single-entry manifest, and only fails when two-or-more entries sum
# past the ceiling while each stays under it. G26b builds 4 GiB + 3 GiB = 7 GiB over a 5 GiB ceiling
# with each entry < 5 GiB — the max (4 GiB) fits, the sum does not — so G26b must go RED.
#
# Verified against CODE: keyed on the `charge += e.ResidentBytes` accumulation line in router.go, not
# on any comment (docs/04 #5). The guard confirms the summation is gone and the max form is present.
set -eu

perl -pi -e 's/\t\tcharge \+= e\.ResidentBytes/\t\tif e.ResidentBytes > charge { charge = e.ResidentBytes } \/\/ MUTANT g26b: charge is the max, not the sum/' services/router/router.go

if grep -qF 'charge += e.ResidentBytes' services/router/router.go; then
    echo "g26b: the summed accumulation is still present — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'if e.ResidentBytes > charge { charge = e.ResidentBytes } // MUTANT g26b' services/router/router.go; then
    echo "g26b: the max form was not injected — mutation did not apply" >&2
    exit 1
fi
exit 0
