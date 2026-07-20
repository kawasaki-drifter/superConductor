#!/usr/bin/env sh
# MUTANT (G-L5a) — the app-facing read returns 403. This is v1's named defect VERBATIM
# (docs/02 §D-L5: "shipped a surface that 403'd"): the /v1/status surface the chrome consumes
# rejects the app's read instead of answering it. G-L5a must go RED on the 401/403 branch.
#
# Injected as an early return so the binary STILL BUILDS, BOOTS and SERVES — the gate must catch
# the 403 by observing the wire, not by the build breaking (a build break reddens every gate and
# proves nothing about G-L5a specifically). The unreachable Invoke/Write below is not a Go compile
# error, and out/err stay used.
set -eu

# Anchor repaired 2026-07-20 (reviewer pass, REVIEW-measured-acceptance.md): the /v1/status handler was
# refactored from a bare `reg` closure into the `(*server).handleStatus` method, so the target is now
# `s.reg.Invoke` at a single tab of indent, not `reg.Invoke` at two. The OLD regex matched nothing —
# the mutant applied nothing and the runner reported "did not apply". The mutation itself is unchanged:
# inject a 403 early-return before the Invoke so the app-facing read rejects instead of answering.
perl -0pi -e 's{(\n\tout, err := s\.reg\.Invoke\(r\.Context\(\), "status", nil\))}{\n\thttp.Error(w, "forbidden", http.StatusForbidden)\n\treturn$1}' cmd/scd/main.go

# Verify against CODE (comments are not evidence): the 403 return must now be present, before Invoke.
if ! grep -q 'http.StatusForbidden' cmd/scd/main.go; then
    echo "g-l5a-status-403: mutation did not apply — no StatusForbidden in cmd/scd/main.go" >&2
    exit 1
fi
exit 0
