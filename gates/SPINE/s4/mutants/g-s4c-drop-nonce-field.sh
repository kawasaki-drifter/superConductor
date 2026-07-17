#!/usr/bin/env sh
# MUTANT (G-S4c) — NONCE BINDING dropped: freshness is not signed, so an approval replays forever.
#
# SigningInput stops appending the nonce field. Two DIFFERENT nonces under the same gate and payload
# now produce the SAME signing input — a single authorisation is replayable indefinitely. G-S4c must
# go RED. The gate field still separates domains (G-S4a green), the payload still varies (G-S4b
# green), and ('a','bc') vs ('ab','c') still differ by their gate/payload fields (G-S4d green).
#
# Verified against CODE: the `out = appendField(out, g.Nonce)` line is deleted from SigningInput;
# scheme, gate and payload fields remain. Package still compiles.
set -eu

perl -0pi -e 's/\tout = appendField\(out, g\.Nonce\)\n//' core/auth/auth.go

if grep -qF 'appendField(out, g.Nonce)' core/auth/auth.go; then
    echo "g-s4c: the nonce field is still appended — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'appendField(out, []byte(scheme))' core/auth/auth.go; then
    echo "g-s4c: SigningInput scheme field not found — wrong file or code moved, refusing" >&2
    exit 1
fi
exit 0
