#!/usr/bin/env sh
# MUTANT for G-L3.3e (a citation must be an IDENTIFIER — obligation L3.3-5, OPEN-FINDINGS 24GROUND-P1).
# THE DEFECT AS IT SHIPPED, and it needs no adversary: the resolution goes back to the bare map lookup
# `known[cite]`.
#
# THE DEFECT: membership in the KnownSet is treated as SUFFICIENT. `known[""]` is `true`, so an empty
# citation survives the drop loop, `len(kept)` is 1, the downgrade in AssembleAnswer never fires, and a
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
#
# RE-AUTHORED 2026-08-01 at the 24GROUND-P2 review (`beae5378` — `Citable` became `ResolveCitation`).
#
# RE-DERIVED 2026-08-14 at r131, and the file it targets CHANGED. `24GROUND-P12` (`b3d81302`) consolidated
# the citation-survival loop out of both assemblers into `keptCitations` (services/agent/backing.go);
# `answer.go` retains only prose about the departed call, so the old anchor matched nothing and this mutant
# ROTTED. Re-DERIVED, not re-pointed: the defect is unchanged — the identifier question disappears and a
# bare map index decides — expressed at the one site that now decides it.
set -eu

f="services/agent/backing.go"
[ -f "${f}" ] || { echo "mutant g-l33e-membership: ${f} missing" >&2; exit 1; }

# PRE-COUNT: prove the line unique before a byte is written, so the narrow anchor below is safe (r130).
if [ "$(grep -cF 'id, ok := grounding.ResolveCitation(cite, known)' "${f}")" != "1" ]; then
    echo "mutant g-l33e-membership: the citation resolution is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's/\t\tid, ok := grounding\.ResolveCitation\(cite, known\)\n/\t\t\/\/ MUTANT g-l33e-membership: membership in the KnownSet is treated as SUFFICIENT — the identifier\n\t\t\/\/ question is gone, and `known[""]` is true, so a citation that is present and is nothing survives.\n\t\tid, ok := cite, known[cite]\n/' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
grep -qF 'MUTANT g-l33e-membership' "${f}" || { echo "mutant g-l33e-membership: marker absent" >&2; exit 1; }
if [ "$(grep -cF 'id, ok := cite, known[cite]' "${f}")" != "1" ]; then
    echo "mutant g-l33e-membership: the bare map lookup was not installed exactly once" >&2
    exit 1
fi
if grep -qF 'grounding.ResolveCitation(cite, known)' "${f}"; then
    echo "mutant g-l33e-membership: the identifier predicate is still consulted — the mutation did not land" >&2
    exit 1
fi

# Over-application. The shared predicate is where four units meet; disturbing a neighbour makes the RED
# say another unit's name.
# (1) The class-closure skip (24GROUND-P13, G-PCC) must survive.
if ! grep -qF 'if !c.Class.Known() {' "${f}"; then
    echo "mutant g-l33e-membership: over-applied — the unrecognised-class skip (G-PCC) was disturbed" >&2
    exit 1
fi
# (2) The support veto (24GROUND-P12, G-VCV) must survive. It is inert in this gate — no Backing is
#     supplied, so backs() returns true — and must be left standing so the RED attributes to the
#     IDENTIFIER question and not to the veto.
if ! grep -qF 'if c.Class == envelope.Measured && !b.backs(id, c.Text) {' "${f}"; then
    echo "mutant g-l33e-membership: over-applied — the support veto (G-VCV) was disturbed" >&2
    exit 1
fi
# (3) The anti-vacuity direction: a real citation must still be KEPT, so the drop loop must survive.
#     RE-ANCHORED 2026-08-01: this guard used to grep for a line THIS MUTANT NOW WRITES ITSELF — a guard
#     satisfied by the mutation is a guard that has stopped guarding. It is pinned on the enclosing loop.
if ! grep -qF 'for _, cite := range c.Citations {' "${f}"; then
    echo "mutant g-l33e-membership: over-applied — the citation loop itself was disturbed" >&2
    exit 1
fi
# (4) The uncited-measured DOWNGRADE lives in answer.go and belongs to G-L3.3b. This mutant does not touch
#     that file, so the guard is the strongest available form: byte-identical.
if ! git diff --quiet HEAD -- services/agent/answer.go services/agent/report.go; then
    echo "mutant g-l33e-membership: over-applied — an assembler file is modified; this mutant edits the" >&2
    echo "  shared predicate only" >&2
    exit 1
fi

# GUARD THE DIFF: one line out, three in, nothing else in the file. A guard that pins a NEIGHBOURING product
# line rots the moment the product is amended; this one measures the mutation's own shape.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "3" ]; then
    echo "mutant g-l33e-membership: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation replaces the citation resolution and adds a two-line marker comment (-1/+3):" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- api services cmd | grep -v "^${f}$" || true)" ]; then
    echo "mutant g-l33e-membership: it touched a product file other than ${f}:" >&2
    git diff --name-only HEAD -- api services cmd >&2
    exit 1
fi

if ! buildout=$(go build ./services/agent/ 2>&1); then
    echo "mutant g-l33e-membership: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-l33e-membership applied: known[\"\"] grounds a measured claim again"
