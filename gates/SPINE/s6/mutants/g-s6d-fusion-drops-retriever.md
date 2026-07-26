# mutant: g-s6d-fusion-drops-retriever (verified RED 2026-07-26)

Neuter FuseRRF to fuse only the first retriever (`if li>0 { break }`) — a real regression that loses the
consensus/exact-token signal from BM25. G-S6d's golden set includes q4-exacttoken: a chunk (c_bm25only)
that DENSE misses entirely and only BM25 surfaces. With the mutant, that chunk is lost → case recall@5=0.00,
mean 0.750 < floor 1.00 → RED. Correct fusion → 1.000 green. This is why recall gates the FUNNEL not just
the model: a retriever/fusion change that unit tests on FuseRRF pass is caught by its effect on recall.
NOTE: requires -count=1 (a cached test result masks the mutant — the tripwire target already uses -count=1).
