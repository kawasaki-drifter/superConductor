# REPORT — 24L24-F1 (BUILDER lane): provenance survives dedup

HEAD `3f9f314`. Builder pass. The reviewer authored `gates/L2.4/g24f` (LIVE) RED-at-HEAD and live-verified it,
discharging the REVIEWER lane (`REVIEW-24L24-F1.md`, `REVIEW-24L24-F1-live-verified.md`, HEAD `a89081f`);
"builder is up." This pass owns and greens the **fix**.

## What I built

**One change: `ingestion/ingest.py` — dedup now accumulates provenance instead of discarding a source.**

The defect (measured HIGH, reproduced RED at HEAD before touching anything): the dedup loop `continue`d on a
content-hash hit, dropping the duplicate chunk *whole*. Byte-identical `twin-a.txt`/`twin-b.txt` collapsed to
one chunk carrying only `twin-a.txt`; `twin-b.txt` vanished from the store — an operator asking which documents
assert a fact gets one when two did (docs/00 citations-trace-to-source; 24L24-F1).

The fix, to the named remediation and inside the frozen seam:
- Track the surviving chunk by content hash (`by_hash: dict[str,int]` → index into `rows`), replacing the old
  `seen: set`.
- On a dedup hit, **merge** the contributing document's provenance onto the surviving chunk via a new
  `_merge_provenance` (` | `-delimited between distinct sources, order-preserving, no duplicate source; the
  within-source `base · decl` fold keeps its ` · `). The frozen `ChunkRow` is a frozen dataclass, so this uses
  `dataclasses.replace`.
- **No schema change.** `provenance TEXT NOT NULL` is owned by `services/knowledge/store.go` and replicated in
  `corpus.py`; g24f is explicitly blind to delimited-string vs many-to-many (its header). A real join table
  would drag in L2.5's Go store and the frozen `Chunk` struct — out of scope and unnecessary to green the
  invariant. dedup still collapses `corpus_chunk` to ONE row per content (half 1 stays green).

Nothing else touched: `git status` shows only `ingestion/ingest.py` (+ `TODO-24L24-F1.md`). No product `.go`
drift; the injection-tag seam (g24b) is unchanged.

## Gates' state

- **`g24f` — GREEN live, both halves.** `TestG24f_EveryContributingSourceRecoverable` (dedup-preserved + both
  sources recoverable) PASS; `TestG24f_ProvenanceStaysAccurate` (anti-vacuous: solo attributed only to itself,
  not smeared onto the twins) PASS. The gate was RED-at-HEAD for the recovery half before the fix and GREEN
  after — proven to bite, not trusted.
- **`g24b` — GREEN live, no regression** (injection-tag seam, mutant-certified 3/3 at `4490e0a`; that impl is
  unchanged by this fix).
- **`just gates` unaffected** — plain `-tags gate` still `ok` (livegate tests don't build there; the
  `live_only` anchor skips).

## Exact commands I ran

```
# RED at HEAD, reproduced before the fix:
go test -tags 'gate livegate' -run TestG24f -count=1 ./gates/L2.4/
  → --- FAIL: TestG24f_EveryContributingSourceRecoverable  (provenance was [twin-a.txt]; twin-b discarded)

# after the fix — both L2.4 livegates:
go test -tags 'gate livegate' -run 'TestG24f|TestG24b' -count=1 -v ./gates/L2.4/
  → PASS (TestG24b_InjectionTagTravels, TestG24b_CleanTextNotFlagged,
          TestG24f_EveryContributingSourceRecoverable, TestG24f_ProvenanceStaysAccurate) — ok

# just gates unaffected:
go test -tags gate -count=1 ./gates/L2.4/            → ok
```

Box: `nomic-embed-text` resident (localhost:11434), so the LIVE gate ran the real `scripts/ingest.sh` →
`python3 -m ingestion.ingest` over `gates/L2.4/fixtures/dedup` and read back through `knowledge.Retrieve` — the
effect on the real store, not the pipeline's internals.

## HOLES

- **`doc_id` stays the first contributor's.** `corpus_chunk.doc_id` is a single-value column; on dedup the
  surviving row keeps `twin-a.txt`'s `doc_id` while provenance accumulates both. This is correct for the
  finding as written — g24f binds *provenance* recovery (the citable-source field), and provenance is the
  many-to-many field. If a later finding wants every contributing `doc_id` recoverable too, that is a schema
  change (a new column or join table, owned by L2.5's Go store) and a fresh reviewer-lane row — not silently
  routed into this fix.
- **Cross-document dedup accumulates; within-document repeats do not double-count.** `_merge_provenance` skips
  a source already present, so a document with a repeated paragraph (or a re-ingest of the same file) does not
  inflate provenance. Not gated by g24f (its fixture has no repeated paragraph within one doc); asserted here
  as the intended behaviour so the reviewer's mutant pass can target it if it wants a `g24f-*` variant.
- **Delimiter choice is representational, not gated.** g24f is blind to it (substring). I chose ` | ` so
  distinct sources stay visually separable from the within-source ` · ` fold; nothing downstream parses
  provenance structure today (it surfaces verbatim as `Chunk.Provenance`). If a later consumer wants
  structured multi-source citations, that consumer defines the format — this fix does not freeze one beyond
  "each source is a substring."

## On GATES.md / CONTRACT.md

Nothing wrong. The contract's change-log entry for `g24f` (the RED-at-HEAD discriminator vs shaped-to-code
late-authoring) is exactly right, and the gate's three-halves design is sound. One note for the acceptance
mutant pass (the reviewer already flagged it in `REVIEW-24L24-F1.md` "My own errors"): half 1's
`distinct Chunk.ID == 1` presumes the correct fix keeps one `corpus_chunk` row per collapsed content — which is
what this fix does (dedup still collapses to one row; only provenance accumulates). Re-read half 1 against this
actual fix before certifying, as the reviewer noted.

## Owed at acceptance (reviewer)

The `g24f-*` mutant, now authorable — the fix exists to mutate away. The natural mutant: revert the provenance
accumulation (restore the bare `continue` on a dedup hit) → the discard returns → g24f RED. A second could
mutate `_merge_provenance` to smear (append unconditionally / attribute foreign sources) → the anti-vacuous
half 3 RED. I did **not** author it (a mutant against my own fix is shaped-to-code) and did **not** edit
`OPEN-FINDINGS.md` — the row stays OPEN·BUILDER until Dave moves it after the reviewer's mutant pass.
