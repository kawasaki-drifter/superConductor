#!/usr/bin/env sh
# MUTANT (G-Q4-c) — the VACUOUS fix: satisfy "names no dead path" and "does not launch the shell" by
# printing nothing at all. The whole final banner block goes, and with it the address, the token, the log
# and the way to stop the box.
#
# This is the anti-vacuity half of the unit, and it is the reason G-Q4-c was written GREEN at authoring
# time. A rule that rejects everything passes "rejects a dead instruction" (docs/03: both halves, always).
#
# G-Q4-c must go RED. G-Q4-a and G-Q4-b stay green under it, which is the point.
set -eu

perl -ni -e 'print unless /superConductor is up/ .. /run-stop\.sh/' scripts/run.sh

# Verify on the banner's OWN marker, not on `.run/address` — that string appears on eight non-banner
# lines (the boot wait at :159-169), so a grep for it would have reported "did not apply" over a
# correctly-applied mutation. It did, on the first pass; recorded rather than quietly corrected.
if grep -qF "printf '  address :" scripts/run.sh; then
    echo "gq4c-delete-banner: mutation did not apply — the banner's address line is still there" >&2
    exit 1
fi
if grep -q 'superConductor is up' scripts/run.sh; then
    echo "gq4c-delete-banner: mutation did not apply — the banner is still there" >&2
    exit 1
fi
exit 0
