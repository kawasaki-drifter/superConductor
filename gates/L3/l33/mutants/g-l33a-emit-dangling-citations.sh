#!/usr/bin/env sh
# MUTANT (G-L3.3a) — the grounding filter is skipped: every proposed citation is emitted verbatim,
# including ids absent from the known set.
#
# `if known[cite]` becomes `if true`, so the loop keeps a citation to `ghost-9` — an id that is not
# in `known`. That is the footnote-pointing-at-nothing laundered into an answer (docs/04 #3, docs/00
# §3): the model's proposed citation reaches the record with no source behind it. This is the exact
# v1 defect ANSWER exists to make structurally impossible, and it is a real bug someone could ship
# (a one-character weakening of the grounding check). G-L3.3a must go RED — ghost-9 is emitted, and
# grounding.Validate over the output is no longer empty.
#
# RE-AUTHORED 2026-07-30 (24GROUND-P1 amended the predicate: `if known[cite]` became
# `if grounding.Citable(cite, known)`), and the rot was SILENT — the old script's only self-check was a
# NEGATIVE grep for the line it meant to replace, and the product having renamed that line satisfied it.
# The mutation applied to nothing and reported success: docs/04 #3 inside the mechanism built to catch it.
# Every check below is now POSITIVE — it asserts what the mutation WROTE, not what it failed to find.
#
# Verified against CODE: the citable predicate is gone; the filter now admits everything.
set -eu

f="services/agent/answer.go"
[ -f "${f}" ] || { echo "g-l33a: ${f} missing" >&2; exit 1; }

# RE-AUTHORED 2026-08-01 at the 24GROUND-P2 review. `beae5378` replaced `grounding.Citable(cite, known)`
# at this site with `grounding.ResolveCitation(cite, known)` — the citation is now RESOLVED and the
# resolved id is what is appended — so the anchor below moved and this mutant ROTTED. The mutation is
# unchanged in substance: the drop is defeated and every proposed citation is emitted verbatim.
if [ "$(grep -cF 'if id, ok := grounding.ResolveCitation(cite, known); ok {' "${f}")" != "1" ]; then
    echo "g-l33a: the citation predicate is not where this mutant expects it — it has ROTTED against the" >&2
    echo "  source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF 'kept = append(kept, id)' "${f}")" != "1" ]; then
    echo "g-l33a: the resolved-id append is not where this mutant expects it — ROTTED; re-author it" >&2
    exit 1
fi

perl -pi -e 's/if id, ok := grounding\.ResolveCitation\(cite, known\); ok \{/if true { \/\/ MUTANT g-l33a: every proposed citation is emitted/' "${f}"
perl -pi -e 's/kept = append\(kept, id\)/kept = append(kept, cite)/' "${f}"

# POSITIVE first: the marker must be in the file, or nothing happened.
grep -qF 'MUTANT g-l33a' "${f}" || { echo "g-l33a: marker absent — the mutation applied to nothing" >&2; exit 1; }
if [ "$(grep -cF 'if true { // MUTANT g-l33a' "${f}")" != "1" ]; then
    echo "g-l33a: the always-admit predicate was not written exactly once" >&2
    exit 1
fi
if grep -qF 'grounding.ResolveCitation(cite, known)' "${f}"; then
    echo "g-l33a: the resolver is still consulted — the mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'kept = append(kept, cite)' "${f}")" != "1" ]; then
    echo "g-l33a: the verbatim-citation append was not written exactly once" >&2
    exit 1
fi
# Over-application: the downgrade must survive, or this reds G-L3.3b's arm instead of G-L3.3a's.
if ! grep -qF 'if class == envelope.Measured && len(kept) == 0 {' "${f}"; then
    echo "g-l33a: over-applied — the uncited-measured downgrade was disturbed" >&2
    exit 1
fi
# ADDED 2026-08-01 with the re-authoring: a compile-fail RED certifies nothing — it reds every arm for a
# reason the gate does not name. This mutant now rewrites two lines, so the build is worth asserting.
if ! buildout=$(go build ./services/agent/ 2>&1); then
    echo "g-l33a: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
