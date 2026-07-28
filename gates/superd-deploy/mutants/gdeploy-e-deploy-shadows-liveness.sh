#!/usr/bin/env sh
# MUTANT (G-DEPLOY-e) — the deploy path SHADOWS the liveness loop. The deploy-path guard
# `if dep.processDeploy() && dep.recorder.Escalated()` drops its `&& dep.recorder.Escalated()` condition,
# so EVERY processed deploy calls markEscalated and latches `escalated = true`. From the next tick on, the
# top-of-loop `if escalated { continue }` skips liveness forever: a single healthy deploy disables the
# supervisor's health loop. A dead child after a swap is then never re-spawned — the deploy wiring shadowed
# the Live->CanaryOK->restart path (docs/01 §5.1/§5.2), the composition concern G-DEPLOY-e exists to close.
#
# This is a real, plausible mis-wiring (a builder who thought "every deploy should halt-and-recheck").
# G-DEPLOY-e must go RED: after a healthy deploy swaps served to `b`, a real SIGKILL of the supervised
# child produces NO new incarnation within budget — liveness is dead. markEscalated stays used; the
# recorder is still used in processDeploy, so cmd/superd STILL BUILDS.
set -eu

perl -pi -e 's# && dep\.recorder\.Escalated\(\)##' cmd/superd/main.go

# Verify against CODE: the deploy guard must now fire on ANY processed deploy (no recorder gate).
if grep -qF '&& dep.recorder.Escalated()' cmd/superd/main.go; then
    echo "gdeploy-e-deploy-shadows-liveness: mutation did not apply — recorder gate still present" >&2
    exit 1
fi
if ! grep -qF 'if dep.processDeploy() {' cmd/superd/main.go; then
    echo "gdeploy-e-deploy-shadows-liveness: mutation did not apply — deploy guard not unconditional" >&2
    exit 1
fi
exit 0
