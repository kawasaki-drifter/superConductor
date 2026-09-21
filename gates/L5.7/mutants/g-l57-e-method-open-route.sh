#!/usr/bin/env sh
# MUTANT (G-L57-e) — leave `/v1/roster` accepting a mutating method again.
#
# P8 (docs/design/L5.7-unified-shell.md): "no control on this surface mutates anything." G-L57-e
# asserts the wire itself refuses a non-GET on every route System's read-only claim depends on. This
# is the measured HEAD state before the builder's requireMethod guard landed (REVIEW-r176) — reverting
# ONE route's wrapper is the smallest real regression: a future refactor of the mux registrations
# that drops the wrapper on one line while leaving the other three intact.
set -eu

perl -pi -e 's#mux\.HandleFunc\("/v1/roster", requireMethod\(http\.MethodGet, s\.product\(s\.handleRoster\)\)\)#mux.HandleFunc("/v1/roster", s.product(s.handleRoster))#' \
    cmd/scd/main.go

if ! grep -qF 'mux.HandleFunc("/v1/roster", s.product(s.handleRoster))' cmd/scd/main.go; then
    echo "g-l57-e-method-open-route: mutation did not apply" >&2
    exit 1
fi
if grep -qF 'mux.HandleFunc("/v1/roster", requireMethod(http.MethodGet, s.product(s.handleRoster)))' cmd/scd/main.go; then
    echo "g-l57-e-method-open-route: original wrapped registration still present" >&2
    exit 1
fi
exit 0
