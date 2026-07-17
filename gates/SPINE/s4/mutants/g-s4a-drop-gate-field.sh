#!/usr/bin/env sh
# MUTANT (G-S4a) — DOMAIN SEPARATION dropped: the gate is left OUT of the signed bytes.
#
# The v1 defect verbatim. SigningInput stops appending the gate field, so two DIFFERENT gates with
# identical payload and nonce now produce the SAME signing input — a signature captured authorising
# a zeroize authorises op-access. Domain separation is gone; only "separate maps" (a coincidence)
# would prevent cross-gate replay. G-S4a must go RED. The payload/nonce/length-delimiting are all
# untouched, so G-S4b, G-S4c and G-S4d stay green.
#
# Verified against CODE: the `out = appendField(out, []byte(g.Gate))` line is deleted from
# SigningInput; the scheme, payload and nonce fields remain. Package still compiles (g stays used).
set -eu

perl -0pi -e 's/\tout = appendField\(out, \[\]byte\(g\.Gate\)\)\n//' core/auth/auth.go

if grep -qF 'appendField(out, []byte(g.Gate))' core/auth/auth.go; then
    echo "g-s4a: the gate field is still appended — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'appendField(out, []byte(scheme))' core/auth/auth.go; then
    echo "g-s4a: SigningInput scheme field not found — wrong file or code moved, refusing" >&2
    exit 1
fi
exit 0
