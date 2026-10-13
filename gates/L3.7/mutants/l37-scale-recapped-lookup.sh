#!/usr/bin/env sh
# MUTANT (l37-scale-recapped-lookup) — CONTRACT.md §5 item 7 (`24THREAD-P1`): re-derives threadChunks's
# re-fetch from the SAME capped admission snapshot (e.corpus) the fix was supposed to stop using, instead
# of the targeted, uncapped e.chunksByID seam. This is exactly the shape of a "fix" that passes the small
# fixture by accident (e.corpus happens to hold everything at this scale) without solving the capacity
# problem: in production e.corpus is provisionedCorpus's MaxLimit-bounded boot snapshot, so a cited chunk
# whose id sorts past the cap is silently absent from it, same failure the operator hit live.
# PREDICTED EFFECT: T9 goes RED (threadScaleChunk is reachable via e.retrieve's superset but is NOT a
# member of e.corpus/fixtureCorpus, so the map-over-e.corpus lookup can never find it; the follow-up's
# echo loses SCALESENT-9042 again). T1-T8 unaffected: none of their fixtures rely on a citation that is
# absent from e.corpus — only T9's fixture constructs that asymmetry.
set -eu

f="cmd/scd/verbs.go"
[ -f "${f}" ] || { echo "l37-scale-recapped-lookup: ${f} missing" >&2; exit 1; }

before='	for _, c := range e.chunksByID(ids) {'
after='	for _, c := range e.corpus { // MUTANT l37-scale-recapped-lookup: re-derive from the capped e.corpus snapshot, not the uncapped by-id seam'

if [ "$(grep -cF "${before}" "${f}")" != "1" ]; then
    echo "l37-scale-recapped-lookup: anchor not found exactly once in ${f} — ROTTED" >&2
    exit 1
fi
BEFORE="${before}" AFTER="${after}" perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

grep -qF 'MUTANT l37-scale-recapped-lookup' "${f}" || { echo "l37-scale-recapped-lookup: marker absent" >&2; exit 1; }
if ! buildout=$(CGO_ENABLED=1 go build ./cmd/scd/... 2>&1); then
    echo "l37-scale-recapped-lookup: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "l37-scale-recapped-lookup: applied and compiles"
