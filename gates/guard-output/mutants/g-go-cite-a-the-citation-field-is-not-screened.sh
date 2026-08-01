#!/usr/bin/env sh
# MUTANT for G-GO-cite-a (THE TEXT THE OUTPUT GUARD SCREENS INCLUDES EVERY FIELD THE WIRE CARRIES — CITE-3,
# gates/verb-cite/CONTRACT.md §2, OPEN-FINDINGS 24CITE-P1). THE DEFECT EXACTLY AS IT SHIPPED.
#
# THE DEFECT: `answerText` concatenates the claim TEXT ONLY, so the `citations` array reaches the operator at
# every depth and tier without the content guard ever seeing it. MEASURED by the prover (pass 43): the guard
# screened `"The convoy turned north at 0400."` — payload present FALSE — while the wire carried
# `"citations":["SENSITIVE COMPARTMENTED: grid 38TXX0000, callsign REDACTED-ACTUAL"]` — payload present TRUE.
# That is `24REDACT-P3`'s content divergence on a whole FIELD, and it is the SECOND time the shape was found.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: it is not a deleted check, it is a field nobody added to a
# concatenation. `answerText`'s job reads as "the answer as the operator would read it", and a citation
# identifier does not look like content — it looks like a key. The whole finding is that at this corpus's
# provenance boundary it is content wearing an identifier's clothes: `grounding.CitableID` is the only test
# an id faces and it deliberately accepts any non-blank scheme.
#
# ONE SITE AND NOT BOTH, DELIBERATELY. `reportText` widens too and this mutant leaves it alone, so the RED
# comes from the site `/v1/ask` drives and from nothing else. That also makes a hole visible rather than
# hiding it: NO GATE OBSERVES THE REPORT SIDE of this fix, recorded in the review at this acceptance.
#
# EFFECT: the marker crosses the wire on a `result` and nothing is screened -> G-GO-cite-a RED.
# G-GO-cite-b stays GREEN: an ordinary answer was never blocked and still carries `fixture-known-1`, which
# is what makes this mutant a statement about the SCREEN's input rather than about the wire's contents.
set -eu

f="cmd/scd/verbs.go"
[ -f "${f}" ] || { echo "mutant g-go-cite-a-unscreened: ${f} missing" >&2; exit 1; }

# Anchored on the SITE: the enclosing function, then its own append. `reportText` two lines below is the
# same idiom on a different type, so an anchor on the idiom alone would be a COUNT COLLISION waiting to
# happen — the class this round diagnosed (builder H-r10-1).
if [ "$(grep -cF 'func answerText(a agent.Answer) string {' "${f}")" != "1" ]; then
    echo "mutant g-go-cite-a-unscreened: answerText is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF '		parts = append(parts, c.Text, guard.CitationsForScreening(c.Citations))' "${f}")" != "1" ]; then
    echo "mutant g-go-cite-a-unscreened: the widening is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's|\Q		parts = append(parts, c.Text, guard.CitationsForScreening(c.Citations))\E|\t\tparts = append(parts, c.Text) // MUTANT g-go-cite-a-unscreened: the answer as the operator would read it|' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
# answerText's doc comment is FOURTEEN LINES arguing for the widening, with the prover's measurement quoted
# in it, and this mutation leaves every word of it standing. Grepping any of it would be docs/04 #5 — the
# antipattern with no mechanical check, which has already defeated this reviewer's own verification once.
grep -qF 'MUTANT g-go-cite-a-unscreened' "${f}" || { echo "mutant g-go-cite-a-unscreened: marker absent" >&2; exit 1; }
if grep -qF 'parts = append(parts, c.Text, guard.CitationsForScreening(c.Citations))' "${f}"; then
    echo "mutant g-go-cite-a-unscreened: answerText still widens — the mutation did not land" >&2
    exit 1
fi

# Over-application, in every direction that matters.
#  - THE WIRE MUST STILL CARRY THE CITATIONS. This mutant's claim is about what the SCREEN is shown, not
#    about what is emitted; stripping the field is g-go-cite-b's mutant and it reds the other gate.
if ! grep -qF 'out[i] = wireClaim{Text: c.Text, Citations: cites, Class: string(c.Class)}' "${f}"; then
    echo "mutant g-go-cite-a-unscreened: over-applied — toWireClaims was disturbed; the wire must still" >&2
    echo "  carry the field, or this RED is about emission rather than about screening" >&2
    exit 1
fi
#  - THE SCREEN MUST STILL RUN, BEFORE ANY TOKEN. That is 24REDACT-P2 and G-GO-b/G-GO-wire-* stand on it.
#    ⚠️ RE-AUTHORED 2026-08-02 (REVIEW r51). This was
#        grep -qF 'if blocked := e.screenAndMaybeBlock(sw, entry.Tier, answerText(ans)); blocked {'
#    and 24REC-P4 SPLIT that helper into `e.screen` (decide) plus an explicit emit, so the guard rotted
#    against a correct change. Re-derived as the PROPERTY it was reaching for rather than re-pointed at the
#    new literal (`H-r46-1`): the ask's screen runs, and it runs BEFORE the first token crosses the wire.
#    That is 24REDACT-P2 stated as an ordering, which is what the fix's teeth actually are — and it now
#    survives the next reshaping of the helper as well.
screen_ln="$(grep -n 'e.screen(entry.Tier, answerText(ans))' "${f}" | head -1 | cut -d: -f1)"
token_ln="$(grep -n 'sw.event("token"' "${f}" | head -1 | cut -d: -f1)"
if [ -z "${screen_ln}" ] || [ -z "${token_ln}" ] || [ "${screen_ln}" -ge "${token_ln}" ]; then
    echo "mutant g-go-cite-a-unscreened: over-applied — the ask's screen no longer runs before the first" >&2
    echo "  token crosses the wire (screen line '${screen_ln}', first token line '${token_ln}'), so this RED" >&2
    echo "  would be about 24REDACT-P2's ordering rather than about what the screen is SHOWN" >&2
    exit 1
fi
#  - reportText's widening SURVIVES: one site, one decision (see the header).
if ! grep -qF 'parts = append(parts, l.Text, guard.CitationsForScreening(l.Citations))' "${f}"; then
    echo "mutant g-go-cite-a-unscreened: over-applied — reportText's widening was disturbed" >&2
    exit 1
fi
#  - and the helper itself is untouched: gutting CitationsForScreening would perturb both sites at once.
if ! git diff --quiet HEAD -- services/guard/; then
    echo "mutant g-go-cite-a-unscreened: over-applied — services/guard was modified" >&2
    exit 1
fi
#  - the gate's own fixture is not this mutant's business (it is the builder's file, and a mutant may not
#    touch the gate dir it certifies — but verbs_gate.go is PRODUCT, so it is asserted rather than assumed).
if ! git diff --quiet HEAD -- cmd/scd/verbs_gate.go; then
    echo "mutant g-go-cite-a-unscreened: over-applied — the gate fixture was modified" >&2
    exit 1
fi

# GUARD THE DIFF: one line out, one in, one file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant g-go-cite-a-unscreened: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation narrows exactly answerText's concatenation:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./cmd/scd/ 2>&1); then
    echo "mutant g-go-cite-a-unscreened: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-go-cite-a-unscreened applied: the citations reach the operator and the guard never sees them"
