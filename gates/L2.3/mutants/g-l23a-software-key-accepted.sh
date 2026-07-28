#!/usr/bin/env sh
# MUTANT (G-L23a) — THE v1 defect, restored: `SealDEK` stops checking that the wrapping key is
# Secure-Enclave-resident, so a software P-256 key with the right SHAPE is accepted and the store reports
# itself sealed. v1 shipped this and logged "Secure Enclave (non-extractable wrapping key)" over it.
#
# WHY THIS MUTANT EXISTS (24TRIP-P4): `just tripwire` now RUNS the seal family every round, signed on the
# fly. A tripwire line with no certified mutant is a claim, so tripwire #1 — docs/00 §3, the whole product
# — needed teeth that a plain `--apply-all` can certify. G-L23a is the member of the family that does not
# need the Secure Enclave to red: it asserts a REFUSAL, and refusing needs no enclave. G-L23b/c/d cannot
# be certified by the unsigned runner (they t.Skip without SE) and are certified by hand against the
# SIGNED binary — see REVIEW-Q4-runsh-banner-accept.md §4.
#
# Only the EPHEMERAL path is mutated (`e.k`); the persistent path's identical refusal is left intact, so
# a red here is G-L23a observing its own seam and not a blast radius.
#
# G-L23a must go RED.
set -eu

# \n and \t are NOT escapes inside \Q…\E (perl quotes the backslash), so the newlines and indentation sit
# OUTSIDE the quoted spans as \n\s*.
perl -0pi -e 's#\Qif C.l23_is_se_resident(e.k) != 1 {\E\n\s*\Qreturn nil, ErrNotSEResident\E\n\s*\}\n##' \
    services/seal/seal_darwin.go

# Verify against CODE. The comment above SealDEK still says "REFUSING if the key is not SE-resident" ON
# PURPOSE — a check that read the comment would report success over a gutted refusal (docs/04 #5).
if grep -qF 'if C.l23_is_se_resident(e.k) != 1 {' services/seal/seal_darwin.go; then
    echo "g-l23a-software-key-accepted: mutation did not apply — SealDEK still checks SE residency" >&2
    exit 1
fi
# ...and the persistent path must be untouched, or this mutant is wider than the gate it certifies.
if ! grep -qF 'if C.l23_is_se_resident(p.k) != 1 {' services/seal/seal_darwin.go; then
    echo "g-l23a-software-key-accepted: over-applied — the persistent refusal was removed too" >&2
    exit 1
fi
exit 0
