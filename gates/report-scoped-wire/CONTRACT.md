# CONTRACT — `gates/report-scoped-wire` (`G-RSW`)

**Finding:** `OPEN-FINDINGS.md` `24REPORT-P1` (FEATURE-rank, `ops/conductor/ADDENDUM.md` "REPORT FROM NAMED
DOCUMENTS, SHAPED BY A TEMPLATE", 2026-10-15). **Design:** `ops/24REPORT-design/DESIGN.md` §"24REPORT-P1 —
scoped retrieval". **Residual closed:** `gates/report-scoped-retrieval/CONTRACT.md` §5 residual 1 — that
unit deliberately gated the `services/knowledge` retrieval-layer mechanism only and named the wire
integration as "real work [that] deserves a round that starts with it," recording a recommended shape so
it would not be re-derived. This unit is that round, built on exactly the recommended shape.

## §0 Authoring-time orientation (read, not yet built)

`docs/07-APP-API.md` §3 (rev 5, applied 2026-10-15) already states the frozen wire shape: `documents` —
optional `[]string` of library `doc_id`s (as `GET /v1/library` serves them) — on both `POST /v1/ask` and
`POST /v1/report`. Present ⇒ the retrieval funnel's candidate set is restricted to those documents BEFORE
fusion. Absent or empty ⇒ the whole corpus, unchanged. An unknown id ⇒ a 4xx naming it; the scope is never
silently widened.

Today (confirmed by reading, not assumed): `handleAsk`/`handleReport` (`cmd/scd/verbs.go:588,782`) decode
no such field; `streamAnswer`/`streamReport` (`verbs.go:838,1009`) take no scope parameter;
`retrieveKnown` (`verbs.go:1159`) takes no scope parameter; `verbEngine` (`verbs.go:47`) has no scoped
retrieval seam. This unit freezes all four additions. It does not touch `services/knowledge` — `G-RSR`'s
`RetrieveQuery.DocIDs` / `RetrieveDenseScoped` already exist and are reused, not re-gated.

## §1 Scope of THIS unit — the wire layer only, not `24REPORT-P2`/`P3`

This unit gates `documents` on `/v1/ask` and `/v1/report` exactly as `24REPORT-P1` specifies. The
`template` field (`24REPORT-P2`) and per-section composition (`24REPORT-P3`) are untouched — separate
units, separate CONTRACTs, not frozen or implied here.

**Self-knowledge store scoping is a named residual, not solved here** (§5 residual 1): `GET /v1/library`
serves rows from both the mission store and the appliance's own self-knowledge store, but this unit's
unknown-id check and scoped retrieval are frozen against the MISSION store's document ids only — the
appliance self-knowledge funnel (`queryAwareRetrieve`'s `s.selfStore` arm, `verbs_prod.go:249`) is opt-in
on question content already and is not threaded through `documents` by this unit.

## §2 The properties and frozen signatures

**Frozen additive signatures** (the builder implements; the gate below compiles against these):

- `verbEngine` (`cmd/scd/verbs.go`) gains two new fields, both nil-able, both additive — no existing field
  is touched:
  - `retrieveScoped func(query string, k int, docIDs []string) []knowledge.Chunk` — the query-aware,
    document-scoped retrieval seam. Production wires it to a function that calls the mission store's
    `Retrieve`/`RetrieveDenseScoped` with `RetrieveQuery.DocIDs: docIDs` (`G-RSR`'s own frozen signatures);
    `//go:build gate` wires it to a fixture closure (§3).
  - `knownDocIDs func() []string` — the fixed identity set a scope request is validated against.
    Production wires it to the mission store's `DistinctDocIDs` (already built, A3); `//go:build gate`
    wires it to the fixture corpus's own distinct `DocID` values. **nil ⇒ validation unavailable — see
    the safety property below; nil must never be read as "every id is known."**
- `retrieveKnown(query string, extra []knowledge.Chunk, docIDs []string) (grounding.KnownSet,
  []knowledge.Chunk, string, grounding.KnownSet)` — gains a third parameter. `len(docIDs) == 0` calls
  `e.retrieve` exactly as today, byte-for-byte (`RSW-regression`). `len(docIDs) > 0` calls
  `e.retrieveScoped(query, k, docIDs)` instead of `e.retrieve` — never both, never a union.
- `streamAnswer`/`streamReport` each gain a `docIDs []string` parameter, threaded straight through to
  their own `retrieveKnown` call (both call sites in `verbs.go`, plus the thread-dispatch call in
  `handleAsk`).
- `handleAsk`'s and `handleReport`'s request structs each gain `Documents []string
  \`json:"documents,omitempty"\`` (docs/07 §3's field name).

**`RSW-1` (ask, correctly scoped, admits):** `POST /v1/ask {"question":"gate scoped-retrieval probe",
"documents":["fixture-doc-1"]}` — `fixture-doc-1` is the known chunk's own document id. The served answer
still carries a `class:"measured"` claim with text `composeBaseClaimText` citing `fixture-known-1`,
unchanged from the unscoped case — scoping to the chunk's own document must not cost the admission.

**`RSW-2` (ask, wrongly scoped, drops):** the identical request, scoped instead to `"documents":
["fixture-doc-5"]` (a different, genuinely-existing document — `fixture-known-2`'s own id, NOT the
known chunk's). The claim carrying `composeBaseClaimText` must NOT be served `class:"measured"` — scoping
away from the only document that backs it must cost exactly that admission, the real defect this unit
exists to make impossible to regress on. (The claim's Text survives per `AssembleAnswer`'s own preserved-
text rule — this property asserts on `Class`, the same idiom `G-INJ-a` already uses.)

**`RSW-3`/`RSW-4` (report, same two arms):** the identical two requests against `POST /v1/report
{"request": "..."}` with the same `documents` values. `streamReport` must thread the scope through the
SAME `retrieveKnown` call `streamAnswer` does — a defect that wires the scope on one verb and not its
sibling is exactly what two independent arms (one per verb) exist to catch.

**`RSW-5` (unknown id refuses, both verbs):** `POST /v1/ask {"question":"gate scoped-retrieval probe",
"documents":["fixture-doc-does-not-exist"]}` and the same `documents` value on `POST /v1/report` must each
return a 4xx **before any SSE stream opens** (no `Content-Type: text/event-stream`, no `result` event) —
docs/07's "never silently widened" is a request-shape refusal, not a degraded-but-served answer. The error
body must NAME the unknown id (`fixture-doc-does-not-exist`), not a generic message — a refusal a caller
cannot act on is the same failure class `docs/04`'s absence-handling antipatterns already name.

**`RSW-6` (regression, byte-identical):** `documents` ABSENT and `documents: []` (present, empty) on the
SAME question (`"gate scoped-retrieval probe"`, no other field touched) must produce byte-identical
terminal `result` envelopes on `/v1/ask` — proving the additive field changes nothing when unused, the
same discipline `G-RSR`'s own `RSR-3` already proved one layer down.

**`RSW-7` (safety: scope requested, no scoped seam):** this property is BUILDER-LATITUDE, not a fixture
assertion the gate can drive under `-tags gate` (the fixture binary always wires `retrieveScoped`/
`knownDocIDs` once built — a nil seam only exists pre-fix or in a deliberately degraded build). Recorded
here instead as a frozen REQUIREMENT the mutant pass at acceptance enforces structurally: a request naming
a non-empty `documents` when `e.retrieveScoped == nil` must refuse (5xx), never silently fall through to
`e.retrieve` unscoped. A mutant that deletes this guard is owed at acceptance (§6).

## §3 Harness

Black-box HTTP, the `gates/verb-injection`/`gates/ask-dispatch` idiom exactly: clone HEAD, `just run` with
`SCD_BUILD_TAGS=gate`, POST real SSE requests at the real daemon, parse the terminal envelope. No import
check, no in-isolation call of `retrieveKnown` — the EFFECT on the wire is what this unit observes, because
a scope that is correctly threaded through `services/knowledge` (G-RSR) but wired to the wrong parameter
one layer up would look identical to a reviewer reading source and invisible to anything but a real request.

This unit does **not** modify `fixtureCorpus` or any of its existing retrieval closures
(`plainRetrieve`/`scaleSeededRetrieve`/`fuseSeededRetrieve`) — `gates/report-scoped-retrieval/CONTRACT.md`
§1's own warning about this exact fixture file (a shared dependency of roughly a dozen ACCEPTED units at an
exact chunk count and selectivity boundary) applies here unchanged. The fixture corpus already carries five
distinct `DocID` values (`fixture-doc-1`…`fixture-doc-5`, one per existing chunk) — sufficient for both
scoping arms without adding a sixth chunk. The recommended `retrieveScoped` fixture closure (not frozen,
latitude for the builder): `plainRetrieve(query, k)` then a Go-side filter by `DocID` — a post-filter is
correct HERE because the fixture corpus is five rows, not `wideK`; the scale property belongs to `G-RSR`
alone, already proven.

## §4 Fixture shapes

None new. Reuses `fixtureCorpus` (`cmd/scd/verbs_gate.go`) verbatim: `fixture-known-1`/`fixture-doc-1` (the
admitted chunk `composeBaseClaimText` cites) and `fixture-known-2`/`fixture-doc-5` (a genuinely different,
existing document to scope to for the wrongly-scoped arm). The probe question `"gate scoped-retrieval
probe"` is a fresh literal, checked against every existing `gateAskedAbout(msgs, "...")` keyword in
`verbs_gate.go` at authoring (`glacial`, `convoy`, `unbacked`, `miscased`, `projection`, `upgrade`,
`frameclass`, `absencecap`, `absencescope`, `ajax`, `espresso budget`, `what did you just say`, `scalecheck
seed`, `scalecheck echo`, `threadfuse echo`) — none match, so only the unconditional base claims
(`composeBaseClaimText`/known-1, the bait/poison claims) are proposed, keeping the fixture's existing poison
claims out of this unit's own assertions' way.

## §5 NAMED RESIDUALS

1. **Self-knowledge store scoping** (§1) — `documents` validates and scopes against the mission store only;
   an id naming an appliance self-knowledge document is treated as unknown (refused) by this unit's own
   `RSW-5`, which is conservative-safe (refuse rather than silently search the wrong store) but not the same
   as supporting it. Revives if/when a report or ask needs to scope into appliance documentation by id.
2. **`template`/`24REPORT-P2` and per-section composition/`24REPORT-P3`** — untouched, not this unit (§1).
3. **The unknown-id error's exact status code** is frozen as "a 4xx," not a specific code — `400` is the
   existing sibling convention in both handlers (`strings.TrimSpace` checks above) and is the builder's
   default absent a reason to choose otherwise; this CONTRACT does not require a specific one so that a
   future wire-error-shape unification is not blocked on this unit's own acceptance.
4. **`RSW-7`'s guard** is latitude, not a fixture-driven RED/GREEN pair (§2) — the mutant pass at
   acceptance is this residual's only certification, by construction (delete-the-guard mutant, §6).

## §6 THE OWED CERTIFYING MUTANTS (at acceptance, not now)

Per `RSW-1`…`RSW-6`, one real-defect mutant each at minimum:
1. Delete the `len(docIDs) > 0` branch in `retrieveKnown` (always calls `e.retrieve`) — `RSW-2`/`RSW-4`
   must go RED (the wrongly-scoped arm wrongly keeps admitting).
2. Swap `e.retrieveScoped`/`e.retrieve` (call scoped when empty, unscoped when non-empty) — `RSW-1`/`RSW-3`
   must go RED (the correctly-scoped arm starts losing its admission).
3. Drop the unknown-id check entirely (never refuses) — `RSW-5` must go RED on both verbs.
4. Delete the `RSW-7` guard (silently fall through to `e.retrieve` when `retrieveScoped == nil` and scope
   was requested) — exercised structurally, not by a fixture RED/GREEN pair (§5 residual 4); the mutant
   pass records how this was certified given the harness cannot drive a nil seam against the fixture
   binary.
5. Every sibling unit touching `cmd/scd/verbs.go`'s shared request-decode/dispatch path (`gates/ask-
   dispatch`, `gates/verb-injection`, `gates/L3.7`, `gates/verbs-substance`) re-run unmodified, confirmed
   to stay green — this unit's additive fields must not perturb any existing wire behaviour.
