#!/usr/bin/env sh
# MUTANT (G-HEAL-a) — the loop STOPS short-circuiting on Healthy, so a HEALTHY service is remediated.
# The `if class == supervisor.Healthy { return ... }` guard is neutralised (`if false`), so a passing
# canary no longer returns early — it falls through to `repair.Select(Healthy)`, which returns Restart
# (Healthy is not DegenerateByThrottle), and the broker (Restart allow-listed in G-HEAL-a) RUNS it.
# The loop restarts a model that is FINE. This is the exact docs/04 #8 disease at the composition
# level — a "health check" that cannot leave the service alone when it is healthy.
#
# G-HEAL-a must go RED on its healthy clause ("healthy -> playbook=%q remediated=%v, want
# Healthy/no-playbook/not-remediated"): the mutated loop reports Playbook=restart, Remediated=true.
# `l.recorder.Escalated()` in the now-dead branch is still referenced, so the package STILL BUILDS —
# the gate must catch the missing short-circuit by observing the EFFECT (a healthy signal remediated),
# not a build break.
set -eu

perl -pi -e 's#if class == supervisor\.Healthy \{#if false \{#' core/heal/heal.go

# Verify against CODE (comments are not evidence): the Healthy short-circuit must now be dead.
if ! grep -qF 'if false {' core/heal/heal.go; then
    echo "gheal-a-healthy-fires: mutation did not apply — Healthy guard not neutralised" >&2
    exit 1
fi
if grep -qF 'if class == supervisor.Healthy {' core/heal/heal.go; then
    echo "gheal-a-healthy-fires: original Healthy short-circuit still present" >&2
    exit 1
fi
exit 0
