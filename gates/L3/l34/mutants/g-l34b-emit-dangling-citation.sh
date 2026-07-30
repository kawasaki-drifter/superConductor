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

if [ "$(grep -cF 'if grounding.Citable(cite, known) {' "${f}")" != "1" ]; then
    echo "g-l34b: the citation predicate is not where this mutant expects it — it has ROTTED against the" >&2
    echo "  source it targets; re-author it" >&2
    exit 1
fi

perl -pi -e 's/if grounding\.Citable\(cite, known\) \{/if true { \/\/ MUTANT g-l34b: every proposed citation survives/' "${f}"

grep -qF 'MUTANT g-l34b' "${f}" || { echo "g-l34b: marker absent — the mutation applied to nothing" >&2; exit 1; }
if [ "$(grep -cF 'if true { // MUTANT g-l34b' "${f}")" != "1" ]; then
    echo "g-l34b: the always-admit predicate was not written exactly once" >&2
    exit 1
fi
if grep -qF 'grounding.Citable(cite, known)' "${f}"; then
    echo "g-l34b: the citable filter is still consulted — the mutation did not land" >&2
    exit 1
fi
exit 0
