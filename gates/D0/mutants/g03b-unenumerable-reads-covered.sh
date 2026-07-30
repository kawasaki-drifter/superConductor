#!/usr/bin/env sh
# MUTANT (G0.3b) — a gate directory the coverage check CANNOT ENUMERATE is reported COVERED.
#
# This is the exact defect scripts/mutants.sh records G0.3b as having caught in its first draft:
# "A directory this cannot enumerate gates from must NOT be reported covered by a rule whose entire
# premise is enumerating them: zero Test functions would leave `uncovered` empty and read as covered
# off nothing at all — a check that checks nothing and reports success, docs/04 #3, in the amendment
# written to close docs/04 #3 one layer up."
#
# Deleting one line restores it. Nothing else in the function notices: `missing` is simply never
# appended to, so the tail prints "all gates in <dir> have a recorded mutant that still applies" and
# returns 0 for a directory in which nothing was certified by anything. It is shippable in the most
# ordinary way — a scanner that silently returns the empty set is indistinguishable from a clean one.
#
# Verified against CODE: the anchor is the assignment itself, and the check is that it is gone.
set -eu

before="$(grep -c 'missing="${missing} ${id}"' scripts/mutants.sh)"
if [ "${before}" -ne 1 ]; then
    echo "g03b-unenumerable-reads-covered: expected exactly 1 zero-gate 'missing' assignment in" >&2
    echo "                                 scripts/mutants.sh, found ${before}. The zero-Test-function" >&2
    echo "                                 branch has been reshaped — re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's#\n\s+missing="\$\{missing\} \$\{id\}"##' scripts/mutants.sh

if grep -q 'missing="${missing} ${id}"' scripts/mutants.sh; then
    echo "g03b-unenumerable-reads-covered: the assignment survived — mutation did not apply" >&2
    exit 1
fi
exit 0
