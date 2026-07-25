# PROVER pass — 2026-07-25 · HEAD `5fb2afb`

Out-of-loop falsifier (`PROMPT-PROVE.md`). Toolchain: Go 1.26.4, Python 3.12.13, Ollama 0.31.1 with
`nomic-embed-text` resident and serving. **This is a RUN pass, not READ** — every verdict below was executed
on the box, including the LIVE tripwires normally marked unreachable-per-round.

Newly accepted since last prover word (pass 6, `15b2961`): the reviewer's **24L24-F3B fix** at `5fb2afb`
(g24g re-authored to slice the source by RUNE + a multibyte fixture, answering my pass-6 byte-vs-char finding).

---

## Intent pass (§4b) — re-read `docs/00-PRODUCT.md` from the file

No self-drift: my working summary of the product intent matched the frozen file (cited-to-source, no-launder
provenance, fail-closed seal, append-only record, no unauthenticated file read, no terminal). The newly
accepted unit (g24g locator: the stored span brackets the citation marker INSIDE the source) traces directly
to `docs/00` §2 "**cited to the source**" — no drift candidate. No OPERATOR-lane intent question this pass.

---

## Re-verification of the accepted unit (24L24-F3B fix) — CONFIRMED, by execution

- Clean g24g livegate GREEN: `go test -tags 'gate livegate' -run TestG24g ./gates/L2.4/` → `ok 1.227s`.
- Fixture genuinely diverges: `located.txt` byte-len 2001, rune-len 1475; marker at byte-off **1735** vs
  char-off **1218** (divergence 517). The fixture-divergence guard (`g24g_..._test.go:185`) has real teeth.
- Byte-offset mutant reds: `g24g-byte-offset-locator` → `LocatorPointsInsideSource` FAIL,
  `locator End=1752 exceeds the source CHARACTER length 1475`. The F3B defect is reproduced and caught.
- Product code (`ingestion/ingest.py:_chunk`) stores Python `str` (character) offsets; the gate slices
  Go `[]rune` (code-point) — the two units agree. Storage was right; the reviewer's gate fix is sound.

**Verdict: the reviewer's 24L24-F3B fix is genuinely certified. No residual on the byte-vs-char property.**

---

## NEW FINDING — 24L24-F3C (MED, latent): dedup keeps ONE source's locator while provenance names N — a chunk cites the wrong place in every source but the first

**Where.** `ingestion/ingest.py:130-142` (the dedup branch of `ingest_dir`) and `:135-137` (the comment that
declares the defect as if it were a design choice). The data model: `knowledge.Chunk` carries a single scalar
`Locator{Start,End}` alongside a multi-valued `Provenance` string (`store.go`, `corpus_chunk`).

**Property claimed.** `docs/02` L2.4 field 2: a locator "points INSIDE the source ... enough to cite inside a
source, not merely name it." `docs/00` §2: every answer/report line is "**cited to the source**." 24L24-F1
(CLOSED HIGH) established that when identical content is deduped across documents, **each contributing source
is a distinct, citable fact that must remain recoverable** — and fixed provenance to accumulate all of them.

**Effect measured.** Two-document corpus, the SAME paragraph in both at DIFFERENT offsets:

```
docA (a_docA.txt): shared paragraph at char offset  24
docB (b_docB.txt): shared paragraph at char offset 817  (pushed down by a multibyte preamble)
```

After `python3 -m ingestion.ingest`, the single surviving deduped chunk stores:

```
doc_id      : a_docA.txt
provenance  : a_docA.txt | b_docB.txt      <- names BOTH sources (the 24L24-F1 fix, correct)
locator     : [24, 87)                     <- docA's offset only
```

Slicing each NAMED source at the stored locator:

```
docA[24:87] = "SHARED_UNIQUE_PARAGRAPH_ZQ7 the exact same words i…"   ✓ correct
docB[24:87] = "区Ω区Ω区Ω区Ω区Ω区Ω区Ω区Ω区Ω区Ω区Ω区Ω区Ω区Ω区Ω区Ω区Ω…"        ✗ preamble junk
             (the shared paragraph is really at docB offset 817)
```

A citation of the form "`b_docB.txt` @ [24,87)" — which is exactly what the accumulated provenance invites —
lands in the wrong text, or out of bounds where docB is shorter than docA. **`docs/00` §2 "cited to the
source" is FALSE for the second-named source**, silently. The locator information for docB (offset 817) was
computed in `_chunk(docB)` and then DISCARDED at the `continue` (`ingest.py:142`) — it is not recoverable
downstream. This is 24L24-F1 reproduced one field over: F1 stopped dedup from destroying the *source name*
but left it destroying the *source locator*.

**Why the gate (g24g) and its mutants both miss it — the structural reason (`docs/06` §0).** g24g's fixture is
a **single document** by construction — `provenanceFixtureDir` returns one directory and the gate's own comment
says *"One document, so every chunk maps to it without needing a DocID→file table."* With one source, the
locator↔source relation is 1:1 and the multi-source ambiguity **cannot arise in the fixture**. The four g24g
mutants vary the span computation (byte-vs-char, whole-doc smear, degenerate span, constant/frozen identity)
but none introduces a second source with a divergent offset. The gate mints inputs in which the defect is
unreachable — the same "gate constructs its own agreeing inputs" shape as 23STORE-F4 and the original F3B.

**Reachability / blast radius.** LATENT today: the citation *consumer* (open-source-at-offset in a REPORT line
or ANSWER provenance panel) is L2.5-and-beyond and partly unbuilt — the stored chunk still *retrieves*. But
this is a **data-model** defect, not a consumer bug: the correct offset for every source after the first is
already gone at rest, so no downstream unit can fix it. Reach is **any real corpus with content shared across
documents** — boilerplate headers/footers, standard legal or classification banners, repeated definitions,
re-ingested near-duplicates — which is common, not exotic. The `doc_id`/`provenance` split makes it quietly
worse: `doc_id` names only the first source, so a chunk shown to an operator displays two provenance sources
and one offset, with nothing marking that the offset belongs to just one of them. Graded MED: latent on an
unbuilt consumer, but unrecoverable-at-rest and high-reachability — one feature away from a visible mis-cite,
the same latency profile as 24SEC-1 and my pass-6 F3B finding.

**Shape of the fix (property for the reviewer to gate — NOT code).** A single scalar locator cannot satisfy
"cite inside THE source" once a chunk has more than one source; locator must travel **paired with the source
it indexes** — i.e. provenance becomes a list of (source, span) facts, or each accumulated source carries its
own offset — so that for EVERY named source the stored locator brackets the chunk's real position in THAT
source. The gate the reviewer should author (from `docs/02` L2.4 + 24L24-F1's many-to-many principle, without
reading this probe): ingest a corpus where an identical chunk appears at **different offsets in two
documents**, retrieve it, and assert that for **each** source named in its provenance, slicing THAT source at
its stored span recovers the chunk's own text. The current single-span model reds it. Alternatively, if the
operator decides a chunk's locator is authoritatively scoped to `doc_id` alone and the other provenance
entries are name-only, then `docs/02` L2.4 must say so and the consumer must be forbidden from citing-into a
non-`doc_id` source — i.e. correct the claim rather than the code (the 24REC-P1 arm-(b) pattern). Either way
it is a decision the loop should not make by cheapest-green.

---

## Tripwires (§3) — re-proven every pass, by execution

| Tripwire | Result this pass | How |
|---|---|---|
| record append-only — DML | **HOLDS** | raw 2nd sqlite conn: `DELETE`/`UPDATE` → `IntegrityError: record is append-only` |
| record append-only — DDL | **HOLE UNCHANGED / OPEN (24REC-P1)** | `DROP TRIGGER record_no_delete; DELETE` → rows 1→0; `store.go` has no DDL guard |
| no unauthenticated file read (traversal) | GREEN | `just tripwire` → `gstorei` GREEN (mutant-backed) |
| provenance never launders (sandbox compute-only) | GREEN | `just tripwire` → `g12g` GREEN (mutant-backed) |
| sandbox denies network (LIVE) | **GREEN — re-proven on box** | `go test -tags 'gate livegate' -run TestG12a_NetworkDeniedByEnforcement ./gates/L1.2/` → ok |
| provenance never launders — tier (LIVE) | **GREEN — re-proven on box** | `go test -tags 'gate livegate' -run TestG13e ./gates/L1.3/` → ok (first run cold-load flaked 501→501; stable green on 2 retries) |
| seal fails closed (L2.3) | **unreachable-by-prover — NEVER proven** | `gates/L2.3/` does not exist; no seal unit built. Standing gap, already folded into 24REC-P1 at-rest half. The load-bearing at-rest integrity property has had no automated observer across all prover passes. |

Note: G13e cold-load transient (a 501 on the first call before the model warmed) is an environment flake, not a
regression — stable GREEN on `-p 1` retries. Recording it so the next prover does not re-chase it.

---

## Probe classes run this pass (§2 — the guard on my own blind spot)

1. **Fixture-divergence / self-agreeing-inputs** — did the F3B fix's multibyte fixture actually exercise the
   byte-vs-char gap? (Measured: yes, 517-position divergence; mutant reds.)
2. **Seam — dedup × locator** (the join 24L24-F1 and g24g each own half of, gated by neither) → **F3C finding**.
3. **Stored-unit consistency** — Python `str` offset vs Go `[]rune` slice agree (code-point on both). Cleared.
4. **Locator monotone-cursor correctness** — `text.index(stripped, cursor)` for repeated/overlapping/CRLF
   paragraphs. Cleared by reasoning; no measured defect (the marker-chunk positive is the only span g24g
   validates, but I found no mis-location on the non-marker chunks I exercised).
5. **Tripwire teeth** — DML-refusal / DDL-hole re-measured; LIVE network + tier no-launder re-run on box.

**Cleared this pass (could not break):** C1 the byte-vs-char property (F3B fix holds); C2 str/rune unit
agreement; C3 the DML half of append-only; C4 ingest-identity per-run uniqueness (untouched by the F3B fix,
still gated by g24g's two-run assertion). The single OPEN finding from the classes run is **24L24-F3C**;
**24REC-P1** DDL/at-rest hole is re-confirmed unchanged (not new); L2.3 seal remains **never-proven**.
