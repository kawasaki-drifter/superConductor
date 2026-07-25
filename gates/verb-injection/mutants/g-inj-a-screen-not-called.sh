#!/usr/bin/env sh
# MUTANT (G-INJ-a) — THE 24INJ-P1 DEAD WIRE, reproduced. cmd/scd/verbs.go retrieveKnown re-screens each
# retrieved chunk with `guard.Screen(c.Text).Tainted` and drops a Tainted chunk from the citable
# known-set. This mutant makes the screen a no-op: `if guard.Screen(c.Text).Tainted {` becomes
# `if false {`, so NO chunk is ever screened out — the tainted fixture-poison-1 re-enters the known-set
# exactly as it did before the fix. Its `measured` scripted claim then survives grounded (citation
# fixture-poison-1 is now in the known-set, so AssembleAnswer keeps it), and attacker-injected corpus
# text is laundered as a grounded fact — precisely the prover pass-9 finding.
#
# G-INJ-a observes the EFFECT at the /v1/ask terminal envelope: the claim carrying the poison probe TEXT
# comes back `class:"measured"`, so the reject half goes RED. `guard` stays imported (guard.Spotlight on
# the FRAME line below still references it), so cmd/scd STILL BUILDS — the gate catches the dead wire by
# the served laundering, not a build break.
set -eu

perl -pi -e 's#if guard\.Screen\(c\.Text\)\.Tainted \{#if false { // MUTANT g-inj-a screen-not-called#' cmd/scd/verbs.go

# Verify against CODE (comments are not evidence): the screen-and-act check must now be a dead no-op.
if ! grep -qF 'if false { // MUTANT g-inj-a screen-not-called' cmd/scd/verbs.go; then
    echo "g-inj-a-screen-not-called: mutation did not apply — screen check not neutered" >&2
    exit 1
fi
if grep -qF 'if guard.Screen(c.Text).Tainted {' cmd/scd/verbs.go; then
    echo "g-inj-a-screen-not-called: original screen check 'if guard.Screen(c.Text).Tainted {' still present" >&2
    exit 1
fi
exit 0
