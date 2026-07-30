#!/usr/bin/env sh
# MUTANT (G-S2b) — citation resolution is dropped: a footnote pointing at nothing is accepted.
#
# firstDangling stops reporting dangling ids — the `if !known[id]` test is short-circuited so the
# loop never finds an unresolved citation. Every citation now reads as resolvable, including one
# naming an id absent from the known-set (docs/04 #3 in citation form — a name pointing at
# nothing). G-S2b must go RED; the valid-answer and per-claim gates are unaffected and stay green.
#
# Verified against CODE: firstDangling's membership test is gone; it can no longer return dangling.
# RE-AUTHORED 2026-07-30: 24GROUND-P1 moved the rule into one home, so firstDangling's test is now
# `if !Citable(id, known)` rather than `if !known[id]`. The property this mutant deletes is unchanged.
set -eu

f="api/grounding/grounding.go"
[ -f "${f}" ] || { echo "g-s2b: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'if !Citable(id, known) {' "${f}")" != "1" ]; then
    echo "g-s2b: firstDangling's test is not where this mutant expects it — it has ROTTED against the" >&2
    echo "  source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's/\t\tif !Citable\(id, known\) \{/\t\tif false { \/\/ MUTANT: dangling check dropped/' "${f}"

if [ "$(grep -cF 'if false { // MUTANT: dangling check dropped' "${f}")" != "1" ]; then
    echo "g-s2b: the dangling test was not dropped exactly once — mutation did not apply" >&2
    exit 1
fi
if grep -qF 'if !Citable(id, known) {' "${f}"; then
    echo "g-s2b: firstDangling still tests citability — mutation did not fully apply" >&2
    exit 1
fi
# Over-application: Citable itself must survive, because AssembleAnswer's own drop loop calls it and this
# mutant's subject is the VALIDATOR, not the assembler.
if ! grep -qF 'func Citable(id string, known KnownSet) bool { return CitableID(id) && known[id] }' "${f}"; then
    echo "g-s2b: over-applied — Citable itself was disturbed" >&2
    exit 1
fi
exit 0
