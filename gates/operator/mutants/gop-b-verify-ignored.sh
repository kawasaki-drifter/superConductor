#!/usr/bin/env sh
# MUTANT (G-OP-b) — the shell IGNORES the signature verdict: `return auth.Verify(...)` in authorize()
# becomes `return nil`. The gate-match survives, so a grant merely CLAIMING Gate == Zeroize now
# authorises the irreversible act with NO signature at all. This is the silent-effect lie (docs/04
# #14) at its most dangerous: the volume is crypto-shredded under a grant that never proved operator
# identity. Verify-alone-ignored is exactly the "authorize by claim, not by proof" defect.
#
# `auth` stays imported (auth.Zeroize / auth.OpAccess / auth.Grant / auth.ErrBadSignature all remain),
# and `s.operatorPub` is still assigned in NewShell, so the package STILL BUILDS — the gate catches the
# skipped verification by observing that an unsigned/garbage grant SHREDDED, not a build break.
#
# G-OP-b must go RED: Zeroize with a nil signature (and with a garbage signature) is no longer refused,
# and the shred flag flips.
set -eu

perl -pi -e 's#return auth\.Verify\(s\.operatorPub, grant, sig\)#return nil#' services/operator/operator.go

# Verify against CODE: the signature check must now be gone from authorize().
if grep -qF 'auth.Verify(s.operatorPub, grant, sig)' services/operator/operator.go; then
    echo "gop-b-verify-ignored: mutation did not apply — auth.Verify still consulted" >&2
    exit 1
fi
exit 0
