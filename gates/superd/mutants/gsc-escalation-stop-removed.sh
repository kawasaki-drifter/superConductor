#!/usr/bin/env sh
# MUTANT (G-SUPERD-c) — the daemon ESCALATES on paper but FLAPS in fact. In run(), the latch
# `escalated = true` becomes `escalated = false`, so the `if escalated { continue }` guard never fires.
# The terminal `{"escalated": true}` line is STILL written (it comes from outcome.Escalated, untouched),
# so a gate that only checked "did escalation get recorded?" would stay GREEN — but the loop keeps
# stepping every tick, and heal.Loop.Step ALWAYS calls broker.Execute regardless of the recorder's
# Escalated() (that is the loop's contract; escalation-stop is the DAEMON's job). So after hysteresis
# trips, a further death is still re-spawned: the supervisor thrashes green-amber-green forever instead
# of going red and stopping — self-thrashing, not self-healing (docs/01 §5.6, docs/02 L0.4).
#
# G-SUPERD-c must go RED on its freeze clause: after escalation the incarnation count keeps CLIMBING
# (`after > frozen`) instead of freezing. `escalated` stays read in `if escalated`, so cmd/superd STILL
# BUILDS.
set -eu

perl -pi -e 's#escalated = true#escalated = false#' cmd/superd/main.go

# Verify against CODE: the escalation latch must no longer be set true (only the decl `escalated :=
# false` remains, and the terminal escalatedLine{Escalated: true} — neither is 'escalated = true').
if grep -qF 'escalated = true' cmd/superd/main.go; then
    echo "gsc-escalation-stop-removed: mutation did not apply — 'escalated = true' still present" >&2
    exit 1
fi
exit 0
