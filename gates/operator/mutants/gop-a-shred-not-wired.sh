#!/usr/bin/env sh
# MUTANT (G-OP-a) — Zeroize AUTHORISES but never fires the effect: `return s.shred()` becomes
# `return nil`. A valid Zeroize grant now verifies and the loop reports success, but the crypto-shred
# NEVER RUNS. This is the inverse silent-effect defect (docs/04 #2): the authorization succeeds, the
# destructive act is reported done, and nothing happened. A gate that only checked `err == nil` would
# stay green; G-OP-a must observe the injected shred flag ACTUALLY FLIPPED, not that Verify passed.
#
# `s.shred` is still assigned in NewShell (struct field, not read) so the package STILL BUILDS — the
# gate catches the un-wired effect by observing the flag, not a build break.
#
# G-OP-a must go RED on its effect clause ("verified but the crypto-shred did NOT run"): with the
# effect dropped, `*ran` stays false under a valid grant.
set -eu

perl -pi -e 's#return s\.shred\(\)#return nil#' services/operator/operator.go

# Verify against CODE (comments are not evidence): the shred effect must now be gone from Zeroize.
if grep -qF 's.shred()' services/operator/operator.go; then
    echo "gop-a-shred-not-wired: mutation did not apply — s.shred() still called" >&2
    exit 1
fi
exit 0
