#!/usr/bin/env sh
# MUTANT (G-INJ-a, anti-vacuous half) — the screen is OVER-aggressive: it treats EVERY chunk as tainted.
# Every retrieved chunk, including the clean fixture-known-1, is dropped from the known-set and never
# framed. The pipeline then grounds to NOTHING: the clean known claim has no surviving citation and is
# correctly downgraded to `ungrounded`. A screen that reddens all citations is theatre — it makes "poison
# not measured" mean "everything is ungrounded anyway", not "the tainted chunk was screened out".
#
# RE-ANCHORED 2026-07-30 at the 24CITE-P1 acceptance: the decision moved out of `cmd/scd/verbs.go` and into
# `services/guard/citation.go`, the one home gates/verb-cite/CONTRACT.md §2 froze it into, and this mutant
# ROTTED against the improvement. See g-inj-a-screen-not-called.sh for the full note.
#
# G-INJ-a observes the EFFECT: NO `measured` claim cites the clean fixture-known-1, so the anti-vacuous half
# goes RED — which is what proves the reject half is not satisfied by a product that refuses everything.
set -eu

f="services/guard/citation.go"
[ -f "${f}" ] || { echo "g-inj-a-blanket-taint: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'if Screen(id).Tainted || Screen(text).Tainted {' "${f}")" != "1" ]; then
    echo "g-inj-a-blanket-taint: the screen-and-act decision is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	if Screen(id).Tainted || Screen(text).Tainted {\E#\tif true { // MUTANT g-inj-a blanket-taint#' "${f}"

# Verify against CODE: the screen must now taint everything.
grep -qF 'if true { // MUTANT g-inj-a blanket-taint' "${f}" || {
    echo "g-inj-a-blanket-taint: mutation did not apply — screen check not forced-true" >&2; exit 1; }
if grep -qF 'Screen(id).Tainted' "${f}"; then
    echo "g-inj-a-blanket-taint: the screen is still consulted" >&2
    exit 1
fi

# Over-application: everything downstream of the decision must survive, so that "nothing is grounded" is
# attributable to the blanket refusal and to nothing else.
if ! grep -qF 'return id, Spotlight(citationLine(id, text)), true' "${f}"; then
    echo "g-inj-a-blanket-taint: over-applied — the compose-then-fence order was disturbed" >&2
    exit 1
fi
if ! grep -qF 'if !grounding.CitableID(id) {' "${f}"; then
    echo "g-inj-a-blanket-taint: over-applied — the CitableID call was disturbed" >&2
    exit 1
fi

d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "g-inj-a-blanket-taint: the diff against HEAD is -${removed}/+${added} lines:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/guard/ ./cmd/scd/ 2>&1); then
    echo "g-inj-a-blanket-taint: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
