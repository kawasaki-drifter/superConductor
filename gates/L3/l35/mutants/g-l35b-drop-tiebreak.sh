#!/usr/bin/env sh
# MUTANT (G-L3.5b) — the CONTENT tie-break is dropped and the sort made STABLE, so tied records keep
# their INPUT (store-feed) position instead of a total, content-derived order.
#
# Two edits that together are one realistic bug: switch `sort.Slice` -> `sort.SliceStable` and replace
# the tie-break `return a.ID < b.ID` with `return false`. The reasoning a builder ships it with: "a
# stable sort preserves order, so I don't need a tie-break." The result is NOT a total order — records
# that tie on the primary signal now follow however the store happened to feed them, so permuting the
# input permutes the output. This PASSES G-L3.5a (a stable sort on IDENTICAL input is still reproducible
# across calls) — which is exactly why (a) and (b) are non-redundant — and must go RED on G-L3.5b (the
# permutation-invariance / total-order gate).
#
# Verified against CODE: keyed on the `sort.Slice(` call and the `return a.ID < b.ID` tie-break in
# salience.go's comparator, not on any comment (docs/04 #5).
set -eu

perl -pi -e 's/\tsort\.Slice\(ranked, func/\tsort.SliceStable(ranked, func/' services/agent/salience.go
perl -pi -e 's/\t\treturn a\.ID < b\.ID.*/\t\treturn false \/\/ MUTANT g-l35b: content tie-break dropped/' services/agent/salience.go

if grep -qF 'return a.ID < b.ID' services/agent/salience.go; then
    echo "g-l35b: the ID tie-break is still present — mutation did not apply" >&2
    exit 1
fi
if grep -qF 'sort.Slice(ranked, func' services/agent/salience.go; then
    echo "g-l35b: the sort was not switched to SliceStable — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'sort.SliceStable(ranked, func' services/agent/salience.go; then
    echo "g-l35b: SliceStable was not written — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'return false // MUTANT g-l35b' services/agent/salience.go; then
    echo "g-l35b: the tie-break was not neutralised to 'return false' — mutation did not apply" >&2
    exit 1
fi
exit 0
