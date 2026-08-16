#!/usr/bin/env sh
# MUTANT (G-SEDEF): a signed bundle claiming the keychain entitlement DEFAULTS to PBKDF2 instead of SE —
# the silent-weakening regression the whole promotion exists to prevent. G-SEDEF reds.
set -eu
f=services/seal/custody.go
grep -q 'return true, "signed bundle claims keychain entitlement — Secure-Enclave custody (default)"' "${f}" || { echo "g-sedef: anchor not found" >&2; exit 1; }
perl -0pi -e 's/return true, "signed bundle claims keychain entitlement/return false, "signed bundle claims keychain entitlement/' "${f}"
grep -q 'return false, "signed bundle claims keychain entitlement' "${f}" || { echo "g-sedef: did not apply" >&2; exit 1; }
exit 0
