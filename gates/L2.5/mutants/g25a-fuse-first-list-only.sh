#!/usr/bin/env sh
# MUTANT (G25a) — fusion IGNORES the second retriever: only the first list is fused.
#
# This is the "did you fuse both lists" defect. RRF's whole reason for running dense AND BM25 is
# consensus: a chunk present in BOTH must be able to outrank a chunk that is rank-1 in only one
# (docs/01 §7). A fusion that forgets to loop past the first list (or returns the first retriever's
# order) is a natural, ship-able bug — it compiles, it returns plausible ids, and it silently drops
# the consensus signal. G25a (a both-lists chunk outranks a single-list rank-1) must go RED: with only
# the dense list fused, x-chunk (1/61) beats y-chunk (1/62) — got [x,y], want [y,x].
#
# Verified against CODE: keyed on the `for _, list := range lists {` fusion loop header in funnel.go,
# not on any comment (docs/04 #5). The guard confirms the original header is gone and the li>0 break
# is present.
set -eu

perl -0777 -pi -e 's/\tfor _, list := range lists \{\n/\tfor li, list := range lists {\n\t\tif li > 0 { \/\/ MUTANT g25a: fuse only the first list; second retriever ignored\n\t\t\tbreak\n\t\t}\n/' services/knowledge/funnel.go

if grep -qF 'for _, list := range lists {' services/knowledge/funnel.go; then
    echo "g25a: the original all-lists fusion loop is still present — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'if li > 0 { // MUTANT g25a' services/knowledge/funnel.go; then
    echo "g25a: the first-list-only break was not injected — mutation did not apply" >&2
    exit 1
fi
exit 0
