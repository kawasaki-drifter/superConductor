#!/usr/bin/env sh
# MUTANT (G-HEAL-e) — the loop records the firing UNCONDITIONALLY, before the err==nil guard, so a
# REFUSED (non-allow-listed) playbook that ran NOTHING is still logged as a firing. This is precisely
# the CONTRACT's imprecise ASCII pipeline taken literally ("record Firing after Execute", no guard) —
# the reading the builder rejected and G-HEAL-e freezes against. `if err == nil {` (the record guard,
# the ONLY such line — the Remediated field uses `err == nil` without an `if`) becomes `if true {`, so
# `l.recorder.Record(...)` fires on every step including refusals. Now 3 refusals of the same id inside
# the window record 3 firings and escalation trips on a CONFIG ERROR — a heat problem misread as
# oscillation (§5.6 counts FIRINGS; a refused playbook did not fire).
#
# G-HEAL-e must go RED ("a REFUSED playbook tripped escalation"). Remediated stays `err == nil` (still
# false on refusal), so G-HEAL-c is untouched, and the success-path firings are unchanged, so G-HEAL-d
# is untouched — the mutant isolates to G-HEAL-e. The package STILL BUILDS (`if true {` is valid), so
# the gate catches it by observing escalation on a refused step, not a build break.
set -eu

perl -pi -e 's#if err == nil \{#if true \{#' core/heal/heal.go

# Verify against CODE (comments are not evidence): the record guard must now be unconditional.
if ! grep -qF 'if true {' core/heal/heal.go; then
    echo "gheal-e-record-on-refusal: mutation did not apply — record guard not forced true" >&2
    exit 1
fi
if grep -qF 'if err == nil {' core/heal/heal.go; then
    echo "gheal-e-record-on-refusal: original err-gated record guard still present" >&2
    exit 1
fi
exit 0
