#!/usr/bin/env sh
# MUTANT (G-S3c) — measured becomes an always-acceptable TARGET: promotion to a grounded fact.
#
# CanCiteAs gains a `|| dst == envelope.Measured` disjunct, so ANY source may be presented in an
# output claiming to be measured — inference, computation and general reasoning all launder up
# into a grounded fact (docs/00 §3). The identity and downgrade cases still hold, so G-S3d stays
# green; only the promotion the predicate exists to refuse now slips through. G-S3c must go RED.
#
# Verified against CODE: the `|| dst == envelope.Measured` promotion is present in CanCiteAs.
set -eu

perl -0pi -e 's/\treturn src == dst \|\| src == envelope\.Measured\n/\treturn src == dst || src == envelope.Measured || dst == envelope.Measured\n/' api/grounding/provenance.go

if ! grep -q 'return src == dst || src == envelope.Measured || dst == envelope.Measured' api/grounding/provenance.go; then
    echo "g-s3c: the dst==measured promotion was not introduced — mutation did not apply" >&2
    exit 1
fi
exit 0
