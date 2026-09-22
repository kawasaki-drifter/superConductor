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
# RE-AUTHORED 2026-08-01 (reviewer, r47), ROTTED: the anchor was the WHOLE registration line, spelled
# `s.product(s.handleWorthALook)`, and the 24REC arc wrapped this route in `s.recordBacked(...)` — so the
# literal stopped matching and this mutant refused to apply. It refused LOUDLY, which is the only reason
# it is repairable rather than silently vacuous; but G-WAL-a's teeth were uncertified for the interval,
# and nothing in the loop noticed (H-r46-1). It is one of three in this repair CLASS: `gates/L1.3` g13h
# and `gates/verbs` g-verbs-a-fail-open rotted on the same product edits, in the same two files.
#
# THE REPAIR IS NOT A LITERAL UPDATED — that would rot again on the next wrapper. The mutation now takes
# whatever this route is mounted as and removes the AUTHENTICATION wrapper from around it, preserving
# every other wrapper verbatim: `s.product(X)` -> `X`. That keeps the mutant about exactly one thing (the
# token check on this route) no matter how the handler is composed, and if `s.product` ever stops being
# the authentication wrapper the pre-check below fails rather than the mutation quietly meaning something
# else.
#
# RE-AUTHORED 2026-09-22 (reviewer, r194): ROTTED — `/v1/library`'s registration gained a
# `requireMethod(http.MethodGet, ...)` wrapper around `s.product(s.handleLibrary)` sometime after this
# mutant was written, so the neighbour-check's WHOLE-LINE anchor (below) stopped matching and refused
# loudly rather than passing silently. Same repair class as the primary mutation already applied
# 2026-08-01: check for the auth wrapper as a SUBSTRING of the neighbour's registration, not the whole
# line, so a future wrapper added around the neighbour (a rate limiter, another method guard) does not
# rot this check again — only actually losing `s.product(s.handleLibrary)` itself would.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/cmd/scd/main.go"

if [ "$(grep -c 'mux.HandleFunc("/v1/worthalook", s.product(' "${f}")" -ne 1 ]; then
  echo "mutant wal-route-unauthenticated: /v1/worthalook is not registered exactly once through" >&2
  echo "  s.product(...) in ${f}. Either the route moved or it is no longer the authenticated" >&2
  echo "  wrapper — re-author rather than letting this apply to something else." >&2
  exit 1
fi

# s.product(<whatever>) -> <whatever>, on this route's line only. $1 carries any inner wrapper through
# untouched, so the ONLY thing this mutation removes is the per-run token check.
perl -pi -e 's{mux\.HandleFunc\("/v1/worthalook", s\.product\((.+)\)\)$}{mux.HandleFunc("/v1/worthalook", $1)}' "${f}"

# Verify against the CODE that the wrapper is gone from this route and still present on its neighbours
# (a mutant that unwrapped the whole surface would red every gate here and prove nothing about G-WAL-a).
if grep -q 'mux.HandleFunc("/v1/worthalook", s.product(' "${f}"; then
  echo "mutant wal-route-unauthenticated: the wrapper was NOT removed in ${f}" >&2
  exit 1
fi
if ! grep -q 'mux.HandleFunc("/v1/worthalook", .*handleWorthALook' "${f}"; then
  echo "mutant wal-route-unauthenticated: the route no longer reaches handleWorthALook — the substitution" >&2
  echo "  removed more than the authentication wrapper, and a 404 is not the fail-open being measured." >&2
  exit 1
fi
if ! grep -qF 's.product(s.handleLibrary)' "${f}"; then
  echo "mutant wal-route-unauthenticated: a neighbouring route lost s.product — over-applied" >&2
  exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
  echo "mutant wal-route-unauthenticated: ${f} does not parse after the mutation." >&2
  exit 1
fi
echo "mutant applied: /v1/worthalook registered without s.product (no token check)"
