#!/usr/bin/env sh
# MUTANT (G26d) — a Resident entry attesting ZERO footprint slips through, charged as zero.
#
# docs/01 §1: a resident model that attests no footprint is how "always resident" accretes silently —
# it must be REFUSED, not charged as zero (CONTRACT Forbidden: "ResidentBytes <= 0 ... refused, not
# silently charged as zero"; the mirror of Verify's blank-digest rule). Narrowing the guard from
# `<= 0` to `< 0` is the classic off-by-one: it still rejects the nonsense negative footprint but lets
# the zero footprint through, where it is added as 0 and the loadout is admitted with an unattested
# resident model. It compiles and behaves identically for every entry with a real (>0) footprint.
# G26d asserts a Resident entry with ResidentBytes == 0 is refused under a 100 GiB ceiling (so only the
# footprint rule, not the budget, can catch it) — this mutant admits it, so G26d must go RED.
#
# Verified against CODE: keyed on the `if e.ResidentBytes <= 0 {` footprint-attestation line in
# router.go, not on any comment (docs/04 #5). The guard confirms `<= 0` is gone and `< 0` is present.
set -eu

perl -pi -e 's/\t\tif e\.ResidentBytes <= 0 \{/\t\tif e.ResidentBytes < 0 { \/\/ MUTANT g26d: zero footprint slips through, charged as zero/' services/router/router.go

if grep -qF 'if e.ResidentBytes <= 0 {' services/router/router.go; then
    echo "g26d: the '<= 0' zero-footprint refusal is still present — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'if e.ResidentBytes < 0 { // MUTANT g26d' services/router/router.go; then
    echo "g26d: the '< 0' narrowing was not injected — mutation did not apply" >&2
    exit 1
fi
exit 0
