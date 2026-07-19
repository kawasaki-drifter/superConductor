#!/usr/bin/env sh
# MUTANT (G-L04d) — "same playbook" is lost: firings are counted in aggregate, not per playbook.
#
# Hysteresis is about the SAME playbook oscillating (docs/01 §5.6). This collapses the per-id bucketing
# — `byID[f.ID]` becomes `byID[""]`, a single constant key — so every firing lands in one bucket and
# the decision counts TOTAL firings across all playbooks. Two unrelated, healthy single-retries (Restart
# and ThermalGovern, each below threshold) now aggregate into a false escalation. This is the forbidden
# body "counts total firings rather than per-playbook" (CONTRACT §L0.4), reproduced. The gate feeds
# Restart×2 + ThermalGovern×2 within the window — 4 total, no single id reaching n=3 — and asserts NO
# escalation, observing the EFFECT of per-playbook counting. G-L04d must go RED; a (3 same-id, one
# bucket) and b/c still behave (a escalates, b too few, c spans beyond window).
#
# `byID[f.ID]` appears twice on the bucketing line; replace both. `f` stays used via f.At, so it
# compiles. Verified against CODE, explicit if/then.
set -eu

perl -0pi -e 's/byID\[f\.ID\]/byID[""] \/*MUTANT: per-playbook bucketing collapsed*\//g' core/repair-broker/flightrecorder.go

# Verify against CODE: the per-id key `byID[f.ID]` must be GONE and the constant-key marker PRESENT.
# (grep -c counts LINES, not occurrences, and both keys sit on one line — so check text, not a count.)
if grep -qF 'byID[f.ID]' core/repair-broker/flightrecorder.go \
   || ! grep -qF 'byID[""] /*MUTANT: per-playbook bucketing collapsed*/' core/repair-broker/flightrecorder.go; then
    echo "g-l04d: per-playbook bucketing was not collapsed to a single key — mutation did not apply" >&2
    exit 1
fi
exit 0
