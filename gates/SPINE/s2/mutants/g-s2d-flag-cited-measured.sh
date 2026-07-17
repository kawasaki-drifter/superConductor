#!/usr/bin/env sh
# MUTANT (G-S2d) — VACUITY: the validator rejects a legitimately cited answer.
#
# The `&& len(c.Citations) == 0` clause is dropped, so a measured claim is flagged even when it IS
# cited. A fully, validly cited answer now produces violations. If G-S2d could not see this, the
# per-claim and dangling gates would have "passed" only because Validate flags good answers too.
# G-S2d must go RED.
#
# Verified against CODE: the citation-count clause is gone; measured is flagged unconditionally.
set -eu

perl -0pi -e 's/c\.Class == envelope\.Measured && len\(c\.Citations\) == 0/c.Class == envelope.Measured/' api/grounding/grounding.go

if grep -q 'len(c.Citations) == 0' api/grounding/grounding.go; then
    echo "g-s2d: the citation-count clause is still present — mutation did not apply" >&2
    exit 1
fi
if ! grep -q 'if c.Class == envelope.Measured {' api/grounding/grounding.go; then
    echo "g-s2d: the unconditional measured flag is not present — mutation did not apply" >&2
    exit 1
fi
exit 0
