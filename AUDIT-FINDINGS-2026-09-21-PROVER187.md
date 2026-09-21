# AUDIT-FINDINGS-2026-09-21-PROVER187 — out-of-loop falsifier, pass 187

HEAD at start: `dd4b794cf` (previous pass: 186 at `0aebf037a`, `AUDIT-LOG.md`). Units accepted since 186:
`gates/grounding-support` SUP-3 amendment (`24GROUND-P38`, builder `892f7445d`, reviewed `577abcd05`
ACCEPTANCE) and the `24CONF-P16` documentation/probe fix (builder `a8a856739`, reviewed `e7c87ceb0`). Both
falsified this pass, by execution, in `api/grounding` — a disposable in-package test written, run, and
deleted before this pass ended; `git status --short` confirms no trace in the live tree
(`ops/conductor/DIGEST-20260921.md` modified by the conductor loop, `ops/conductor/.driver.lock/` untracked
scaffolding — neither touched by this pass).

## Finding 1 — `24GROUND-P40` (filed): SUP-3's all-or-nothing and-clause split reopens `24GROUND-P38`'s own graft when one clause is quantity-less

**Property claimed:** SUP-3 (`892f7445d`, `api/grounding/support.go`'s `splitAndClauses`/`splitClauseUnits`)
closes the same-sentence, "and"-joined, no-period fact-boundary gap `24GROUND-P38` found — a claim can no
longer graft one and-joined clause's entity onto a different clause's value, because `factBacks` now checks
each and-clause independently rather than pooling the whole line into one bigram bag.

**Effect measured.** `CGO_ENABLED=1 go test ./api/grounding/... -run TestProver187_HedgeClauseReopensAndClauseGraft -v`
(disposable, deleted):

- Chunk: `"The pump was recently inspected and the primary loop operates at a pressure of 47.3 bar and the
  secondary loop operates at a pressure of 12.1 bar."` — three and-joined clauses; the first (`"the pump was
  recently inspected"`) is a plain lead-in with NO quantity of its own.
- Claim: `"The secondary loop operates at a pressure of 47.3 bar."` — a straight numeric fabrication
  (chunk's secondary loop is 12.1 bar, not 47.3; 47.3 is the PRIMARY loop's value).
- `ChunkBacksClaim(chunk, claim)` = **`true`** — **FABRICATION ADMITTED**, want `false`.
- Isolating control, hedge clause removed (byte-identical two-clause G-SUP-l fixture): `ChunkBacksClaim` =
  `false` — correctly refused, confirming the hedge clause specifically is what defeats the split, not some
  other confound.
- Isolating control, the TRUE fact through the SAME hedge-clause chunk (`"The secondary loop operates at a
  pressure of 12.1 bar."`): `ChunkBacksClaim` = `true` — correctly admitted, confirming the mechanism works
  normally on genuine facts; the hole is specific to the fabrication path, not a blanket refusal regression.
- Position-independence: the identical fabrication with the hedge clause moved to the MIDDLE (`"The primary
  loop operates at a pressure of 47.3 bar and the pump was recently inspected and the secondary loop operates
  at a pressure of 12.1 bar."`) also `ChunkBacksClaim` = `true` — not a leading-position artefact.

**Mechanism.** `splitAndClauses` (`support.go:~975-1015`) is deliberately ALL-OR-NOTHING: it cuts a line on
every "and" it finds, but if ANY resulting segment's `extractQuantities` comes back empty, the whole function
returns the line UNSPLIT (`support.go:1010-1012`, comment: *"some side asserts no quantity of its own: not an
independent-clause split"*). The doc comment on this rule (`support.go:996-999`) claims it is *"conservative
in the same direction as `splitSentences`' own doc comment (a mis-split only ever REFUSES more, never ADMITS
a recombination it shouldn't)"* — true for the case the comment is reasoning about (a WRONGLY-cut compound
subject), but the fallback path it lands on when it declines to split is not neutral: an unsplit multi-clause
line is exactly `24GROUND-P38`'s own original vulnerable state, pooling ALL clauses' tokens into one bag for
condition (3)'s bigram-SET check. `numericGuard` (`support.go:1138`, called before the lexical entailer on the
now-unsplit "fact") does not save this either: it only asks whether SOME quantity anywhere in the sentence
entails the claim's quantity, with no entity binding — it was never built to catch a value attached to the
WRONG entity, which is precisely why condition (3)'s bigram-adjacency check exists and precisely what pooling
defeats. So a lead-in/hedge clause with no number — an entirely ordinary technical-writing shape ("the unit
was recently inspected and…", "per the maintenance log, the pump operates at…") — silently downgrades a
multi-fact and-joined sentence back to the pre-P38 unsplit behaviour for EVERY clause in the line, not only
the quantity-less one.

**Why the gate and mutants missed it.** `gates/grounding-support`'s G-SUP-l/m/n/o/p fixture rows (added this
same round for `24GROUND-P38`) are the only fixtures exercising the and-clause axis, and every one of them is
built from clauses that ALL independently carry a quantity (two-clause `l`/`m`, three-clause middle-entity
`n`). None samples a clause with ZERO quantities mixed into an otherwise-fabricable multi-fact line — the
axis literally has no substitution point in the authoring rule, the identical structural gap class `24GROUND-
P23`/`P38` themselves were found through (checked against the actual fixture file,
`gates/grounding-support/g_sup_a_lexical_overlap_is_not_a_support_relation_test.go:154-208`, read in full).

**Reachability.** Constructed, not yet observed live on the shipped corpus: `gates/L1.3/fixtures/grounding-
corpus/coolant-spec.txt` line 7 (`"The secondary loop runs cooler, at 31.0 bar, and uses pump code
QX-1190."`) DOES hit the all-or-nothing non-split today (its second clause, `"uses pump code QX-1190"`, has
no bare-digit quantity token — `QX-1190` fails `numTokenRe`) but the line carries only ONE quantity total, so
there is nothing to graft within it; the hole needs a line with a quantity-less clause AND two-or-more
quantity-bearing clauses, which the shipped corpus does not currently contain but ordinary technical prose
plausibly does (the same "constructed, not yet confirmed live" posture pass 185 recorded for the parent
finding). Graded HIGH on structure, same reach class as `24GROUND-P38`/`P39`: a direct fabrication admission
through an ALREADY-ACCEPTED trust-path fix, no adversary beyond ordinary prose shape, in the unit whose whole
purpose was closing exactly this fabrication class.

**Fix shape, as a property, not code:** the all-or-nothing fallback must not treat "one segment lacks a
quantity" as "leave the whole line pooled." Either (a) drop only the quantity-less segment(s) from the
and-clause split and still independently check the remaining quantity-bearing segments (the segments that
DO carry a number are exactly the ones `24GROUND-P38`'s graft targets), or (b) if the conservative all-in-one
behaviour is kept for genuinely ambiguous cases, it must not silently re-admit the pooled-bigram graft
condition (3) already contains — i.e., the fallback path itself needs the entity-binding check `24GROUND-P38`
established, not a reversion to the pre-fix pooling.

## Finding 2 — `24CONF-P17` (filed): `admittedBySBLCarveOut` classifies by co-occurrence, not by what the span actually dropped

**Property claimed.** The `24CONF-P16` fix's commit message and in-file comments state
`admittedBySBLCarveOut` (added to `zz_p17_punctuation_cost_probe_test.go`, `a8a856739`) "names that class
using the SAME discriminator `support.go` applies" (the production `dropsScopeAdjunct`/`dropsFrontedAdjunct`
functions) so that the P17 cost probe "only fails on genuinely unexplained REFUSED → ADMITTED moves" —
i.e. it is meant to certify, for each admitted span, that THIS SPECIFIC admission is explained by the claim
having dropped the sentence's own SBL/SBLF baseline-condition adjunct.

**Effect measured.** `CGO_ENABLED=1 go test ./api/grounding/... -run TestProver187_SBLCarveOutIsCoOccurrenceNotCausation -v`
(disposable, deleted), against the real shipped sentence (`gates/L1.3/fixtures/grounding-corpus/coolant-
spec.txt:3`, `"The primary coolant loop operates at a nominal pressure of 47.3 bar under standard load."`):

- `admittedBySBLCarveOut(sentence, span)` where `span` = the FULL sentence verbatim, dropping nothing at all
  → **`true`**. A span that drops nothing cannot have been admitted BECAUSE it dropped the SBL adjunct — there
  is nothing for SBL-1/SBL-2 to have exempted.
- `admittedBySBLCarveOut(sentence, span)` where `span` = `"the primary coolant loop operates at a nominal
  pressure of 470 bar."` — a fabricated, WRONG number (470, not 47.3), the "under standard load" adjunct never
  mentioned or dropped by name, an admission mechanism (if any fired) that would have nothing to do with SBL
  → **`true`** again — MISCLASSIFIED as "explained by SBL-1/SBL-2."
- Honesty check, same payload against the real production path: `ChunkBacksClaim(sentence, span)` = `false`
  — `numericGuard` correctly refuses "470" against the sentence's "47.3" today, so this exact payload is a
  **dormant** blind spot, not a currently live fabrication path.

**Mechanism.** `admittedBySBLCarveOut` (`api/grounding/zz_p17_punctuation_cost_probe_test.go`, added by
`a8a856739`) checks two things: (1) does `span`'s content-token set contain a `valueFlagWords` word
("nominal"/"rated"/"typical") ANYWHERE, and (2) does the FULL `sentence` contain a `scopeAdjunctHeadLen`
match immediately followed by a `baselineConditionMarkers` word ANYWHERE (or, for the fronted case, does the
pre-comma lead read as one). Neither check asks whether the SPECIFIC adjunct phrase found in (2) is actually
ABSENT from `span` — which is the one question the real `dropsScopeAdjunct`/`dropsFrontedAdjunct` it claims to
mirror always asks (`support.go:2744-2753`'s `dropped` loop: `phraseToks` must have NONE of its tokens present
in `claimSet`). So the test-file discriminator is a co-occurrence check ("does this shape exist somewhere in
this sentence, and does that word survive somewhere in this span") standing in for a causal one ("did dropping
THIS adjunct produce THIS span"), and the two diverge on any span that keeps the adjunct, drops something else
entirely, or is admitted for a wholly unrelated reason.

**Why this matters given the shipped corpus has exactly one SBL-eligible sentence today, and why it is not
oversold as a live hole.** The corpus's ONE nominal-flagged sentence (`coolant-spec.txt:3`) sits in the same
neighbourhood as three OTHER admission mechanisms this same date range has been actively finding fresh holes
in on adjacent sentences — `24GROUND-P38`'s and-clause graft (Finding 1 above), `24GROUND-P39`'s paragraph-
crossing `admitsBlockRelocation` (65 unexplained spans, filed by the conformance auditor, still OPEN). The
`admittedBySBLCarveOut` check's entire job is to be the backstop that catches ANY future admission on this
sentence for a reason OTHER than the one named exception. Measured here: if a future admission ever lands on
this exact sentence via a DIFFERENT mechanism while the span happens to retain "nominal" (extremely likely,
since "nominal" is literally the sentence's own load-bearing value-flag word and any partial-fact projection
of it keeps rich text around that word), the probe will silently bucket it as "explained" and never
`t.Fatalf` — precisely the failure mode `24CONF-P16` was filed to correct in the FIRST place (a known-false
safety claim sitting uncorrected because nothing forced a re-check). The dormant/live distinction is honestly
characterised above: TODAY, `numericGuard` happens to independently catch the one constructed payload tried,
so this is not (yet) a live fabrication path — it is a soundness gap in the probe's OWN safety net, on the
probe's single highest-traffic sentence, at the exact moment that sentence has become the most contested piece
of text in the whole grounding arc.

**Why the gate/mutants and reviewer round missed it.** `zz_p17_punctuation_cost_probe_test.go` is explicitly
non-gate (`PROMPT-BUILD §3`) and untested by any `gates/` mutant sweep; `REVIEW-r179`'s acceptance discharged
the REWORDING obligation (striking the "safe by construction" language) and reviewed the 48/48 reconciliation
count, but nothing in that round re-derived `admittedBySBLCarveOut` against the ACTUAL per-adjunct-dropped
semantics of `dropsScopeAdjunct` it was supposed to mirror — the two functions were compared by their stated
intent ("same discriminator"), not by execution against a case where they diverge.

**Fix shape, as a property, not code:** `admittedBySBLCarveOut` should test the same thing
`dropsScopeAdjunct`/`dropsFrontedAdjunct` test — that the SPECIFIC baseline-condition phrase found in the
sentence is ABSENT from the span's own token set — not merely that the pattern and the flag word each occur
somewhere in their respective texts. The cheapest correct fix is likely to call the production functions
directly (`dropsScopeAdjunct(sentence, contentTokens(span))` / `dropsFrontedAdjunct`) rather than
re-implementing a looser proxy in the test file, which would also delete the duplication this file's own
comment flags as a re-derivation risk ("read here rather than re-derived, so a change to either list is
picked up... without a second edit" — true for the WORD LISTS, not true for the actual per-occurrence drop
logic, which IS re-derived, more loosely, right below that comment).

## Cleared

- Both disposable probes (`zz_prover187_hedge_clause_test.go`, `zz_prover187_sbl_carveout_proxy_test.go`)
  deleted before this pass ended; `git status --short` shows no trace (only the conductor loop's own
  `ops/conductor/DIGEST-20260921.md` modification and untracked `.driver.lock/`, neither touched here).
- `892f7445d`'s claimed regression sweep (G-FRC `r2`, G-FPS/G-FPP `e1` content floors) not independently
  re-run this pass — out of scope for a probe pass whose target was the NEW and-clause mechanism specifically;
  no reason to doubt the builder's own reported 18/18 given both isolating controls above behaved exactly as
  the mechanism's design predicts.

## §3 TRIPWIRES, re-proven by execution this pass

- `sandbox-denies-network` (LIVE, `TestG12a_NetworkDeniedByEnforcement`, `./gates/L1.2/`) — PASS.
- `provenance-never-launders` (tier, LIVE, `TestG13e_MlxLabelledSwapStillRefused`, `./gates/L1.3/`) — PASS.
- `record-append-only` (`TestG22a_RecordIsAppendOnly`, `./gates/L2.2/`) — PASS.
- `no-unauthenticated-file-read` (`TestGStoreI_TraversalTagFailsClosed`, `./gates/STORE/`) — PASS.
- `seal-fails-closed` — UNREACHABLE-THIS-PASS, standing (non-interactive sandboxed session, no console/
  hardware access — consistent with every recent pass's own mark, not newly blocked this session).

`just tripwire` — fresh GREEN (deterministic subset, foreground). `sh scripts/citations.sh --check` —
`cited=358 resolving=353 declared=0 violations=0`. `sh scripts/lineage.sh --check` — `violations=0 files=375
json-bindings=10`. `CGO_ENABLED=1 go test -tags gate -run TestG09 ./gates/D0/` — PASS.

## §4b — intent check

Re-read `docs/00` before judging (working summary re-checked against the file, not from memory): both
findings above reach `docs/00-PRODUCT.md:47`'s IMMUTABLE no-fabrication line directly — a `measured`, cited
answer that states a number the corpus does not, for the entity claimed. No drift candidate this pass; both
units under scrutiny (SUP-3, the P16 probe fix) are themselves direct responses to that same line, not
scaffolding reached through a chain of loop-introduced justifications.

## PROBE CLASSES run this pass

(1) direct adversarial construction against the newly-accepted and-clause mechanism, targeting the specific
conservative-fallback branch its own doc comment names, with two isolating controls (hedge removed; true fact
through the same hedge chunk) and one position variant (leading vs medial hedge). (2) direct unexported-
function comparison between a test-file discriminator and the production function it claims to mirror,
using a minimal pair (a span that drops nothing) to prove the two ask different questions, then a realistic
adversarial pair (wrong number, adjunct untouched) to characterise the practical gap, then a live-path check
(`ChunkBacksClaim`) to honestly bound today's reachability rather than assume it. (3) full §3 tripwire
re-execution. (4) §4b re-check against the frozen file.

**NOT RUN, gap visible:** no sweep of `gates/L1.3` livegate for whether Finding 1's shape appears in ANY other
corpus document beyond `coolant-spec.txt`; no attempt to construct a live (not dormant) exploit of Finding 2
via a mechanism OTHER than a wrong bare number (e.g. an entity-swap fabrication that keeps the correct digit);
`gates/L5.7` (SwiftUI/frontend) untouched by this Go-side pass, same standing gap prior passes have named.
