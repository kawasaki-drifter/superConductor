#!/usr/bin/env sh
# MUTANT (G-S3b) — VACUITY: Derive always downgrades, erasing legitimate provenance.
#
# The fold accumulator starts at the FLOOR (ungrounded) instead of the top (measured), so it can
# never climb: even Derive(measured, measured) folds down to ungrounded. This is "prevent
# laundering by downgrading everything" — which is not preventing laundering, it is destroying
# provenance, and it would make G-S3a pass for the wrong reason. G-S3b must go RED; G-S3a stays
# green (the result is still not measured, just now wrongly so).
#
# Verified against CODE: the accumulator seed is ungrounded, not measured.
set -eu

perl -0pi -e 's/\tacc := envelope\.Measured/\tacc := envelope.Ungrounded/' api/grounding/provenance.go

if ! grep -q 'acc := envelope.Ungrounded' api/grounding/provenance.go; then
    echo "g-s3b: the accumulator was not seeded at the floor — mutation did not apply" >&2
    exit 1
fi
if grep -q 'acc := envelope.Measured' api/grounding/provenance.go; then
    echo "g-s3b: the measured seed is still present — mutation did not fully apply" >&2
    exit 1
fi
exit 0
