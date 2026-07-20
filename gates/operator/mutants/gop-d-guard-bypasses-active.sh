#!/usr/bin/env sh
# MUTANT (G-OP-d) — Guard STOPS routing through guard.Active and hard-codes a shell-local "op-access =>
# everything off": `return guard.Active(l, s.opAccess)` becomes `return !s.opAccess`. Under an engaged
# op-access this turns OFF every layer — including the four that PROTECT the operator
# (InjectionDefense, TierIsolation, GroundingGuard, ConfirmBoundary) — making it an unrestricted
# SYSTEM, not "unrestricted access for a cleared operator, never an unrestricted system" (docs/01 §6,
# S.5). This is the exact defect the contract names: a shell that decides layer state itself instead of
# deferring to guard.Active's per-layer table.
#
# `guard` stays imported (the Guard signature still names guard.Layer) so the package STILL BUILDS —
# the gate catches the bypass by walking the full (layer x engaged?) table and seeing a protective
# layer fall, not a build break.
#
# G-OP-d must go RED: after a valid OpAccess engagement, a protective layer (e.g. InjectionDefense) is
# reported INACTIVE.
set -eu

perl -pi -e 's#return guard\.Active\(l, s\.opAccess\)#return !s.opAccess#' services/operator/operator.go

# Verify against CODE: the routing through guard.Active must now be gone, replaced by the shell-local off.
if grep -qF 'guard.Active(l, s.opAccess)' services/operator/operator.go; then
    echo "gop-d-guard-bypasses-active: mutation did not apply — guard.Active still consulted" >&2
    exit 1
fi
if ! grep -qF 'return !s.opAccess' services/operator/operator.go; then
    echo "gop-d-guard-bypasses-active: mutation did not apply — shell-local off not present" >&2
    exit 1
fi
exit 0
