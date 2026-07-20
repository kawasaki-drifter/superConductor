#!/usr/bin/env sh
# MUTANT (G-VERBS-a) — the WRITE surface FAILS AUTH OPEN. The six POST routes are re-mounted on
# `s.withWireVersion` (stamps X-Wire-Version, NO token check) instead of `s.product` (version +
# per-run token). This is the "split-brain fail-open on the write surface" the CONTRACT names: the
# reads stay authenticated (G-WIRE-a unaffected) while the verbs — the MOST sensitive surface, the
# ones that invoke the model and mutate state — answer with no token. A verb-specific fail-open, so
# it isolates G-VERBS-a from G-WIRE-a rather than shadowing it.
#
# Because the deferred handler is an honest 501 (not yet a real answer), an unauthed POST now reaches
# it and returns 501, not a literal 200 — so G-VERBS-a reddens on its "unauthed POST returned N, want
# 401" branch (501 != 401), which is the SAME floor: an unauthenticated request penetrated the auth
# gate. When the verb body lands, this identical wiring bug leaks a 200-SSE answer to an anonymous
# caller; the gate catches the breach either way.
#
# `s.withWireVersion` takes the same http.HandlerFunc, so the binary STILL BUILDS, BOOTS and SERVES —
# the gate must catch the fail-open by observing the wire, not by the build breaking (a build break
# reddens every gate and proves nothing about G-VERBS-a).
set -eu

perl -pi -e 's{s\.product\(s\.handleVerbNotBuilt\)}{s.withWireVersion(s.handleVerbNotBuilt)}' cmd/scd/main.go

# Verify against CODE (comments are not evidence): the auth-bypassing mount must now be present and
# the authenticated one gone.
if ! grep -qF 's.withWireVersion(s.handleVerbNotBuilt)' cmd/scd/main.go; then
    echo "g-verbs-a-fail-open: mutation did not apply — no withWireVersion mount" >&2
    exit 1
fi
if grep -qF 's.product(s.handleVerbNotBuilt)' cmd/scd/main.go; then
    echo "g-verbs-a-fail-open: original s.product verb mount still present" >&2
    exit 1
fi
exit 0
