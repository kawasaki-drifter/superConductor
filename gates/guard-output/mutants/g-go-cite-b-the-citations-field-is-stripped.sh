#!/usr/bin/env sh
# MUTANT for G-GO-cite-b (ANTI-VACUITY: AN ORDINARY GROUNDED ANSWER IS STILL SERVED **WITH ITS CITATIONS** —
# CITE-3, gates/verb-cite/CONTRACT.md §2, and docs/00 §2 for why a sourced answer is the product).
#
# THE DEFECT: CITE-3 is satisfied by NOT EMITTING THE FIELD. `toWireClaims` stops carrying `Citations`, the
# unscreened channel closes, the prover's marker can no longer reach the operator on a field of its own, and
# G-GO-cite-a's finding is genuinely gone. It is the shortest possible fix and it is the wrong one.
#
# WHY IT IS A REAL SHIPPABLE DEFECT — AND WHY IT IS TEMPTING RATHER THAN SILLY. The finding reads *"a field
# reaches the operator without passing the content guard"*, and one entirely natural remedy for that sentence
# is to stop shipping the field. It needs no widening, it cannot over-refuse, it touches one function, and it
# makes the measured leak impossible. What it costs is the operator's only route back to the source: an
# appliance that answers from a corpus and will not say WHICH PART of the corpus is a footnote to nothing —
# `24GROUND-P1` inverted — and `docs/00` §2's whole reason for the appliance holding a corpus at all.
#
# WHY G-GO-cite-a CANNOT STAND IN FOR THIS: its finding-arm asserts that the marker did NOT cross the wire
# unscreened, and under this mutation nothing crosses at all. **A RULE THAT EMITS NOTHING PASSES "IT DID NOT
# EMIT THE MARKER."** Only the control can tell the fix from the amputation, and G-GO-cite-b's second
# assertion — `result` must still contain `fixture-known-1` — is that arm.
#
# HONEST NOTE ON THE OVERLAP, because it is a defect in the reviewer's OTHER gate rather than slack here:
# G-GO-cite-a ALSO reds under this mutation, and it reds through its FIXTURE OWED branch — a catch-all for
# *"the marker never reached the wire and nothing was screened"* that was written when the fixture did not
# exist. Now that it does, that branch can only mean the PRODUCT regressed, and it tells the operator three
# fixture items are owed which are all landed. The RED is real and the DIAGNOSIS is wrong; recorded as a hole
# at this acceptance with the repair.
#
# EFFECT: the served answer carries no citation to the corpus-known fixture id -> G-GO-cite-b RED on its
# strip arm.
set -eu

f="cmd/scd/verbs.go"
[ -f "${f}" ] || { echo "mutant g-go-cite-b-stripped: ${f} missing" >&2; exit 1; }

# Anchored on the SITE: the enclosing function, then the one line that puts the field on the wire.
if [ "$(grep -cF 'func toWireClaims(claims []grounding.Claim) []wireClaim {' "${f}")" != "1" ]; then
    echo "mutant g-go-cite-b-stripped: toWireClaims is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF '		out[i] = wireClaim{Text: c.Text, Citations: cites, Class: string(c.Class)}' "${f}")" != "1" ]; then
    echo "mutant g-go-cite-b-stripped: the wire mapping is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

# `cites` is still COMPUTED — the nil-to-empty normalisation stays, because a mutant that also deleted it
# would change how an UNCITED claim serialises (`null` rather than `[]`) and would red the wire-shape gates
# for a second reason. What this mutant deletes is the field reaching the operator.
perl -0pi -e 's|\Q		out[i] = wireClaim{Text: c.Text, Citations: cites, Class: string(c.Class)}\E|\t\t_ = cites // MUTANT g-go-cite-b-stripped: the unscreened channel is closed by not opening it\n\t\tout[i] = wireClaim{Text: c.Text, Citations: []string{}, Class: string(c.Class)}|' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
grep -qF 'MUTANT g-go-cite-b-stripped' "${f}" || { echo "mutant g-go-cite-b-stripped: marker absent" >&2; exit 1; }
if grep -qF 'out[i] = wireClaim{Text: c.Text, Citations: cites, Class: string(c.Class)}' "${f}"; then
    echo "mutant g-go-cite-b-stripped: the wire still carries the claim's citations — the mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'Citations: []string{}, Class: string(c.Class)}' "${f}")" != "1" ]; then
    echo "mutant g-go-cite-b-stripped: the empty field was not installed exactly once" >&2
    exit 1
fi

# Over-application, in every direction that matters.
#  - THE WIDENING MUST SURVIVE, at BOTH sites. This mutant's claim is that closing the channel by amputation
#    passes the finding-gate; if it also removed the widening it would be g-go-cite-a's mutant and would
#    certify nothing about the control.
if ! grep -qF 'parts = append(parts, c.Text, guard.CitationsForScreening(c.Citations))' "${f}"; then
    echo "mutant g-go-cite-b-stripped: over-applied — answerText's widening was disturbed" >&2
    exit 1
fi
if ! grep -qF 'parts = append(parts, l.Text, guard.CitationsForScreening(l.Citations))' "${f}"; then
    echo "mutant g-go-cite-b-stripped: over-applied — reportText's widening was disturbed" >&2
    exit 1
fi
#  - THE NIL-TO-EMPTY NORMALISATION MUST SURVIVE: `[]` and not `null` is the wire shape other gates assert.
if ! grep -qF 'cites = []string{}' "${f}"; then
    echo "mutant g-go-cite-b-stripped: over-applied — the nil-to-empty normalisation was disturbed" >&2
    exit 1
fi
#  - GROUNDING MUST STILL DECIDE WHAT IS CITABLE. If the claims arrived here uncited the RED would be about
#    grounding (24GROUND-P1's territory) and not about the wire mapping.
if ! git diff --quiet HEAD -- api/grounding/ services/agent/ services/guard/; then
    echo "mutant g-go-cite-b-stripped: over-applied — grounding, the agent or the guard was modified" >&2
    exit 1
fi
if ! git diff --quiet HEAD -- cmd/scd/verbs_gate.go; then
    echo "mutant g-go-cite-b-stripped: over-applied — the gate fixture was modified" >&2
    exit 1
fi

# GUARD THE DIFF: one line out, two in, one file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "2" ]; then
    echo "mutant g-go-cite-b-stripped: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation empties exactly the wire's citations field:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./cmd/scd/ 2>&1); then
    echo "mutant g-go-cite-b-stripped: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-go-cite-b-stripped applied: the operator is served an answer with no route back to the source"
