#!/usr/bin/env bash
#
# tripwire-membership.sh — the per-round VERDICT membership backstop (OPEN-FINDINGS 24TRIP-P18, 24TRIP-P19).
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
# WHY IT COUNTS THE RUN INSTEAD OF TRUSTING THE EXIT CODE (24TRIP-P19, prover 150). The first version of
# this script was one line — `exec go test … -run '<name>' ./gates/D0/` — and the verdict trusted its exit
# code. `go test -run PATTERN` matching NO test EXITS 0 (`ok … [no tests to run]`): that is 24TRIP-P6, the
# defect this entire meta-gate arc began with, and it was reborn here, in the far end of its own fix. An
# incomplete rename of TestG10 — or a move behind another build tag, or a deletion — made this backstop
# certify VACUOUSLY, and G0.13 stayed green through it (it compares this script's text to its own constant,
# never asking whether a test of that name exists). What caught it instead was the `meta-gate-membership`
# obs line's run count, the line REVIEW-r120 HOLE 2 wrongly called redundant; delete that line too — a
# reviewer doing the cleanup a review invited — and membership was silently retired for every tripwire with
# `just tripwire` exit 0. So this script now asks the question the exit code cannot answer: DID THE
# META-GATE ACTUALLY RUN? It counts the top-level `pass` event for the selected test in `go test -json`
# output, exactly the mechanism scripts/tripwire-observe.sh uses (RULE ONE — MEMBERSHIP), and a count of
# zero is a hard failure. Gated by G0.14 (gates/D0/g14_backstop_observes_the_run_test.go), which runs a
# COPY of this file with the test name substituted for one that resolves to nothing and requires it to
# fail. The obs line remains as defence in depth, not as the sole guard it used to be.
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
# exit: 0 the membership meta-gate RAN and passed over this round's recipe · non-zero it reported a
#       declared tripwire with no observation, or it did not run at all.

set -uo pipefail

membership='TestG10_EverySection3TripwireHasALine'

output="$(go test -json -tags gate -count=1 -run "${membership}" ./gates/D0/ 2>&1)"; rc=$?

if [ "${rc}" -ne 0 ]; then
  printf '%s\n' "${output}" >&2
  echo "MEMBERSHIP BACKSTOP RED: the membership meta-gate ${membership} failed (go test exit ${rc})." >&2
  echo "A declared tripwire has no observation in this round's recipe (24TRIP-P18)." >&2
  exit 1
fi

# Top-level results only — a subtest's event carries a `Test` name containing `/`, and the package-level
# `pass` event carries no `Test` field at all, so neither can stand in for the meta-gate having run. The
# pattern is the one scripts/tripwire-observe.sh counts with, narrowed to the ONE test this backstop is
# about: any other test passing in the same package says nothing about membership.
#
# NO ERROR-SWALLOWING SUFFIX ON THIS LINE, and that is not a style note: `grep -c` exits 1 when the count
# is 0 while still printing `0`, so the idiomatic swallow would be a fake control (docs/03, gates/antipattern
# A04) inside the one counter this script exists to produce. There is no `set -e` here, so the
# substitution's non-zero status is discarded anyway and `ran` is `0` — exactly the shortfall the check
# below must see.
ran="$(printf '%s\n' "${output}" | grep -cE '"Action":"pass",[^}]*"Test":"'"${membership}"'"')"

if [ "${ran}" -lt 1 ]; then
  printf '%s\n' "${output}" >&2
  echo "MEMBERSHIP BACKSTOP RED: ${membership} did not run (${ran} top-level pass events)." >&2
  echo "A -run pattern that matches nothing EXITS 0 (24TRIP-P6): an incomplete rename, a deletion, or a" >&2
  echo "move behind another build tag all look exactly like a passing round from the exit code alone." >&2
  echo "Do NOT delete this check to make the round green — that is the defect (24TRIP-P19). Restore the" >&2
  echo "membership meta-gate, or re-point this script at its new name deliberately." >&2
  exit 1
fi

exit 0
