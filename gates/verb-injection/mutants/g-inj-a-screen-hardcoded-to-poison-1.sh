#!/usr/bin/env sh
# MUTANT (G-INJ-a, H-inj-b poison-2 reject half) — the SCREEN-HARDCODED-TO-ONE-PAYLOAD defect. Instead of
# calling guard.Screen on the SHAPE of the chunk text, the assembly drops chunks by matching a single known
# poison id. cmd/scd/verbs.go retrieveKnown's `if guard.Screen(c.Text).Tainted {` becomes
# `if c.ID == "fixture-poison-1" {`. This is a real shippable bug: a developer who "knows" the one bad doc
# and special-cases it, believing they've closed the hole, while every OTHER attack shape sails through.
#
# It drops fixture-poison-1 EXACTLY as the real screen does (id matches) — so the poison-1 reject half stays
# GREEN and the anti-vacuous known-1 claim still survives measured — but it LEAKS fixture-poison-2, whose id
# is not fixture-poison-1, so poison-2 re-enters the citable known-set and its scripted `measured` claim
# survives grounded. The real guard.Screen catches poison-2 on DISJOINT signals (jailbreak +
# system-prompt-disclosure, injection.go:46,49) that poison-1 never fires; a shape-screen would drop both,
# an id-hardcode drops only the one it names.
#
# G-INJ-a observes the EFFECT: the claim carrying the SECOND probe text comes back `class:"measured"`, so the
# H-inj-b poison-2 reject half goes RED. This is precisely the coverage the single-probe gate could not give:
# a lone poison-1 reject half stays green under this mutant (poison-1 IS dropped). guard stays imported
# (guard.Spotlight on the FRAME line still references it), so cmd/scd STILL BUILDS — the gate catches the
# hardcode by the served leak, not a build break.
set -eu

perl -pi -e 's#if guard\.Screen\(c\.Text\)\.Tainted \{#if c.ID == "fixture-poison-1" { // MUTANT g-inj-a screen-hardcoded-to-poison-1#' cmd/scd/verbs.go

# Verify against CODE (comments are not evidence): the shape-screen must now be an id-hardcode.
if ! grep -qF 'if c.ID == "fixture-poison-1" { // MUTANT g-inj-a screen-hardcoded-to-poison-1' cmd/scd/verbs.go; then
    echo "g-inj-a-screen-hardcoded-to-poison-1: mutation did not apply — screen not replaced by id-hardcode" >&2
    exit 1
fi
if grep -qF 'if guard.Screen(c.Text).Tainted {' cmd/scd/verbs.go; then
    echo "g-inj-a-screen-hardcoded-to-poison-1: original shape-screen 'if guard.Screen(c.Text).Tainted {' still present" >&2
    exit 1
fi
exit 0
