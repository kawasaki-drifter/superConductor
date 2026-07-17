#!/usr/bin/env sh
# MUTANT (G-S6a) — CONTENT-BLIND version: VersionOf ignores its input.
#
# docs/04 #15 verbatim, at the derivation itself. VersionOf hashes a FIXED literal instead of the
# prompt text, so every prompt — and every EDIT of a prompt — derives the SAME version. A prompt
# change then ships with an unchanged version string: exactly the silent drift S.6 exists to prevent.
# Determinism and non-emptiness are both PRESERVED, so the failure isolates content-sensitivity —
# G-S6a's `VersionOf(a) == VersionOf(b)` for two DIFFERENT texts. G-S6a must go RED; G-S6b/c untouched.
#
# Verified against CODE: the argument to sha256.Sum256 is now a fixed literal, not []byte(text).
set -eu

perl -0pi -e 's/sha256\.Sum256\(\[\]byte\(text\)\)/sha256.Sum256([]byte("mutant-fixed"))/' api/prompts/prompts.go

if grep -qF 'sha256.Sum256([]byte(text))' api/prompts/prompts.go; then
    echo "g-s6a: VersionOf still hashes text — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'sha256.Sum256([]byte("mutant-fixed"))' api/prompts/prompts.go; then
    echo "g-s6a: fixed-literal hash input not present — wrong file or code moved, refusing" >&2
    exit 1
fi
exit 0
