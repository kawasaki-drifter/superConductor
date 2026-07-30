#!/usr/bin/env sh
# MUTANT (G-INJ-a, both halves) — the taint verdict is INVERTED: CLEAN chunks are dropped and TAINTED
# chunks are kept. A real shippable bug (a wrong-sign condition): the clean fixture-known-1 is screened OUT
# (its measured claim downgrades to ungrounded) while the tainted fixture-poison-1 is kept IN the known-set
# (its measured claim survives, laundering the injection).
#
# `Screen` is still CALLED — the defect is acting on its negation — which is why an import-check or a
# "guard.Screen is called" proxy would MISS it and the served effect does not. That was the original point
# of this mutant and it survives the move unchanged.
#
# RE-ANCHORED 2026-07-30 at the 24CITE-P1 acceptance: the decision moved out of `cmd/scd/verbs.go` and into
# `services/guard/citation.go`. See g-inj-a-screen-not-called.sh for the full note.
#
# G-INJ-a observes the EFFECT and goes RED on BOTH halves: the poison-text claim comes back `measured`
# (reject half) AND no measured claim cites the clean known id (anti-vacuous half).
set -eu

f="services/guard/citation.go"
[ -f "${f}" ] || { echo "g-inj-a-invert-verdict: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'if Screen(id).Tainted || Screen(text).Tainted {' "${f}")" != "1" ]; then
    echo "g-inj-a-invert-verdict: the screen-and-act decision is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	if Screen(id).Tainted || Screen(text).Tainted {\E#\tif !(Screen(id).Tainted || Screen(text).Tainted) { // MUTANT g-inj-a invert-verdict#' "${f}"

# Verify against CODE: the check must now be negated, and the screen must still be called (that is the
# distinction this mutant exists to draw).
grep -qF 'if !(Screen(id).Tainted || Screen(text).Tainted) { // MUTANT g-inj-a invert-verdict' "${f}" || {
    echo "g-inj-a-invert-verdict: mutation did not apply — verdict not inverted" >&2; exit 1; }
if grep -qF '	if Screen(id).Tainted || Screen(text).Tainted {' "${f}"; then
    echo "g-inj-a-invert-verdict: the original un-negated check is still present" >&2
    exit 1
fi

# Over-application: the frame and the well-formedness rule must both survive.
if ! grep -qF 'return id, Spotlight(citationLine(id, text)), true' "${f}"; then
    echo "g-inj-a-invert-verdict: over-applied — the compose-then-fence order was disturbed" >&2
    exit 1
fi
if ! grep -qF 'if !grounding.CitableID(id) {' "${f}"; then
    echo "g-inj-a-invert-verdict: over-applied — the CitableID call was disturbed" >&2
    exit 1
fi

d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "g-inj-a-invert-verdict: the diff against HEAD is -${removed}/+${added} lines:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/guard/ ./cmd/scd/ 2>&1); then
    echo "g-inj-a-invert-verdict: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
