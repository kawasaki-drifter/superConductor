# PHASE D — the analyst: design one-pagers (D1–D4)

Design checkpoint per `ops/CAMPAIGN-2026-09-10.md` PHASE D + its 2026-09-11 amendment. No code below
this line. Evidence base: dockets #3, #5, #9, #10 in `ops/DEPLOY-WINDOW-RECORD-2026-09-10.md` — every
one is a question answerable by ONE inferential step over grounded content, or a question whose
ANSWER-LEVEL properties (not per-claim properties) were wrong. Grounded in the current code: the
closed class set already carries `Inferred` (`api/envelope/envelope.go:47`) and the lattice
(`api/grounding/provenance.go`) already forbids laundering up — nothing emits `Inferred` today. The
mission record already has a bounded, `Kind`-filterable reader (`Store.Query`, `services/knowledge/
store.go:663`) — the substrate D3 needs already exists as the transparency/worthalook surfaces' own
read path.

Recommendations only. The reviewer rules; the operator rules on anything that changes what the
product IS. Build order at the end.

---

## D1 — the inferred class, made real

**The gap, pinned (docket #10).** The corpus knows the answer distributed across two table rows (SA80
assault-rifle row, L119A1 carbine-designated-a-rifle row) and never states it as one sentence. Every
draft that tried to state it as one sentence fell into the L119A1 lexical trap and got refused —
honest per-draft, FalseRefused per-question. The right answer is a step of reasoning OVER two already-
measured facts, and the product has no mechanism to serve that step: `class=inferred` exists in the
type system and has never been emitted.

**What an inference is.** A generator-authored step whose PREMISES are `class=measured` claims — each
independently cited, each already gate-certified by the SAME veto every other measured claim on this
answer passes through — and whose conclusion is labeled `inferred`, never `measured`. The inference
itself is never NLI-verified (there is no single corpus span to entail it against); it is DECLARED,
not certified. The wire and the glass say so in fixed, server-authored text — `"inferred from: <cited
premises>"` — never composed client-side, same discipline as B3/B7's deliberate-refusal text.

**Trigger.** Runs only when the ordinary claim pipeline would otherwise REFUSE (empty-or-all-
ungrounded, per A4/B3's existing definition) AND the retrieval set already fetched for this turn — no
new retrieval — contains **two or more** measured claims relevant to the question, each independently
verified against a DIFFERENT chunk. One premise is a restatement, not an inference, and restating a
refused draft under a new class name is exactly the laundering vector this design exists to foreclose
— **the ≥2-distinct-chunk-premise floor is load-bearing, not a tuning knob.** Zero or one relevant
measured claims ⇒ ordinary refusal. No premise, no inference.

**Closure rule (the hard boundary).** Every citation on an inferred claim MUST already be a citation
on a `measured` claim in this turn's served set. Enforced structurally, server-side, the same way
`wireCitation` resolution already works (citations are resolved from the admitted set, never taken
from what the model names) — never a new retrieval, never a new veto call, never a citation the model
invents at the inference step. This is the literal answer to "what the analyst may NOT draw": nothing
whose premises aren't in the served claim set. The class is assigned BY THE PIPELINE, unconditionally,
never trusted from a model-proposed token — same defense-in-depth pattern `services/agent/class.go`
already uses (`closeClass`) for the four canonical classes.

**Worked example (docket #10, the acceptance test).**
- Premise 1 (measured, cites the SA80 table row): *"List_of_equipment states SA80 — Assault rifle
  (L85A2/A3)."*
- Premise 2 (measured, cites the L119A1 table row): *"List_of_equipment states L119A1 — Carbine
  (officially designated and treated as a rifle)."*
- Inference (inferred, both cited): *"The SA80 is the Army's standard assault rifle — i.e. its
  service rifle; the L119A1 is a special-forces carbine designated a rifle."*

**Forbidden example (the boundary, named).** The analyst may NOT infer unit issuance, quantity, or
recency from the same two rows — no measured claim in the served set states any of that, so there is
no premise for it. It may NOT lean on a REFUSED draft (the Colt C8/L115A3 guesses) as a premise even
though the generator drafted them first — only claims that reached `class=measured` are eligible.

**Wire.** `servedOnly()` (`cmd/scd/verbs.go:218`) today drops everything but `measured` "by the same
anti-laundering logic" as computed/future classes — that filter needs a NAMED exception for `inferred`
claims that pass the closure rule above, not a blanket loosening. The glass renders inferred claims in
a visually distinct lane from measured claims, never merged into one undifferentiated list — same
"progress distinct from answer" discipline B6 already established for sources-consulted vs
claims-asserted.

**Dependency.** Do not ship ahead of D4's structural premises-certified check (see Build order) — an
unmeasured "inferred" is exactly the correct-idea/unvalidated-implementation shape this project has
stopped four times already (A2-fix, A2-fix-2, reranker, AlignScore).

---

## D2 — the answer-level owner

**The gap, pinned four ways (dockets #3, #5, #9, and the pattern note under docket #6): no component
judges the CLAIM SET as an answer.** Per-claim grounding is sound and has been for three phases; what
was never built is the thing that looks at the whole served set the way an analyst reading the reply
would. Four judgments, four dockets:

1. **Completeness** (docket #5, five-eyes). A surviving subset of a membership-shaped question (UK/NZ
   refused, GCHQ/SIS measured) must not present as complete. Distinct from B3's existing partiality
   COUNT: this is a semantic judgment — does the question's shape imply an enumerable set at all?
   Recommend starting from a small, closed set of question-shape patterns ("who is/are", "what are the
   members/types of") rather than a learned shape classifier — this corpus has punished exactly that
   kind of generalization three times (A2-fix's Title-Case reuse, the reranker, AlignScore). A shape
   match sets a FLAG; the flag selects among fixed, pre-authored server text (never composed) — same
   as B3's partiality strings.

2. **Consistency** (docket #3, taiwan). **This is the deferred B3 STEP 2c check, landing here as
   ruled.** Mutually exclusive values for one slot (2049/2039/2025 all "the" invasion date) must
   demote the set from a joined answer to explicitly-enumerated alternatives with shared/distinct
   citations. This is a MERGE, not authoring: the claims' own already-cited text ships unchanged, only
   the wire STRUCTURE changes — an `alternatives` grouping wrapping the same claim objects, instead of
   N independent claims presented as jointly true.

3. **Near-duplicate collapse** (docket #9, Bolton's eight footnotes). Detection should be the cheap,
   auditable move first: claim-text-minus-the-varying-token match (the eight claims are one template
   sentence differing only in a footnote-index digit), in the spirit of the lowercase-twin
   discriminator's own preference for simple corpus-grounded checks over fuzzy/semantic ones. Collapse
   to ONE served claim carrying all contributing citations plus a count ("stated in 8 places"), REMOVE
   the siblings. Whether embedding-similarity near-dup detection is worth the risk for
   non-template paraphrase dups is left to the reviewer — flagged, not decided, consistent with how
   this campaign treats every open axis.

4. **Relevance** (docket #9, "measured-and-meaningless"). Docket #9's specific defect is mostly NOT
   D2's to own: **24INGEST-P4** (apparatus-text as `retrieval_text`-class, navigable never a citing
   premise, already scoped to Phase C) removes footnote-index claims from the candidate pool before D2
   ever sees them. D2's relevance duty is the residual backstop — a served claim whose subject doesn't
   match the question's asked-about entity/predicate gets LABELED tangential/supplementary rather than
   silently presented as primary. Do not build a relevance model to substitute for P4's ingest fix;
   that would be curing the ingest defect's symptom at the answer layer instead of its source.

**Constraint (given, restated as the hard boundary).** D2 runs PRE-SCREEN (`screened ⊇ streamed`,
24REDACT-P2) — i.e. it sits between `AssembleAnswer`/`AssembleReport` and `Guardrail.Screen`, so
nothing it drops needs screening and nothing it merges/labels escapes screening. It may REMOVE, MERGE,
or LABEL — it may NEVER author new claim text. Authoring is D1's, gated by D1's premise-closure rule;
a component that can both judge completeness AND write prose to fill the gap is the laundering path
docs/00 §3 exists to prevent.

**Wire.** Additive, fixed-vocabulary fields on `wireAnswer`/`wireReport`: a `completeness` enum
(`full`/`partial`/`partial_enumeration`), an `alternatives` grouping for consistency-demoted sets, and
a `merged_from` count+citation-list on a claim that absorbed near-duplicates. No free text from D2
itself anywhere on the wire.

---

## D3 — memory + conversation

Five constraints are RULED (2026-09-11 amendment), not open — this section proposes the substrate,
ranking, budget, wire, and window mechanics within them.

**No new store.** `Store.Query(ctx, Query{Limit, Kinds, Since})` (`services/knowledge/store.go:663`)
already reads the mission's own append-only `record` table, bounded, most-recent-first, filterable by
`Kind` (Question/Answer/Report/Computation) — the exact surface `/v1/transparency` and `/v1/worthalook`
already use. "Third store" is a PROVENANCE label (`mission | appliance | record`), not a third storage
engine — recall is this same reader, scoped to `Kind ∈ {Answer, Report}` and, at selection time,
`Class ∈ {Measured, Inferred}` — never `Ungrounded` (constraint 1's "refused/ungrounded record content
is never recalled" is a filter on this call, not new infrastructure).

**Two horizons, one mechanism.**
- **Recent (conversation window).** The current mission's own tail — `Query{Kinds:[Answer,Report],
  Limit: small}` — resolves a contextless follow-up's referent ("expand on the answer", docket #6/#7)
  against the operator's OWN sealed record instead of falling through to appliance-store retrieval,
  which is the literal root cause ticket #7 named. Recommend detecting referential follow-ups with a
  small closed pattern set ("expand on…", "what about…", bare "and X?"), not general anaphora
  resolution — scope to the pinned live case and named siblings, generalize later on evidence, per this
  campaign's own repeated discipline (name the axis, don't solve the space).
- **Whole-record (recall).** When a question references something established earlier but outside the
  recent tail, rank candidates with the SAME funnel already proven for corpus chunks (dense+BM25→
  RRF→Trim) applied to record-entry bodies instead of inventing a second ranking mechanism — one
  audited path, not two implementations of "rank text against a query" to keep in step
  (`record_custody.go`'s own stated reason for not duplicating `takeCorpusInventoryCustody`).

**Re-grounding (constraint 1).** A recalled entry replays through the VERIFIER stage only — does its
original citation still resolve, and does the current veto still back the claim text against it — NEVER
through the generator again. Recall is a re-verified quote, not a second authoring path; this mirrors
D1/D2's own boundary (never author, only judge/replay). Recommend UNCONDITIONAL re-grounding on every
recall, no staleness cache: the check is cheap (bounded set, no retrieval, verifier calls only) and
this project has been burned repeatedly by caches that silently go stale (store.db generation
mismatches, stale readiness files, the 24GATE-CENSUS drift). `Producer.Artefact`/`PromptVersion`
already on every envelope (`api/envelope/envelope.go:70`) make "superseded producer config" a direct
field comparison, not new bookkeeping — but re-ground regardless of whether it changed, for the same
reason: simpler to audit than a cache with its own invalidation bugs.

**Augments, never substitutes (constraint 2).** Recall candidates UNION with fresh corpus retrieval;
they never replace it. A recalled claim carries no override — it goes through the same closure/veto
treatment as a fresh citation, so if corpus and record disagree, the corpus retrieval simply stands
beside it, tagged, and the operator sees both.

**Wire (constraint 3).** `wireCitation.Store` gains a third legal value: `"record"`. Badge shows dual
provenance — original time AND re-grounded time — which needs a second timestamp the citation object
doesn't carry today; propose an additive `recalled_from{store:"record", original_time,
regrounded_time}` sub-object, omitted for non-recalled claims so existing consumers are unaffected
(same additive discipline B2's citation object itself was introduced with).

**Scope (constraint 4).** Already true structurally, nothing to build: `Store.Query` reads from
whichever mission is currently open, so recall is mission-scoped by construction. No cross-mission
recall is possible. Multi-operator scoping stays parked, as ruled.

**Drift detection (constraint 5).** When re-grounding fails, the terminal envelope carries a DECLARED
signal, never a silent drop and never a silent re-render as before — same "never silent" discipline as
A4/B3/B7. Recommend a PARALLEL counter to `RefusedClaims`, e.g. `DriftedRecall int` — a fresh refusal
("the corpus never supported this") and a drift ("the corpus used to, and no longer does") are
different operator-facing facts and collapsing them into one count would blur exactly the distinction
this capability exists to surface.

**Conversation mechanics.** No session/thread id in the request contract — recommend against that
redesign. "Conversation" == "this mission's recent tail," relying on the existing single-open-mission
model (if that assumption is wrong, this whole section's recent-horizon design needs revisiting —
flagged, not verified against a multi-mission code path). Budget: a small fixed K (3–5 recent
Answer/Report envelopes), not a token-budget-driven variable window — tune on measurement, don't guess
a number up front, per this campaign's own recurring lesson about pre-stated expectations becoming
alarms.

---

## D4 — instrument growth

**Gold set.** New `inferred` category: questions answerable ONLY by one inferential step. Each entry
states its expected PREMISES (which corpus facts must combine) — NEVER expected wording, same
authoring/checking separation as 0a/0b. Authored and checked by separate contexts.

**Verifier-set shapes for bad inference.**
- *Conclusion unsupported by premises* — premises are real and cited, but the stated conclusion isn't
  actually entailed by them (e.g. inferring relative commonality from two rows that state nothing about
  frequency).
- *Premise not entailed* — one of the cited "premises" isn't genuinely `class=measured` — i.e. D1's
  structural closure rule failed and an uncertified premise slipped through.

**Metrics.**
- `measured` stays measured-must-be-true — unchanged.
- `inferred` adds a TWO-PART bar. (a) **Premises certified** — mechanically checkable, gateable: every
  premise citation resolves to a `class=measured` claim in the served set. (b) **Conclusion follows** —
  NOT structurally checkable (it's a judgment about an argument, not a span-level NLI call) —
  adjudicated by a SEPARATE CONTEXT on a SAMPLE, reviewer-verified, periodic and paired-run-shaped, the
  same discipline as the gold set's own original 330, not run at gate-time on every pass.
- **FalseAnswered rule.** An inferred claim whose premises fail the structural check is FalseAnswered,
  full stop, regardless of whether its conclusion happens to be true — a claim is judged by its PATH,
  not only its truth (docs/00 §3, applied to a new class the same way it's applied to every other one).

**Why this comes first.** D4's structural premises-certified check is the acceptance bar D1 needs to
ship measured-safe rather than measured-by-vibes — without it there is no way to tell "inferred works"
from "inferred became the new place refused content goes to get served anyway," which is precisely the
shape this campaign has caught and stopped four times on other units.

---

## Build order (recommendation)

1. **D4 instrument** — gold `inferred` category + the structural premises-certified check + a small
   reviewer-verified conclusion-follows sample. Grow the instrument before the capability it measures,
   as every prior phase in this campaign has done (Phase 0 before A, the 64-screen before full runs).
2. **D1** — gated on (1) existing. Rifle question (docket #10) is the acceptance test.
3. **D2** — independent of D1/D4, can build in parallel. Suggested internal order: consistency
   (docket #3) first — it's the already-specified, already-deferred B3 check, lowest risk to land;
   then near-duplicate collapse (docket #9) — cheapest, most mechanical; then completeness and
   relevance last — both need new shape-classification judgment and carry the most risk of repeating
   this project's correct-idea/unvalidated-implementation pattern.
4. **D3** — largest new wire surface (third store, drift detection, conversation window), and recalls
   INTO whatever D1/D2 establish as measured/inferred/answer-level-judged. Land after D1 and D2 ship so
   recall has a stable target rather than compounding two kinds of new risk at once. Within D3: the
   recent-tail conversation-window fix (closes ticket #7's cross-store leakage root cause) is
   independently valuable and low-risk — consider landing it ahead of full whole-record recall if the
   reviewer wants ticket #7 closed sooner than the rest of D3.

Phase C's `24INGEST-P4` (apparatus-text class) and `24INGEST-P5` (table-row reassembly) are inputs
D1/D2 depend on for their pinned worked examples (the rifle table's premises are single-cell chunks
today; Bolton's footnotes need P4 to stop reaching the claim pipeline at all) but are scoped and
tracked separately per the campaign document — not redesigned here.
