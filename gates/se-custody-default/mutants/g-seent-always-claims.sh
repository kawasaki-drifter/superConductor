#!/usr/bin/env sh
# MUTANT (G-SEENT): the self-check unconditionally reports the keychain entitlement as claimed (return 1),
# so an unsigned binary reads as "signed bundle". G-SEENT (unsigned must read NOT claimed) reds. NOTE: the
# inner key-check cannot be mutated effectively because an unsigned binary has no entitlements dict at all
# (ents == NULL), so both original and inner-mutant return false — the result-level return is the seam.
set -eu
f=services/seal/entitlement_darwin.go
grep -q "    return has;" "${f}" || { echo "g-seent: anchor not found" >&2; exit 1; }
perl -0pi -e 's/    return has;/    return 1;/' "${f}"
grep -q "    return 1;" "${f}" || { echo "g-seent: did not apply" >&2; exit 1; }
exit 0
