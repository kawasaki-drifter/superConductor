# `gates/worthalook-resolve` — R3-1's WIRE half: worth-a-look rows resolve to a document

*Reviewer-authored FIRST against `OPEN-FINDINGS.md` row `R3-1` and `TODO-L5.7-shell.md` ROUND 3,
**without reading any change to `cmd/scd/worthalook.go`** — R3-1's wire half is not built yet (the
ROUND 3 checklist item is unticked). `gates/L5.7` and `gates/worthalook` are both ALREADY ACCEPTED and
FROZEN (`REVIEW-r177-accept-L5.7-unified-shell-floor.md`); this is a NEW property found live by the
operator after acceptance, so it gets its OWN unit rather than reopening either frozen CONTRACT — the
same precedent `gates/ask-dispatch` set for `H-L57-2`.*

## 0. What R3-1 is, and what this unit owns

Operator, dogfooding the shipped shell: *"if I click on Worth a Look it takes me to the Library surface
not an individual document — I want the actual doc to open up."* Root cause, confirmed against the
shipped code, is TWO defects (`OPEN-FINDINGS.md` `R3-1`):

- **(a) WIRE (this unit):** `GET /v1/worthalook`'s `walRow` (`cmd/scd/worthalook.go`) carries only
  `id/kind/class/why` — no field that names the document the surfaced record is about. The UI has
  nothing honest to resolve against.
- **(b) UI (client-only, HOLE — see §3):** `AskView.openInLibrary` falls back to `open(doc: "")`
  (Library, unfiltered) on any resolution miss. Cannot be observed by a Go exam (`gates/L5.7/CONTRACT.md`
  §0's "a Go exam cannot run SwiftUI" applies identically here) — LIVE obligation on the builder,
  verified by the operator's next dogfood pass.

This unit gates (a) only. It does not re-gate `gates/worthalook`'s own properties (pull-only,
determinism, `why`, top-K — untouched) or `gates/L5.7`'s G-L57-c/d (citation↔library resolution,
citation↔worth-a-look structural disjointness — untouched, and see §2's compatibility note).

## 1. The property

A worth-a-look row's underlying record is one append-only-record `envelope.Envelope` (Answer, Report, or
Computation kind — `services/agent/salience.Rank` ranks the generic record, `gates/worthalook`'s own
scope note). An Answer/Report envelope's `Body` is `[]grounding.Claim`, each claim's `Citations` a list
of **chunk ids** the claim survived grounding on (`services/agent/answer.go`, `report.go`) — the same
citation shape `cmd/scd/verbs.go`'s `citationInfoByChunkID` already resolves to a `doc_id` at ask-time,
just never persisted or re-resolved for a later `/v1/worthalook` read. A Computation envelope's `Body` is
raw output bytes — no citations exist to resolve, ever.

**The property:** `/v1/worthalook` names, per row, the document (if any) its record is actually about —
never a guess, never invented, never left for the client to reverse-engineer from an id it cannot look
up.

- **RESOLVES (the positive half):** when the record's claims carry at least one surviving citation, the
  row's `doc_id` is that citation's resolved document id, and that id appears as a `doc_id` in the SAME
  session's `GET /v1/library` response — i.e. it is a real, openable document, not a fabricated string
  that merely looks like one.
- **HONEST ABSENCE (the half a resolver that always fabricates would fail):** when the record's claims
  carry NO surviving citation (an ungrounded answer, a refused answer, or a Computation record — none of
  these have anything to point at), the row's `doc_id` is absent or empty. Never a stale, wrong, or
  first-available document id standing in for "I don't actually know."

## 2. The gate

### `//go:build livegate` — `g_walr_resolve_test.go`

*Same tier as `gates/L5.7`'s ask-seam gates and for the identical reason (CONTRACT.md there, §2): this
needs a REAL grounded record entry — a fixture blob cannot exercise a citation that genuinely resolves
against the sealed store, and the honest-absence arm needs a REAL ungrounded answer, not a synthesised
one.*

**RUN at authoring time against the real, provisioned stack (real Ollama, `gpt-oss:20b`, the committed
`gates/L1.3/fixtures/grounding-corpus`), before any fix exists: G-WALR-a FAILED (RED, confirming the real
gap — `/v1/worthalook`'s row for the grounded, cited answer carried no `doc_id`); G-WALR-b PASSED
(vacuously honest today: no `doc_id` field exists yet at all, so "never fabricated" trivially holds — it
stays in the exam as the regression tripwire against the wrong fix, exactly as `gates/L5.7`'s own
already-solid floor gates passed at its authoring time while only its one genuine gap, G-L57-e, was red).**

*Harness note, discovered running this: the record is never JUST this test's own ask.
`scripts/run.sh`'s step 7b (the honoured-`SC_LOADOUT` serve probe) sends its own real `/v1/ask` —
`"serve-probe: confirm this box can serve its loadout"` — against the same fresh store before either test
body runs, and that lands its own (ungrounded, uncited) record entry every time. Both gates below identify
"the row under test" by CLASS rather than by row count for exactly this reason; G-WALR-b turns it into a
second, independent ungrounded case for free instead of working around it.*

| id | asserts |
|---|---|
| **G-WALR-a** | Ask a question the fixture corpus answers (grounded, ≥1 surviving citation). The `/v1/worthalook` row with `class=measured` (unique — the serve probe's own row is never measured) carries a non-empty `doc_id`, and that `doc_id` appears among the SAME session's `GET /v1/library` rows' `doc_id` values. A row whose `doc_id` cannot be found in `/v1/library` is a footnote pointing at nothing R3-1's own fix (open the document, on screen, selected) could ever open. |
| **G-WALR-b** | Ask a question the fixture corpus does NOT answer (ungrounded — zero surviving citations). EVERY non-`measured` `/v1/worthalook` row (this test's own entry AND the serve probe's) carries no `doc_id` (absent key or empty string) — never the grounded question's document, never any other document. This is the anti-vacuousness half: a resolver that just always returns "the first library row's id" passes G-WALR-a and fails here, exactly because this arm has nothing true to report. |

**Compatibility with the frozen `gates/L5.7` G-L57-d** (worth-a-look rows and citation objects are
structurally disjoint): this property asks for `doc_id` on a worth-a-look row, never `chunk_id`.
G-L57-d's own frozen assertion only forbids a WAL row carrying `chunk_id` (the field that, combined with
no `why`, makes a row indistinguishable from a citation) — it does not forbid `doc_id`, which a citation
object *also* carries. Adding `doc_id` here does not redden G-L57-d; adding `chunk_id` instead would be
the wrong fix and this CONTRACT names that explicitly so the builder does not reach for it.

## 2a. REOPENED 2026-09-22 — `R3-1-LIVE`: the accepted fix is gate-green and dead on real multi-claim
answers

**Recorded reason (`docs/03-METHOD.md` §"once a unit's code exists, its gates are FROZEN... changing one
requires a recorded reason"), same precedent as `gates/ask-dispatch`'s `G-DISP-f` reopening for
`24DISP-P1`.** The operator's LIVE dogfood read (`OPEN-FINDINGS.md` `R3-1-LIVE`, HIGH) found worth-a-look
links still inert on a real corpus/real query after G-WALR-a/b were measured GREEN against the real stack.
This section corrects the ROW's own account of the mechanism (its prose names `resolveWorthALookDocID`
joining "the salience-entry id" against `chunkDocIDs` — that is not what the function does; it joins each
CLAIM's citations, and the row-id is never in the join at all) with one confirmed directly against
`cmd/scd/worthalook.go` (MEASURED, disposable in-package probe run this session, deleted before it ended,
`git status --short cmd/scd/` confirmed clean):

`resolveWorthALookDocID` gates on **`e.Class`, the WHOLE-ENVELOPE class** (line: `if e.Class !=
envelope.Measured { return "" }`), before it ever looks at an individual claim. The envelope's own class
is `grounding.Derive(classes...)` (`services/agent/answer.go`) — the **lattice MEET** over every claim in
the answer (`api/grounding/provenance.go`'s `Derive`/`meet`): **one non-Measured claim anywhere in the
answer drags the WHOLE envelope's class down**, even when a SIBLING claim is genuinely `Measured` with a
citation that resolves. A real multi-claim answer routinely has at least one claim the veto downgrades
(dangling citation, an unbacked/vetoed measured claim, an ungrounded aside) — the CONTRACT's own §1 fixture
census never exercised this shape: G-WALR-a's fixture question was chosen to ground CLEANLY (one claim, or
every claim measured) and G-WALR-b's to ground NOT AT ALL (every claim ungrounded) — an all-or-nothing
pair, and exactly the gap `24COND-GATELIVE-1` (filed the same run) generalizes: **a gate exercised only at
the extremes of an axis is gate-green over the realistic middle.**
The fix is the builder's; this CONTRACT only freezes the property and does not name the shape of a
resolver-side fix (per §0's existing discipline).

### G-WALR-c

| id | asserts |
|---|---|
| **G-WALR-c** | An answer with a MIXED set of claim classes — at least one claim genuinely `Measured` with a citation that resolves in the live corpus, and at least one sibling claim downgraded to `Ungrounded` (so the WHOLE envelope's derived class is `Ungrounded`, not `Measured`) — still surfaces a `doc_id` on its `/v1/worthalook` row, resolved from the surviving Measured claim's citation. A resolver keyed on the envelope's own class rather than on its claims individually passes G-WALR-a/b (both single-class-shape fixtures) and fails here. |

**RUN at authoring time, this session, against a real booted daemon** (`SCD_BUILD_TAGS=gate`, the same
deterministic scripted-model/fixture-corpus composition `gates/ask-dispatch`/`gates/record-wiring`/
`gates/verbs-substance` already use — no real Ollama needed, because the property under test is the
resolver's OWN class-granularity, not grounding quality; `docs/08 §3`'s NATSEC invariant keeps this tier
out of shipped builds exactly as it does for those units). The scripted model's UNCONDITIONAL base claim
set (`cmd/scd/verbs_gate.go`'s `scriptedModel.Turn`, no topic keyword needed) already IS this exact mixed
shape: one claim cites `fixture-known-1` (clean, admitted, resolves) and three cite ids that dangle
(`fixture-absent-1`, not in the known set; `fixture-poison-1`/`-2`, screened out) — so the served envelope
is `class=ungrounded` overall while carrying one genuinely `measured`, cited claim. This gate additionally
seeds the daemon's REAL `corpus_chunk` table (direct SQL against the store FILE while the daemon holds it,
the same "harness writes the FILE, never the product's door" idiom `gates/record-wiring/harness_test.go`
established for the `record` table) with one row, `id=fixture-known-1 doc_id=fixture-doc-1`, so the join
`chunkDocIDs`/`resolveWorthALookDocID` performs against the real store has a genuine document to find —
never a hand-built response fixture standing in for the round-trip (`24COND-GATELIVE-1`'s own rule).
**FAILED (RED) at authoring time**, confirming the live finding mechanically: the terminal `/v1/ask` result
carries `class=ungrounded` with one `measured` claim citing `fixture-known-1` exactly as scripted, and the
subsequent `/v1/worthalook` row for that same record entry carries `class=ungrounded` and `doc_id=""` — the
UI has nothing to open, reproducing R3-1-LIVE without needing the operator's own corpus. No mutants yet
(§3's rule: mutants are authored at ACCEPTANCE, after the builder's fix; recording RED now is this
session's obligation, not the mutant pass).

## 2b. REOPENED 2026-10-13 — `24WALR-P3`: the §3 hole is no longer latent, it is measured dead on the glass

**Recorded reason** (same precedent as §2a's own reopening, and `gates/ask-dispatch`'s `G-DISP-f`): §3's
`24WALR-P1` hole named the shared `Retrieve{TopK: MaxLimit}` ceiling as latent, LOW-MED, "not reproduced
live." `OPEN-FINDINGS.md` `24WALR-P3` (HIGH) now measures it live, twice, on deployed builds `9e46009ec`
and `b7dd019df`: a `measured` answer's one citation resolves (via `/v1/ask`'s own ask-time resolver) to a
real document, but that same chunk id never appears in `chunkDocIDs`'s map, because the live corpus is
~43.8k chunks and `chunkDocIDs` only ever sees the lexically-first 1,000 of them — every worth-a-look row
reads "no document to open." Confirmed by reading (`cmd/scd/worthalook.go`'s `chunkDocIDs`,
`services/knowledge/store.go`'s `MaxLimit`/`retrieveCorpus`'s empty-text `ORDER BY c.id LIMIT ?` arm) and
by execution (`/v1/library` returns exactly 1,000 rows sorting `000058…`–`05c836…`, the cited chunk sorts
after). This is `24COND-GATELIVE-1`'s pattern again, SCALE rather than shape this time (`PROMPT-REVIEW.md`
§4's own widened line, added for exactly this row): a gate exercised at fixture scale (one seeded chunk)
is green while the live join silently drops a resolvable citation past the cap.

**The property, stated without naming a fix mechanism (per §0's existing discipline):** `resolveWorthALookDocID`
must resolve a citation's document regardless of how many chunks the corpus holds or where the cited
chunk's id sorts among them — the RESOLVES half of §1's property has no corpus-size exception, the same
reading `24WALR-P1` already gave it, now gated rather than merely recorded. (`24WALR-P1`'s own hole entry,
§3, is superseded by this section for the live/measured half of its claim; the LOW-MED grading there was
for a latent, un-reproduced case — this section gates the now-measured HIGH one.)

### `//go:build gate` — `g_walr_d_scale_test.go`

Same tier as `G-WALR-c` (§2a) and for the identical reason: the property under test is the resolver's own
SCALE behaviour, not grounding quality, so the deterministic scripted-model/fixture-corpus composition
needs no real Ollama. `24COND-GATELIVE-1`'s "never a fixture sized to dodge the cap" rule applies at full
strength here — the seeded corpus must exceed `knowledge.MaxLimit` for real, in the REAL `corpus_chunk`
table (direct SQL while the daemon holds the store file, same idiom G-WALR-c's `gcSeedCorpusChunk`
established), never a hand-built response.

| id | asserts |
|---|---|
| **G-WALR-d** | Seed the real `corpus_chunk` table with `knowledge.MaxLimit` (1,000) rows whose ids all sort LEXICALLY BEFORE `fixture-known-1`, plus `fixture-known-1` itself (`doc_id=fixture-doc-1`) — 1,001 total rows, so the cited chunk sorts strictly after the cap boundary `retrieveCorpus`'s `ORDER BY c.id LIMIT 1000` enforces. Ask a question the scripted model answers citing `fixture-known-1` (the same unconditional base claim `G-WALR-c` uses — unaffected by `corpus_chunk`'s size, since the ask-time funnel grounds against the separate in-memory `fixtureCorpus`, not the real table). The `/v1/worthalook` row for that record must still carry `doc_id=fixture-doc-1`. A resolver whose join is a capped bulk scan (`chunkDocIDs`) passes `G-WALR-a`/`G-WALR-c` (corpus far under the cap in both) and fails here, exactly because the citation this row needs is the 1,001st id in ascending order, one past what the scan ever sees. |

**MEASURED (RED) at authoring, this session, against a real booted `SCD_BUILD_TAGS=gate` daemon from a
clean clone**, before any fix exists: 1,000 filler rows (`filler-0000`…`filler-0999`, all sorting before
`fixture-known-1` — "filler" and "fixture" share their first two characters, and `l`(0x6C) < `x`(0x78) at
the third, so every filler id sorts first regardless of its numeric suffix) seeded alongside the
`fixture-known-1`/`fixture-doc-1` row `G-WALR-c` already uses. The terminal `/v1/ask` answer cites
`fixture-known-1` as `measured`, exactly as `G-WALR-c` measures with zero filler rows present. The
subsequent `/v1/worthalook` row for that record carries `doc_id=""` — `chunkDocIDs`'s capped scan returns
the 1,000 filler rows (all of which sort before the cap boundary) and never reaches `fixture-known-1`,
reproducing `24WALR-P3` without the operator's own 43.8k-chunk corpus.

## 3. Holes (recorded)

- **R3-1(b) — the UI navigation half** (open Library filtered+scrolled to the resolved document; a
  citation, not just a worth-a-look row, gets the same treatment; never `open(doc: "")` silently) is
  pure SwiftUI client behaviour. Same reasoning as `gates/L5.7/CONTRACT.md` §0/H-L57-0: unobservable by
  `go test`, forbidden to fake with a source-text regex, accepted as a LIVE obligation the operator
  verifies on the next dogfood pass. Not closable from `gates/`.
- **24WALR-P1 (prover pass 190) — the RESOLVES half's unconditional promise inherits a shared,
  pre-existing corpus-size ceiling this CONTRACT never named.** `chunkDocIDs` builds its chunk-id→doc-id
  map from one `st.Retrieve(ctx, knowledge.RetrieveQuery{TopK: knowledge.MaxLimit})` call, and
  `knowledge.MaxLimit = 1000` (`services/knowledge/store.go:50`) is a hard cap shared with the pre-existing
  ask-time resolver (`cmd/scd/main.go:1252`/`:1262`, `verbs_prod.go:360`), not a defect novel to this unit.
  For a corpus whose chunk count exceeds the cap, a citation whose chunk falls outside whatever subset
  `Retrieve` returns is invisible to the map, so `resolveWorthALookDocID` would return `""` for a record
  that DOES have a real, resolvable citation — exactly the case §1's RESOLVES half promises unconditionally.
  Not reproduced live (constructing a >1000-chunk corpus is out of scope for a prover pass); graded
  LOW-MED, latent — the mission corpora this project has visibility into sit two to three orders of
  magnitude below 1000 chunks (`docs/00`'s single-MacBook, single-mission framing), and G-WALR-a/b's own
  fixture corpus is far too small to exercise this boundary either way, so no gate below can see it. Full
  detail: `AUDIT-FINDINGS-2026-09-22-PROVER190.md`. Recorded rather than gated: closing it mechanically
  needs either a corpus-scale live fixture (expensive, and still wouldn't prove the *absence* of a ceiling,
  only push it) or a code change replacing the bulk capped scan with a per-citation targeted lookup — a
  product decision, not something a reviewer-authored gate should force without a builder round to weigh
  the two fix shapes named in the finding.

## 4. Mutants — deferred to acceptance, correctly empty now

`mutants/` is empty (`gates/README.md`): nothing exists yet for a mutant to patch. At acceptance, after
the builder greens G-WALR-a/b, the reviewer writes at minimum:

- **fabricated-doc-id** — resolve `doc_id` from the FIRST admitted/retrieved chunk regardless of whether
  it was actually cited (or regardless of whether the record has any citation at all) → G-WALR-b red.
- **stale-doc-id** — resolve `doc_id` once at answer time and never re-check it against the live
  `/v1/library` set (a document later removed from the corpus would leave a dangling id) → covered by
  G-WALR-a's live cross-check, exercised as a mutant that hardcodes a plausible-looking but
  never-served id.
- **merged-shape** — add `chunk_id` to the WAL row (the wrong fix, §2) → `gates/L5.7`'s frozen G-L57-d
  reds; recorded here as a cross-unit tripwire, not duplicated as a new assertion.

(§2a's own `G-WALR-c` and this amendment's `G-WALR-d` were added after the above was written; `G-WALR-c`'s
mutant, `g-walr-c-envelope-class-gate`, already exists in `mutants/` — the "stays empty" sentence above is
stale prose from before that acceptance, left unedited per the frozen-gates discipline; not corrected here
since nothing in this amendment depends on it.)

**`G-WALR-d`'s own owed mutant (acceptance, not now):**

- **scan-not-lookup** — once the builder's fix replaces the capped bulk scan with a targeted per-citation
  lookup, a mutant that reverts to `chunkDocIDs`'s original `st.Retrieve(ctx, RetrieveQuery{TopK:
  knowledge.MaxLimit})` bulk-scan join → `G-WALR-d` must go RED again (green-before) while `G-WALR-a`/
  `G-WALR-c` (both far under the cap) stay green, proving the fix is the targeted lookup and not
  something that happens to also pass at small scale.

## 5. Change log

| Date | Change | Reason |
|---|---|---|
| 2026-09-22 | Created. Gate-authored against `OPEN-FINDINGS.md` R3-1's wire half, before any fix exists (`TODO-L5.7-shell.md` ROUND 3 checklist unticked). Reviewer lane, per the standing L5.7-shell pin (`ops/conductor/ADDENDUM.md` §4, reaffirmed 2026-09-22): R3-1 ordered ahead of R3-2 within the pin. | Operator LIVE finding, dogfooding the deployed shell, 2026-09-22. |
| 2026-09-22 | Accepted at `REVIEW-r194` (2/2 mutants RED). Added §3 hole recording the shared `Retrieve{TopK: MaxLimit}` ceiling. No gate, mutant, or assertion changed — the unit's own accepted property and its 2/2 mutant pass stand untouched; this is documentation only, the legitimate "gates frozen" exception for a hole the CONTRACT's own text did not anticipate at authoring time. | `24WALR-P1` (prover pass 190, LOW-MED, REVIEWER lane): the RESOLVES half's unconditional wording has an unstated corpus-scale exception this pass measured (traced, not driven at scale) — recording it here so a future reader does not read §1 as a promise with no boundary. |
| 2026-10-13 | **§2b added. New arm `G-WALR-d` — the §3/`24WALR-P1` corpus-scale ceiling, now measured live (not latent) and gated, not merely recorded.** Measured RED at authoring (real booted `SCD_BUILD_TAGS=gate` daemon, clean clone, 1,000 filler rows + `fixture-known-1` seeded directly into the real `corpus_chunk` table): `chunkDocIDs`'s capped scan misses the cited chunk once the corpus exceeds `MaxLimit` and the citation sorts past it, reproducing `24WALR-P3` without the operator's own corpus. One mutant added to §4 (`scan-not-lookup`), owed at acceptance. No existing arm, fixture, hole or mutant changed or weakened — `G-WALR-a`/`b`/`c` are untouched. | `OPEN-FINDINGS.md` **`24WALR-P3`** (HIGH): the live, measured escalation of `24WALR-P1`'s own latent hole — worth-a-look links are dead on the glass at real corpus scale, an `L3.8` X4 prerequisite. Gated per the `24COND-GATELIVE-1` SCALE widening (`PROMPT-REVIEW.md` §4) and the pinned build order (`ops/conductor/ADDENDUM.md` §4: `24WALR-P3` first among the library-reads group). |
