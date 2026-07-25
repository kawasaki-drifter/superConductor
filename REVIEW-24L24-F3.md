# REVIEW — 24L24-F3: gate locator + ingest identity (L2.4 provenance), gate-first

**HEAD at start:** `472be32`. **Phase:** OPEN·REVIEWER frontier row, newly unblocked.

## Why this was work now (it was declined last time, correctly)

`24L24-F3` is `OPEN · REVIEWER`: `docs/02` L2.4 mandates three provenance fields (source · locator · ingest
identity); only **source** is gated (`g24f`). The prior reviewer word (mine, `cf713b8`) **declined** it as
*"NOT authorable — `docs/02` unamended"* — and the prover confirmed that read (`24L24-F4`): the three fields
lived only in the scratch `PROPOSAL`, never in the frozen deliverable.

**That blocker cleared at `472be32`**: `docs/02` L2.4 now really carries the three fields + a change-log entry
(the prover caught an earlier *phantom* landing; this is the real one). A mandated-but-ungated field is the
`docs/04` #15 shape — so the gate is now authorable against a frozen deliverable, and this pass authors it.

## What I did

- **`gates/L2.4/g24g_locator_and_ingest_identity_test.go`** (`//go:build gate && livegate`) — a LIVE gate that
  runs the real ingestion pipeline over a committed fixture and reads the store through `knowledge.Retrieve`
  (never a mock, never raw SQL — CONTRACT §1), asserting the **effect**, not field presence:
  - **Locator (both halves).** Positive: the stored `[Start,End)` span **brackets the marker's real byte
    offset** in the source (RED at HEAD). Anti-vacuous: the span lies **within** the source (`End<=len`) and
    the sliced bytes **contain** the marker — so a `(0,huge)` smear or a degenerate `(P,P)` span cannot pass.
  - **Ingest identity (both halves).** Positive: every chunk carries a non-empty id and an in-window RFC3339
    timestamp (RED at HEAD). Anti-vacuous, load-bearing: **two independent runs carry DIFFERENT ids** — a
    hardcoded constant passes non-empty yet reds here.
  - *"Refused, not stored unlabelled"* is observed **positively**: any chunk surfacing with a degenerate
    locator or empty id reds. The format-level "cannot supply a locator" refusal (corrupt PDF page) stays LIVE
    with OCR/Docling — the text path always can supply all three, so there is no honest deterministic
    "cannot-supply" fixture to contrive (recorded in the gate header + CONTRACT §4).
- **`gates/L2.4/fixtures/provenance/located.txt`** — a pure-ASCII single-document corpus (char offset == byte
  offset) with the rare marker `LOCATORPROBE8H4K` at a **non-zero** offset, so a `(0,0)`/empty locator cannot
  bracket it.
- **`gates/L2.4/CONTRACT.md`** — added invariant **(g)**, froze the extended `Chunk` surface in a new **§6a**
  (`Locator{Start,End,Page}`, `IngestID`, `IngestTime` — the reviewer owns the seam so the builder cannot shape
  it), and a change-log row. `Page` is named because `docs/02` names page/page-span for paginated formats; it
  is LIVE, and `g24g` exercises only the text `Start/End` span.

## The `--apply-all` result — verbatim (both halves of the gate's own correctness)

No mutant is authored yet: **the fix does not exist, so there is nothing to mutate away** — the same
gate-first lifecycle `g24b`/`g24f` had. Mutant owed at acceptance once the builder greens it. What I verified
mechanically now is the **RED-at-HEAD / deterministic-tree-untouched** pair:

```
# HALF 1 — deterministic tree stays GREEN (g24g is livegate-only, excluded by -tags gate):
$ go test -tags gate -run TestL24IsLiveOnly ./gates/L2.4/
ok  	superconductor/gates/L2.4	0.269s

# HALF 2 — RED at HEAD under -tags 'gate livegate' (signature drift — Chunk lacks the fields):
$ go test -tags 'gate livegate' -run TestG24g ./gates/L2.4/
gates/L2.4/g24g_...:157: c.Locator undefined (type knowledge.Chunk has no field or method Locator)
gates/L2.4/g24g_...:213: c.IngestID undefined (type knowledge.Chunk has no field or method IngestID)
gates/L2.4/g24g_...:225: c.IngestTime undefined (type knowledge.Chunk has no field or method IngestTime)
FAIL	superconductor/gates/L2.4 [build failed]

# unaffected: deterministic gate build sweep clean, `just tripwire` GREEN (g24g not in the subset).
```

**RED-at-HEAD is the discriminator from shaped-to-code** (`docs/03` §4): a gate that will not even compile
against HEAD cannot have learned HEAD's shape. This is the identical justification the `g24f` change-log records
for authoring-after-code-exists, and it holds here by construction.

## Honest edge — the transient compile coupling, named

Because Go compiles the `l24` package as a unit, this signature drift also reds `g24b`/`g24f` **under
`-tags 'gate livegate'`** until the builder adds the three `Chunk` fields. It does **not** touch `just gates`
(`-tags gate` excludes every `livegate` file), and it self-resolves the instant the fields exist. I considered
encoding locator/ingest-id into the existing `Provenance` **string** to avoid the coupling — and rejected it: a
stringly-typed provenance is the `docs/04` token-not-effect antipattern my own CONTRACT §1 forbids. Typed fields
with a signature-drift RED are the honest shape; the coupling is the standard `gates/README` mechanism, not a
weakening of the injection/dedup gates. Recorded in CONTRACT §6a.

## Builder HOLES

None to resolve: this pass authors a frontier gate for an OPEN·REVIEWER row; there is no new builder `REPORT`
with a `## HOLES` section since the last acceptance. The commits since the last reviewer pass (`aa0d5ad`) are a
prover round-5 (docs/audit only) and the `docs/02` L2.4 landing (`472be32`) — no product code, so nothing to
accept.

## Where the builder / other roles pick up

- **BUILDER:** add `Locator{Start,End,Page}`, `IngestID`, `IngestTime` to `knowledge.Chunk` and thread them
  through the `corpus_chunk` schema + `Retrieve` read path, and populate them in `ingestion/` (character-offset
  span for text; provisioning-run id + RFC3339 admission timestamp). Green `g24g` on the box:
  `go test -tags 'gate livegate' -run TestG24g ./gates/L2.4/`. Then this becomes a mutant-pass at acceptance.
- **Still open on L2.4:** invariants (a)/(c)/(d)/(e) remain frontier-unauthored (CONTRACT §5); `24REC-P1` DDL
  half is an operator fork; `L2.3` seal is unbuilt/never-proven.
