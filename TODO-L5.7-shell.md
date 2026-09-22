# TODO — L5.7 Unified shell: BUILD THE SWIFTUI (the LIVE half)

**Operator-directed builder work, 2026-09-21.** Reviewer-owned exam already DONE: `gates/L5.7` G-L57-a..e
green, 6/6 mutants RED (REVIEW-r177). That exam covers the SERVER/WIRE half of P1–P11. This TODO is the
other half — the shell itself — which a Go exam cannot run (`gates/L5/CONTRACT.md` H1; `gates/L5.7/
CONTRACT.md` H-L57-0). **Its acceptance is LIVE: the operator observes P1, P4 and P10 on a deployed build.**
That is how L5.1–L5.5 were accepted; it is not a lower bar, it is the only bar that exists for rendering.
The unit is NOT done until the operator has seen the shell. Read `docs/design/L5.7-unified-shell.md` in
full first; the design canvas linked there is APPROVED and locked.

## Order — two steps, the first gated, the second LIVE

### Step 1 — H-L57-1: the backend fields the shell renders (reviewer gates FIRST, then you)
`OPEN-FINDINGS.md` row `H-L57-1` (forked to `D-15`, ruled: a SEPARATE additive, read-only change — L5.7
re-decides nothing). Expose, read-only, on the existing routes: `/v1/status` → custody (sealed/open),
network (dark/connected), mission id, tripwire status, producer digest; `/v1/roster` → per-model digest +
lineage verdict (from the loadout / MBOM attestation); `/v1/library` → per-document category, ingested
date, attestation; provision → per-step attestation + a persisted dark-state to read back. Additive only:
no existing field changes, no verb changes. The reviewer authors its red gate first (wire required-key
shape per `docs/07`); you green it. **This blocks P2, P7, P8, P9's data — do it before Step 2's screens
that need it, not after.**

### Step 1b — H-L57-2: Ask dispatch — one door on the wire (reviewer gates FIRST, then you)
Today the ENDPOINT is the verb: `handleAsk`→`AssembleAnswer`, `handleReport`→`AssembleReport`,
`handleCompute` apart; nothing dispatches, so `/v1/ask` can never return a report. The operator ruled Report
is "an ability through Ask, not a surface" — so a plain-language ask must reach the right assembler on the
BACKEND, never by client-side inference. Add a dispatcher in front of the three UNCHANGED verbs: classify
the request as question / document / calculation, route to the existing assembler, stamp the chosen `kind`
(and the dispatch decision) in the envelope so it is auditable, and DEFAULT CONSERVATIVELY TO ANSWER when
unsure — a wrong "report" reading is visible to the operator via the result header and costs a rephrase;
a fabricated kind would not be. By D-15's logic this is a SEPARATE additive unit, not L5.7 re-deciding a
verb: no assembler changes, `/v1/report` and `/v1/compute` stay as they are. Gate properties (reviewer):
a document-shaped fixture reaches `AssembleReport` and returns kind `report` with every line cited-or-
UNKNOWN (L3.4's bait-it holds through the door); a calculation-shaped fixture returns `computed`; an
ambiguous fixture returns `answer`; the chosen kind is stamped; the three direct endpoints are byte-for-
byte unchanged. File it as an OPEN-FINDINGS row (`H-L57-2`, MED, on L5.7's critical path like H-L57-1).

### Step 2 — the SwiftUI shell (you; accepted LIVE by the operator)
Replace the separate L5.1–L5.5 surfaces with ONE window per the design:
- **Shell (P1):** a persistent ~240pt left rail listing Ask · Library · System · Provision · Recovery
  (Recovery launches the separate L5.6 app); a 48pt top status strip; the content area swaps. One
  window, ever. No surface opens its own.
- **State (P2):** rail footer = Custody / Network / Mission; strip = serving address, generator + digest,
  corpus documents + sections, tripwire — all from the live Step-1 fields, re-read on change, never a
  cached copy.
- **Ask (P3, P5, P6, P12):** ONE input, NO verb selector, NO mode — the operator asks in plain language
  and the surface renders whatever `kind` the backend returns (answer · report · computation), never
  inferring it client-side. Typed input; render the SSE stages live as they arrive (retrieved → drafted →
  attributed → adjudication → guard → result). **Answer:** the badge BEFORE the text from the result's
  `class` — MEASURED / UNGROUNDED / REFUSED; a refusal renders as a result (badge + reason), never an
  error view. **Report:** line-by-line; every line carries its citation chip OR a visible `UNKNOWN`
  marker — never a bare line; half-filled = complete-and-honest. **Computation:** `computed` provenance +
  sandbox attestation, visibly not an answer. The result header names the kind the appliance chose
  ("read as a request for a document") so a wrong reading is visible. Citations: document · section,
  excerpt, chunk id; activating one opens that document in Library. Worth-a-look is a separate secondary
  panel, never merged into citations. **Build the three renderers now, driven by `kind`.** The dispatcher
  that lets a plain ask reach the report/compute assemblers is `H-L57-2` (Step 1b, backend, gated
  separately) — until it lands, `/v1/ask` returns answers only and your renderers for the other two kinds
  are exercised by the gate's fixtures, not by live asks.
- **Library (P7):** the document table (title · category · sections · ingested · attestation), totals, a
  filter; zeroize as HOLD-TO-CONFIRM — ≥3s continuous press with a visible fill, NO dialog. The destruct
  itself is unchanged (`gates/zeroize-*`); you re-present the trigger only.
- **System (P8):** read-only. Custody / Network / Tripwire / Build cards; the loadout table role · model ·
  origin · lineage · digest; the integrity checks. Not one mutating control on the surface.
- **Provision (P9):** three attested steps, Loadout → Corpus → Go dark; Go dark enabled only when 1 and 2
  attest; after it, Dark everywhere.
- **Type + a11y (P10):** IBM Plex Sans for UI, IBM Plex Mono for every identifier; real controls, ≥44pt
  targets, ≥4.5:1 contrast. Tokens are in the design doc — use them exactly; a colour census must find no
  chromatic colour outside teal `#3dd6b8` / amber `#f0b43c` / red `#f0665a` (P4).
- **No network (P11):** talk only to `run/address`; **BUNDLE the two Plex families** in the app target —
  the canvas loads them from Google Fonts, the appliance must never.

## Constraints you must hold
- The existing verb gates stay green — `gates/L5` ("L5 runs against the real binary"), `gates/provision`,
  `gates/zeroize-*`, `gates/worthalook`. You re-present; you do not re-decide. If a design line seems to
  need a verb to change, that is a D-item, not an edit.
- `xcodebuild -scheme superConductor -configuration Release` must succeed; the bundle must launch and reach
  READY (`run/address` + `run/token`) exactly as the current one does.
- You do not write `gates/**` (rail). Your report names every P-property you believe is met and which are
  owed to LIVE observation.

## Acceptance (the whole unit)
G-L57-a..e green + Step-1 gate green with red mutants + `just tripwire` green + a REPORT naming the
property-by-property status → then the OPERATOR deploys the build (runsheet) and observes P1, P4, P10 and
the rendering half of P2/P3/P5/P6/P7/P9 on the glass. Only that observation closes L5.7. If the operator
files a P-regression, it comes back to you as a finding.

## HOLES

- **`gates/verbs-substance` G-VSUB-c was RED at HEAD (`96619dac1` fixes it — `/v1/report` was dropping its
  own `UNKNOWN` sentinel lines via B7's `servedOnly()`, discovered researching P12's wire shape; it blocked
  P12's Report renderer directly, so fixed in-band rather than parked).** `gates/verbs-substance` is not in
  `just tripwire`'s selection, which is how a live regression against an already-accepted contract sat
  undetected — same shape as `24CONF-P16`/`P17`'s "missing tripwire coverage" findings, worth an audit row.
- **G-VSUB-a (sibling subtest) is STILL RED and left untouched.** It asserts a `class:"ungrounded"` claim
  survives in `/v1/ask`'s `claims[]` — an assertion that appears to predate B7's deliberate redesign
  (claims[] serves `measured` only; refusal is signalled via `refused_claims`/`refusal`, not an entry).
  Whether this is a stale gate needing `CONTRACT.md` updated to check the count fields instead, or the
  fixture/assertion is still correct and something else regressed, is not diagnosed here — it is a
  `gates/` authoring question, not builder's to decide or fix. Not on L5.7's critical path (Ask's laundering
  behaviour is unchanged by P12/P3). Flagging for the reviewer/an audit pass to pick up and file properly.

---

## ROUND 2 — CANVAS FIDELITY (operator LIVE read, 2026-09-21 evening): L5.7 NOT ACCEPTED

The operator looked at the deployed shell (`336853a31`) against the locked canvas and found it
**under-featured — "the demo surfaces were more featured, stuff like Worth a Look."** Verified against the
Swift: round 1 shipped the SKELETON of the canvas (rail, strip, surfaces, kind-driven Ask, hold-to-confirm,
tokens, fonts — all real and kept), not the canvas. Two of the gaps are UNMET SPEC PROPERTIES whose data is
already on the wire; the rest is canvas content with data available. **The canvas is not a mood board. It is
the checklist. Every line below is a checkbox; the unit is done when every box is ticked or is explicitly
a placeholder blocked on `H-L57-1`.**

### A — unmet spec properties, data ALREADY on the wire (fix first)
- [x] **P6 — Worth a look panel.** `WorthALookPanel` in `AskView.swift`, wired from `AskModel.worthALook`
      (fetched post-result via `ApplianceAPI.worthALook`). Heading, caption, per-row card (id · why),
      structurally distinct type from `CitationCard`, opens Library via `LibraryNavigation`.
- [x] **P5 — stage progression.** `StageStripView` in `AskView.swift`, driven by `AskModel.stage`. See
      REPORT for the "result" stage's own limit (AskView, not the strip, owns that transition).

### B — canvas content absent, data available now
**Ask (Main.dc.html / Report.dc.html):**
- [x] Result header line: "grounded in N passages · answered in N s" in `ResultHeaderView`. **Envelope id
      NOT rendered** — searched `wireAnswer`/`wireReport`/`wireComputation`/`api/envelope`: no id reaches
      this client event. Omitted per absence-is-honest, not invented. See REPORT.
- [x] Citation cards carry the PASSAGE EXCERPT: `CitationCard` in `AskView.swift`, resolved via the new
      `LibraryIndex` shared cache against `/v1/library`. `corpus <size> · ingested <date>` tokens omitted
      (H-L57-1 holes, not on the wire) — `chunk <id> · store <store>` shown instead.
- [x] Citation title as "document · §section" — `CitationCard.title`.
- [x] The three-class legend row — `ClassLegendView` in `AskView.swift`.
- [x] The Provenance note at the foot of the worth-a-look panel — in `WorthALookPanel`.
- [x] Report result header "N lines · M cited · K unknown · 0 unsourced" — `ReportResultView`, `unsourced`
      computed (not hardcoded) so a line that is neither UNKNOWN nor cited is visible if it ever occurs.
      Per-line citation chip / amber `UNKNOWN` inline — done. Separate "Sources list below" NOT added as a
      second, redundant list — the per-line chips already carry full citation cards; see REPORT.

**Library (Library.dc.html):**
- [x] Totals row — `LibraryView`, `m.totalDocuments`/`totalSections`/`totalPassages`.
- [x] Filter input + "Showing N of M" — `LibraryView`, filters by docID/chunk id/text.
- [x] Table columns incl. PROVENANCE (live, chunk-level, first-chunk-stands-for-doc) + ATTESTATION
      (placeholder, H-L57-1).
- [x] Zeroize band untouched — confirmed unchanged in the diff.

**System (System.dc.html):**
- [x] Four cards row built. Custody/Network placeholder (H-L57-1) as expected. **Tripwire is ALSO a
      placeholder, not live** — searched `cmd/scd/*.go` for a served tripwire field; none exists (`just
      tripwire` is a dev-time check, not appliance state). This contradicts this checklist's "Tripwire and
      Build are live now" — flagging as a checklist error, not a builder gap. See REPORT.
- [x] Loadout table — real rows (role/model/origin), honest "roster not yet exposed on the wire" empty
      state, lineage/digest columns placeholder.
- [x] Integrity panel — `record checkpoint` row IS live (`/v1/transparency` via new `RecordCheckpointModel`);
      the other five rows are placeholders (no wire route found for any of them).

**Provision (Provision.dc.html):**
- [x] Three numbered step cards (`stepCard`) with loadout/corpus detail rows and the Go-dark band, copy
      always visible above the button, dialog kept as the confirmation gate.

### C — placeholders, correctly blocked on `H-L57-1` (keep labelled, do not invent)
custody / network / mission / generator digest values; roster digest + lineage; library attestation
verdicts; provision per-step attestation. The FRAMES for these must exist (see B); only the VALUES wait.

### Acceptance for round 2
Every A and B box ticked in your REPORT, each pointing at the Swift that renders it; `xcodebuild` Release
green; verb gates green; `just tripwire` green. Then the operator redeploys and reads it against the canvas
again. Report what you did NOT do and why — a ticked box you did not build is worse than an unticked one.

---

## ROUND 3 — operator LIVE read, 2026-09-22 (two findings, root causes confirmed in the Swift)

### R3-1 — Worth-a-look opens the LIBRARY, not the document (partly a WIRE gap)
Operator: "if I click on Worth a Look it takes me to the Library surface not an individual document — I
want the actual doc to open up." Confirmed: `AskView.openInLibrary(row)` resolves `row.id` via
`LibraryIndex.shared.chunk(row.id)?.docID` and calls `LibraryNavigation.shared.open(doc:)`, BUT falls to
`open(doc: "")` (Library unfiltered) whenever the id does not resolve — and a `WorthALookRow` carries only
`id/kind/class/why`, **no document field** (`/v1/worthalook`, `handleWorthALook`), so the resolution is a
guess that is failing. Two parts, both needed:
- [x] **Wire (H-L57-1 family / backend):** `/v1/worthalook` rows must carry the resolving handle — a
      `doc_id` (and section/chunk) — so the UI never has to guess. Additive, read-only; reviewer red gate.
      **Done 2026-09-22:** `gates/worthalook-resolve` G-WALR-a/b both green — `handleWorthALook` resolves
      `doc_id` from the record's surviving citation against the live corpus (`chunk_id` NOT added, per
      G-L57-d compatibility). See `REPORT-R3-1-wire-builder.md`.
- [x] **UI:** opening a worth-a-look row (and a CITATION — same defect, citations also lack an open action)
      navigates to Library **filtered/scrolled to that document**, not Library unfiltered. "Open the actual
      doc" = the document is on screen, selected, not a list the operator must search again. Never
      `open(doc: "")` silently — if a row genuinely has no document, say so, do not navigate to nowhere.
      **Done 2026-09-22:** `WorthALookRow` now decodes the wire's `doc_id` (`ApplianceClient.swift`) instead
      of `AskView.swift`'s old `LibraryIndex.shared.chunk(row.id)` guess (which could never resolve — `row.id`
      is the RECORD id, not a chunk id; that was the actual bug, independent of the wire gap). Both
      `WorthALookPanel` and `CitationCard` now render a tap target ONLY when a real doc_id resolves; with
      none, the row/card renders inert with a visible "no document to open" note instead of ever calling
      `open(doc: "")`. `LibraryView`'s existing `pendingDocFilter` consumption (Round 2) still does the
      actual "filtered to that document" — this shell has no separate per-document detail pane, so filtering
      the table down to one row IS its "open". `xcodebuild -scheme superConductor -configuration Release`
      → BUILD SUCCEEDED. LIVE: not yet observed by the operator.

### R3-2 — Ask input + result are WIPED on tab switch. This is the persistence + memory gap.
Operator: "when I go back to Ask the question has been wiped — I want persistence." Confirmed structural:
`Shell.content` does `case .ask: AskView()` — a FRESH `AskView` is constructed every time the surface is
selected, so its `@Published var question` and the whole result are born empty on each visit. Nothing is
held above the swapping content area. **This is the same statelessness as the missing conversation memory,
and the operator ties them together explicitly** (SA80 example: "What is the current service rifle?" →
"SA80"; "What calibre round does it fire?" → "5.56mm" — the second question only works if the first is
remembered). Fix in two layers:
- [x] **Session persistence (UI, now):** lift the Ask surface's state (question, current result, the
      thread so far) OUT of the swapped view into a shell-lived model (`@StateObject` on `Shell`, or an
      `AskSession` held above `content`), so switching to Library and back leaves the question, the answer,
      and the scroll exactly as they were. Surface state survives navigation; it is not reborn.
      **Done 2026-09-22:** `Shell` now holds `@StateObject private var askModel = AskModel()`, passed to
      `AskView(m: askModel)`; `AskView` itself takes `@ObservedObject var m: AskModel` instead of owning its
      own `@StateObject`. `case .ask: AskView(m: askModel)` in `Shell.content` still rebuilds the VIEW on
      every visit (unavoidable — it's a `@ViewBuilder` switch) but the MODEL instance is unchanged, so
      `question`/`result`/`worthALook`/scroll all survive. `xcodebuild -scheme superConductor -configuration
      Release` → BUILD SUCCEEDED. LIVE: not yet observed by the operator. Multi-turn THREAD grounding (the
      second checkbox below, L3.7/P13) is untouched — this is state survival only, not conversation memory.
- [ ] **Conversation (the queued L3.7 thread — this is its UI half, P13):** the Ask surface becomes a
      scrolling THREAD — prior turns above (each with its badge), input at the bottom — carried across
      questions so "what calibre does IT fire" resolves against "the current service rifle". This is the
      client half of L3.7 (`docs/design/L3.7-thread.md`); the backend `thread` id + corpus-only grounding
      is the L3.7 verb. The two land together: UI thread view (here) + `/v1/ask` thread param (L3.7). Until
      the L3.7 verb lands, session persistence (above) still applies — the question and last answer survive
      navigation even before multi-turn grounding exists.

**Sequencing note for the reviewer/builder:** R3-2's session-persistence layer is pure UI and can land
immediately, independent of L3.7. The conversational layer is L3.7 + P13 together and is already queued.
R3-1's UI half can land now against a placeholder doc-open; its wire half needs the `/v1/worthalook`
`doc_id`. File R3-1 and R3-2 as OPEN-FINDINGS rows on L5.7's critical path.

---

## ROUND 3 cont. — R3-4: NO DOCUMENT READER (operator LIVE read, 2026-09-22)

Operator: "cited articles DO click through to Library filtered to the correct doc — good — but I can't open
the source document." Confirmed: **Library renders a TABLE only; there is no reader view anywhere in the
app** (no `DocumentView`/`ReaderView` exists). Tapping a doc filters/selects the row; it never shows the
document's content. A citation lands the operator at the right ROW, then there is nothing to read.

**Why this is not polish:** a citation you cannot open is a claim you cannot VERIFY, and verification is the
whole reason the product cites every line. The cited passage must be readable in place, or the grounding
guarantee is unauditable by the person relying on it.

**The content is already on the wire** — `/v1/library` is chunk-granular: 1,364 rows / 80 docs, each row
carries `id`, `doc_id`, `provenance`, `text`, `parent_text`, `store`. Nothing new to expose to READ a doc.

- [ ] **R3-4 — a document reader.** Tapping a document (from the table, from a citation, from a worth-a-look
      row once R3-1-LIVE lands) opens a reader that shows the document's full content — its chunks for that
      `doc_id` assembled IN ORDER — scrolled to and highlighting the cited/target chunk. Back returns to
      where you were. The reader is READ-ONLY (no edit — same discipline as export).
  - **Ordering gap to solve:** a chunk row carries no explicit ordinal; `parent_text` gives section context
    ("## BULK EQUIPMENT INTERFERENCE WARRANTS") but order must be preserved from the store's chunk sequence.
    If store order is not currently exposed, that is a small additive wire field (a per-chunk index), gated
    — do NOT reassemble in a guessed order; a document shown out of order is a correctness failure, not a
    cosmetic one.
  - **Classification banner:** when L2.7 lands, the reader shows the document's banner top/bottom. Until
    then, no banner (honest — the mark does not exist yet), not a fake one.
  - **Gate (per 24COND-GATELIVE-1):** exercise the reader-assembly against a REAL `/v1/library` doc from a
    fixture corpus — assert the reassembled text matches the document's chunks in store order and the target
    chunk is located — NOT a hand-built fixture.

Sequencing: R3-4 is pinned shell work alongside R3-1-LIVE / the dispatcher / 24COND-GATELIVE-1. It is the
one that turns "the answer cites a source" into "and I can read the source" — the highest-value of the open
shell items for a verifying analyst.
