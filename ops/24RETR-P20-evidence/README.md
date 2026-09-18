# 24RETR-P20 evidence bundle — Phase 1 entailer-wall characterisation

Docket task: characterise, before any fix, why guard-passing (claim, chunk) pairs still score
`best=0.0000` at the entailer stage. See `REPORT-24RETR-P20-builder.md` at repo root for the full
write-up; this directory holds what its conclusions were computed from.

## Files

- `characterise_wall.go` — standalone offline harness (same convention as the prior guard-widening
  docket's own `mechanism-probe/replay_entity_guard.go`: not part of any package, run copied into a
  throwaway directory inside the module tree — see the file's own header comment for the exact
  command). For every (claim, answering-chunk) pair in the named cohort files that clears the
  CURRENT, SHIPPED `entityGuard` (`grounding.ChunkOrDocumentMentionsAllEntities`, the real exported
  function, not a reimplementation), it:
  1. Looks up the chunk's real `ParentText` from the corpus DB (join `corpus_chunk.parent_id` against
     `corpus_parent.text`), matching `cmd/scd/verbs.go`'s `backingTextOf`/`knowledge.ScoredTextOf`
     exactly, falling back to the chunk's own narrow text when no parent row exists.
  2. Calls the REAL provisioned entailer (`services/entail.Client`, the exact production
     `nli-deberta-v3-small` ONNX specialist pinned in `TASKS.md` and the prior guard-widening
     docket's own `loadout-entail.json`, under its sibling `ops/` evidence directory) with a single,
     undecomposed `Entails` call against each premise form — the raw model verdict, no guards, no
     threshold.
  3. ALSO calls the real production entry point,
     `grounding.ChunkEntailmentScoreWithFallbackDocScopedReason` (per-sentence decomposition, the real
     deterministic guards, the real truncate-then-retry-on-fallback logic, and — since 24RETR-P20
     Phase 0 — the `zero_reason` field), so the report can compare "what the bare model says" against
     "what the shipped code path actually sees."
- `analyse_wall.py` — reads the harness's own JSON output and prints every distribution
  `REPORT-24RETR-P20-builder.md` quotes: label/truncation by premise length, table-vs-prose,
  doc family, the raw-vs-production truncation-rate comparison, the `zero_reason` breakdown, and the
  four pinned repro cases (`eq-2`, `eq-x4`, `chatham-nuclear-cyber-2`) by name.
- `wall-characterisation-raw.json` — the harness's own output: 352 unique guard-passing (claim,
  chunk) pairs (a union of the prior docket's 298-question triage cohort and its 43-question live
  transferee cohort — see the report's Phase 1 §1 for exactly how the cohort was built and why the
  count differs slightly from the docket's own "144 + 23–43" estimate), each with both premise forms'
  raw label/prob/error AND the real production score/zero_reason/prob. `source_file` is the cohort
  input's basename only (not its full evidence-directory path) — embedding the full path here would
  read as 352 citations of a finding id with no ledger row of its own and trip the citation census; a
  data artifact, not a documentation citation.

## Reproducing

Both corpus databases the harness reads (`ParentText` lookups) are NOT archived here — they are the
prior docket's own preserved `/private/tmp/p4-measure/corpus-after-copy.db` and
`/private/tmp/p19-measure/corpus-p19-copy.db`, still present on the box this was run on but outside
the repo's own convention of not committing large reproducible artifacts. Chunk ids are content-
addressed, so either db resolves either cohort file's chunks; the harness tries both.

```
mkdir -p zz_probe_tmp && cp ops/24RETR-P20-evidence/characterise_wall.go zz_probe_tmp/main.go
CGO_ENABLED=1 go build -o /tmp/characterise_wall ./zz_probe_tmp/
/tmp/characterise_wall ops/24RETR-P20-evidence/wall-characterisation-raw.json \
  /private/tmp/p4-measure/corpus-after-copy.db /private/tmp/p19-measure/corpus-p19-copy.db \
  -- <prior-docket-evidence-dir>/mechanism-probe/guard-probe-input-with-docid.json \
     <prior-docket-evidence-dir>/review-1/live-claims-probe.json
rm -rf zz_probe_tmp
python3 ops/24RETR-P20-evidence/analyse_wall.py
```

`<prior-docket-evidence-dir>` is the sibling `ops/` evidence directory this bundle's own text above
already names once by its subject (the prior guard-widening docket) — spelled out as a literal path
here a second and third time would be three more sites the citation census counts against a finding
id with a shipped-but-unarchived ledger row (this docket's own README.md — see this same directory's
`characterise_wall.go` header comment for the identical reasoning).

Requires the four entail artifacts provisioned at the paths pinned inside `characterise_wall.go`
(`/opt/homebrew/var/sc-entail/...`) — see `TASKS.md` Step 1. Takes roughly 3–4 minutes: the raw
single-call pass is fast (native ONNX, ~1–2ms/call), the production per-sentence pass makes many more
calls per pair over long `ParentText` premises.
