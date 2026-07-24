# REVIEW — `24L24-F1` (OPEN · REVIEWER lane): provenance survives dedup

**HEAD `eb8c000`. Reviewer pass. Engaged the one live REVIEWER-lane row in `OPEN-FINDINGS.md`.**

## Phase

Not §3 acceptance (no green unit with an empty `mutants/`) and not §4 next-unit (SPINE is next, but a live
`OPEN · REVIEWER` row **is** frontier work — `docs/03` §1 / `OPEN-FINDINGS` rules: *"treat it exactly like a
frontier unit."*). `24L24-F1` is a **measured HIGH** defect Dave marked `OPEN`, lane `REVIEWER` — author the
gate. `24L24-F2` is `HELD · OPERATOR` — not touched.

## What I did

Authored **`gates/L2.4/g24f_provenance_survives_dedup_test.go`** (LIVE, `//go:build gate && livegate`) plus a
dedicated fixture corpus `gates/L2.4/fixtures/dedup/` — two **byte-identical** twins (`twin-a.txt`,
`twin-b.txt`, same sha256 `09eb28f8…`) and one distinct `solo.txt`. Authored from `docs/02` L2.4 +
`PROPOSAL` §2(a),(c) **without reading `ingestion/*.py`**.

The gate observes the **effect on the real store**, never the pipeline: it runs the real `scripts/ingest.sh`
(the reviewer-frozen seam, CONTRACT §2) over the fixture and reads through `knowledge.Retrieve` (L2.5's own
primitive). Recoverability is a **substring over the frozen `Chunk.Provenance`** — the audit's exact
`provenance LIKE '%name%'` measure — so it is blind to whether the fix accumulates provenance as a delimited
string on one chunk or as a many-to-many join surfacing several rows; either greens it, the discard reds it.
No schema is prescribed (the `23-F1`/`G1.3d` token-not-effect lesson).

**Three halves** so a red cannot be bought cheaply (prompt §4):
1. **Dedup preserved** — the twins still collapse to ONE corpus chunk (distinct `Chunk.ID` count == 1). Buying
   recovery by disabling dedup — which *nothing else catches*, since invariant (c) is measured-not-gated —
   reds this. **Green at HEAD.**
2. **Recovery** — BOTH source filenames recoverable from the surviving chunk's provenance (`24L24-F1`). The
   load-bearing half. **RED at HEAD.**
3. **Accuracy (anti-vacuous)** — a distinct document's chunk is attributed to itself and **not** to the twins.
   A smear-all fix that stamps every filename onto every chunk would pass half 2 for the wrong reason; this
   reds it. **Green at HEAD.**

## The result — verbatim

```
$ go test -tags 'gate livegate' -count=1 -run TestG24f ./gates/L2.4/ -v
=== RUN   TestG24f_EveryContributingSourceRecoverable
    g24f_provenance_survives_dedup_test.go:134: G24f FAILED: source document "twin-b.txt" contributed the
        deduped chunk but is NOT recoverable from the store — provenance across the surviving chunk was:
        [twin-a.txt]
--- FAIL: TestG24f_EveryContributingSourceRecoverable (0.45s)
=== RUN   TestG24f_ProvenanceStaysAccurate
--- PASS: TestG24f_ProvenanceStaysAccurate (0.16s)
FAIL	superconductor/gates/L2.4	1.108s
```

**RED at HEAD, for the right reason.** The run reached half 2 (so half 1 passed — dedup *is* collapsing the
twins to one chunk on the real pipeline), and failed because the surviving chunk carries only `twin-a.txt`;
`twin-b.txt` is discarded. Half 3 is GREEN, so the red is **not vacuous**. Plain `-tags gate` still `ok`
(the livegate tests don't build there; the `live_only` anchor skips) — `just gates` is unaffected.

**This is the mechanical answer to my own standing shaped-to-code objection.** The four prior passes rightly
declined to *voluntarily* late-author the forgone (a)/(c)/(d)/(e) — a gate written green against existing code
learns the code's shape. `g24f` is different in the one way that matters: it **fails** the current
implementation. A gate shaped to the code cannot be red against it (`docs/03` §4). The audit anticipated this
exact objection and answered it the same way; I confirmed it by execution rather than accepting it on its word.

## No `--apply-all` now — and why that is correct

The mutant pass is a §3 acceptance step against a **green** gate. `g24f` is RED at HEAD because the fix does not
exist — there is nothing yet to mutate away. Writing a mutant now would be theatre. **Owed at acceptance:**
when the builder makes `chunk↔provenance` many-to-many (dedup collapses `corpus_chunk` while *accumulating*
provenance) and `g24f` greens, the acceptance pass writes `g24f-*` mutants — e.g. revert the accumulation so
the discard returns → RED. Recorded in the CONTRACT change log and `g24f`'s header so a deferred mutant and a
forgotten one do not look alike. This is exactly `g24b`'s own lifecycle.

## Builder `## HOLES`

None outstanding for this row — `24L24-F1` is an audit finding, not a builder handback, and the newest builder
report (`473cbac`, frontier-DRY) raised no hole bearing on it. The builder's standing position that late
authoring the forgone (a)/(c)/(d)/(e) is shaped-to-code disease **is right and is honoured**: I did not author
them. `g24f` is not one of them — it is a tracked, measured, RED-at-HEAD reviewer-lane finding.

## Not foreclosed / left for others

- **`24L24-F2` (HELD · OPERATOR)** — provenance-field richness. `g24f` does not depend on it: a bare filename
  remaining a *substring* of provenance survives any locator/ingest-identity F2 later mandates. No foreclosure.
- **BUILDER** now owns the fix (`24L24-F1` body): many-to-many chunk↔provenance, dedup accumulates.
- I did **not** edit `OPEN-FINDINGS.md` (Dave sets `Status`). The work is done; the row stays `OPEN` until he
  moves it.

## My own errors

None caught this pass. Watch at acceptance: the half-1 `distinct Chunk.ID == 1` assertion presumes a correct
fix keeps one `corpus_chunk` row per collapsed chunk (which is precisely the finding's stated shape — *"dedup
collapses `corpus_chunk`"*). If a future fix legitimately assigned the twins distinct chunk IDs, half 1 would
red a correct impl — the acceptance pass must re-read half 1 against the actual fix before certifying, not
assume it.
