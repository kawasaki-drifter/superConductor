#!/usr/bin/env sh
# MUTANT (G-HEAL-b) — the loop wires the WRONG class into the selector, so a throttle selects restart.
# `repair.Select(class)` becomes `repair.Select(supervisor.Down)` — a plausible copy-paste/refactor
# bug where the loop hardcodes the class it hands the selector instead of passing the one the
# supervisor computed. Under a throttle (DegenerateByThrottle) the loop now asks Select for the Down
# playbook and gets Restart. A restart does not cool the chip and burns the breaker budget — the
# docs/02 L0.2 verbatim prohibition, breached in the COMPOSITION even though the selector itself is
# still correct. This is why the invariant must be gated at the loop, not only at Select.
#
# G-HEAL-b must go RED ("a throttle selected restart on step N"). The package STILL BUILDS (Select's
# signature is unchanged) — the gate catches it by observing the selected playbook under throttle,
# not by a compile break.
set -eu

perl -pi -e 's#repair\.Select\(class\)#repair.Select(supervisor.Down)#' core/heal/heal.go

# Verify against CODE: the loop must now pass a hardcoded Down, and the class-driven call must be gone.
if ! grep -qF 'repair.Select(supervisor.Down)' core/heal/heal.go; then
    echo "gheal-b-throttle-restart: mutation did not apply — Select not rewired to Down" >&2
    exit 1
fi
if grep -qF 'repair.Select(class)' core/heal/heal.go; then
    echo "gheal-b-throttle-restart: original class-driven Select still present" >&2
    exit 1
fi
exit 0
