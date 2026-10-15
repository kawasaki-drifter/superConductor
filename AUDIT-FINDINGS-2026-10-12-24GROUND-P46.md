# `24GROUND-P46` (HIGH for dogfood) — the just-accepted `G-FPR` fix is lexicon-item-specific, not sense-general; the CONTRACT's own named-but-uncounted homograph words still over-refuse

**PROVER PASS 207**, at HEAD `2191c1492` (previous pass: 206 at `3d2a9a295`). Falsification target: the
one unit accepted since pass 206 — `24GROUND-P43`/`G-FPR` (r260, `gates/grounding-frame-precision`) —
and specifically its own `CONTRACT.md` §5 residual 2, which names this exact question and declines to
pre-judge it: *"This unit does not certify that FPR-hom's three rows exhaust the homograph class... A fix
narrow enough to green exactly these three words and no others would be defensible only if the owed
mutant cannot tell the difference — recorded as a mutant-pass question, not pre-judged here."*

---

## Where

- `api/grounding/support.go:3030-3064` — `frameOperatorSenseActive`, the sense discriminator the `G-FPR`
  fix (`807491982`) added. Its `switch` has exactly three cases (`"states", "reports"`, `"target"`); its
  `default` branch — reached by every other entry in `frameOperators` — returns `true` unconditionally,
  unchanged from the pre-fix bare-match behaviour.
- `api/grounding/support.go:3116-3151` — `frameOperators`, the lexicon. The ATTRIBUTION class alone
  carries `claims`, `claimed`, `reports`, `reported`, `stated`, `states`, `said`, `says`, `asserts`,
  `asserted`, `alleges`, `alleged`; the IRREALIS class carries `plans`, `planned`, `draft`, `future`,
  `target`, `targeted`, among others — every one of these reaches `frameOperatorsIn` via the same bare
  lowercased-token match as `states`/`target`/`reports` did before the fix.
- `gates/grounding-frame-precision/CONTRACT.md` §4 — the fixture, four admit-rows, exactly the three
  words the switch now handles (plus `adj_purpose`, a different mechanism).
- `gates/grounding-frame-precision/mutants/gfpr-revert-the-discriminator.sh` and
  `.../gfpr-widen-to-swallow-controls.sh` — the two owed mutants r260 authored and certified. Both patch
  **the same three anchors the fix itself touched** (the `frameOperatorSenseActive` call, the `for`+gerund
  carve-out, the `they`/`something` stopword row) and assert the four fixture rows flip. Neither mutant
  adds, or asks about, a lexicon word outside the fixture.
- `24GROUND-P43`'s own `OPEN-FINDINGS.md` row (mechanism B) already lists the collision set by name,
  from the live replay evidence: *"ordinary nouns that happen to collide with frame-operator spellings
  (`target`, `future`, `states`, `draft`, `plans`, `reports`, `claims`)"* — four of these seven
  (`future`, `draft`, `plans`, `claims`) are not in `frameOperatorSenseActive`'s switch and were never
  counted in the 92-span replay sample (the replay's 3 documents did not happen to contain them in the
  colliding sense); this finding is the first to put them to the function directly.

## The property claimed

`FPR-1` (`CONTRACT.md` §1): *"A CLAIM THAT ASSERTS NOTHING THE SENTENCE DOES NOT ALSO ASSERT MUST NOT BE
REFUSED SOLELY BECAUSE IT OMITS A WORD THE SENTENCE USES IN A NON-EPISTEMIC SENSE."* The property is
stated over the CLASS of homograph collisions in the lexicon, not over three named words — the CONTRACT's
own §0 contamination note reads `frameOperatorsIn` as "a bare-token lexicon matched against a sentence
with no sense disambiguation," a description of the mechanism, not of three rows. `G-FPR` was accepted
(r260) as closing `24GROUND-P43` mechanism B. The acceptance commit's own words: *"G-FPR is DONE — this
closes only mechanisms B/C of `24GROUND-P43`"* — stated as closing the mechanism, with mechanism A
(premise construction) the only named carve-out.

## The effect measured

**The fix generalizes to zero of the three additional named-but-uncounted collision words tried.**
Disposable in-repo scratch package (`tmp-prover-scratch/probe/`, a `_test.go` file calling
`grounding.ChunkBacksClaim` directly — the package's one exported entry point, same discipline `G-BKP`'s
and `G-FPR`'s own CONTRACTs establish — deleted after, `git status --short` clean before and after),
default lexical backend, same structural shape as the ACCEPTED fixture's own `hom_states`/`hom_reports`
rows (sentence uses the lexicon word in its ordinary, non-epistemic sense; claim is a strict subset that
omits only that word):

| row | sentence | claim | want | got |
|---|---|---|---|---|
| `hom_claims_insurance` (ATTRIBUTION, `claims` as plural noun — insurance claims) | "Policy claims from affected customers overwhelmed the support team." | "Affected customers overwhelmed the support team." | admit | **REFUSED** |
| `hom_plans_blueprint` (IRREALIS, `plans` as plural noun — blueprints) | "Building plans from the architecture firm specified two emergency exits." | "The architecture firm specified two emergency exits." | admit | **REFUSED** |
| `hom_draft_beer` (IRREALIS, `draft` as adjective — a beverage style, no forecast sense) | "The draft beer selection at the venue included four regional ales." | "The beer selection at the venue included four regional ales." | admit | **REFUSED** |
| `hom_states_FIXED_already` (sanity: the ACCEPTED fixture's own row, same harness) | "The affected states agreed to coordinate a response." | "They agreed to coordinate a response." | admit | admit (OK) |
| `ctl_claims_attribution` (sanity: genuine epistemic use of `claims` must stay refused) | "The report claims that the valve failed." | "The valve failed." | refuse | refuse (OK) |

The two sanity rows confirm the harness and the installed fix both work exactly as `CONTRACT.md` §3
measures (ruling out "the probe is wrong" or "the fix regressed" as explanations) — isolating the result
to the three new rows: all three reproduce the identical over-refusal `24GROUND-P43` was filed to fix,
through the identical mechanism (a `frameOperators` lexicon hit on an ordinary-sense noun/adjective, with
`frameOperatorSenseActive`'s `default: return true` leaving the match unchallenged), on words the
CONTRACT's own `OPEN-FINDINGS.md` row already named as colliding and uncounted.

**Backend independence not independently re-measured this pass** — `frameGuard`/`adjunctGuard` are
established backend-independent preconditions (`G-BKP`'s `BKP-1`, accepted r258; `support.go:1300-1307`'s
own comment: "a deterministic precondition checked BEFORE the Entailer is ever consulted"), run from
`ChunkBacksClaim` before either backend is reached, so the lexical-backend result above structurally
cannot differ under the real on-box entailer. Re-deriving that structural fact a third time (after
`G-BKP`'s and `G-FPR`'s own authors both already measured it both ways) was judged not worth this pass's
probe budget; flagged here rather than silently assumed.

## Why the gate and its mutant both missed it

**The owed mutants test whether the fix's OWN three anchors are load-bearing, not whether the fix's
PROPERTY generalizes past them — the same gap `CONTRACT.md` §5 residual 2 named in advance and left to
the mutant pass to settle, which the mutant pass then did not settle.** `gfpr-revert-the-discriminator`
reverts the sense check back to a bare match and asserts the four FIXTURE rows go red — a correct test
that the discriminator (not luck) is what admits `states`/`target`/`reports`/`for+gerund`. It says
nothing about `claims`/`plans`/`draft`, because `frameOperatorSenseActive`'s `default` branch was `true`
both before and after this mutant's revert — there is no code-level difference for those words to detect.
`gfpr-widen-to-swallow-controls` forces the function to always return `false`, probing the OPPOSITE risk
(the fix is secretly "stop checking the lexicon at all") — again a test about the fixture's own control
rows, silent on words the switch never touched either way. Both mutants are well-aimed AT THE CODE THE
FIX CHANGED; neither is aimed at the CLASS the finding and the property (`FPR-1`) are stated over. This
reproduces the exact pattern pass 206 found in `G-DEC`/`G-CWP` one unit over: a reviewer-authored mutant
that is a correct mutation of the code just written, standing in for a question about the code's effect
that the mutant was never shaped to ask.

## Reachability / blast radius

**Live on the appliance's documented NORMAL boot path**, same standing fact `24GROUND-P41`/`24L38-P3`
already established for this whole guard family — not gated behind any rare configuration. `claims` and
`plans` in their ordinary (non-attribution, non-forecast) noun senses are common in exactly the kind of
operational/technical corpus text this product serves (contract terms, procurement documents, blueprints,
maintenance logs); `draft` carries at least three unrelated ordinary senses (preliminary document,
beverage/cask style, a current of air) only one of which is even arguably irrealis. The CONTRACT's own
residual 2 already flags this as a scale question ("`states` in 26% of one document's sentences") without
counting these four; this finding adds the first direct measurement that the uncounted words are not
merely untested but actively defective, at 3-for-3 on the words tried. Not measured: a corpus-wide
frequency count of `claims`/`plans`/`draft`/`future` in their ordinary senses (would need the same
92-span-style live replay `24GROUND-P43`'s own evidence used; out of this pass's budget given the direct
reproduction already in hand) — so this finding establishes the MECHANISM still fires outside the fixture,
not the live corpus RATE, the same honest limit `24GROUND-P43`'s own row states for itself.

## Cleared, not disputed

- The three words the fix DOES handle (`states`, `target`, `reports`) and the `for`+gerund / `they`/
  `something` mechanisms stay correctly admitted — confirmed by `hom_states_FIXED_already` above and by
  r260's own certified mutant pass. This finding does not reopen `G-FPR`'s own narrow, accepted claim
  (closing mechanisms B/C for the four fixture rows specifically); it is about the CLASS the acceptance
  commit's language ("closes mechanism B") claims and the CONTRACT's own residual 2 declines to claim.
- The genuine-epistemic-sense control (`ctl_claims_attribution`) stays correctly refused — a fix for this
  finding that merely deletes more lexicon entries wholesale would need to keep passing this row and
  `G-FPR-ctl`'s existing three, the same `FPR-2` corollary `CONTRACT.md` already states.
- Did not find any case where the EXISTING three-word fix regressed or weakened under this probe — the
  mismatch is confined to words the fix never touched.

## Shape of the fix (a property, not code)

Not named here as code. The CONTRACT's own residual 2 already poses the right question — "does the fix
exhaust the homograph class, and if not, does it need to?" — and this finding answers the empirical half:
no, measurably, for at least three more lexicon words in the same two classes the fixture already picked
from. Two shapes are visible, neither chosen here: (a) extend `frameOperatorSenseActive`'s switch
per-word, the same shape the fix already uses, accepting that the lexicon's full ATTRIBUTION/IRREALIS
membership (~25 words) needs auditing one at a time for a plausible ordinary sense; or (b) replace the
per-word switch with a structural discriminator that covers the CLASS (e.g., a POS-shaped check — is the
token a finite verb/participle in this position, or a bare noun/adjective — since every miss here and in
the fixture shares that same noun-vs-verb or adjective-vs-forecast shape). Whichever the reviewer picks,
the next mutant pass for it should include at least one lexicon word NOT in the authoring fixture, or it
will certify the same narrow thing again.

## Probe classes run this pass

1. Orientation: one commit range since pass 206 (`3d2a9a295..HEAD`), identifying the one newly-accepted
   unit (`G-FPR`, r260) among the range's gate/build/operator activity (`G-CWP` gated but not yet built;
   `G-PCX` gated, builder-attempted and stopped — both left untouched, neither accepted yet, out of this
   pass's scope).
2. Contract-residual-directed falsification: reading `CONTRACT.md` §5 residual 2 as a standing, explicit
   invitation to measure rather than assume, then measuring it directly against the real exported entry
   point with fresh fixture rows built from words the CONTRACT's own prose (via the `24GROUND-P43` row)
   already named as collision candidates but did not count.
3. Mutant-aim audit: reading both owed, certified mutants' actual patch anchors against the fix's own
   source, to confirm (not assume) that neither mutant's predicted effect depends on any lexicon word
   outside the four-row fixture — the structural reason the gap survived acceptance.
4. Sanity controls: one already-fixed row and one already-refused row through the SAME harness, to rule
   out a probe-harness bug or an unrelated regression before attributing the three mismatches to the
   mechanism this finding names.
5. Standing-tripwire re-execution (citations/lineage/G0.9/`just tripwire`) before and after this pass's
   own `OPEN-FINDINGS.md` append.

## Tripwires

`just tripwire`: deterministic subset GREEN, every line printed its own observed count (run to
completion, foreground). `citations.sh --check`: `violations=0` (`cited=415 resolving=410`).
`lineage.sh --check`: `violations=0` (`files=416`). `TestG09`: pass. Standing LIVE-hardware tripwires:
UNREACHABLE-PER-ROUND, unchanged from every prior pass since 187.

## Not run / gap named

- `future` (named in the same CONTRACT-adjacent collision list) was deliberately not tried — every
  ordinary-seeming sentence tried during drafting ("future generations will benefit...") still reads as
  genuinely irrealis/forecast on inspection, unlike `claims`/`plans`/`draft`; a clean non-epistemic
  example was not readily constructed, so this pass does not claim `future` is or is not affected.
- No corpus-scale (live replay) measurement of how often `claims`/`plans`/`draft` occur in their
  colliding ordinary sense in real documents — this finding reproduces the mechanism on hand-built
  minimal pairs, the same discipline the ACCEPTED fixture itself uses, and does not claim a population
  rate.
- Did not survey the remaining ~20 ATTRIBUTION/IRREALIS/HEDGING words for homograph exposure beyond the
  three tried (e.g. `claimed`, `reported`, `planned`, `forecast`, `anticipated`) — three was enough to
  establish the class-level gap; a full per-word audit is the fix-shape question above, not this pass's.
