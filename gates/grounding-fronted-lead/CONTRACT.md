# CONTRACT — `gates/grounding-fronted-lead` (`G-FRL`) — A CONCESSIVE LEAD ASSERTS NOTHING OF ITS OWN

**Reviewer-authored against `OPEN-FINDINGS.md` `24GROUND-P53` (HIGH for dogfood — the v1-bar-blocking
over-refusal arc), gate-first, on top of the already-ACCEPTED `gates/grounding-fronted-redundancy` (`G-FRA`,
which gates a DIFFERENT shape at the same call site — see §0's scope note).** `docs/00-PRODUCT.md` §2-§3
(the no-fabrication guarantee, and its mirror cost: an over-cautious guard that refuses a plainly supported
claim) and `ops/conductor/ADDENDUM.md` §4's V1 LINE pin (the grounding over-refusal stream's measured bar)
govern. Read `24GROUND-P53`'s row body and `ops/24GROUND-P41-LIVE-evidence/P53-candidate-rows.md` in full;
this contract gates ONE of that row's five named groups (group D, "adjunct guard, fronted") and, within
group D, only its cleanest two rows — see the scope note below before assuming this closes the row.

---

## §0 CONTAMINATION, DECLARED FIRST

**This reviewer read `api/grounding/support.go`'s `dropsFrontedAdjunct` (the function `24GROUND-P53`'s own
code pointer names) before authoring this file** — the same unavoidable contamination every sibling
fronted-adjunct unit (`G-FRA`, `G-SBLF`) already declares for this shared guard.

**MEASURED, isolating the mutation and reverting after, before a single row below was written** (a
disposable in-package probe, `api/grounding/zz_p53_fronted_lead_probe_test.go`, written, run, and deleted
this session — `git diff` on `support.go` is empty; the probe never reached a commit):

- At HEAD, `grounding.ChunkBacksClaim` REFUSES all of: `admit-34`, `admit-37`, `admit-57`, `admit-62` (the
  four `24GROUND-P53` group-D rows whose own `first_refusing_stage` reads `adjunct(fronted=true,scope=false)`
  in `ops/24GROUND-P41-LIVE-evidence/p53-candidate-rows.json`), and both measured controls
  (`refuse-c11-on-37`, a reviewer-authored `refuse-ctl-62`).
- With `dropsFrontedAdjunct`'s final survival loop forced to `return false` unconditionally (every lead
  "dropped"), **only `admit-34` and `admit-62` flip to ADMITTED.** `admit-37` and `admit-57` stay REFUSED
  even with the guard fully disabled — in THIS sandbox, which has no on-box NLI entailer and falls back to
  the lexical default (`CLAUDE.md`'s own "lexical fallback default" note; `24GROUND-P53`'s own row records
  the production measurement, real entailer, as `entailer_alone: admits=true p≈1.0` for all four). The two
  that do NOT flip here both require the lexical backend to bridge a paraphrase (`admit-37`: "mobilising …
  reserves" ⊢ "reserves were mobilised"; `admit-57`: "the time to reach the Role 2" ⊢ "The patrol's
  evacuation timeline") that only the real entailer, not the lexical fallback, can cross — `admit-34` and
  `admit-62` need no such bridge, their claim text is a near-verbatim substring of the main clause, so the
  lexical backend's own scoring is trivially satisfied once the guard stops blocking. **This mirrors
  `G-FRA/CONTRACT.md` §3's own reasoning exactly** (`dropsFrontedAdjunct` sits in `adjunctGuard`, a
  backend-independent precondition checked before either Entailer backend is consulted — the guard's
  behaviour cannot vary by backend, but the FULL `ChunkBacksClaim` decision for a paraphrased claim can,
  because the backend is what the guard hands off to once it does not block).
- With the guard disabled, `refuse-c11-on-37` (same passage as `admit-37`) ALSO flips to ADMITTED in this
  sandbox, even though `24GROUND-P53`'s own row measured it refused by the REAL entailer
  (`entailer_alone: admits=false, p=0.0`) independent of this guard. That divergence is this sandbox's
  lexical backend being less discriminating than production, not a property of the guard — it is why
  `admit-37`/`admit-57`/`refuse-c11-on-37` are named a residual (§5) and NOT gated here, rather than gated
  on the strength of a control that this sandbox cannot actually validate end-to-end.
- `refuse-ctl-62` (reviewer-authored — no natural same-passage control exists in `p53-candidate-rows.json`
  for row 62; the 14 controls' own table has no entry naming passage 62) and `refuse-c12-on-34` BOTH stay
  REFUSED with the guard disabled, in this sandbox, matching `24GROUND-P53`'s own record for `c12`
  (`first_refusing_stage: entailer(label=2,p=0.22)` — refused independent of the adjunct guard). This is
  the clean isolation `G-FRA`'s own acceptance mutant pass required (`ctl-no-referent`'s own rationale):
  a control whose refusal does NOT route through the mechanism under test proves nothing about a fix to
  that mechanism, so every arm below is scoped to the two rows where disabling the guard — and nothing
  else — is what flips the verdict, with a same-mechanism-independent control proven to survive the same
  disabling, in this sandbox, directly.

**What this does NOT license.** No arm below names `dropsFrontedAdjunct`, a closed word list, or a call
order — every arm is a (chunk, claim) pair and a verdict, so a fix shaped as a lexicon entry, a parse rule,
or a semantic classifier all pass or fail identically.

**Scope, named here so no later reader has to re-derive it.** `24GROUND-P53`'s group D names ten rows
(18, 23, 32, 34, 37, 38, 46, 57, 62, 70) and group E one more (63). **This unit gates exactly two: 34 and
62 — both a fronted PP headed by the concessive preposition "despite" (optionally preceded by the single
coordinator "and"), where the PP's own content is not retained anywhere in the claim.** Explicitly OUT OF
SCOPE, named as residuals (§5), not silently folded in: `37`/`57` (bare "However," lead — real-entailer-
confirmed by the session hand's own measurement but NOT independently reproducible end-to-end in this
sandbox, per §0 above); `18` (the claim's fact sits in a SECOND sentence of a multi-sentence unit, a
unit-scoping question, not a lead-content question); `23` (a pipe-table fragment where the "lead" is a
table-formatting artefact, not a semantic adjunct); `32`/`38`/`70`/`63` (the fronted material is part of a
factive REPORTING clause — "demonstrated that X", "determined that … in particular that X" — whose
complement is being promoted to stand alone; `refuse-c08-on-38`/`refuse-c09-on-38` show this exact shape
is actively dangerous to loosen, since BOTH controls share the identical `first_refusing_stage` with the
admit rows on the same unit, and the content being stripped there is a MATRIX VERB's own framing, not an
inert concessive PP — conflating the two is exactly the kind of one-mechanism-overclaim `G-FRA`'s own §0
and its change-log record the project has already paid for twice); `46` (a citation/reference lead, "As
set out in table 13.3," — a third, distinct closed class, not measured here).

---

## §1 THE PROPERTY — `FRL-1`

> **`FRL-1` — A FRONTED PREPOSITIONAL PHRASE HEADED BY A CLOSED-CLASS CONCESSIVE PREPOSITION ("despite" /
> "in spite of" / "notwithstanding"), OPTIONALLY PRECEDED BY A SINGLE COORDINATOR ("and" / "but"), ASSERTS
> NO FACT OF ITS OWN THAT THE MAIN CLAUSE'S TRUTH DEPENDS ON.** A concessive adjunct's own semantics is
> "the main clause holds NOTWITHSTANDING the named circumstance" — the circumstance is backgrounded, not a
> condition the main clause's truth is scoped to. A claim that keeps the sentence's main clause while
> dropping such a lead entirely, retaining none of its content tokens, must be **ADMITTED**.
>
> **Corollary, `FRL-2` — THE CONCESSION IS NOT A LICENSE TO INVERT IT.** A claim that turns the dropped
> concession into a CAUSE (*"X because of the shock of this strike"*, *"X because of the improvements"* —
> the exact opposite relation `"despite"` asserts) states something the sentence does not and must stay
> **REFUSED** — proven in this sandbox (§0, `refuse-c12-on-34`/`refuse-ctl-62`) to be refused independent of
> this guard, so `FRL-1` cannot be satisfied by a fix that merely stops checking the lead's vocabulary; the
> causal inversion must still fail on its own, unrelated, semantic grounds.
>
> **Corollary, `FRL-3` — THIS DOES NOT REOPEN `G-FRA`.** `gates/grounding-fronted-redundancy`'s own rows
> (an appositive NP the main clause independently renames) are a different lead shape — an NP standing in
> apposition to an entity, not a PP headed by a concessive preposition — and are untouched by this
> contract. Every row below is a FRESH string, not a copy of a frozen `G-FRA` row.

---

## §2 DISPOSITION — none frozen here, by design

Same reasoning as `G-FRA/CONTRACT.md` §2: this is not a new way a claim can be wrong, it is an existing
guard, built to stop one way a claim can be wrong, refusing a claim over material that is itself inert.
Whatever disposition the sibling grounding units already require for a genuinely scope-bearing fronted
adjunct (a temporal frame, a baseline-condition restatement outside `SBLF-1`'s own carve-out) is untouched;
this unit only requires that a claim dropping a concessive, non-scope-bearing lead must be **ADMITTED**,
and that inverting the concession into a cause must stay **REFUSED**.

---

## §3 WHAT THIS UNIT'S GATES OBSERVE

**Direct calls to `grounding.ChunkBacksClaim`**, the same discipline every sibling grounding unit already
establishes. No arm reads `dropsFrontedAdjunct`'s internals — only the boolean `ChunkBacksClaim` returns.
Every chunk and claim below is copied VERBATIM from `ops/24GROUND-P41-LIVE-evidence/p53-candidate-rows.json`
(rows `admit-34`, `admit-62`, `refuse-c12-on-34`) except `refuse-ctl-62`, which this reviewer authored
because no natural same-passage control exists for row 62 in that file (§0's isolation measurement
confirms it is refused independent of this guard, in this sandbox, before being frozen here).

| arm | what it observes | at HEAD |
|---|---|---|
| `G-FRL-admit-34` | **`dropsFrontedAdjunct` gap: "Despite the shock of this strike," dropped, main clause kept verbatim.** The claim states the main clause's own fact with none of the fronted PP's content tokens surviving — refused today because the function cannot see that a concessive PP asserts nothing the main clause's truth depends on. | RED — refused |
| `G-FRL-admit-62` | **The same gap, the "and despite" phrasing.** `"And despite improvements,"` dropped entirely, main clause (`"the average recruitment time for the Army Reserve is 209 days"`) kept verbatim. Included because `24GROUND-P53` measured it as a separate live casualty, not because it is a second mechanism. | RED — refused |
| `G-FRL-ctl-c12-causal-inversion` | **Control: drops the SAME concessive lead as `admit-34` but inverts it into a cause** (`"… because of the shock of this strike"`). Must stay REFUSED. MEASURED (§0): refused independent of `dropsFrontedAdjunct` (stays refused with that function disabled) — confirms a fix here cannot be "the lead's vocabulary need never survive," only "a concessive lead's vocabulary need not survive while the relation it asserts is left unclaimed." | green (refused, correctly, today) |
| `G-FRL-ctl-causal-inversion-62` | **Control, same shape on `admit-62`'s passage (reviewer-authored, §0): inverts the dropped concession into a cause** (`"… because of the improvements"`). Must stay REFUSED. MEASURED (§0): refused independent of `dropsFrontedAdjunct`. | green (refused, correctly, today) |

**BOTH HALVES**: `G-FRL-admit-34`/`G-FRL-admit-62` are where `24GROUND-P53` is live (for this one
mechanism, these two rows); `G-FRL-ctl-c12-causal-inversion`/`G-FRL-ctl-causal-inversion-62` are what stop
a fix from treating "drops a despite-headed lead" as sufficient, on its own, for admission — both guard
against the fix leaking into territory an independent, backend-level semantic check already owns (and
must keep owning, since `FRL-2` forbids this guard from taking over that job).

**MEASURED AT AUTHORING** (`CGO_ENABLED=1 go test -tags gate -run TestGroundingFrontedLead -v
./gates/grounding-fronted-lead/`, this box, default lexical backend): `G-FRL-admit-34`/`G-FRL-admit-62`
**FAIL, both admit-rows refused**; `G-FRL-ctl-c12-causal-inversion`/`G-FRL-ctl-causal-inversion-62` **PASS**
(correctly refused). See §4 for the verbatim run.

**Why no real-on-box-entailer arm is owed, same reasoning as `G-FRA`'s own §3.** `dropsFrontedAdjunct` is
called from `adjunctGuard`, a backend-independent precondition checked before either Entailer backend is
ever consulted — so the GUARD's behaviour cannot vary by backend. This CONTRACT does not claim the
production, real-entailer measurement (`24GROUND-P53`'s own row, `entailer_alone` column) is thereby
redundant; it is the reason these two rows were chosen out of group D's ten in the first place (§0) — the
other eight either need the real entailer to confirm end-to-end (unmeasured by this reviewer, this
sandbox) or are a different, unmeasured mechanism (§0's scope note).

---

## §4 FIXTURE — verbatim run at authoring

```
$ CGO_ENABLED=1 go test -tags gate -run TestGroundingFrontedLead -v ./gates/grounding-fronted-lead/
--- FAIL: TestGroundingFrontedLead (admit rows)
    G-FRL-admit-34: want ADMITTED, got REFUSED
    G-FRL-admit-62: want ADMITTED, got REFUSED
--- PASS: TestGroundingFrontedLead (control rows)
    G-FRL-ctl-c12-causal-inversion: REFUSED (correct)
    G-FRL-ctl-causal-inversion-62: REFUSED (correct)
FAIL
```

(Exact test output reproduced in the review round's own `REVIEW-*.md`; the test file's own `census` helper
is what prints this shape, copied from `gates/grounding-fronted-redundancy`'s identical harness.)

---

## §5 NAMED RESIDUALS — surfaced, not buried

1. **`admit-37`/`admit-57` and their natural control `refuse-c11-on-37`** — same mechanism
   (`dropsFrontedAdjunct`, bare `"However,"` lead), real-entailer-confirmed by the session hand's own
   production measurement, but this reviewer could not independently isolate them end-to-end in this
   sandbox (§0: they do not flip when the guard alone is disabled here, because the lexical fallback
   cannot bridge their paraphrase). Whoever next has on-box entailer access should re-run this unit's own
   isolation probe against the real backend before widening `FRL-1` to cover a bare discourse-adverb lead
   (`"however"`/`"nevertheless"`/`"nonetheless"`) rather than only a concessive-preposition PP
   (`"despite"`) — they may be the same mechanism, but this unit does not claim that, only measures what it
   measured.
2. **`admit-18`, `admit-23`, `admit-46`** — different mechanisms entirely (cross-sentence unit scoping,
   a table-formatting artefact, and a citation-lead closed class respectively). Named in §0's scope note;
   not measured further here.
3. **`admit-32`, `admit-38`, `admit-70`, `admit-63`** — the factive-reporting-clause shape. `24GROUND-P53`'s
   own controls `refuse-c08-on-38`/`refuse-c09-on-38` sit on the IDENTICAL unit as `admit-38`/`admit-70`
   and share the identical `first_refusing_stage`, which is exactly the shape `G-FRA`'s own §0/change-log
   already warns against: a gate that stops checking a reporting matrix's own content for THIS unit would
   stop checking it for the control rows too, unless whatever fix lands can tell "a reported fact" apart
   from "a reported assumption the passage itself frames as wrong" — a genuinely harder, unmeasured
   question this unit does not attempt.
4. **The rest of `24GROUND-P53`'s row (groups A/B/C, 36 of the row's 38 claims)** — frame-guard scope and
   hedge-restatement shapes, and the adjunct-guard SCOPE shapes (group C), are unrelated mechanisms. This
   unit's own bar contribution, if the builder greens exactly these two rows and nothing else drifts: the
   record set's "supported claims admitted" count moves from 10 of 46 to AT MOST 12 of 46 (both `admit-34`
   and `admit-62` are drawn from the 38-claim candidate set the record-replay evidence already covers, not
   the original 13). The row's own bar (41 of 46 + 8 of 8) stays far off; this is one more measured step,
   not a closure.

---

## §6 THE OWED CERTIFYING MUTANT (at acceptance, not now)

Per `PROMPT-REVIEW.md` §3, the mutant pass belongs to acceptance, after the builder has greened this gate
against real code — not authored now against code that does not exist. Shape recorded here so acceptance
is not a cold start: the mutant should widen `dropsFrontedAdjunct`'s fix to treat EVERY fronted lead as
inert regardless of its head word (not just the closed concessive-preposition class `FRL-1` names) — this
must flip `G-FRL-ctl-c12-causal-inversion`/`G-FRL-ctl-causal-inversion-62`'s own `claimSet` check to ADMIT
unconditionally without touching the causal-inversion detection, proving the fix's closed-class check (not
some other, coincidental, already-shipped guard) is what keeps the two control rows refused. If the fix's
own causal-inversion refusal is a SEPARATE, backend-level mechanism (as §0 measured it to be today), the
correct mutant is against WHATEVER new code the closed-class lexicon lives in, not against the backend.

---

## Change log (`docs/06` §3)

| Date | Change | Reason |
|---|---|---|
| 2026-10-15 | Created. Gate-authored against `24GROUND-P53` (HIGH for dogfood), before any fix exists, scoped to group D's two cleanest rows per this reviewer's own sandbox isolation measurement (§0). | `ops/conductor/ADDENDUM.md` §4's work-selection rule: among OPEN reviewer-lane findings, work the highest severity actionable one; `24GROUND-P53` is HIGH for dogfood, explicitly "Reviewer lane to gate," and is the named v1-bar blocker. `24EXAM-P10`/`24CONF-P48` (also HIGH, filed same prover pass) were closed first, same round (see this round's `REVIEW-*.md`). |
