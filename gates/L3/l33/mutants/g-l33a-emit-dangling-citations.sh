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
# Verified against CODE: the `if known[cite]` predicate is gone; the filter now admits everything.
set -eu

perl -pi -e 's/if known\[cite\] \{/if true { \/\/ MUTANT g-l33a/' services/agent/answer.go

if grep -qF 'if known[cite] {' services/agent/answer.go; then
    echo "g-l33a: the known-set filter is still present — mutation did not apply" >&2
    exit 1
fi
exit 0
