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

Until then, `mutants/` stays empty.

## 5. Change log

| Date | Change | Reason |
|---|---|---|
| 2026-09-22 | Created. Gate-authored against `OPEN-FINDINGS.md` R3-1's wire half, before any fix exists (`TODO-L5.7-shell.md` ROUND 3 checklist unticked). Reviewer lane, per the standing L5.7-shell pin (`ops/conductor/ADDENDUM.md` §4, reaffirmed 2026-09-22): R3-1 ordered ahead of R3-2 within the pin. | Operator LIVE finding, dogfooding the deployed shell, 2026-09-22. |
| 2026-09-22 | Accepted at `REVIEW-r194` (2/2 mutants RED). Added §3 hole recording the shared `Retrieve{TopK: MaxLimit}` ceiling. No gate, mutant, or assertion changed — the unit's own accepted property and its 2/2 mutant pass stand untouched; this is documentation only, the legitimate "gates frozen" exception for a hole the CONTRACT's own text did not anticipate at authoring time. | `24WALR-P1` (prover pass 190, LOW-MED, REVIEWER lane): the RESOLVES half's unconditional wording has an unstated corpus-scale exception this pass measured (traced, not driven at scale) — recording it here so a future reader does not read §1 as a promise with no boundary. |
