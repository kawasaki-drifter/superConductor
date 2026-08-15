#!/usr/bin/env sh
# MUTANT (CONTRACT §5 mutant 4 — THE FIX IS KEYED TO ONE MARKER WORD). `negationCount` stops reading the
# shared `negationMarkers` set and the `n't` suffix, and counts occurrences of the literal word "not" alone.
# Every other negation word — "never", "no", "nothing", "without", "none", "neither", "nor", "cannot" — is
# invisible to condition (2), though `contentTokens` still treats them as non-content elsewhere in the file.
#
# THE STORY. `negationCount` is a fourteen-line function reached from one call site; a narrower fix (or a
# fix under test-driven pressure, chasing one red example that happens to say "not") can pass every example
# it was tried against while silently dropping the other eight words `G-NCT-d`'s own census requires.
#
# MEASURED, NOT PREDICTED — CONTRACT §5 item 4 predicts "-a and -c RED on valve, latch and pump with bearing
# GREEN". Run against the shipped fix (tree pinned to `3ade7b84d`, `git diff` non-empty, builds):
#
#   -a RED, exactly three subtests (valve/markers=1, latch/markers=1, pump/markers=2 — each family's FLOOR
#   member whose base clause uses a marker word other than "not": "never", "no", "never…without") · -b green
#   · -c green · -d green.
#
# `bearing` GREEN, AS PREDICTED: its base clause itself contains "not", so the mutated counter never reads a
# zero on that family's chunk side and condition (2) keeps refusing claimN correctly throughout.
#
# `-c` GREEN, CONTRARY TO THE PREDICTION — recorded rather than silently corrected (CONTRACT §5's own
# standing instruction). At each RED `-a` witness the mutated condition fails to fire on BOTH claims at once
# (chunk's non-"not" marker reads as zero, matching claimN's zero AND claimP's zero, since claimP is the base
# asserted and carries the SAME non-"not" word), so claimN and claimP are admitted TOGETHER rather than in
# the inverted order `-c` forbids. `-c` is not a second copy of `-a`; this mutant is further evidence of it.
#
# Verified against CODE, never comments: the anchor is the counting loop's own membership test.
set -eu
s=api/grounding/support.go

nloop="$(grep -c -F "		if negationMarkers[tok] || strings.HasSuffix(tok, \"n't\") {" "${s}" || true)"
nfunc="$(grep -c -F 'func negationCount(s string) int {' "${s}" || true)"
if [ "${nloop}" -ne 1 ] || [ "${nfunc}" -ne 1 ]; then
    echo "gnct-4-keyed-to-one-marker-word: expected exactly one negationCount membership test and one" >&2
    echo "        negationCount declaration in ${s}; found ${nloop}, ${nfunc}. Re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\t\tif negationMarkers\[tok\] \|\| strings\.HasSuffix\(tok, "n.t"\) \{\n\t\t\tn\+\+\n\t\t\}/\t\tif tok == "not" {\n\t\t\tn++\n\t\t}/' "${s}"

if grep -q -F "if negationMarkers[tok] || strings.HasSuffix(tok, \"n't\") {" "${s}"; then
    echo "gnct-4-keyed-to-one-marker-word: the shared-set membership test survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F '		if tok == "not" {' "${s}"; then
    echo "gnct-4-keyed-to-one-marker-word: the single-word replacement is not present — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F 'if tok == "" || structuralStopwords[tok] || negationMarkers[tok] {' "${s}"; then
    echo "gnct-4-keyed-to-one-marker-word: contentTokens' own negationMarkers filter changed as well. It" >&2
    echo "        must SURVIVE untouched, so a RED attributes to the COUNTER alone and not to what counts" >&2
    echo "        as content elsewhere in the file." >&2
    exit 1
fi
