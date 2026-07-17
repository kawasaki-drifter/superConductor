#!/usr/bin/env sh
# MUTANT (G-S3d) — the OTHER HALF: CanCiteAs over-tightens and refuses identity.
#
# The `src == dst ||` disjunct is dropped, so only measured material may be cited as anything —
# a non-measured class can no longer even be cited AS ITSELF (CanCiteAs(inferred, inferred) is now
# false). A predicate that refuses legitimate citation trivially passes G-S3c, so G-S3d is what
# makes G-S3c mean something. G-S3d must go RED; G-S3c stays green (promotion is still refused).
#
# Verified against CODE: the identity disjunct is gone; CanCiteAs keys only on src == measured.
set -eu

perl -0pi -e 's/\treturn src == dst \|\| src == envelope\.Measured\n/\treturn src == envelope.Measured \/\/ MUTANT: identity dropped\n/' api/grounding/provenance.go

if ! grep -q 'return src == envelope.Measured // MUTANT: identity dropped' api/grounding/provenance.go; then
    echo "g-s3d: the identity disjunct was not dropped — mutation did not apply" >&2
    exit 1
fi
if grep -q 'return src == dst ||' api/grounding/provenance.go; then
    echo "g-s3d: the src==dst identity clause is still present — mutation did not fully apply" >&2
    exit 1
fi
exit 0
