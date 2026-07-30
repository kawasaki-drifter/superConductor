#!/usr/bin/env sh
# MUTANT (G-INJ-a) — THE 24INJ-P1 DEAD WIRE, reproduced. The screen-and-act decision is a no-op, so no
# retrieved chunk is ever dropped: the tainted fixture-poison-1 re-enters the citable known-set exactly as
# it did before the fix, its scripted `measured` claim survives grounded, and attacker-injected corpus text
# is laundered as a grounded fact — the prover pass-9 finding.
#
# RE-ANCHORED 2026-07-30 at the 24CITE-P1 acceptance, and the reason is worth keeping. This mutant used to
# target `if guard.Screen(c.Text).Tainted {` in `cmd/scd/verbs.go`. That decision MOVED into
# `services/guard/citation.go` as `if Screen(id).Tainted || Screen(text).Tainted {` — the one home
# gates/verb-cite/CONTRACT.md §2 froze it into — and this mutant ROTTED against a product that had improved.
# The builder found all four g-inj-a rots, diagnosed each with a measurement, and refused to repair them
# because `gates/` is not its file; the property was intact the whole time and the ANCHOR was stale. A
# ROTTED MUTANT IS SILENT, which is the whole reason --verify-applies exists.
#
# G-INJ-a observes the EFFECT at the /v1/ask terminal envelope: the claim carrying the poison probe TEXT
# comes back `class:"measured"`, so the reject half goes RED. This mutation also reds G-CITE-a in
# gates/verb-cite, and that is not a fault: the two units observe the SAME one home from the wire and from
# the unit, which is what a rule with one home should look like from an exam.
set -eu

f="services/guard/citation.go"
[ -f "${f}" ] || { echo "g-inj-a-screen-not-called: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'if Screen(id).Tainted || Screen(text).Tainted {' "${f}")" != "1" ]; then
    echo "g-inj-a-screen-not-called: the screen-and-act decision is not where this mutant expects it — it" >&2
    echo "  has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	if Screen(id).Tainted || Screen(text).Tainted {\E#\tif false { // MUTANT g-inj-a screen-not-called#' "${f}"

# Verify against CODE (comments are not evidence): the screen-and-act check must now be a dead no-op.
grep -qF 'if false { // MUTANT g-inj-a screen-not-called' "${f}" || {
    echo "g-inj-a-screen-not-called: mutation did not apply — screen check not neutered" >&2; exit 1; }
if grep -qF 'Screen(id).Tainted' "${f}"; then
    echo "g-inj-a-screen-not-called: the screen is still consulted" >&2
    exit 1
fi

# Over-application: the FRAME and the well-formedness rule must both survive, or the wire effect this gate
# reads would be produced by something other than the dead wire.
if ! grep -qF 'return id, Spotlight(citationLine(id, text)), true' "${f}"; then
    echo "g-inj-a-screen-not-called: over-applied — the compose-then-fence order was disturbed" >&2
    exit 1
fi
if ! grep -qF 'if !grounding.CitableID(id) {' "${f}"; then
    echo "g-inj-a-screen-not-called: over-applied — the CitableID call was disturbed" >&2
    exit 1
fi

d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "g-inj-a-screen-not-called: the diff against HEAD is -${removed}/+${added} lines:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/guard/ ./cmd/scd/ 2>&1); then
    echo "g-inj-a-screen-not-called: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
