#!/usr/bin/env sh
# MUTANT (G-S2a) — PER-CLAIM collapses into PER-ANSWER.
#
# The classic v1 regression: the uncited-measured check reads the WHOLE ANSWER's shape instead of
# THIS claim's citations — `len(c.Citations) == 0` becomes `len(claims) == 0`. A single-claim
# answer with the sole claim uncited would still flag, but the moment there is more than one claim
# (the real case) `len(claims) == 0` is false and the uncited grounded claim rides through among
# the cited ones. This is exactly "the report is 90% cited, pass" — grounding gone per-answer.
# G-S2a must go RED (claim 1 is no longer flagged); G-S2b/c/d stay green.
#
# Verified against CODE: the condition now tests len(claims), and len(c.Citations) is gone from it.
set -eu

perl -0pi -e 's/c\.Class == envelope\.Measured && len\(c\.Citations\) == 0/c.Class == envelope.Measured && len(claims) == 0/' api/grounding/grounding.go

if ! grep -q 'c.Class == envelope.Measured && len(claims) == 0' api/grounding/grounding.go; then
    echo "g-s2a: the per-claim check was not switched to per-answer — mutation did not apply" >&2
    exit 1
fi
if grep -q 'len(c.Citations) == 0' api/grounding/grounding.go; then
    echo "g-s2a: the per-claim citation test still present — mutation did not fully apply" >&2
    exit 1
fi
exit 0
