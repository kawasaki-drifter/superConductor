# AUDIT FINDING — 24GROUND-P50 (HIGH) — PROVER PASS 209

**Where:** `api/grounding/support.go`, `mainClauseRenamesLead` (the `G-FRA` carve-out inside
`dropsFrontedAdjunct`, `24GROUND-P48` mechanism (a), accepted `65d26d433`).

**Property claimed** (`gates/grounding-fronted-redundancy/CONTRACT.md` §1, `FRA-1`): "A claim that names
the sentence's subject by a form the sentence itself also uses, **independently of its fronted segment**,
must not be refused merely for dropping that fronted segment entirely" — scoped explicitly to a fronted
segment that is "a purely descriptive, non-restrictive appositive NP **whose own referent the main clause
independently renames a second time**."

**The effect measured.** The code implementing `FRA-1` (`mainClauseRenamesLead`) never tests the premise
its own CONTRACT states — that `lead` (the fronted segment) is an entity-denoting NP with a referent at
all. It tests only the structure on the OTHER side of the comma: a short bare NP (≤4 tokens), closed by a
second comma, sharing no vocabulary with `lead`, that the claim repeats. Any sentence of the shape
`"FRONTED-MATERIAL, SHORT-NP, VERB..."` satisfies this regardless of whether `FRONTED-MATERIAL` is a
redundant appositive (the unit's own fixture) or a genuine, truth-conditioning frame.

Minimal pair, measured directly via `grounding.ChunkBacksClaim` (default lexical backend) and at the
`dropsFrontedAdjunct` function level, in a disposable white-box test
(`api/grounding/zz_prover209_fra_norenamee_test.go`, deleted after measurement; `git status --short` clean
before and after):

```
sentence = "In early trials, the XR90, achieved an 85 percent hit rate."
claim    = "The XR90 achieved an 85 percent hit rate."

frameGuard(sentence, claim)              = true   (passes -- does NOT independently refuse)
dropsFrontedAdjunct(sentence, claimToks) = false  (claims nothing was dropped -- WRONG)
ChunkBacksClaim(sentence, claim)         = true   (ADMITTED -- WANT false)
```

The claim drops the sentence's only scoping information (the achievement is scoped to early trials, not
general operation) and is wrongly admitted as if the two sentences assert the same thing. This is the same
shape `frameOperators`' own IRREALIS class comment calls "the purest form" of the no-fabrication violation
("a forecast wearing a corpus footnote") — here a trial-scoped measurement wearing an unscoped one.

**Why `frameGuard` does not independently catch it (ruled out, not assumed).** `frameGuard` is a SEPARATE,
backend-independent guard (`CONTRACT.md` §3's own hoist structure) that requires the claim to carry forward
any `frameOperators`-listed word in the sentence's lead clause. `frameOperators`' TEMPORAL RESTRICTION
class enumerates `when, whenever, while, whilst, until, till, after, before, during, temporarily,
initially, eventually` — it has no entry for `trial(s)`, `laboratory conditions`, `pilot phase`, or similar
scope-limiting technical-writing hedges. Confirmed directly: `frameGuard(sentence, claim) = true` (passes)
for the pair above, so nothing outside `dropsFrontedAdjunct` rescues the refusal.

**Reproduced on a second, more naturalistic pair** (two genuine appositives, the same punctuation style as
`G-FRA`'s own `L22A2` fixture), to rule out the first pair being a one-off construction:

```
sentence = "Following extended trials, the XR90, the production variant, achieved an 85 percent hit rate."
claim    = "The XR90, the production variant, achieved an 85 percent hit rate."

dropsFrontedAdjunct(sentence, claimToks) = false
ChunkBacksClaim(sentence, claim)         = true   (ADMITTED -- WANT false)
```

**A third construction was tried first and correctly stayed REFUSED — recorded as a cleared variant, not
folded into the finding, per this role's "record what you could not break too" discipline:**

```
sentence = "In early trials, the XR90, the lightweight variant, achieved a hit rate of 85 percent."
claim    = "XR90 achieved a hit rate of 85 percent."

dropsFrontedAdjunct(sentence, claimToks) = false  (the carve-out STILL wrongly fires, confirmed)
ChunkBacksClaim(sentence, claim)         = false  (correctly refused anyway)
```

Isolated directly: `orderOK` (the raw bigram/adjacency check, condition (3) of `sentenceBacksClaim`) is
`false` and `admitsBlockRelocation` is `false` for this pair. The claim here drops BOTH the lead ("In early
trials,") AND a second appositive ("the lightweight variant,") that sits between the renamed subject and
the verb; removing the second appositive independently breaks the `(XR90, achieved)` bigram the chunk never
writes adjacently (the chunk has `(XR90, lightweight)`), and `admitsBlockRelocation` does not treat a
straight excision-with-nothing-relocated as a block relocation. This is a coincidental mask, not a fix: the
second and third pairs above remove only the confound (no second appositive, or the second appositive kept
verbatim) and reproduce the over-admission cleanly. **This is exactly the "confounded by other guards"
shape passes 207/208 already documented for `G-PCX`'s own residual probing — isolating the cleanest case
rather than writing up every attempt.**

**Controls** (claim keeps the lead's own vocabulary, both reproducing pairs) correctly stay ADMITTED,
ruling out a broken test harness:

```
"In early trials, the XR90 achieved an 85 percent hit rate."                                    -> ADMITTED
"Following extended trials, the XR90, the production variant, achieved an 85 percent hit rate." -> ADMITTED (identical to sentence)
```

**Why the gate and its mutants missed it.** `gates/grounding-fronted-redundancy/CONTRACT.md` §5 residual 2
already names, in prose, that "a fronted segment that is NOT purely descriptive (a genuine
temporal/conditional frame that happens to share a word with the main clause)" is unmeasured and out of
scope. Two things follow from measuring it directly rather than trusting the prose: (1) the residual is
real and reachable through the exported `ChunkBacksClaim` entry point, not merely a theoretical gap in an
internal helper; (2) the residual's own phrasing is narrower than the actual gap — it frames the risk as
turning on "happens to share a word with the main clause," but the measured mechanism has **no vocabulary
check on `lead` at all**; it fires on ANY fronted material, descriptive or not, provided the structural
shape (short NP, second comma, no shared vocabulary with `lead`) matches. The unit's five fixture arms
(`G-FRA-bare`, `G-FRA-the-bare`, `G-FRA-ctl-relocated`, `G-FRA-ctl-dropped`, `G-FRA-ctl-no-referent`) all
share one premise chunk (`G-PCX`'s own `foot` row) in which the fronted segment IS a genuine descriptive
appositive — none varies whether `lead` is an entity NP at all, so no arm could have caught this.

**Reachability / blast radius.** `adjunctGuard` (which calls `dropsFrontedAdjunct`) is a deterministic
precondition checked BEFORE either Entailer backend is consulted (`CONTRACT.md` §3, the same hoist
structure `24GROUND-P41` established and `24GROUND-P49` already relied on for its own backend-independent
claim) — activating the real on-box entailer does not route around this. The trigger shape — a
scope-limiting fronted phrase using vocabulary absent from `frameOperators`' enumerated list, followed by a
comma-set-off subject before the verb — sits in the same technical/equipment-description genre this
project's own fixtures are drawn from (trial results, test conditions, pilot deployments are common
phrasing in that genre and are exactly the kind of scope the no-fabrication guarantee exists to protect).

**Fix (a property, not code, for the reviewer to gate):** `mainClauseRenamesLead` must not fire unless
`lead` is affirmatively confirmed to be an entity-denoting NP capable of being renamed — e.g. requiring the
same kind of positive signal `leadNamesOwnAcronym`/`secondDisjunctByFullName` already require (an
acronym-closed designation, or equivalent), or explicitly refusing to fire when `lead` contains any
`frameOperators` vocabulary (covering the named-but-undertested residual) AND cannot be confirmed nominal.
A carve-out that can fire on arbitrary fronted material, descriptive or not, is wider than the property
`FRA-1`/`CONTRACT.md` itself states.

**Reopens nothing already accepted.** `G-FRA-bare`/`G-FRA-the-bare`/both `ctl` rows were re-run (implicitly,
via the controls above using the same mechanism) and are unaffected — this finding is an adjacent,
unexercised input shape, not a regression on the unit's own fixture.

## Probe classes run this pass

1. Orientation: diffed `AUDIT-LOG.md`'s last recorded pass (208, `b7a875db8`) against HEAD, identifying
   `G-FRA` (`65d26d433`) and `G-HOS` (`ec11bed2f`) as the two units accepted in the window. `G-FCB`
   (mechanism (c) half, `b11e55cda`/`e8b9522a7`) and the in-progress uncommitted `G-CLD` (mechanism (b))
   work were confirmed out of scope — gated/builder-greened but not yet reviewer-accepted — and left
   untouched (the working tree's uncommitted diff was read only to confirm its scope, never modified).
2. CONTRACT-residual-directed falsification on `G-FRA` (the discipline passes 206-208 already established):
   read `CONTRACT.md` in full, found §5 residual 2's own named-but-unmeasured gap, and measured whether it
   is real and reachable rather than trusting the prose description of its shape.
3. Direct function-level confirmation (`dropsFrontedAdjunct`, `frameGuard`, the raw bigram/
   `admitsBlockRelocation` checks) to isolate WHICH guard admits or refuses, bypassing `ChunkBacksClaim`'s
   own layering — the same discipline pass 208 used for `G-PCX`.
4. Multiple independently-worded minimal pairs (three constructions) to separate the real finding from a
   confound: the first construction's correct refusal was traced to an unrelated guard (order/bigram) and
   recorded as cleared, not folded into the finding; the second and third isolate the mechanism cleanly.
5. Sanity controls (claim retains the dropped material) through the identical harness, both reproducing
   pairs.
6. `G-HOS` (`24GROUND-P49`'s own fix, accepted `ec11bed2f`) was read (`copulaPrecedesThroughDeterminer`,
   `support.go:3173`) against the bounded-scope fix the finding asked for, but not probed further this
   pass — one unit's falsification (this finding) was enough to fill the pass; `G-HOS` is carried forward
   as unread-this-pass, not cleared.
7. Standing-tripwire re-execution: `scripts/citations.sh --check` (violations=0, cited=421 resolving=416),
   `scripts/lineage.sh --check` (violations=0, files=416), `TestG09` (pass), `just tripwire` deterministic
   subset (GREEN, exit 0, run to completion in the foreground/background-to-completion per this role's own
   rule against an interrupted sweep) — all run before this finding was appended and confirmed unaffected
   by this pass's own file edits (the disposable test file was deleted before any of these ran).

## Not run, gap named

- `G-HOS` (`24GROUND-P49`'s fix) was not falsified this pass — named above, carried forward.
- No corpus-scale replay of how often a `"[temporal/scope-limiting phrase not in frameOperators], SHORT-NP,
  VERB..."` shape occurs in the real ingested corpus or the generator's actual output — this pass
  reproduces the mechanism on hand-built minimal pairs, the same discipline the unit's own fixture and
  `24GROUND-P49` both use, not a population rate.
- Real-on-box-entailer behaviour for this exact pair is unmeasured by this pass directly (no on-box
  entailer run), though the backend-independence of `adjunctGuard`'s hoist position (§3 of this unit's own
  CONTRACT, relied on identically by `24GROUND-P49`) is why it is expected to reproduce under the real
  backend too — named as expected-by-structure, not separately confirmed.
- Whether `24GROUND-P50` is reachable through `/v1/ask` end-to-end was not measured — this pass, like the
  unit's own gates, stays at the `ChunkBacksClaim` level.

## Tripwires

Deterministic subset GREEN (`just tripwire`, run to completion, exit 0). `citations.sh --check`
violations=0 (cited=421 resolving=416). `lineage.sh --check` violations=0 (files=416). `TestG09` pass.
Standing LIVE-hardware tripwires UNREACHABLE-PER-ROUND, unchanged from every prior pass since 187.
