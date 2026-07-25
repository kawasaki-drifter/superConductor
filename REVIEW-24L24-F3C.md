# REVIEW — 24L24-F3C: per-source locator gate `g24h`, authored gate-first, RED at HEAD

**HEAD at start:** `a4fb13d` (prover out-of-loop pass round 2). Tree clean (prover rounds only appended
`AUDIT-*`/`OPEN-FINDINGS`/memory). **Phase:** a live `OPEN · REVIEWER`-lane finding is frontier work
(`docs/03` §1; `OPEN-FINDINGS` rules) — I gated it exactly like a next unit.

## Which finding, and why this one

`OPEN-FINDINGS` REVIEWER-lane rows, triaged:

- **24L24-F3B** — my memory + prover pass 7 record it FIXED at `5fb2afb` (g24g rune-sliced + multibyte fixture,
  8/8 RED). Discharged; awaits Dave's Status flip. Not re-done.
- **24TRIP-P1** — tripwire target built + wired (`a5e08f7`/`90ce5f9`); `just tripwire` GREEN this pass.
  Discharged; awaits Status.
- **24REC-P1** — the DDL/at-rest half is an **operator fork** tied to unbuilt L2.3; the DML half is already
  gated (`G2.2g`). Not touched — gating the seq-continuity arm would foreclose the operator's (a)/(b) choice.
- **24L24-F3C** — NEW, prover-appended at `5fb2afb`, unaddressed. **This is the live reviewer work.**

## What I did — gate added, fixture built, RED-at-HEAD verified

**Gate `gates/L2.4/g24h_per_source_locator_test.go`** (`//go:build gate && livegate`), invariant (h), and
frozen surface **CONTRACT §6b**. **No mutant** (the fix does not exist — one is owed at acceptance, the
`g24f`/`g24g` lifecycle).

**The property (from `docs/02` L2.4 + the already-accepted `24L24-F1` many-to-many principle, WITHOUT reading
`ingestion/*.py` or the prover's probe):** a deduped chunk that names N sources carries a **per-source**
locator — slicing **each** named source at **its** stored span recovers the chunk's exact text. A single scalar
span shared across N sources mis-cites every source but the first.

**Frozen surface (I own the contract, `docs/03` §4) — additive, so `g24f`/`g24g` stay frozen:**
```go
type Chunk struct { …; Locator Locator; …; Sources []SourceRef }   // Sources is NEW
type SourceRef struct { DocID string; Locator Locator }            // per-source character-offset span
```

**Fixture `gates/L2.4/fixtures/multisource/`** — `a-early.txt` (shared paragraph at char offset 48),
`b-late.txt` (a dense multibyte preamble pushes the byte-identical shared paragraph to char offset 247 /
**byte** offset 449 — divergence 202), `solo.txt` (distinct, anti-vacuous).

**Both halves + anti-vacuous:**
- HALF 1 (dedup preserved, green@HEAD) — the byte-identical paragraph collapses to ONE chunk naming both
  sources; a disable-dedup dodge reds here.
- HALF 2 (per-source recovery, LOAD-BEARING, RED@HEAD) — for each of `{a-early.txt, b-late.txt}` the chunk's
  `SourceRef` rune-slices to the chunk text in THAT source. Includes the `24L24-F3B` char/byte divergence guard
  on the late doc.
- ANTI-VACUOUS — the solo chunk carries only its own `SourceRef`, recovering, and is NOT cross-attributed
  (catches a smear-every-source "fix").

**Fixture validated by EFFECT on the box before authoring** (Ollama + nomic present; the sanctioned
store-observation discipline, not reading the pipeline source). Real `scripts/ingest.sh` over `multisource/`:
```
provenance="a-early.txt | b-late.txt"   doc_id=a-early.txt   loc=[48,238]   (ONE chunk, dedup ok)
a-early.txt[48:238]  = "SHAREDANCHORX7Q2 this identical paragraph…"   ✓ recovers
b-late.txt [48:238]  = "节偏移明显不同。你好世界，🚀🚀🚀 émigré café…"        ✗ preamble junk (real SP at char 247)
```
The mis-cite reproduced — the RED is for the real defect, not merely compile drift (the "gate mints its own
agreeing inputs" trap, `docs/06` §0).

**RED-at-HEAD verified by execution:**
```
$ go test -tags 'gate livegate' -run TestG24h ./gates/L2.4/
gates/L2.4/g24h_per_source_locator_test.go:203:21: undefined: knowledge.SourceRef
… c.Sources undefined (type knowledge.Chunk has no field or method Sources)
FAIL	superconductor/gates/L2.4 [build failed]
```
Signature drift IS red (`gates/README.md`; `docs/03` §4) — a gate that fails to compile against HEAD cannot
have learned HEAD's shape. `-tags gate` (the `just gates` path) EXCLUDES this livegate file: `go build`/`go vet`
`-tags gate ./gates/L2.4/` exit 0, `just tripwire` GREEN — the deterministic frontier is unaffected (the
transient-coupling mechanism CONTRACT §6a already documents).

## The operator fork — engaged without foreclosing it (`24L24-F3C` arm (b))

`g24h` enforces **arm (a)** — every provenance source carries a recovering locator — because that is the
consistent extension of the **frozen, already-accepted** `24L24-F1` many-to-many decision, and a gate that
compels it is exactly what stops the builder resolving F3C by the cheapest green (silently dropping the extra
sources' locators). **Arm (b)** — declare the locator authoritatively scoped to `DocID` alone, the other
sources name-only — is a *retreat* from many-to-many that requires **Dave to amend `docs/02` L2.4** (the loop
writes no `docs/`); if he chooses it, `g24h` is re-authored against the amended doc with a recorded reason. Arm
(a) is the loop-actionable default; arm (b) is preserved as an operator escape hatch (CONTRACT §6b). This is
the `24REC-P1` "the loop must not pick an operator fork by cheapest-green" discipline — applied by gating the
arm the accepted principle already implies, not the arm that walks it back.

## The builder's HOLES — F3C did not arise from a builder HOLE

The 24L24-F3 build's `REPORT` recorded 4 HOLES; the relevant one — *"dedup-locator single-source"* — is
**exactly** what the prover measured into F3C. So this pass **resolves that recorded HOLE**: the builder
flagged that the locator was single-source under dedup; this gate makes that a RED driver rather than an
un-compelled note. The other three HOLES (char-vs-byte — closed by `24L24-F3B`; loc_page=0 sentinel — LIVE/OCR;
whole-second timestamp — within g24g's window tolerance) are unaffected.

## What the prover was right about

The prover (pass 7, `5fb2afb`) was right, and by execution: provenance went many-to-many at `24L24-F1` but the
locator stayed a single scalar span, so a deduped chunk cites the wrong place in every source but the first —
`docs/00` §2's "cited to the source" false for all but the first. I reproduced the exact mis-cite on the box
before writing a line of the gate. That channel is load-bearing; it caught a data-model defect (the wrong
offset is gone *at rest*, not merely a consumer bug) that `g24g`'s single-document fixture cannot see by
construction (`provenanceFixtureDir` returns one dir; its own comment: "One document, so every chunk maps to
it").

## My own errors / honest edges

- **The gate is not LIVE-certified green here** — only RED-at-HEAD is proven (the fix is unbuilt; the positive
  half cannot green until the builder adds per-source locators). This is the correct gate-first state, but it
  means the final proof (each source's span rune-slices to the chunk text) waits for acceptance on the box,
  where the `g24h-*` mutants are also owed.
- **Fixture dedup rests on the pipeline chunking the shared paragraph identically in both docs** — I confirmed
  it does on this box (ONE chunk), matching the prover's measurement, but it is a property of the chunker, not
  a guarantee. If a future chunker change breaks it, HALF 1 reds loudly (>1 chunk) rather than passing
  vacuously — the failure is visible, not silent.

## Result

- `gates/L2.4/g24h_per_source_locator_test.go` — added, RED at HEAD (signature drift), verified by execution.
- `gates/L2.4/CONTRACT.md` — invariant (h), frozen surface §6b, change-log row; arm (b) recorded not foreclosed.
- `gates/L2.4/fixtures/multisource/{a-early,b-late,solo}.txt` — added, validated by effect on the box.
- No product code. No mutant (owed at acceptance). `just gates` unaffected under `-tags gate`; the two
  `just gates` FAILs are pre-existing (A03 ledger RED @ `docs/04` #11/#12; `wire` boot-external flake, `ok` in
  isolation).

**Next:** BUILDER adds `Chunk.Sources []SourceRef` and populates each source's own character offset → `g24h`
greens; then reviewer ACCEPTANCE owes `g24h-*` mutants. **OR** Dave chooses arm (b) and amends `docs/02` L2.4.
