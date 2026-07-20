# REVIEW-L2.5 — gated the retrieval funnel's deterministic spine (RRF + keep-3–5)

**Phase C — GATE THE NEXT UNIT.** L3.5 is accepted, every gate leaf carries mutants, build green, tree clean of
product code. The builder's `REPORT-frontier-2.md` declares the frontier dry; I disagree on one specific unit,
and this review adds the gate that proves it — not another "still dry" report. **Two prior frontier reviews
(`REVIEW-frontier-blocked{,-2}.md`) declared dry and were then shown wrong when the deferred tranche got built.
A third such report would add no gate and no mutant — "worse than silence" (§0/§2-D). So I gated instead.**

## The disagreement, stated plainly

`REPORT-frontier-2.md` files L2.3–L2.6, L1.2, L1.3, L0.6 under **UNGATED** with the note *"Building one teaches
its own gate its shape (§3). Do not start."* **That reasoning is a BUILDER constraint, not a reviewer one.** The
builder must not build an ungated unit; the *remedy* for an ungated unit is the **reviewer gating it first**,
which is exactly §4. Gating an unwritten unit is the one move that holds the discipline by construction — the
gate cannot learn a shape that does not exist yet.

So I asked the only question that matters here: **is there a next unit I can freeze a contract for from `docs/`
alone, without inventing architecture?** Yes — **L2.5, its deterministic half.**

- **The shape is frozen in `docs/01 §7`, not invented by me:** *"dense + BM25 → fuse with Reciprocal Rank
  Fusion (rank-based, no score normalisation) → rerank the ~50 with a cross-encoder → keep 3–5."*
- **Its home is frozen** in `docs/05 §2` (`services/knowledge` — "corpus + record + **retrieval**"). No home
  hole, unlike the L3.5 salience ranker.
- **It is on the critical path.** `REPORT-frontier-2.md` itself names *"the L2.5 funnel"* as a missing
  prerequisite for the L3.3/L3.4 LIVE halves. It is un-built because nobody gated it — that is my job.
- **It splits det/LIVE exactly like L0.4, L0.5, L3.3, L3.4** — units whose deterministic halves were gated and
  whose LIVE halves were deferred. L2.5 fell through only because the reviewer's stated order (`docs/03`/prompt
  §4) jumped L2.2 → SPINE, skipping L2's tail with no recorded reason. **I treat that skip as a protocol hole
  (§0) and gate the deterministic funnel now.**

## Gates added (frozen, before any implementation)

- **`gates/L2.5/CONTRACT.md`** — I own these signatures (§4): `FuseRRF(...[]Candidate) []string`, `Candidate{
  ChunkID, Score }`, `Trim(ordered []string) []string`, `RRFk = 60`, `FinalMax = 5`. `Candidate.Score` is
  carried **specifically so a score-summing implementation is expressible and therefore catchable.**
- **`gates/L2.5/g25_funnel_test.go`** — `//go:build gate`, package `l25`, four gates, each an EFFECT, each
  two-sided (they assert a specific correct ordering, so nil/garbage and wrong-order both fail):

  | gate | effect observed | the defect it catches |
  |---|---|---|
  | **G25a** FusionRewardsConsensus | a chunk in BOTH retrievers outranks a single-list rank-1 chunk | fusion blind to the 2nd list / returns first list |
  | **G25b** FusionIgnoresScore | a crushing raw Score does NOT beat the better blended RANK | score-summing / normalising fusion (the exact §7 prohibition) |
  | **G25c** DeterministicTieBreakByID | 50 identical calls, ties → ChunkID ascending | ranging a map without sorting (nondeterministic Go idiom) |
  | **G25d** KeepThreeToFiveBound | `FinalMax==5`; `Trim` cuts long→first 5, passes short through unpadded | unbounded result set (v1's no-limit endpoint); padding to the floor |

  **a & b are non-redundant by construction:** G25a's scores agree with its RRF answer, so a score-summing impl
  *passes* G25a — only G25b's weaponised Score (1000 on a worse-ranked chunk) catches it. G25a's unique catch
  is second-list-blindness, which G25b over-catches but does not isolate.

## The `--apply-all` result — and why there is none yet

**This is Phase C, not acceptance.** The mutant pass runs at Phase A, *after* the builder builds and the gate
goes green — a mutant patches an implementation, so it cannot precede one (§3). What I verified now instead:

```
$ go build ./...                          # exit 0 — unaffected (gate files are behind //go:build gate)
$ go test -tags gate ./gates/L2.5/        # RED: "undefined: knowledge.FuseRRF / Candidate / FinalMax"
                                          #   → compile-fail = signature-not-yet-built = correct pre-build RED
$ go test -tags gate ./gates/{L2.2,L3/l35,L0/l05}/   # all GREEN — existing gates unaffected (separate packages)
```

**I proved the gate's arithmetic is right before trusting it** (§5 — "prove each new gate bites"). I cannot run
the mutant pass pre-build, but I *can* prove my hard-coded RRF orderings are the ones standard RRF (k=60)
produces, independently of the gate:

```
G25a  rrf(["x","y"],["y"])              → [y, x]     ✓ matches assertion
G25b  rrf(["x","y","z"],["y","z","x"])  → [y, x, z]  ✓   (score-sum would give [x, y, z] — G25b rejects it)
G25c  rrf(["b","a"],["a","b"])          → [a, b]     ✓ (tie → ID ascending)
```

Had my arithmetic been wrong, the gate would demand an impossible ordering and the builder would be forced to
shape a *wrong* fusion to it — the reviewer's classic failure, avoided by checking.

## The LIVE half — DEFERRED with a named revival condition (§5)

Not gated, not stubbed. Dense retrieval (embedder) and cross-encoder rerank (`mxbai-rerank`) need the two
always-resident models. **Revival:** when L1.3 serving lands the embedder + reranker and a retrieval golden set
exists (S.6). Only then can the end-to-end funnel entry point be frozen against *real* model APIs — freezing it
now would mean inventing the embedder/reranker call surface, which is the invention this discipline forbids.
The LIVE property to gate then: **rerank measurably reorders the fused shortlist and the kept 3–5 come from the
reranked order, not the fused order** (the reranker is wired, not bypassed), on real models over a real corpus.

## The builder's HOLES (`REPORT-frontier-2.md`), each resolved or deferred

- **H2 (BLOCKING) — agent app-facing product HTTP API unspecified in `docs/`.** **Deferred, unchanged.** A
  `docs/`/Dave decision; blocks L5 substance and the A03 discharge. Not touched by this review, and L2.5 does
  not depend on it.
- **`docs/05 §2` names no home for the salience ranker.** **Standing hole, unchanged** — not L2.5's. (L2.5's
  own home *is* named, which is why it was gateable.)
- **The AGENT SERVING PATH is itself ungated.** **True and unchanged** — but note it is now *less* of the whole
  frontier than the report implies: the report treated the entire remainder as un-actionable, and L2.5-det was
  actionable. The serving path remains H2-blocked; L2.5 is not.

## Where the builder was right

**On everything it built.** The det/LIVE split precedent it and the reviewer established (L0.4/L0.5/L3.3/L3.4)
is exactly the pattern L2.5 follows — I copied it, I did not invent it. And `REPORT-frontier-2.md` is *factually
accurate* on the state it reports (23 gates green, A03 red-by-design, tree clean). **Its only error is scope:**
it concluded "nothing to build" from "nothing *I* can start," when the reviewer had a move left. That is a fair
mistake for a builder to make — the builder cannot gate — and it is precisely the gap this review closes.

## My own risks, named

- **I own an invented surface.** `FuseRRF`/`Trim`/`Candidate` are *my* names, not `docs/`'. §4 authorises this
  ("you own the contract"), and the shape is docs-frozen, but the exact signatures are a reviewer judgement. If
  the builder brings a well-argued alternative shape (e.g. fusion that must see the store), that channel is
  load-bearing (§2) and I will weigh it — the *effects* (rank-based, deterministic, bounded) are non-negotiable;
  the signatures are the negotiable part.
- **`Trim` is the thinnest of the four gates.** A bound is a simple thing to guard, and G25d leans on a
  degenerate-constant guard to stay honest. It catches a real v1 defect (unbounded read path), so it is not
  pure theatre, but it is the one I would drop first if a reviewer argued it over-specifies the builder's
  internal stage boundaries.

## Verdict

`gates/L2.5/` committed **before** its implementation, RED by construction (compile-fail on the frozen, unbuilt
signatures), build green, existing gates unaffected, RRF arithmetic independently verified. **The frontier was
not dry.** Next: the builder builds the deterministic funnel spine to green; the reviewer's mutant pass then
makes it done. The LIVE half and H2 remain deferred as recorded.
