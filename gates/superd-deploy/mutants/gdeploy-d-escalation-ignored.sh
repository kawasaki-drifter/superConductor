#!/usr/bin/env sh
# MUTANT (G-DEPLOY-d) — deploy oscillation FLAPS forever because the deploy path bypasses the shared
# FlightRecorder. processDeploy's `d.recorder.Record(repair.Firing{ID: slotSwap, ...})` is deleted, so
# successful slot-swaps are appended to the offline flight.jsonl (the audit line survives) but NEVER
# counted toward hysteresis. The shared recorder's slot-swap bucket stays empty, so it never trips —
# deploys keep swapping past any threshold, self-thrashing rather than self-healing (docs/01 §5.6,
# docs/02 L0.4). This is the "records no slot-swap firing => never escalates" defect CONTRACT.md §Mutants
# names.
#
# NOTE (reviewer, recorded in REVIEW-Q1-L0.5-deploy-accept.md): the OBVIOUS mutant — disabling the deploy
# path's `&& dep.recorder.Escalated()` short-circuit — is VACUOUS: escalation is ALSO surfaced by the
# shared recorder through heal.Loop.Step (heal.go:63, `Escalated: l.recorder.Escalated()`) on the next
# tick, so the daemon still escalates and stops. The load-bearing thing G-DEPLOY-d guards is that the
# deploy path FEEDS the shared recorder — attack the Record, not the redundant short-circuit.
#
# G-DEPLOY-d must go RED: two slot-swap firings within the window produce no {"escalated":true}, and a
# later deploy still swaps instead of freezing. d.recorder stays used (run() reads dep.recorder), repair
# stays imported (repair.New etc.), so cmd/superd STILL BUILDS — the gate reds by the un-escalated flap.
set -eu

perl -ni -e 'print unless /d\.recorder\.Record\(repair\.Firing\{ID: slotSwap/' cmd/superd/main.go

# Verify against CODE: the deploy path must no longer feed the shared FlightRecorder.
if grep -qF 'd.recorder.Record(repair.Firing{ID: slotSwap' cmd/superd/main.go; then
    echo "gdeploy-d-escalation-ignored: mutation did not apply — the recorder.Record call still present" >&2
    exit 1
fi
exit 0
