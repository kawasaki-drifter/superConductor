#!/usr/bin/env sh
# MUTANT (G-VERBS-a) — the write surface rejects a missing/wrong token with 403 instead of 401. This
# is v1's named defect class VERBATIM (docs/07 §2: the honest failure for a missing token is a
# legible 401 "re-read .run/token", not a 403 dead end). The verbs route through the SAME `s.product`
# middleware as the reads, so mutating its single StatusUnauthorized is mutating the verb auth floor
# — a no-token POST to /v1/ask now answers 403. G-VERBS-a must go RED on its "unauthed POST returned
# 403" branch. (This also reddens G-WIRE-a — the reads share the middleware — but --apply-all
# gates/verbs runs only TestGVerbsA; that both gates observe the shared floor is correct, not a
# defect in the mutant.) There is exactly one StatusUnauthorized in the daemon; the binary still
# builds and serves.
set -eu

perl -pi -e 's{http\.StatusUnauthorized}{http.StatusForbidden}' cmd/scd/main.go

# Verify against CODE: the 403 reject must now be present and the 401 gone.
if ! grep -qF 'http.StatusForbidden' cmd/scd/main.go; then
    echo "g-verbs-a-reject-403: mutation did not apply — no StatusForbidden" >&2
    exit 1
fi
if grep -qF 'http.StatusUnauthorized' cmd/scd/main.go; then
    echo "g-verbs-a-reject-403: original StatusUnauthorized still present" >&2
    exit 1
fi
exit 0
