#!/usr/bin/env sh
# MUTANT (G-L04c) — the M-minute window is ignored: n same-id firings escalate no matter how far apart.
#
# Hysteresis is "N times in M MINUTES" (docs/01 §5.6). This drops the window predicate: the span test
# `times[i+r.n-1].Sub(times[i]) <= r.window` becomes `>= 0`, which — the times being sorted ascending —
# is always true, so ANY n firings of one playbook escalate regardless of the time they span. An
# occasional restart spread over hours (or a week) now reads as a self-thrashing loop. This is the
# forbidden body "counts n firings regardless of the time window" (CONTRACT §L0.4), reproduced. The
# gate feeds 3 Restart firings across 13m (none within the 10m window) and asserts NO escalation, so
# it observes the EFFECT of the window, not the presence of the comparison. G-L04c must go RED; a/b/d
# are untouched (a's 3 firings still span <=window; b/d never reach n in any bucket).
#
# `<= r.window` is unique to the span check. Verified against CODE, explicit if/then.
set -eu

perl -0pi -e 's/<= r\.window \{/>= 0 \{ \/\/ MUTANT: window check dropped/' core/repair-broker/flightrecorder.go

if ! grep -qF '>= 0 { // MUTANT: window check dropped' core/repair-broker/flightrecorder.go; then
    echo "g-l04c: the window span check was not dropped — mutation did not apply" >&2
    exit 1
fi
exit 0
