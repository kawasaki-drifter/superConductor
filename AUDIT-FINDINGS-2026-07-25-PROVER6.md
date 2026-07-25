# PROVER pass 6 — HEAD 15b2961 (2026-07-25)

Out-of-loop falsifier (`PROMPT-PROVE.md`). Toolchain: Go 1.26.4 + Ollama UP (nomic-embed-text resident) —
verdicts **RUN, not READ**; the full ingestion pipeline was executed on the box.

Delta since prover pass 5 (`aa0d5ad`) = 4 commits. One **new accepted product unit**: **24L24-F3 (`g24g`)** —
locator + ingest identity (`472be32` landed docs/02 L2.4, `420b7c9` gated, `f9605fc` built, `15b2961` reported
GREEN). §1 falsification target.

---

## P-1 (24L24-F3 / `g24g` / `ingestion` / `services/knowledge`) — MED

**The locator is a CHARACTER offset but the gate — and any byte-oriented consumer — reads it as a BYTE
offset; on any UTF-8 document with non-ASCII before a chunk, the stored locator points at the WRONG text, and
the gate greens only because its fixture is (almost) ASCII.**

### Where
- `ingestion/ingest.py:87` — `start = text.index(stripped, cursor)` returns a **character** offset (Python
  `str`), stored verbatim as `loc_start`/`loc_end` (`ingest.py:153-154`). Spec-correct: docs/02 L2.4 and
  `gates/L2.4/CONTRACT.md §6a:144` both say **"character-offset span … for TEXT"**.
- `gates/L2.4/g24g_locator_and_ingest_identity_test.go:179` — the gate's anti-vacuous half slices the **raw
  source bytes**: `bytes.Contains(src[loc.Start:loc.End], []byte(locatorMarker))`, where
  `src, _ = os.ReadFile(...)` (`:147`). It uses `bytes.Index` for the marker position (`:151`) — a **byte**
  offset — and compares it to the stored **char** offsets (`:171`). The comment at `:177-178` claims this
  "guards char-vs-byte confusion." It does the opposite: it bakes in the byte interpretation.
- `gates/L2.4/fixtures/provenance/located.txt` — the committed fixture is essentially ASCII (one em-dash at
  char 17), so char-offset ≈ byte-offset and the gap is invisible.

### Property claimed
`docs/02` L2.4 / CONTRACT §6a / `g24g` header: *"the locator's character-offset span points inside its
source (brackets the chunk's real text region, not merely names the document); enough to cite INSIDE a
source"* — the field that makes `docs/00` §2's *"cited to the source"* / *"cite INSIDE a source"* TRUE for a
report line.

### Effect measured (on the box, real pipeline via `scripts/ingest.sh`, read via `knowledge.Retrieve`)
A realistic multilingual operational document (`utf8doc.txt`: emoji 🔐📦🗄📄, CJK 交接/验证/文档, curly quotes,
em-dash, accents éèü before the marker), marker placed at its chunk's real end:

```
marker CHAR offset: 335   BYTE offset: 370   divergence: 35
STORED locator [Start=230 End=351 Page=0]   len(src bytes)=387
  byte-slice src[230:351] contains marker?  false
  byte-slice tail:  "...document appears at the end of this para"
  chunk text really ends with:  "...paragraph, right here: LOCATORPROBE8H4K"
```

The stored char-span `[230,351)`, byte-sliced from the real source, is shifted **35 bytes early** (exactly the
multibyte divergence) and **drops the marker entirely** — it recovers `"...end of this para"` instead of the
chunk's true tail. The gate's own assertion `bytes.Contains(src[loc.Start:loc.End], marker)` is **FALSE** on
this legitimate document → **`g24g` would RED on a well-formed multilingual corpus.** Yet on the committed
fixture the real gate is **GREEN** (`go test -tags 'gate livegate' -run TestG24g` → `ok`, exit 0): the single
em-dash yields a 2-byte divergence and the marker sits centered in a large chunk with slack, so the byte-window
still happens to contain it.

Systematic bias: char-offset ≤ byte-offset always (multibyte chars only add bytes), so **every chunk after the
first non-ASCII character in a document is byte-misaligned — shifted early and truncated at the tail — the
misalignment growing with each additional multibyte char.** A consumer could also slice mid-multibyte-char and
get invalid UTF-8 (didn't fire in this probe; the boundaries fell cleanly).

### Two defects, one root
1. **The gate observes a proxy, not the property.** It validates a *character* offset by *byte* slicing. On
   an ASCII-ish fixture the two units are indistinguishable, so the gate passes for the wrong reason and cannot
   discriminate a correct char-locator from a byte-locator from a broken one. It is fixture-locked to ASCII.
2. **Latent consumer hazard (the field-level defect — `24SEC-1` shape).** Storage is char-offset
   (spec-correct). The ONLY code that reads a locator and slices a source today is the gate, and it treats the
   value as a byte offset — the natural Go idiom. **L2.5 retrieval / citation assembly (`docs/02` L2.5) is
   unbuilt — one feature away.** If that consumer byte-slices (as the gate models), every citation into a
   document containing any non-ASCII before the cited span points at the **wrong text**, silently violating
   `docs/00` §2's *"cited to the source."*

### Why the gate and its (owed) mutant both miss it (`docs/06` §0 structural reason)
The gate **constructs its own input** — a hand-authored fixture — and that fixture is (essentially) ASCII, so
char-offset and byte-offset collapse to the same integer in the observation. The mutants named as owed at
acceptance (`g24g:56-58`: "write locator `(0,len(doc))`" / "hardcode a constant ingest-id") all orbit the same
ASCII fixture and vary the *span* or the *id* — **none varies the char/byte relationship**, because the
author's mental model treats the offset as "an integer into the source" without asking its *units*. The blind
spot is the **units of the offset**, which neither the gate nor any shape-preserving mutant over the same
fixture can see. This is the exact `23STORE-F4` shape one tier over: gate mints its own inputs, gate agrees
with impl, both share an assumption production/consumers will not.

### Reachability / blast radius
- **Now:** latent — no byte-consumer of `Locator` exists (L2.5 unbuilt), so nothing mis-cites *today*, and the
  stored value is internally consistent as a char offset.
- **One feature away:** the field appliance's corpus is real-world operational documents — precisely the ones
  that carry emoji, curly quotes, em-dashes, accents, CJK. The moment L2.5 slices a source by this locator to
  build a citation snippet (its purpose), the mis-alignment is live for every such document. Graded like
  `24SEC-1`: a correctness hole latched behind an unbuilt consumer, in the field's most common input shape.
- Not a tripwire regression (no seal/net/launder/append-only/traversal property crosses here).

### Shape of the fix — a PROPERTY for the reviewer to gate, not code
The unit (char vs byte) must be **pinned and observed consistently across the seam** L2.4-stores → L2.5-consumes:
- docs/02 L2.4 already says **character** offset, so **storage is right and the GATE is wrong.** Re-author
  `g24g` to slice in the **same decoded unit it stores** — index the marker by *rune* offset and slice the
  source as a decoded string (`[]rune`/`utf8`), not raw bytes — so a byte-offset regression in ingestion REDS
  and a correct char-offset GREENS. Add a fixture (or extend one) with **multibyte characters before the
  marker and the marker near a chunk boundary**, so the char/byte divergence is actually exercised — an ASCII
  fixture cannot observe this property, by construction.
- Downstream (BUILDER/OPERATOR, when L2.5 lands): the citation consumer MUST treat `Locator.Start/End` as
  **character** offsets into the decoded source, never byte offsets — or the project decides bytes are the wire
  unit and ingestion + gate + consumer all switch together. Either way the seam must agree; today it silently
  does not. This is the recurring **seam-gate hole** (owned by neither unit) behind `23L12-F1` / `23STORE-F1` /
  `23STORE-F4` / `24L24-F1`.

### Cleared this pass (recorded so the next prover does not re-run blind)
- **Ingest identity** (`IngestID`/`IngestTime`) — probed the anti-vacuous half by execution: two real runs over
  the same corpus produced **different** uuid4 ids and in-window RFC3339 stamps. No constant, no laundering.
  Solid. (Noted holes from the build report — whole-second timestamp granularity, `loc_page=0` sentinel — are
  cosmetic, not falsifiable defects.)
- **Locator degenerate/smear cases** — the positive + `End<=len` + `Start<End` halves are honest; the *only*
  gap is the char/byte unit above.
- **Fail-closed / dedup provenance accumulation** (`g24f` territory) — unchanged by this build; not re-probed.

---

## Tripwire sweep (§3) — every pass, by execution

| Tripwire | Gate | This pass |
|---|---|---|
| no-unauthenticated-file-read | STORE `TestGStoreI` | **GREEN** |
| record-append-only (surface) | L2.2 `TestG22a` | **GREEN** |
| record-append-only (EFFECT/DML) | L2.2 `TestG22g` | **GREEN**; tooth re-proven — `g22g-drop-triggers` mutant → RED, revert → GREEN |
| provenance-never-launders (computed) | L1.2 `TestG12g` | **GREEN** |
| sandbox-denies-network | L1.2 `TestG12a` (LIVE) | **unreachable-by-prover** |
| provenance-never-launders (tier swap) | L1.3 `TestG13e` (LIVE) | **unreachable-by-prover** |
| seal-fails-closed | L2.3 (UNBUILT) | **unreachable-by-prover — NEVER genuinely proven, all 6 prover passes** |

`-tags gate` gate-tree compile: exit 0. `just tripwire`: exit 0.

**24REC-P1 DDL/at-rest hole — re-measured UNCHANGED/OPEN.** `store.go` changed since `aa0d5ad` (34+/4-) but the
diff is **purely additive** — the corpus_chunk locator/ingest columns + Retrieve SELECT; the `record`
append-only triggers (`record_no_delete`, `BEFORE UPDATE/DELETE`) are **byte-identical**. DML still refused;
`DROP TRIGGER`/`DROP TABLE` still destroy the trail silently (`Open` recreates empty = wiped==cold); G2.2g
never attempts DDL. At-rest half still rests on the UNBUILT L2.3 seal. Stands, awaiting Dave (arm fork owed).

## §4b intent — self-check first, then the unit
Re-read `docs/00` §2 from file. My compressed summary (*locator exists so a citation can point INSIDE a
source, making "cited to the source" true*) **matches** the file — no prover self-drift. The 24L24-F3 unit's
justification reaches a `docs/00` invariant **directly** (§2 "cite INSIDE a source" → docs/02 L2.4 amendment →
locator field) — legitimate elaboration, **not drift**. P-1 in fact *reinforces* intent: the field was added to
make that invariant true and, as built, does not make it true for UTF-8 documents. No drift candidate this pass.

## Probe classes run this pass
seam-unit-mismatch (char vs byte across L2.4-store→consumer); property-not-code fixture (hostile UTF-8 vs the
owner's ASCII fixture); real-pipeline effect read-back via the store's own `Retrieve`; anti-vacuous re-probe of
ingest identity (two-run id divergence + timestamp window); tripwire teeth re-execution (g22g mutant); at-rest
DDL re-measure (24REC-P1); §4b intent re-derivation from frozen `docs/00`.

## Verdict
**One new OPEN finding: P-1 (24L24-F3 locator char/byte unit mismatch, MED, REVIEWER lane).** 24REC-P1 +
24DONE-P1 stand from prior passes, awaiting Dave. The loop is NOT a fixed point at `15b2961` — a newly accepted
unit carries a measured latent defect.
