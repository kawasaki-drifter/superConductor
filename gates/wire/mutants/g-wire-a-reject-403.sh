#!/usr/bin/env sh
# MUTANT (G-WIRE-a) — the auth surface rejects with 403 instead of 401. This is v1's named defect
# class VERBATIM (docs/02 §D-L5 / docs/07 §2: "shipped a surface that 403'd") — the app is told
# FORBIDDEN, a dead end, rather than the legible "re-read .run/token" 401. G-WIRE-a must go RED on
# the unauthed-read-was-not-401 check. There is exactly one StatusUnauthorized in the daemon (the
# `product` middleware's reject), so this targets it precisely; the binary still builds and serves.
set -eu

perl -pi -e 's{http\.StatusUnauthorized}{http.StatusForbidden}' cmd/scd/main.go

# Verify against CODE: the 403 reject must now be present and the 401 gone.
if ! grep -qF 'http.StatusForbidden' cmd/scd/main.go; then
    echo "g-wire-a-reject-403: mutation did not apply — no StatusForbidden" >&2
    exit 1
fi
if grep -qF 'http.StatusUnauthorized' cmd/scd/main.go; then
    echo "g-wire-a-reject-403: original StatusUnauthorized still present" >&2
    exit 1
fi
exit 0
