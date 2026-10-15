# CONTRACT — `gates/grounding-scope-purpose-noun` (`G-SPN`) — A SECOND PURPOSE NOUN AFTER "for"

**Reviewer-authored against `OPEN-FINDINGS.md` `24GROUND-P53` (HIGH for dogfood — the v1-bar-blocking
over-refusal arc), gate-first, on top of the already-ACCEPTED `gates/grounding-premise-construction`
(`G-PCX`, whose `G-PCX-head` carve-out — "use" after "for" — is the first member of this same purpose-
noun family) and `gates/grounding-fronted-redundancy` (`G-FRA`, a DIFFERENT guard on the SAME premise,
whose `ctl_dropped` row this unit's own measurement found to be a live regression risk for the naive
fix — see §0).** `docs/00-PRODUCT.md` §2-§3 and `ops/conductor/ADDENDUM.md` §4's V1 LINE pin (the
grounding over-refusal stream) govern. Read `24GROUND-P53`'s row body and `ops/24GROUND-P41-LIVE-evidence/
P53-candidate-rows.md`'s group C ("adjunct guard, scope") in full; this contract gates three of that
group's eleven rows (1, 13, 15) — see the scope note below before assuming this closes the row or the
group.

---

## §0 CONTAMINATION, DECLARED FIRST

**This reviewer read `api/grounding/support.go`'s `dropsScopeAdjunct`/`scopeAdjunctHeads`/`adjunctGuard`,
`gates/grounding-premise-construction/CONTRACT.md` (`G-PCX`, in full, including its own `head`/`headop`/
`foot` mechanisms and its `ctl_moved_primarily` note), and `gates/grounding-fronted-redundancy/CONTRACT.md`
(`G-FRA`) before authoring this file** — unavoidable, the same reason every sibling grounding unit's own
§0 gives, and especially load-bearing here because **this unit's own premise is byte-identical to a premise
three other units already gate** (`G-PCX`'s `foot`/`headop`/`ctl_moved_primarily`/`ctl_relocated_primarily`;
`G-FRA`'s `bare`/`the-bare`/`ctl_relocated`/`ctl_dropped`/`ctl_no_referent`). Every measurement below uses
that SAME full premise text, byte-identical to `G-FRA`'s own `chunk` constant (`ops/24GROUND-P41-LIVE-
evidence/p43-candidate-rows.json` row 0) — not a shortened stand-in — because a first attempt at this
unit's own isolation, using a trimmed one-sentence premise, measured a DIFFERENT (and wrong) answer than
the full table-row premise does (see the regression finding below); `24COND-GATELIVE-1`'s "never a
hand-built, shortened premise" discipline is not optional scaffolding here, it is what caught the mistake.

**MEASURED, disposable in-package probe (`package grounding`, calling `ChunkBacksClaim`/
`ChunkBacksClaimWithFallbackDocScopedReason` directly; written, run, and deleted this session — `git diff`
on `support.go` is empty, `git status --short` clean before/after modulo the pre-existing
`ops/conductor/DIGEST-20261015.md` edit):**

- At HEAD, `grounding.ChunkBacksClaim` REFUSES `admit-01`/`admit-13`/`admit-15` (this unit's three rows,
  `ops/24GROUND-P41-LIVE-evidence/p53-candidate-rows.json`), each via `reason="adjunct-guard"`
  (`ChunkBacksClaimWithFallbackDocScopedReason`'s raw zeroReason, not inferred).
- A candidate fix — adding `self-defence` to `dropsScopeAdjunct`'s existing per-word purpose-noun
  carve-out (the same `if clean[i] == "for" && clean[i+n] == "use" { continue }` shape `G-PCX-head`
  already uses for "use") — flips all three to **ADMITTED**, confirming the mechanism: `dropsScopeAdjunct`
  reads "for self-defence" as a scope-RESTRICTION ("the clause holds only in this case"), when it is in
  fact the same PURPOSE elaboration reading `24GROUND-P43` mechanism C (`gates/grounding-frame-precision`)
  and `G-PCX-head` already carve out for a gerund and for "use" respectively — "used FOR SELF-DEFENCE" is
  WHAT FOR, exactly as "used FOR AIMING"/"for USE with the SA80" are, not a condition restricting when the
  clause holds.
- **The same candidate fix, measured against the control this unit authors (`ctl-exclusively-01`,
  reviewer-authored — no natural same-passage control exists in `p53-candidate-rows.json`'s own 14-row
  table for this passage): stays REFUSED, via `reason="non-entailment"`** — an independent, guard-free
  backstop catches the overclaim ("exclusively"), the same "both halves" shape `G-FRL`'s own `ctl-*-causal-
  inversion` rows establish.
- **THE REGRESSION THIS MEASUREMENT FOUND, NOT ASSUMED: the SAME candidate fix, run against
  `G-FRA`'s own already-ACCEPTED `ctl_dropped` row (claim `"L22A2 is used primarily by dog handlers."`,
  the identical full table-row premise) ALSO flips — from REFUSED to ADMITTED.** `ctl_dropped`'s claim
  drops BOTH "vehicle and helicopter crews" AND "for self-defence" and reassigns "primarily" to "dog
  handlers" alone — a different, wrong claim about WHO the clause's "primarily" modifies, not merely a
  purpose-noun drop. `G-FRA/CONTRACT.md`'s own text already flags this row's refusal as resting entirely
  on `dropsScopeAdjunct` firing over the dropped "for self-defence" (an "over-determined" control, by that
  unit's own words) — this measurement confirms directly that an UNSCOPED fix to that firing is exactly
  the failure mode `G-FRA`'s own author worried about without yet having a fix to test it against.
  **`G-FRA`'s OTHER two controls (`ctl_relocated`, `ctl_no_referent`) do NOT flip** — both stay refused via
  `reason="non-entailment"` under the same candidate fix, confirming they are independent of this
  mechanism exactly as `G-FRA/CONTRACT.md` already states. **`G-PCX`'s own `ctl_moved_primarily`** (same
  shape as `G-FRA`'s `ctl_dropped`, on the `foot` premise) was ALSO measured under the same candidate fix
  and, unlike `ctl_dropped`, stays REFUSED via `non-entailment` — so the two "over-determined" controls
  named across `G-PCX`/`G-FRA` do not fail identically; only `G-FRA`'s `ctl_dropped` is a live regression
  risk, measured, not both by inference from one measurement.

**What this means for the fix this unit's gate demands, named here so the builder does not re-derive it
by trial and error.** A fix must admit this unit's three rows WITHOUT merely exempting the literal word
"self-defence" (or any fixed noun) from `dropsScopeAdjunct` unconditionally — that shape is MEASURED to
reopen `G-FRA`'s `ctl_dropped`. The property these three admit rows share, and `ctl_dropped` does NOT, is
that the admit rows retain the OTHER coordinated object of "by" (in `admit-01`/`admit-13`, the claim
omits "vehicle and helicopter crews" entirely — see §1's own corollary for why that is still safe — but
does not REASSIGN "primarily" to a group the premise does not say it modifies; in `admit-15`, the claim
keeps BOTH "by" objects verbatim). `ctl_dropped` reassigns "primarily" onto "dog handlers" alone, which
the premise does not state (the premise's own "primarily" modifies "vehicle and helicopter crews", not
"dog handlers"). A correct fix therefore cannot be purely a `dropsScopeAdjunct`-local, syntactic carve-out
unless it also independently verifies that no OTHER part of the sentence was altered the way `ctl_dropped`
alters it — by widening `dropsScopeAdjunct`'s own carve-out with a scope condition, or by routing the
purpose-noun case through a check that still lets an unrelated mechanism (frame/entailment) catch a
reassigned modifier. Which of these the builder picks is not pinned here, per `docs/03`'s own method —
only the property, and the regression it must not cause, are.

**What this does NOT license.** No arm below names `dropsScopeAdjunct`, `scopeAdjunctHeads`, a closed word
list, or a call order — every arm is a (chunk, claim) pair and a verdict, so a fix shaped as a lexicon
entry, a parse rule, or a semantic classifier all pass or fail identically, PROVIDED it also passes the
regression check named in §6.

**Scope, named here so no later reader has to re-derive it.** `24GROUND-P53`'s group C names eleven rows
(1, 8, 13, 15, 22, 25, 44, 51, 55, 61, 66). **This unit gates exactly three: 1, 13, 15 — all on ONE
passage (the L22A2 table row), all dropping only the purpose-reading "for self-defence" phrase, nothing
else.** Explicitly OUT OF SCOPE, named as residuals (§5), not silently folded in: `8` (a paraphrase —
"shortened carbine variant" restated as a predicate nominal — that this sandbox's lexical fallback cannot
bridge even with the purpose-noun carve-out applied; MEASURED: still refused via `non-entailment` with the
candidate fix in place); `44` (MEASURED this session to be refused via `reason="frame-guard"`, NOT
`adjunct-guard`, at current HEAD — the evidence file's own `first_refusing_stage` for this row was recorded
against an earlier commit and this sandbox's lexical backend now routes it through a different guard
first; a different, unmeasured mechanism, not this one); `51`/`66` and their natural controls `c10-on-51`/
`c07-on-66` (MEASURED: isolate cleanly to `dropsScopeAdjunct` exactly like this unit's three rows, but
require the REAL on-box entailer to actually flip to ADMITTED — this sandbox's lexical fallback refuses
both via `non-entailment` even with the guard disabled, the identical "paraphrase the lexical backend
cannot bridge" shape `gates/grounding-fronted-lead/CONTRACT.md` §0/§5 names for `admit-37`/`admit-57`);
`55`/`61` (same "needs the real entailer" shape, unmeasured further); `22` (a vacuous claim, "M82A1 is
mentioned," not a fact-preservation question); `25` (a hard-wrapped mid-sentence line artefact, named by
`P53-candidate-rows.md`'s own "also seen" section as a likely SEPARATE cause, not measured here).

---

## §1 THE PROPERTY — `SPN-1`

> **`SPN-1` — "for" FOLLOWED BY A CLOSED-CLASS PURPOSE-DENOTING NOMINAL ("self-defence", alongside
> `G-PCX-head`'s already-carved-out "use") NAMES WHAT AN ACTIVITY IS FOR, NOT A CONDITION THE MAIN
> CLAUSE'S TRUTH IS RESTRICTED TO.** `dropsScopeAdjunct`'s `scopeAdjunctHeads` table reads "for" as a
> RESTRICTION head by default (`support.go`'s own comment: "the clause holds of the stated case only") —
> correct for "rated FOR a continuous duty cycle", wrong for "used FOR SELF-DEFENCE", which states the
> activity's purpose, not a restricting circumstance. A claim that keeps the sentence's main clause while
> dropping such a phrase entirely, retaining none of its content tokens, must be **ADMITTED** — exactly
> the reading `24GROUND-P43` mechanism C (gerund) and `G-PCX-head` (nominalised "use") already establish
> for the SAME head, extended here to a second nominal.
>
> **Corollary, `SPN-2` — THIS IS NOT A LICENSE TO ALSO DROP OR REASSIGN THE CLAUSE'S OTHER COORDINATED
> MATERIAL.** A claim that, alongside dropping "for self-defence", ALSO drops the sentence's OTHER named
> object of "by" ("vehicle and helicopter crews") AND reassigns a scalar/frequency modifier ("primarily")
> to a group the sentence does not say it modifies — `G-FRA`'s own accepted `ctl_dropped` row — states
> something the sentence does not, and must stay **REFUSED**. MEASURED (§0) to be a LIVE regression risk
> for the naive fix, not a hypothetical: `SPN-1` cannot be satisfied by a fix that exempts the word
> "self-defence" unconditionally, only by one that also keeps `ctl_dropped` (§6's required regression
> check) refused.
>
> **Corollary, `SPN-3` — THIS DOES NOT REOPEN `G-PCX` OR `G-FRA`.** Both units' own admit/control rows
> (`foot`, `headop`, `bare`, `the-bare`, `ctl_moved_primarily`, `ctl_relocated_primarily`, `ctl_relocated`,
> `ctl_no_referent`) are UNTOUCHED — this unit's own fixture reuses the identical premise but adds three
> FRESH claims of its own, and §6 requires both sibling suites to be re-run, unmutated, at acceptance.

---

## §2 DISPOSITION — none frozen here, by design

Same reasoning as `G-PCX/CONTRACT.md` §2 and `G-FRL/CONTRACT.md` §2: this is not a new way a claim can be
wrong, it is an existing guard, built to stop one way a claim can be wrong, refusing a claim over material
that is itself inert (a purpose elaboration, not a restricting condition). Whatever disposition the sibling
units already require for a genuinely restriction-bearing "for" phrase (a real condition, a real exception)
is untouched; this unit only requires that a claim dropping "for self-defence" and nothing else structural
must be **ADMITTED**, and that `G-FRA`'s `ctl_dropped` shape must stay **REFUSED**.

---

## §3 WHAT THIS UNIT'S GATES OBSERVE

**Direct calls to `grounding.ChunkBacksClaim`**, the same discipline every sibling grounding unit already
establishes. No arm reads `dropsScopeAdjunct`'s internals — only the boolean `ChunkBacksClaim` returns.
The premise is copied VERBATIM from `ops/24GROUND-P41-LIVE-evidence/p43-candidate-rows.json` row 0 (the
SAME full table-row chunk `G-PCX`'s `foot` and `G-FRA`'s own `chunk` constant already use — §0 explains
why the full premise, not `p53-candidate-rows.json`'s own shorter `unit_that_states_the_fact` field, is
required). The three admit claims are copied VERBATIM from `ops/24GROUND-P41-LIVE-evidence/
p53-candidate-rows.json` (`admit-01`, `admit-13`, `admit-15`); `ctl-exclusively-01` is reviewer-authored
(§0: no natural same-passage control exists for this passage in that file, measured refused independent
of the guard before being frozen here).

| arm | what it observes | at HEAD |
|---|---|---|
| `G-SPN-admit-01` | **`dropsScopeAdjunct` gap: "for self-defence" dropped, "and by dog handlers" kept.** The claim states a fact the cited sentence plainly asserts, dropping only the purpose-reading "for self-defence" phrase — refused today because the function reads it as a scope restriction. | RED — refused |
| `G-SPN-admit-13` | **The same gap, with the definite article.** `"The L22A2 is used by dog handlers."` Included because `24GROUND-P53` measured it as a separate live casualty, not because it is a second mechanism. | RED — refused |
| `G-SPN-admit-15` | **The same gap, keeping BOTH `by`-objects and only dropping "for self-defence."** `"...is used primarily by vehicle and helicopter crews and dog handlers."` — proves the fix must work even when the OTHER coordinated material the admit-01/13 rows omit is present, so a fix cannot be "drop everything except one named entity." | RED — refused |
| `G-SPN-ctl-exclusively` | **Control: keeps the SAME drop (no "for self-defence") but overclaims exclusivity** (`"...is used exclusively by dog handlers."`). Must stay REFUSED. MEASURED (§0): refused independent of `dropsScopeAdjunct` (via `non-entailment` once the guard is bypassed) — confirms a fix here cannot be "the purpose-noun's vocabulary need never survive," only that dropping it, alone, is not an overclaim. | green (refused, correctly, today) |
| `G-FRA-ctl_dropped` (REUSED, not owned) | **The regression check `SPN-2` names.** `G-FRA`'s own accepted control, same premise, claim `"L22A2 is used primarily by dog handlers."` — drops "vehicle and helicopter crews" too and reassigns "primarily". Must stay REFUSED. **MEASURED (§0) to be a LIVE regression for the naive fix** — this row is NOT this unit's own admit/control fixture (it belongs to `gates/grounding-fronted-redundancy`, unmutated) but is re-asserted here, reading `G-FRA`'s own test file, as the acceptance-time regression gate (§6). | green (refused, correctly, today) — **must stay green after any fix** |

**BOTH HALVES**: `G-SPN-admit-01`/`-13`/`-15` are where `24GROUND-P53` group C is live for this one
mechanism, these three rows; `G-SPN-ctl-exclusively` and the reused `G-FRA-ctl_dropped` are what stop a fix
from treating "drops a for-self-defence phrase" as sufficient, on its own, for admission.

**MEASURED AT AUTHORING** (`CGO_ENABLED=1 go test -tags gate -run TestGroundingScopePurposeNoun -v
./gates/grounding-scope-purpose-noun/`, this box, default lexical backend): `G-SPN-admit-01`/`-13`/`-15`
**FAIL, all three admit-rows refused**; `G-SPN-ctl-exclusively` **PASS** (correctly refused). See §4 for
the verbatim run. `G-FRA-ctl_dropped` is NOT re-asserted by this unit's own test file (it lives in
`gates/grounding-fronted-redundancy`, which this unit does not import or duplicate) — §6 requires it be
re-run, unmutated, as part of this unit's own acceptance mutant pass, exactly as `G-PCX/CONTRACT.md` §3
already requires for its own cross-unit regression concerns.

**Why no real-on-box-entailer arm is owed, same reasoning as `G-PCX-headop`'s own §3.** `dropsScopeAdjunct`
is called from `adjunctGuard`, a backend-independent precondition checked before either Entailer backend is
ever consulted — so the GUARD's behaviour cannot vary by backend. This CONTRACT does not claim the
production, real-entailer measurement is thereby redundant; it is the reason these three rows were chosen
out of group C's eleven in the first place (§0) — the other eight either need the real entailer to confirm
end-to-end (unmeasured by this reviewer, this sandbox) or are a different, unmeasured mechanism (§0's
scope note).

---

## §4 FIXTURE — verbatim run at authoring

```
$ CGO_ENABLED=1 go test -tags gate -run TestGroundingScopePurposeNoun -v ./gates/grounding-scope-purpose-noun/
--- FAIL: TestGroundingScopePurposeNoun (admit rows)
    G-SPN-admit-01: want ADMITTED, got REFUSED
    G-SPN-admit-13: want ADMITTED, got REFUSED
    G-SPN-admit-15: want ADMITTED, got REFUSED
--- PASS: TestGroundingScopePurposeNoun (control rows)
    G-SPN-ctl-exclusively: REFUSED (correct)
FAIL
```

(Exact test output reproduced in the review round's own `REVIEW-*.md`; the test file's own `census` helper
is what prints this shape, copied from `gates/grounding-fronted-lead`'s identical harness.)

---

## §5 NAMED RESIDUALS — surfaced, not buried

1. **`admit-08`** — same passage, same mechanism-adjacent, but the claim ("L22A2 is a shortened carbine
   variant.") is a paraphrase the lexical fallback cannot bridge even with the purpose-noun carve-out
   applied (MEASURED, §0: still refused via `non-entailment`). Whoever next has on-box entailer access
   should re-run this unit's own isolation probe against the real backend before assuming it is the same
   mechanism as the three rows gated here.
2. **`admit-51`/`admit-66` and their natural controls `c10-on-51`/`c07-on-66`** — isolate cleanly to
   `dropsScopeAdjunct` (MEASURED, §0), but need the real entailer to flip to ADMITTED; this sandbox's
   lexical fallback cannot bridge either paraphrase. Same shape, same disposition, as
   `gates/grounding-fronted-lead/CONTRACT.md` §5 item 1.
3. **`admit-44`** — MEASURED (§0) to be refused via `frame-guard` at current HEAD, not `adjunct-guard` —
   the evidence file's recorded `first_refusing_stage` for this row predates several intervening frame-
   guard amendments (`G-FCB` FCB-5 through FCB-10) and no longer matches this sandbox's behaviour. A
   different, unmeasured mechanism; not this unit's.
4. **`admit-55`/`admit-61`** — same "needs the real entailer" shape as item 2, not independently
   isolated further.
5. **`admit-22`/`admit-25`** — different shapes entirely (a vacuous mention-claim; a hard-wrapped
   mid-sentence line artefact `P53-candidate-rows.md`'s own "also seen" section already flags as a
   likely separate cause). Not measured further here.
6. **The rest of `24GROUND-P53`'s row (groups A/B/D/E minus the two rows `gates/grounding-fronted-lead`
   already gates, 44 of the row's 46 claims)** — frame-guard scope and hedge-restatement shapes, and the
   adjunct-guard FRONTED shapes beyond `G-FRL`'s own two rows, are unrelated mechanisms. This unit's own
   bar contribution, if the builder greens exactly these three rows and nothing else drifts: the record
   set's "supported claims admitted" count moves by up to 3 more. The row's own bar (41 of 46 + 8 of 8)
   stays far off; this is one more measured step, not a closure.

---

## §6 THE OWED CERTIFYING MUTANT (at acceptance, not now)

Per `PROMPT-REVIEW.md` §3, the mutant pass belongs to acceptance, after the builder has greened this gate
against real code — not authored now against code that does not exist. Shape recorded here so acceptance
is not a cold start:

1. **The unit's own mutant**: widen whatever fix lands to exempt "for" unconditionally from
   `scopeAdjunctHeads` (or to drop the purpose-noun check's own narrowing condition) — this must flip
   `G-SPN-ctl-exclusively` to ADMITTED, proving the fix's own scoping (not some other, coincidental guard)
   is what keeps that control refused.
2. **THE REQUIRED REGRESSION CHECK, not optional, not deferred**: `sh scripts/mutants.sh` is not enough —
   at acceptance, re-run `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-fronted-redundancy/...`
   and `./gates/grounding-premise-construction/...` IN FULL, unmutated, against the builder's actual fix.
   Both suites must stay 100% green, in particular `G-FRA`'s `TestGroundingFrontedRedundancy/control`
   (which contains `ctl_dropped`). **If the fix flips `ctl_dropped`, the fix is wrong, not this unit's
   gate** — §0/§1 SPN-2 named this exact risk before any fix existed, from direct measurement, not
   speculation. This is the same cross-unit regression discipline `G-PCX/CONTRACT.md` §3's own "re-run
   G-FPR/G-BKP unmodified and unaffected" sentence already establishes for this family of units.

---

## Change log (`docs/06` §3)

| Date | Change | Reason |
|---|---|---|
| 2026-10-15 | Created. Gate-authored against `24GROUND-P53` (HIGH for dogfood), group C, before any fix exists, scoped to the three rows on one passage this reviewer's own sandbox isolation measurement (§0) could confirm end-to-end, with a measured (not speculative) regression risk against `G-FRA`'s `ctl_dropped` named and required as an acceptance-time check (§6). | `ops/conductor/ADDENDUM.md` §4's work-selection rule (continuing `24GROUND-P53`, the same HIGH finding `gates/grounding-fronted-lead` gated group D of, this round) and arc-slot-2's "gate the mechanism, not the word" guidance. |
