#!/usr/bin/env sh
# MUTANT (G26c) — the Resident flag is ignored: EVERY entry is charged, on-demand models included.
#
# This is the docs/04 "sum everything" defect (CONTRACT Forbidden: "a check that charges the on-demand
# reasoning/specialist models against the always-resident ceiling is the defect"). docs/01 §1 puts the
# primary reasoning model and the hot-swap specialist on their OWN budget lines — they load on demand
# and must never be charged against the always-resident ceiling. Deleting the `if !e.Resident { continue }`
# skip charges them anyway; a small resident set beside one big on-demand model then blows the ceiling
# it should pass. G26c passes a 2 GiB resident set plus a 16 GiB ON-DEMAND model under a 6 GiB ceiling
# and requires it to FIT — this mutant charges the full 18 GiB and refuses it, so G26c must go RED.
#
# Verified against CODE: keyed on the two-line `if !e.Resident {\n continue` skip in router.go, not on
# any comment (docs/04 #5). The guard confirms the resident-gating skip is gone from the source.
set -eu

perl -0777 -pi -e 's/\t\tif !e\.Resident \{\n\t\t\tcontinue\n\t\t\}\n/\t\t\/\/ MUTANT g26c: resident skip removed; on-demand models charged against the ceiling\n/' services/router/router.go

if grep -qF 'if !e.Resident {' services/router/router.go; then
    echo "g26c: the '!e.Resident' skip is still present — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF '// MUTANT g26c: resident skip removed' services/router/router.go; then
    echo "g26c: the skip removal was not injected — mutation did not apply" >&2
    exit 1
fi
exit 0
