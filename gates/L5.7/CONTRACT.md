# `gates/L5.7` — Unified shell ("Instrument"): the frozen contract

*Reviewer-authored FIRST, against `docs/design/L5.7-unified-shell.md` P1–P11 and the operator-approved
design canvas, **without reading any L5.7 implementation** — none exists. `superConductor/App.swift` today
is a two-tab (Ask, Provision) shell with no rail, no Library/System surfaces, and a four-colour class
chip — confirmed absent, not merely unread. That is the correct step-1 state (`docs/03-METHOD.md` §3):
frozen from here; the builder builds to it.*

Read `docs/design/L5.7-unified-shell.md` first; this does not restate its eleven properties. Read
`docs/07-APP-API.md` and `ops/PHASE-B-WIRE-V2-CONTRACT-2026-09-15.md` for the wire this unit rides —
this does not restate those either.

---

## 0. What this unit owns, and what it does not

L5.7 **re-presents** L5.1–L5.5's verbs; it does not re-decide grounding, provisioning, or destructive-act
semantics. Consequently:

- **The transport floor (auth, one wire version, loopback binding, roster/library/transparency required-key
  shapes) is `gates/wire`'s.** Green there today (`/v1/status`, `/v1/roster`, `/v1/library`,
  `/v1/transparency`, `/v1/wire`, `/v1/worthalook` are all wired — confirmed at `cmd/scd/main.go:1026-1068`).
  This unit does not re-gate it.
- **The provision verbs' own behaviour (`ingest`/`refresh`/`dark` atomicity and refusal shapes) is
  `gates/provision`'s** (`G-PROV-a/b/c`). This unit does not re-gate it.
- **The worth-a-look ranker's own behaviour (pull-only, deterministic salience, non-empty `why`) is
  `gates/worthalook`'s** (`G-WAL-a..e`). This unit gates only the SEAM between it and citations (§2, P6).
- **Zeroize's destructive mechanics are `gates/zeroize-*`'s.** This unit does not re-gate the act; P7's
  hold-to-confirm INTERACTION is client-only (§Holes).
- **What is genuinely new here** is the shape L5.7 needs that no existing unit observes: (a) the terminal
  envelope's badge/refusal signal read as a UI state machine, (b) the full six-marker event ordering across
  *event types* (not just per-event shape), (c) the citation↔library resolution seam, (d) the
  citation↔worth-a-look structural-distinctness seam, (e) the read-only-System floor (no mutating verb is
  wire-reachable through the routes System depends on).

**A Go exam cannot run SwiftUI.** Exactly as `gates/L5/CONTRACT.md` H1 and `docs/07` §6–§7 already settled:
these gates own the **server/wire** side of each property; SwiftUI rendering (layout, colour, timing,
fonts, accessibility) is accepted as a **LIVE obligation**, proven on the real device, not by `just gates`.
Properties that are entirely client-side are named as holes below, not faked with a source-text regex —
`docs/03-METHOD.md` §5 names that exact failure mode ("a regex over source text... went green over a
regression") and this box's own standing rule forbids `osascript`/`screencapture`-based UI probing, so no
gate here attempts one.

---

## 1. Disposition of P1–P11

| Property | Disposition | Gate(s) |
|---|---|---|
| P1 — one shell, one window, rail lists 6 | **HOLE** — pure SwiftUI layout/window-count. LIVE. | — |
| P2 — state always visible (custody/network/mission/digest/tripwire on rail+strip) | **HOLE + gap.** The rendering rule ("never cached, changes on every surface") is client-only. The backing WIRE VALUES mostly do not exist yet — see §3 Holes H-L57-1. | — |
| P3 — grounding badge from `class`, refusal renders as a result not an error | **GATED** | G-L57-a |
| P4 — closed 3-colour language | **HOLE** — pure SwiftUI styling. LIVE. | — |
| P5 — Ask renders the stage stream live, all six stages represented | **GATED** | G-L57-b |
| P6 — citations resolve; worth-a-look structurally separate | **GATED** (resolution + separateness); "activating opens Library" is client nav (HOLE) | G-L57-c, G-L57-d |
| P7 — Library table + hold-to-confirm zeroize, no dialog | **HOLE + gap.** Table fields (category/ingested/attestation) mostly absent from `/v1/library` — H-L57-1. Hold-timing/no-dialog is client-only. Zeroize's own mechanics: `gates/zeroize-*`. | — |
| P8 — System read-only; loadout table incl. lineage/digest; integrity checks | **GATED** (no mutating control is wire-reachable) **+ gap** (digest/lineage/tripwire absent from `/v1/roster`/`/v1/status` — H-L57-1) | G-L57-e |
| P9 — Provision 3 attested steps; go-dark gated on attestation; post-dark Dark everywhere | **Verbs already gated** (`gates/provision`). Per-step "attestation" + a persisted dark-state to read back: **gap** — H-L57-1. Enable/disable + "everywhere" rendering: client-only (HOLE). | — |
| P10 — type + accessibility | **HOLE** — cannot be probed without OS accessibility APIs, which this box forbids (`osascript`/`screencapture` close Dave's terminal). LIVE. | — |
| P11 — no network but the local address; bundled fonts | Server floor already gated (`gates/L5` G-L5b, `gates/wire` G-WIRE-c). Client half (only calls that host; fonts never fetched): **HOLE**, LIVE. | — |

---

## 2. The gates

### `//go:build gate` (cheap; no live model) — `g_l57_floor_test.go`

| id | asserts |
|---|---|
| **G-L57-e** | Every route the System surface (P8) depends on for its read-only claim — `/v1/status`, `/v1/roster`, `/v1/library`, `/v1/transparency` — refuses a non-`GET` method (`405`), so "no control on this surface mutates anything" has a wire floor and is not solely a promise the client keeps. **RUN at authoring time against the real binary (clean clone, `just run`): RED on all four routes — every one answers `POST` with `200`, not `405`.** This is a genuine, pre-existing gap this gate found, not a defect in the gate. |

### `//go:build livegate` (real Ollama + a real ingested corpus) — `g_l57_ask_seam_test.go`

*Same tier as `gates/L1.3`'s live-serving gates, for the same reason: P3/P5/P6 need a REAL grounded
`/v1/ask` response with real citations, not a fixture blob. CI green here is necessary and NOT sufficient
(`docs/03-METHOD.md` §4).*

**RUN at authoring time against the real, provisioned stack (real Ollama, `gpt-oss:20b`, the committed
`gates/L1.3/fixtures/grounding-corpus`): all four PASSED — `G-L57-a` (20.7s), `G-L57-b` (23.1s), `G-L57-c`
(18.0s), `G-L57-d` (26.9s). This is the correct and expected outcome, not vacuous gates** — L5.7
"re-presents, does not re-decide" the verbs, and the wire seams these four observe (the badge/refusal
contract, the six-marker event ordering, citation↔library resolution, citation↔worth-a-look
distinctness) were already built by Phase B, `gates/L1.3`, `gates/wire`, and `gates/worthalook`
respectively — just never asserted TOGETHER, at this seam, the way L5.7's shell specifically depends on
them. A green here at authoring time is evidence the floor P3/P5/P6 depend on already holds — the
remaining gap for those three properties is entirely the client-side rendering, already named a hole (§1).
They stay in the exam as regression tripwires: if a future change to the verb layer ever reorders the
progress lane, drops a citation's resolvability, or lets the two list shapes converge, one of these
reddens without L5.7 itself changing. **Only `G-L57-e` (the floor gate, §2 above) found a genuine,
previously-ungated gap** — P3/P5/P6's wire floor was already solid; P8's was not.

| id | asserts |
|---|---|
| **G-L57-a** | The terminal `result` event's `class` is always present and in the closed set; a `refusal:true` answer is STILL a normal `result` event (never `error`, never a distinct `class="refused"` token — that value does not exist on the wire). This is the ONLY signal the shell has to render the REFUSED badge from, so it must be observed directly: `refusal` is present as a boolean on every terminal envelope, `refused_claims` is a non-negative int, and when `refusal==true`, `claims` is empty (post-B7 `servedOnly` filtering) rather than carrying drafted/refused text. |
| **G-L57-b** | Across ONE `/v1/ask` SSE stream, the six markers the design doc names (retrieved → drafted → attributed → adjudication → guard → result) occur, in that order, as: `stage:"retrieved"` < `stage:"drafted"` < `stage:"attributed"` < (first `adjudication` event, if any claims were proposed) < `guard` event < `result` event. Asserted on EVENT ARRIVAL ORDER in the raw stream, not on shape alone — the seam `gates/wire`/`gates/L1.3` do not observe (they check individual event shapes, never the cross-event-type sequence a live-rendering progress lane depends on). |
| **G-L57-c** | Every `citations[].chunk_id` on a `measured` claim in the terminal envelope resolves to a row's `id` in a same-session `GET /v1/library` call (mission or appliance store, matching `citations[].store`). A citation that does not resolve is a footnote pointing at nothing the Library surface could ever open (P6's "activating it opens that document in Library" has no ground to stand on otherwise). |
| **G-L57-d** | `GET /v1/worthalook` rows and `/v1/ask` terminal-envelope citation objects are STRUCTURALLY DISJOINT: a worth-a-look row carries `why` and `kind` and no `chunk_id`; a citation carries `chunk_id`/`doc_id`/`section`/`store` and no `why`. Observed on real, non-empty responses from both endpoints in the same session (the ask populates the record worth-a-look reads). A client cannot merge the two lists by accident and have it typecheck — the wire itself keeps them apart, not just the UI's discipline. |

---

## 3. Holes (recorded)

- **H-L57-0 (carried, `gates/L5` H1 / `docs/07` §6–7).** The SwiftUI client is un-runnable by `go test`.
  P1, P4, P7's hold-to-confirm timing and no-dialog rule, P8's full "no mutating control" claim (client
  half), P10, and P11's client half are accepted **LIVE** — proven on the real device when the shell is
  dogfooded, per the design doc's own Acceptance section ("the operator dogfoods the shell and files no
  P1–P11 regression"). Not closable from `gates/`.

- **H-L57-1 — P2's rail/strip state, P7's Library table fields, P8's loadout digest/lineage, and P9's
  per-step attestation + a persisted dark-state ALL NAME BACKEND WIRE THAT DOES NOT EXIST TODAY, and this
  unit's own framing ("re-presents, does not re-decide") does not settle whether adding it is this unit's
  work.** Measured directly against `cmd/scd/main.go` and `services/inference/loadout.go` at authoring
  time (not asserted from the design doc's wishes):
  - `/v1/status` reports ONLY `capability-name → "never-fired"|"exercised"` (`handleStatus`,
    `core/capability`). No custody, network/dark, mission id, generator model, artefact digest, or
    tripwire/integrity field exists anywhere on the wire.
  - `/v1/roster` rows carry `name/capability/tier/origin/resident` (`rosterRow`, `main.go:1187-1193`).
    `digest` and `lineage` exist only in the signed loadout FILE (`services/inference/loadout.go:202-214`,
    not served) — the System surface's own P8 table cannot be built from the wire as it stands.
  - `/v1/library` rows carry `id/doc_id/provenance/text/store/parent_text` (`libraryRow`,
    `main.go:1220-1232`). No `category`, `ingested` date, or `attestation` field exists.
  - `/v1/provision/ingest|refresh|dark` respond `{ingested,staging}` / `{refreshed}` / `{acknowledged}`
    (`ProvisionClient.swift`, cross-checked against `cmd/scd/provision*.go`) — none carries an
    "attestation" concept, and `dark` is `acknowledged` with **no server-side state change to read back**
    (`ProvisionClient.swift:14`: *"the box takes no network action of its own"*). There is nowhere to ask
    "are we dark" after the fact.

  **This is a scope question, not a code defect, and the reviewer does not decide it alone
  (`ops/conductor/ADDENDUM.md` §1).** Filed as `D-15` in `ops/conductor/DECISIONS-PENDING.md`: whether
  additive, read-only extensions to `/v1/status`, `/v1/roster`, `/v1/library`, and the provision verbs'
  responses — serving exactly P2/P7/P8/P9's stated fields and nothing else, never touching grounding,
  routing, or provisioning DECISIONS — are in scope for this unit (my recommendation, there) or need a
  separate, operator-titled unit. Until ruled, gates for the fields named in this hole are not authored:
  writing them now would be guessing at a shape nobody has decided, the exact inversion of "the reviewer
  and builder are forbidden from inventing the product API" (`docs/07` header).

---

## 4. Mutants — deferred to acceptance, correctly empty now

`mutants/` is empty and that is correct (`gates/README.md`): a mutant patches an implementation, so it
cannot precede one. At acceptance, after the builder greens G-L57-a/b/c/d/e, the reviewer writes — against
the now-frozen gate and the now-existing implementation — at minimum:

- **refused-as-error** — make a refusal terminate as an `error` event instead of `result` → `G-L57-a` red.
- **fabricated refused class** — emit `class:"refused"` on the terminal envelope → `G-L57-a` red (the value
  is not in the closed set; a shell keyed on it would silently stop matching the real wire the day this
  reverts).
- **reordered progress lane** — emit `guard` before `adjudication` → `G-L57-b` red.
- **dangling citation** — cite a `chunk_id` absent from `/v1/library`'s response → `G-L57-c` red.
- **merged shape** — add a `why` field to the citation object (or a `chunk_id` to a worth-a-look row) →
  `G-L57-d` red.
- **method-open route** — leave `/v1/roster` (or any System-backing read) accepting `POST` → `G-L57-e` red
  (already the measured HEAD state — the first honest mutant pass here may simply BE landing the fix).

Until then, `mutants/` stays empty.

## 5. Change log

| Date | Change | Reason |
|---|---|---|
| 2026-09-21 | Created. `gates/L5.7` gate-authored against `docs/design/L5.7-unified-shell.md` P1–P11, before any L5.7 implementation exists. G-L57-a/b/c/d/e written; P1/P4/P10/P11-client named LIVE holes per the `gates/L5` H1 precedent; P2/P7/P8/P9's undeclared backend fields named H-L57-1 and forked to `D-15` rather than gated or guessed. | Operator approved the design canvas 2026-09-21 (`d0daca555`) and set Q-L5.7 to be gated next, ahead of open findings absent a blocking HIGH — none of the open HIGH findings (`24GROUND-P36/37/38`, `24LINEAGE-P5`, `24CONF-P13`) blocks the already-dogfooded build itself, so none forecloses this work under that ruling. |
