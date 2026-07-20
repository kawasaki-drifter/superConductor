#!/usr/bin/env sh
# MUTANT (G-L3.5d) — the ranker DROPS the last (least-salient) record instead of ranking all of them.
#
# This injects `ranked = ranked[:len(ranked)-1]` just before the emit — a top-K THRESHOLD leaking into
# the ranker. docs pins that the "whether to surface" cut is L5.2's presentation concern, NOT the
# ranker's (the gate's own docstring, and ../CONTRACT.md): Rank orders ALL candidates and drops none, so
# a downstream cut can be reasoned about in one place. A record ordered away here is a candidate silently
# lost before the surface even sees it. A real bug someone could ship (an off-by-one "trim" / a cap put
# in the wrong layer). G-L3.5d (output is a bijection onto the candidates) must go RED — got 3, want 4.
#
# Verified against CODE: keyed on the `out := make([]Surfaced, len(ranked))` emit-allocation line, not a
# comment (docs/04 #5).
set -eu

perl -pi -e 's/\tout := make\(\[\]Surfaced, len\(ranked\)\)/\tranked = ranked[:len(ranked)-1] \/\/ MUTANT g-l35d: drop the least-salient record\n\tout := make([]Surfaced, len(ranked))/' services/agent/salience.go

if ! grep -qF 'ranked = ranked[:len(ranked)-1] // MUTANT g-l35d' services/agent/salience.go; then
    echo "g-l35d: the drop-last trim was not injected — mutation did not apply" >&2
    exit 1
fi
exit 0
