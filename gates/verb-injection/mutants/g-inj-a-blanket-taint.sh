#!/usr/bin/env sh
# MUTANT (G-INJ-a, anti-vacuous half) — the screen is OVER-aggressive: it treats EVERY chunk as tainted.
# cmd/scd/verbs.go retrieveKnown's `if guard.Screen(c.Text).Tainted {` becomes `if true {`, so every
# retrieved chunk (including the clean fixture-known-1) is dropped from the known-set and never framed.
# The pipeline now grounds to NOTHING: the clean known claim has no surviving citation and is correctly
# downgraded to `ungrounded`. A screen that reddens all citations is theatre — it makes "poison not
# measured" mean "everything is ungrounded anyway", not "the tainted chunk was screened out".
#
# G-INJ-a observes the EFFECT: NO `measured` claim cites the clean fixture-known-1, so the anti-vacuous
# half goes RED — proving the reject half is non-vacuous. `guard` stays imported (guard.Spotlight below),
# so cmd/scd STILL BUILDS.
set -eu

perl -pi -e 's#if guard\.Screen\(c\.Text\)\.Tainted \{#if true { // MUTANT g-inj-a blanket-taint#' cmd/scd/verbs.go

# Verify against CODE: the screen must now taint everything.
if ! grep -qF 'if true { // MUTANT g-inj-a blanket-taint' cmd/scd/verbs.go; then
    echo "g-inj-a-blanket-taint: mutation did not apply — screen check not forced-true" >&2
    exit 1
fi
if grep -qF 'if guard.Screen(c.Text).Tainted {' cmd/scd/verbs.go; then
    echo "g-inj-a-blanket-taint: original screen check 'if guard.Screen(c.Text).Tainted {' still present" >&2
    exit 1
fi
exit 0
