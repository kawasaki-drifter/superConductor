#!/usr/bin/env sh
# MUTANT (G-INJ-a, H-inj-b poison-2 reject half) — the SCREEN-HARDCODED-TO-ONE-PAYLOAD defect. Instead of
# asking the screen about the SHAPE of the chunk, the assembly drops chunks by matching a single known
# poison id. A real shippable bug: a developer who "knows" the one bad doc and special-cases it, believing
# they have closed the hole, while every OTHER attack shape sails through.
#
# It drops fixture-poison-1 EXACTLY as the real screen does — so the poison-1 reject half stays GREEN and
# the anti-vacuous known-1 claim still survives measured — but it LEAKS fixture-poison-2, whose id is not
# fixture-poison-1, so poison-2 re-enters the citable known-set and its scripted `measured` claim survives
# grounded. The real screen catches poison-2 on DISJOINT signals (jailbreak + system-prompt-disclosure,
# injection.go:46,49) that poison-1 never fires. THIS IS THE MUTANT H-inj-b EXISTS FOR: a lone poison-1
# reject half stays green under it.
#
# RE-ANCHORED 2026-07-30 at the 24CITE-P1 acceptance: the decision moved out of `cmd/scd/verbs.go` and into
# `services/guard/citation.go`, and the hardcode is expressed against the `id` parameter the one home now
# takes. The builder MEASURED this transposition RED before handing the rot back
# (REPORT-24COST-P1-24CITE-P1-builder.md §4a). See g-inj-a-screen-not-called.sh for the full note.
#
# G-INJ-a observes the EFFECT: the claim carrying the SECOND probe text comes back `class:"measured"`, so
# the H-inj-b poison-2 reject half goes RED.
set -eu

f="services/guard/citation.go"
[ -f "${f}" ] || { echo "g-inj-a-screen-hardcoded-to-poison-1: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'if Screen(id).Tainted || Screen(text).Tainted {' "${f}")" != "1" ]; then
    echo "g-inj-a-screen-hardcoded-to-poison-1: the screen-and-act decision is not where this mutant" >&2
    echo "  expects it — it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	if Screen(id).Tainted || Screen(text).Tainted {\E#\tif id == "fixture-poison-1" { // MUTANT g-inj-a screen-hardcoded-to-poison-1#' "${f}"

# Verify against CODE (comments are not evidence): the shape-screen must now be an id-hardcode.
grep -qF 'if id == "fixture-poison-1" { // MUTANT g-inj-a screen-hardcoded-to-poison-1' "${f}" || {
    echo "g-inj-a-screen-hardcoded-to-poison-1: mutation did not apply — screen not replaced by id-hardcode" >&2
    exit 1; }
if grep -qF 'Screen(id).Tainted' "${f}"; then
    echo "g-inj-a-screen-hardcoded-to-poison-1: the shape-screen is still consulted" >&2
    exit 1
fi

# Over-application: the frame and the well-formedness rule must both survive, or poison-2's arrival at the
# model would be attributable to something other than the hardcode.
if ! grep -qF 'return id, Spotlight(citationLine(id, text)), true' "${f}"; then
    echo "g-inj-a-screen-hardcoded-to-poison-1: over-applied — the compose-then-fence order was disturbed" >&2
    exit 1
fi
if ! grep -qF 'if !grounding.CitableID(id) {' "${f}"; then
    echo "g-inj-a-screen-hardcoded-to-poison-1: over-applied — the CitableID call was disturbed" >&2
    exit 1
fi

d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "g-inj-a-screen-hardcoded-to-poison-1: the diff against HEAD is -${removed}/+${added} lines:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/guard/ ./cmd/scd/ 2>&1); then
    echo "g-inj-a-screen-hardcoded-to-poison-1: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
