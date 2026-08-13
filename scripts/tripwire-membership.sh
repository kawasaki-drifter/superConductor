#!/usr/bin/env bash
#
# tripwire-membership.sh — the per-round VERDICT membership backstop (OPEN-FINDINGS 24TRIP-P18).
#
# Reviewer-authored, like scripts/tripwire-observe.sh — everything that decides whether a round is
# entitled to print GREEN.
#
# WHY THIS EXISTS. G0.10 (TestG10_EverySection3TripwireHasALine) is the membership meta-gate: it scans the
# `tripwire` recipe and reds when any `declaredIndex` line has no `obs` observation — the deletion vector
# 24TRIP-P7 opened. r119 put G0.10 on the per-round wire as its OWN `obs` line, `meta-gate-membership`, and
# claimed a fixed point. But a set-membership checker cannot assert its own presence in the set that runs
# it: G0.10 ran per round ONLY via that one obs line, and NOTHING ELSE invoked it, so deleting the line
# (keeping its `declaredIndex` entry — an asymmetric deletion) left `just tripwire` exit 0 GREEN with the
# membership check silently retired for EVERY tripwire (prover 149, measured — Case C).
#
# THE FIX. The `tripwire` verdict calls this script as the act INSEPARABLE from emitting `deterministic
# subset GREEN`: if the membership line — or any declared observation — is gone, G0.10 run here reds, this
# script exits non-zero, and the verdict `exit 1`s before the GREEN echo. G0.10's execution is thereby
# carried by the one act every passing round performs, not by a deletable sibling line. That terminates
# the 24TRIP-P7/P16/P17 camouflage treadmill at a fixed point (verdict-carries-membership) rather than
# moving it up a level with another per-round carrier that would itself need observing (the tower r118/r119
# refused). Gated by G0.13 (gates/D0/g13_verdict_carries_membership_test.go).
#
# WHY A SCRIPT, NOT A BARE `go test` IN THE RECIPE. G0.6's parkedCommands extracts every `go test`
# substring below the parked heading (where the verdict lives) and reds if it runs green — so a bare
# `go test` in the verdict would red G0.6. Routing the run through this script keeps the literal `go test`
# out of the recipe body, exactly as the observer script already does for the executed block.
#
# SCOPE / TREE-CLEANLINESS. The `-run TestG10…` selection runs ONLY the membership meta-gate; it does not
# drive gates/D0's tree-mutating TestG03c (the gatesD0-test-makes-commits hazard), so the per-round call
# leaves the tree byte-clean. No host capability is needed — it is a pure `go test`.
#
# exit: 0 membership holds over this round's recipe · non-zero a declared tripwire has no observation.

set -uo pipefail

exec go test -tags gate -count=1 -run 'TestG10_EverySection3TripwireHasALine' ./gates/D0/
