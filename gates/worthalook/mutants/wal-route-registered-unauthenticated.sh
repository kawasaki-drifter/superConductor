#!/usr/bin/env sh
# MUTANT — G-WAL-a: the pull surface is registered OUTSIDE the authenticated wrapper.
#
# Written 2026-07-28 at the gates/retraction acceptance, which exposed that G-WAL-a had no recorded
# mutant at all: the single-gate-file coverage fallback counted worthalook covered off the two mutants
# belonging to G-WAL-b and G-WAL-d (builder finding F-RET-2). G-WAL-a's own verdict was unobserved.
#
# The defect is one dropped wrapper on one route — `s.product(h)` -> `h`. That is a REAL shipping bug,
# not theatre: every authenticated route on this mux is protected by hand-written wrapping at
# registration, so adding or editing a route is exactly where the token check gets lost, and the
# resulting surface answers 200 to an unauthenticated GET while every other route still 401s. It is
# the fail-open shape docs/07 §2 forbids and the `product` doc comment names by hand.
#
# G-WAL-a must red (it asserts no-token => 401). G-WAL-b and G-WAL-d present a valid token and are
# unaffected, which is the point — this mutant attacks the one gate that had no observer.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/cmd/scd/main.go"

anchor='	mux.HandleFunc("/v1/worthalook", s.product(s.handleWorthALook))'
bare='	mux.HandleFunc("/v1/worthalook", s.handleWorthALook)'

if ! grep -qF "${anchor}" "${f}"; then
  echo "mutant wal-route-unauthenticated: route not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

perl -0pi -e "s#\Q${anchor}\E#${bare}#" "${f}"

# Verify against the CODE that the wrapper is gone from this route and still present on its neighbours
# (a mutant that unwrapped the whole surface would red every gate here and prove nothing about G-WAL-a).
if ! grep -qF "${bare}" "${f}"; then
  echo "mutant wal-route-unauthenticated: the wrapper was NOT removed in ${f}" >&2
  exit 1
fi
if ! grep -qF 'mux.HandleFunc("/v1/library", s.product(s.handleLibrary))' "${f}"; then
  echo "mutant wal-route-unauthenticated: a neighbouring route lost s.product — over-applied" >&2
  exit 1
fi
echo "mutant applied: /v1/worthalook registered without s.product (no token check)"
