#!/usr/bin/env sh
# MUTANT (G-OP-c) — the LOAD-BEARING one. The shell drops its domain separation: the
# `if grant.Gate != g {` guard in authorize() is neutralised to `if false {`, leaving verify-only. A
# grant VALIDLY SIGNED for the OpAccess gate now authorises ZEROIZE, because auth.Verify passes for any
# validly-signed grant (SigningInput binds the gate into the bytes, so an op-access signature verifies
# against its own grant). This is the v1 defect, S.4 — cross-gate replay — reproduced at the
# composition step S.4's own unit gate cannot see: whether the shell passes the CORRECT gate to Verify.
#
# `auth.ErrBadSignature` stays referenced (the dead branch keeps it) so the package STILL BUILDS — the
# gate catches the missing gate-match by observing that an OpAccess grant SHREDDED the volume, not a
# build break.
#
# G-OP-c must go RED: an OpAccess-gate grant presented to Zeroize is authorised (err nil) and the shred
# flag flips.
set -eu

perl -pi -e 's#if grant\.Gate != g \{#if false \{#' services/operator/operator.go

# Verify against CODE: the gate-match must now be neutralised, and the real per-gate check gone.
if ! grep -qF 'if false {' services/operator/operator.go; then
    echo "gop-c-gate-match-dropped: mutation did not apply — gate-match not neutralised" >&2
    exit 1
fi
if grep -qF 'if grant.Gate != g {' services/operator/operator.go; then
    echo "gop-c-gate-match-dropped: original gate-match still present" >&2
    exit 1
fi
exit 0
