#!/usr/bin/env sh
# MUTANT (G25b) — fusion is SCORE-BASED, not rank-based: it sums Candidate.Score instead of
# 1/(RRFk+rank).
#
# This is the exact v1-class defect the "no score normalisation" decision forbids (docs/01 §7). Raw
# per-retriever scores are NOT comparable across retrievers, so summing them lets one retriever's large
# raw magnitude float a worse-ranked chunk to the top. A ship-able reflex ("higher score = better, add
# them up"). G25b weaponises this: x-chunk carries score 1000 but a worse blended RANK than y-chunk;
# rank-based RRF returns [y,x,z], a score-sum returns [x,y,z]. G25b must go RED.
#
# NOTE this mutant PASSES G25a (there the scores agree with the RRF answer, so summing still ranks
# y-chunk first) — which is why a & b are non-redundant. Its .gate runs ONLY G25b.
#
# Verified against CODE: keyed on the `weight[c.ChunkID] += 1.0 / float64(RRFk+rank)` accumulation and
# the `rank := i + 1` line in funnel.go, not on any comment (docs/04 #5).
set -eu

perl -0777 -pi -e 's/\t\t\trank := i \+ 1 \/\/ rank is 1-based position; Score is deliberately never read\n\t\t\tweight\[c\.ChunkID\] \+= 1\.0 \/ float64\(RRFk\+rank\)\n/\t\t\t_ = i \/\/ MUTANT g25b: rank ignored\n\t\t\tweight[c.ChunkID] += c.Score \/\/ MUTANT g25b: sum raw Score instead of rank\n/' services/knowledge/funnel.go

if grep -qF '1.0 / float64(RRFk+rank)' services/knowledge/funnel.go; then
    echo "g25b: the rank-based accumulation is still present — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'weight[c.ChunkID] += c.Score // MUTANT g25b' services/knowledge/funnel.go; then
    echo "g25b: the score-summing accumulation was not injected — mutation did not apply" >&2
    exit 1
fi
exit 0
