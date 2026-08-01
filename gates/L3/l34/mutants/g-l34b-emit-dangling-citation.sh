#!/usr/bin/env sh
# MUTANT (G-L3.4b) — the grounding filter is skipped: every proposed citation survives, dangling ids
# included.
#
# `if known[cite]` becomes `if true`, so a line citing one real id and one ghost keeps BOTH — a footnote
# pointing at nothing reaches the emitted report line (docs/04 #3, the footnote to nothing). This is the
# exact v1 defect REPORT exists to make structurally impossible, and a real one-token weakening someone
# could ship. G-L3.4b must go RED — ghost-9 is emitted on the line and grounding.Validate over the output
# is no longer empty.
#
# Verified against CODE: the `if known[cite]` predicate is gone; the citation-keep loop now admits every
# id regardless of the known set.
# RE-AUTHORED 2026-07-30: 24GROUND-P1 replaced `if known[cite]` with `if grounding.Citable(cite, known)`
# at this site too (the sibling defect, with a worse outcome — REPORT does not downgrade).
set -eu

f="services/agent/report.go"
[ -f "${f}" ] || { echo "g-l34b: ${f} missing" >&2; exit 1; }

# RE-AUTHORED 2026-08-01 at the 24GROUND-P2 review: `beae5378` replaced `grounding.Citable(cite, known)` at
# this site too — the sibling half of the same one-class fix — with `grounding.ResolveCitation`, so the
# anchor moved and this mutant ROTTED. Substance unchanged: every proposed citation survives, dangling or not.
if [ "$(grep -cF 'if id, ok := grounding.ResolveCitation(cite, known); ok {' "${f}")" != "1" ]; then
    echo "g-l34b: the citation predicate is not where this mutant expects it — it has ROTTED against the" >&2
    echo "  source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF 'kept = append(kept, id)' "${f}")" != "1" ]; then
    echo "g-l34b: the resolved-id append is not where this mutant expects it — ROTTED; re-author it" >&2
    exit 1
fi

perl -pi -e 's/if id, ok := grounding\.ResolveCitation\(cite, known\); ok \{/if true { \/\/ MUTANT g-l34b: every proposed citation survives/' "${f}"
perl -pi -e 's/kept = append\(kept, id\)/kept = append(kept, cite)/' "${f}"

grep -qF 'MUTANT g-l34b' "${f}" || { echo "g-l34b: marker absent — the mutation applied to nothing" >&2; exit 1; }
if [ "$(grep -cF 'if true { // MUTANT g-l34b' "${f}")" != "1" ]; then
    echo "g-l34b: the always-admit predicate was not written exactly once" >&2
    exit 1
fi
if grep -qF 'grounding.ResolveCitation(cite, known)' "${f}"; then
    echo "g-l34b: the resolver is still consulted — the mutation did not land" >&2
    exit 1
fi
# The ungroundable-line branch must survive, or this reds for G-L3.4's UNKNOWN rule instead of for the
# dangling-citation rule this mutant names.
if ! grep -qF 'if len(kept) == 0 {' "${f}"; then
    echo "g-l34b: over-applied — the ungroundable-line (UNKNOWN) branch was disturbed" >&2
    exit 1
fi
# ADDED 2026-08-01 with the re-authoring: a compile-fail RED certifies nothing — it reds every arm for a
# reason the gate does not name. This mutant now rewrites two lines, so the build is worth asserting.
if ! buildout=$(go build ./services/agent/ 2>&1); then
    echo "g-l34b: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
