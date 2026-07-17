#!/usr/bin/env sh
# MUTANT (G-S3a) — measured becomes an ABSORBING top instead of the meet identity: laundering UP.
#
# In meet, the measured branch returns `a` (measured) instead of the other input `b`. measured now
# dominates every mix, so Derive(measured, inferred) = measured — an inferred conclusion laundered
# into a grounded fact (docs/00 §3). An output is supposed to be never more authoritative than its
# weakest source; here the strongest source wins. G-S3a must go RED; G-S3b (all-measured) stays
# green because the a==b branch above is untouched.
#
# Verified against CODE: the `return b` in the measured branch is gone (measured now returns a).
set -eu

perl -0pi -e 's/\tif a == envelope\.Measured \{\n\t\treturn b\n\t\}/\tif a == envelope.Measured {\n\t\treturn a \/\/ MUTANT: measured absorbs instead of yielding\n\t}/' api/grounding/provenance.go

if grep -q 'return b' api/grounding/provenance.go; then
    echo "g-s3a: the measured branch still returns b — mutation did not apply" >&2
    exit 1
fi
if ! grep -q 'return a // MUTANT: measured absorbs instead of yielding' api/grounding/provenance.go; then
    echo "g-s3a: the absorbing-measured mutation is not present — did not apply" >&2
    exit 1
fi
exit 0
