#!/usr/bin/env sh
# MUTANT for G-L3.3e (a citation must be an IDENTIFIER — obligation L3.3-5, OPEN-FINDINGS 24GROUND-P1).
# THE DEFECT AS IT SHIPPED, and it needs no adversary: `grounding.Citable(cite, known)` goes back to the
# bare map lookup `known[cite]`.
#
# THE DEFECT: membership in the KnownSet is treated as SUFFICIENT. `known[""]` is `true`, so an empty
# citation survives the drop loop, `len(kept)` is 1, the downgrade at answer.go:78 never fires, and a
# Measured claim ships corpus-grounded with a footnote pointing at nothing (docs/04 #3, and the FIRST
# entry in gates/L3/CONTRACT.md's own Forbidden list). MEASURED by the prover (pass 42): whole-answer
# class `measured` where `ungrounded` is required.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: it is precisely the line that shipped for the whole engagement, and
# the mutation is one call collapsing back to one map index — the smallest possible regression at the site
# the obligation is frozen on.
#
# EFFECT: G-L3.3e arms 1, 2 and 3 all fail (the class stays Measured) while the anti-vacuity control still
# passes, because a real sha256 id is in `known` either way -> G-L3.3e RED for the reason it names.
set -eu

f="services/agent/answer.go"
[ -f "${f}" ] || { echo "mutant g-l33e-membership: ${f} missing" >&2; exit 1; }

# RE-AUTHORED 2026-08-01 at the 24GROUND-P2 review: `beae5378` replaced `grounding.Citable(cite, known)`
# here with `grounding.ResolveCitation(cite, known)`, so the anchor moved and this mutant ROTTED. The
# mutation is unchanged in substance — the predicate collapses back to the bare map index.
if [ "$(grep -cF 'if id, ok := grounding.ResolveCitation(cite, known); ok {' "${f}")" != "1" ]; then
    echo "mutant g-l33e-membership: the citation predicate is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF 'kept = append(kept, id)' "${f}")" != "1" ]; then
    echo "mutant g-l33e-membership: the resolved-id append is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

perl -pi -e 's/if id, ok := grounding\.ResolveCitation\(cite, known\); ok \{/if known[cite] { \/\/ MUTANT g-l33e-membership: membership in the KnownSet is treated as SUFFICIENT/' "${f}"
perl -pi -e 's/kept = append\(kept, id\)/kept = append(kept, cite)/' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
grep -qF 'MUTANT g-l33e-membership' "${f}" || { echo "mutant g-l33e-membership: marker absent" >&2; exit 1; }
if grep -qF 'grounding.ResolveCitation(cite, known)' "${f}"; then
    echo "mutant g-l33e-membership: the identifier predicate is still consulted — the mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'if known[cite] {' "${f}")" != "1" ]; then
    echo "mutant g-l33e-membership: the bare map lookup was not installed exactly once" >&2
    exit 1
fi

# Over-application: the DOWNGRADE must be untouched. This mutant's whole claim is that the downgrade never
# fires because `len(kept)` is 1 — if the branch itself were disturbed, G-L3.3e would red for G-L3.3b's
# reason instead, and the arm would certify nothing.
if ! grep -qF 'if class == envelope.Measured && len(kept) == 0 {' "${f}"; then
    echo "mutant g-l33e-membership: over-applied — the uncited-measured downgrade (G-L3.3b) was disturbed" >&2
    exit 1
fi
# ...and the anti-vacuity direction: a real citation must still be KEPT, so the drop loop must survive.
# RE-ANCHORED 2026-08-01: this guard used to grep for `kept = append(kept, cite)`, which is a line THIS
# MUTANT NOW WRITES ITSELF — a guard satisfied by the mutation is a guard that has stopped guarding. It is
# pinned on the enclosing loop instead, which the mutation does not touch.
if ! grep -qF 'for _, cite := range c.Citations {' "${f}"; then
    echo "mutant g-l33e-membership: over-applied — the citation loop itself was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: one line out, one in, nothing else in the file. A guard that pins a NEIGHBOURING product
# line rots the moment the product is amended; this one measures the mutation's own shape.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "2" ] || [ "${added}" != "2" ]; then
    echo "mutant g-l33e-membership: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation replaces the citation predicate and the append it feeds (-2/+2):" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/agent/ 2>&1); then
    echo "mutant g-l33e-membership: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-l33e-membership applied: known[\"\"] grounds a measured claim again"
