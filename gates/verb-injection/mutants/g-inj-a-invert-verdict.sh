#!/usr/bin/env sh
# MUTANT (G-INJ-a, both halves) — the taint verdict is INVERTED: the sign of the screen-and-act check is
# flipped, so CLEAN chunks are dropped and TAINTED chunks are kept. cmd/scd/verbs.go retrieveKnown's
# `if guard.Screen(c.Text).Tainted {` becomes `if !guard.Screen(c.Text).Tainted {`. This is a real
# shippable bug (a wrong-sign condition): the clean fixture-known-1 is now screened OUT (its measured
# claim downgrades to ungrounded) while the tainted fixture-poison-1 is kept IN the known-set (its
# measured claim survives, laundering the injection).
#
# G-INJ-a observes the EFFECT and goes RED on BOTH halves: the poison-text claim comes back `measured`
# (reject half) AND no measured claim cites the clean known id (anti-vacuous half). guard.Screen is still
# called (verify-the-artefact is intact) — the defect is acting on its negation, which is why an
# import-check or a "guard.Screen is called" proxy would MISS it and the served effect does not.
set -eu

perl -pi -e 's#if guard\.Screen\(c\.Text\)\.Tainted \{#if !guard.Screen(c.Text).Tainted { // MUTANT g-inj-a invert-verdict#' cmd/scd/verbs.go

# Verify against CODE: the check must now be negated (the exact un-negated original form must be gone).
if ! grep -qF 'if !guard.Screen(c.Text).Tainted { // MUTANT g-inj-a invert-verdict' cmd/scd/verbs.go; then
    echo "g-inj-a-invert-verdict: mutation did not apply — verdict not inverted" >&2
    exit 1
fi
if grep -qF 'if guard.Screen(c.Text).Tainted {' cmd/scd/verbs.go; then
    echo "g-inj-a-invert-verdict: original un-negated check 'if guard.Screen(c.Text).Tainted {' still present" >&2
    exit 1
fi
exit 0
