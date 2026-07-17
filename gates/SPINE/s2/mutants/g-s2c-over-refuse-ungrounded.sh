#!/usr/bin/env sh
# MUTANT (G-S2c) — the OTHER HALF: the validator becomes an over-refuser.
#
# The class guard is dropped, so EVERY uncited claim is flagged regardless of class — an
# ungrounded claim ("general reasoning, not grounded in your data", docs/01 §7) is now a
# violation for lacking a citation it was never required to have. This is the over-refusal that
# breaks ANSWER's most common case. G-S2c must go RED; a validator that rejects everything would
# still pass G-S2a/b, which is exactly why the other half exists.
#
# Verified against CODE: the `c.Class == envelope.Measured &&` guard is gone from the check.
set -eu

perl -0pi -e 's/c\.Class == envelope\.Measured && len\(c\.Citations\) == 0/len(c.Citations) == 0/' api/grounding/grounding.go

if grep -q 'c.Class == envelope.Measured && len(c.Citations) == 0' api/grounding/grounding.go; then
    echo "g-s2c: the class guard is still present — mutation did not apply" >&2
    exit 1
fi
if ! grep -q 'if len(c.Citations) == 0 {' api/grounding/grounding.go; then
    echo "g-s2c: the unguarded uncited check is not present — mutation did not apply" >&2
    exit 1
fi
exit 0
