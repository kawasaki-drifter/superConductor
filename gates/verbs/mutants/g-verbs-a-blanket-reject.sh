#!/usr/bin/env sh
# MUTANT (G-VERBS-a) — the auth check rejects EVERY request, including the correctly-tokened one. The
# `product` middleware's guard is forced always-true (`if true || !s.tokenOK(r)`), so the 401 branch
# fires unconditionally: even a POST bearing the current .run/token gets 401. This is the exact
# "rejects everything passes 'rejects a diff'" trap (docs/03 §4) — a handler that 401s everything
# would satisfy a reject-only gate while being broken. G-VERBS-a must go RED on its ACCEPT half
# ("authed POST returned 401 — auth rejected a request bearing the current token"), proving that half
# is not theatre: it is what makes the missing-token 401 mean "the token was missing", not "this
# route is closed".
#
# `s.tokenOK` is still referenced (no unused-method), so the binary STILL BUILDS, BOOTS and SERVES;
# the gate must catch the blanket reject by observing that the authed request was refused, not by a
# build break.
set -eu

perl -pi -e 's#if !s\.tokenOK\(r\) \{#if true || !s.tokenOK(r) {#' cmd/scd/main.go

# Verify against CODE: the always-reject guard must now be present.
if ! grep -qF 'if true || !s.tokenOK(r) {' cmd/scd/main.go; then
    echo "g-verbs-a-blanket-reject: mutation did not apply — guard not forced true" >&2
    exit 1
fi
exit 0
