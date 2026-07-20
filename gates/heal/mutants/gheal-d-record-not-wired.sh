#!/usr/bin/env sh
# MUTANT (G-HEAL-d) — the loop never WIRES firings into the flight recorder, so hysteresis has no
# substrate to read and can never escalate. The `l.recorder.Record(repair.Firing{...})` call is
# replaced by a no-op (`_ = l.clock()` — the timestamp is still computed, just discarded), so no
# firing is ever recorded. `Escalated()` then reads an empty history and returns false forever: an
# oscillating loop flaps without limit. This is the OTHER half of the escalate wiring from
# gheal-d-escalate-ignored — that one reads the trip and drops it; this one never records the firings
# that would trip it. Both are real, independent composition omissions (§5.5 record -> §5.6 escalate).
#
# G-HEAL-d must go RED on its flapping clause ("3 same-playbook firings within the window did NOT
# escalate"). The recorder field is still used by `Escalated()`, and `l.clock()` is still referenced,
# so the package STILL BUILDS; the gate catches the missing record by observing escalation never
# trips, not a build break.
set -eu

perl -pi -e 's#l\.recorder\.Record\(repair\.Firing\{ID: playbook, At: l\.clock\(\)\}\)#_ = l.clock()#' core/heal/heal.go

# Verify against CODE: the Record call must be gone, replaced by the discarding no-op.
if grep -qF 'l.recorder.Record(' core/heal/heal.go; then
    echo "gheal-d-record-not-wired: mutation did not apply — Record call still present" >&2
    exit 1
fi
if ! grep -qF '_ = l.clock()' core/heal/heal.go; then
    echo "gheal-d-record-not-wired: mutation did not apply — no-op replacement not present" >&2
    exit 1
fi
exit 0
