#!/usr/bin/env sh
# MUTANT (G25c) — the deterministic ChunkID tie-break is DROPPED, so tied-weight chunks fall back to
# the order they were collected in — which is a Go map range, i.e. randomized per call.
#
# funnel.go collects the fused ids by `for id := range weight` (random order) and RELIES on the
# sort comparator's `return ids[i] < ids[j]` tie-break to impose a total, deterministic order. Replace
# that tie-break with `return false` and the sort no longer disambiguates equal-weight chunks — they
# stay in whatever random order the map range produced, so the SAME input yields a DIFFERENT order on
# the next call. This is the exact v1 broker nondeterminism (docs/01 §2.4: a set emitted by ranging a
# map) and a natural "a sort already orders things, I don't need an explicit tie-break" reflex. G25c
# (identical order across 50 calls, ascending by ChunkID) must go RED.
#
# Verified against CODE: keyed on the `return ids[i] < ids[j]` tie-break line in funnel.go's comparator,
# not on any comment (docs/04 #5). `sort` stays imported and used (sort by weight is untouched), so the
# red is the observed nondeterminism, not a compile error.
set -eu

perl -pi -e 's/\t\treturn ids\[i\] < ids\[j\]/\t\treturn false \/\/ MUTANT g25c: ChunkID tie-break dropped; tied weights follow random map order/' services/knowledge/funnel.go

if grep -qF 'return ids[i] < ids[j]' services/knowledge/funnel.go; then
    echo "g25c: the ascending ChunkID tie-break is still present — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'return false // MUTANT g25c' services/knowledge/funnel.go; then
    echo "g25c: the tie-break was not neutralised to 'return false' — mutation did not apply" >&2
    exit 1
fi
exit 0
