#!/usr/bin/env sh
# MUTANT (G-SUPERD-a) — THE v1 DOUBLE-WAIT, reproduced. The Restart playbook's real effect,
# `return sup.spawn()`, becomes `return nil`. The loop still CLASSIFIES the death as Down, still
# SELECTS Restart, the broker still runs it "successfully" (nil), so `outcome.Remediated` is true and a
# `restart` firing is dutifully appended to flight.jsonl — but NO new process is ever spawned. This is
# precisely v1's supervisor that "believed it had restarted, silently, forever" (docs/02 §4.1): the
# record says restarted, the world shows nothing re-spawned.
#
# A gate that trusted the loop's own `restart` firing would stay GREEN here. G-SUPERD-a must observe the
# EFFECT out-of-band — a NEW incarnation line, a real new PID — never the record. With this mutant the
# incarnation count never grows past `before`, so the waitIncarnations(before+1) assertion times out RED.
#
# `sup` stays used (observe(sup,...) reads liveness; the initial spawn in main), so cmd/superd STILL
# BUILDS — the gate catches the un-re-spawned restart by the missing incarnation, not a build break.
set -eu

perl -pi -e 's#return sup\.spawn\(\)#return nil#' cmd/superd/main.go

# Verify against CODE (comments are not evidence): the Restart playbook must no longer re-spawn.
if grep -qF 'return sup.spawn()' cmd/superd/main.go; then
    echo "gsa-restart-never-respawns: mutation did not apply — 'return sup.spawn()' still present" >&2
    exit 1
fi
exit 0
