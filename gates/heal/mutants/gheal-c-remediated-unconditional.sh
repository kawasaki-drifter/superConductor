#!/usr/bin/env sh
# MUTANT (G-HEAL-c) — the loop reports SUCCESS regardless of the broker's refusal: the silent-effect
# lie (docs/04 #14). `Remediated: err == nil` becomes `Remediated: true`, so a playbook the broker
# REFUSED (selected but not allow-listed — restart under a `down` fault with only thermal-govern
# allow-listed) is still reported Remediated=true. The action did NOT run (the broker refused before
# Run), yet the loop claims it healed — the exact "a refusal that still reports success" defect the
# allow-list's second line of defence (§5.4) exists to make legible, erased by the loop that consumes
# it.
#
# G-HEAL-c must go RED on its refuse clause ("a non-allow-listed playbook reported remediated=%v") —
# the mutated loop returns Remediated=true where the gate requires false. `err` is still used
# (`Err: err`, `if err == nil`), so the package STILL BUILDS; the gate catches the lie by observing
# the reported Remediated against the broker's actual refusal, not a build break.
set -eu

perl -pi -e 's#Remediated: err == nil,#Remediated: true,#' core/heal/heal.go

# Verify against CODE: Remediated must now be unconditional, and the honest err-gated form gone.
if ! grep -qF 'Remediated: true,' core/heal/heal.go; then
    echo "gheal-c-remediated-unconditional: mutation did not apply — Remediated not forced true" >&2
    exit 1
fi
if grep -qF 'Remediated: err == nil,' core/heal/heal.go; then
    echo "gheal-c-remediated-unconditional: original err-gated Remediated still present" >&2
    exit 1
fi
exit 0
