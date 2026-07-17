#!/usr/bin/env sh
# MUTANT (G-S4b) — PAYLOAD BINDING dropped: the signature binds a bare nonce, not what was authorised.
#
# SigningInput stops appending the payload field. Two DIFFERENT payloads under the same gate and
# nonce now produce the SAME signing input — an operator who approved wiping one scope has, by
# replay, approved wiping another. This is the forbidden "signing over a bare nonce". G-S4b must go
# RED. The gate field still separates domains (G-S4a green), the nonce still varies (G-S4c green),
# and ('a','bc') vs ('ab','c') still differ because their GATE fields differ (G-S4d green).
#
# Verified against CODE: the `out = appendField(out, g.Payload)` line is deleted from SigningInput;
# scheme, gate and nonce fields remain. Package still compiles.
set -eu

perl -0pi -e 's/\tout = appendField\(out, g\.Payload\)\n//' core/auth/auth.go

if grep -qF 'appendField(out, g.Payload)' core/auth/auth.go; then
    echo "g-s4b: the payload field is still appended — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'appendField(out, []byte(scheme))' core/auth/auth.go; then
    echo "g-s4b: SigningInput scheme field not found — wrong file or code moved, refusing" >&2
    exit 1
fi
exit 0
