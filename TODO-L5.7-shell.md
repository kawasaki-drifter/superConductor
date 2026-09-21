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
- [ ] **P6 — Worth a look panel.** `ApplianceClient.worthALook()` fetches `/v1/worthalook` and
      `WorthALookRow` decodes it; **AskView never renders it.** Build the right-hand secondary panel per the
      canvas: heading "Worth a look", the line "Passages that scored near the answer but were not cited.
      Not an answer — a reading list.", one card per row (document · section + one line of why), structurally
      distinct from citations (never merged), each opening its document in Library.
- [ ] **P5 — stage progression.** `AskClient` receives typed `.stage(String)` events; **nothing draws them.**
      Render the six stages live as they arrive — retrieved → drafted → attributed → adjudication → guard →
      result — as the small mono strip above the result card, each lighting teal as it completes.

### B — canvas content absent, data available now
**Ask (Main.dc.html / Report.dc.html):**
- [ ] Result header line: "Grounded in N passages · answered in N s" (N = citation count; time from the
      request) and the envelope id in mono on the right.
- [ ] Citation cards carry the PASSAGE EXCERPT: resolve each citation's chunk id against the `/v1/library`
      rows (they carry `text`) and show the excerpt in muted type under "document · section"; the mono
      metadata line: `chunk <id> · corpus <size> · ingested <date>` (size/date from library / H-L57-1 where
      available, else omit the missing token — never invent).
- [ ] Citation title as "document · §section" where the chunk carries a section, else document alone.
- [ ] The three-class legend row under the result: MEASURED / UNGROUNDED / REFUSED chips with the caption
      "The three classes you will see".
- [ ] The Provenance note at the foot of the worth-a-look panel: "Every citation resolves to a chunk id
      inside the sealed store. Nothing shown here was fetched from a network."
- [ ] Report result (kind = report): the "N lines · M cited · K unknown · 0 unsourced" header, each line
      with its citation chip on the right OR the amber mono `UNKNOWN` inline, the Sources list below —
      exercised by the gate fixtures until `H-L57-2` lands.

**Library (Library.dc.html):**
- [ ] Totals row at top right: Documents · Sections · Passages, counted from `/v1/library`.
- [ ] Filter input ("Filter by title, section or chunk id") with the "Showing N of M" caption.
- [ ] Table columns per the canvas: Document · Category · Sections · Ingested · Provenance — `provenance` IS
      on the wire today (`/v1/library` returns it); the attestation verdict text awaits `H-L57-1`, so show
      provenance now and the verdict as a placeholder.
- [ ] Keep the zeroize band exactly as built (hold-to-confirm, no dialog) — it is right.

**System (System.dc.html):**
- [ ] The FOUR cards row: Custody · Network · Tripwire · Build — build all four; Custody and Network show
      the labelled placeholder until `H-L57-1`, Tripwire and Build are live now.
- [ ] The Loadout TABLE (Role · Model · Origin · Lineage · Digest) — build the table; rows come from
      `/v1/roster` which returns `[]` today (H-L57-1), so render the table with its header and an honest
      "roster not yet exposed on the wire" row, NOT an empty area.
- [ ] The Integrity panel (corpus digest · record checkpoint · mission generation · index custody ·
      lineage census · undeclared objects) — wire what exists (tripwire status does), placeholder the rest.

**Provision (Provision.dc.html):**
- [ ] Three numbered step cards with their detail rows (loadout file/digest/models; corpus source/taken-in/
      attestation/store) and the Go-dark band with its one-way copy and "Requires steps 1 and 2 attested"
      — per-step attestation values await `H-L57-1`; the structure does not.

### C — placeholders, correctly blocked on `H-L57-1` (keep labelled, do not invent)
custody / network / mission / generator digest values; roster digest + lineage; library attestation
verdicts; provision per-step attestation. The FRAMES for these must exist (see B); only the VALUES wait.

### Acceptance for round 2
Every A and B box ticked in your REPORT, each pointing at the Swift that renders it; `xcodebuild` Release
green; verb gates green; `just tripwire` green. Then the operator redeploys and reads it against the canvas
again. Report what you did NOT do and why — a ticked box you did not build is worse than an unticked one.
