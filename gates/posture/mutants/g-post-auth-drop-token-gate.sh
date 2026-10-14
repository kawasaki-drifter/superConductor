#!/usr/bin/env sh
# MUTANT for G-POST-auth (no token -> 401, wrong token -> 401, real token -> 200).
#
# THE DEFECT: drops the s.product (per-run-token) wrapper from the /v1/posture route registration,
# exactly the "forgot to gate a new read behind the token" shape docs/07 §2 warns against. The route
# stays wired (no 404), method-restricted (still GET-only), but fail-open: ANY request, with or without
# a bearer token, now reaches handlePosture directly and gets 200. This is the live consequence of the
# CONTRACT's own text ("custody posture and a mission id do not belong on an unauthenticated route") not
# being honoured in the wiring, not an adjacent change — removing one function call in the exact line
# that decides whether this route requires the token at all.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/cmd/scd/main.go"

unique='mux.HandleFunc("/v1/posture", requireMethod(http.MethodGet, s.product(s.handlePosture)))'
if ! grep -qF "${unique}" "${f}"; then
  echo "mutant g-post-auth-drop-token-gate: /v1/posture route registration not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

perl -pi -e 's/\Qmux.HandleFunc("\/v1\/posture", requireMethod(http.MethodGet, s.product(s.handlePosture)))\E/mux.HandleFunc("\/v1\/posture", requireMethod(http.MethodGet, s.handlePosture))/' "${f}"

if grep -qF "${unique}" "${f}"; then
  echo "mutant g-post-auth-drop-token-gate: the token-gated registration is still present — the mutation did not apply" >&2
  exit 1
fi
if ! grep -qF 'mux.HandleFunc("/v1/posture", requireMethod(http.MethodGet, s.handlePosture))' "${f}"; then
  echo "mutant g-post-auth-drop-token-gate: the fail-open registration is not present after mutation — the mutation did not apply" >&2
  exit 1
fi
echo "mutant applied: /v1/posture is wired WITHOUT s.product — any request, tokened or not, now reaches handlePosture"
