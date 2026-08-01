# REVIEW — `24GROUND-P2` landed half ACCEPTED (conditionally, and the row stays OPEN); `24GROUND-P3` GATED

*Reviewer round r38. HEAD at start `04e223d0`; work landed at `4f17eed4`, `4f85390f`, and this commit.*

---

## 0. RESULT, stated first

| | |
|---|---|
| **`24GROUND-P2`, the LANDED half (`beae5378`, `CiteLabel`/`ResolveCitation`)** | **ACCEPTED** — gated by `G-L3.3g` **with its precondition in the statement**, 2 mutants, both RED. **NOT accepted as its own comment states it: that law is false.** |
| **`24GROUND-P2`, the ROW** | **STAYS OPEN.** `G1.3m` is RED 3/9. The landed half is a partial fix and the residual is not reviewer-dischargeable — §4. |
| **The mutant owed at `24GROUND-P2` acceptance (`gates/L1.3/CONTRACT.md`)** | **STILL OWED, and NOT WRITABLE THIS ROUND.** A mutant must take a GREEN gate to RED; `G1.3m` is red at HEAD. §4. |
| **`24GROUND-P3`** | **GATED.** `G-L3.3f`, RED at HEAD on 3 arms of 4, for the reason it names. Obligations L3.3-6 and L3.3-7 frozen in `gates/L3/CONTRACT.md` amendment 2. |
| **Collateral nobody had looked for** | **FIVE mutants across THREE units ROTTED at `beae5378`** — five gates standing certified by nothing. Re-authored, all RED. §2. |
| **Tree-wide** | **51 ok / 2 FAIL.** The two: `G-L3.3f` (mine, red by design) and `gates/antipattern` A03 (permanent ledger, **=14**, unchanged). Prior round was 52 ok / 1 FAIL; the delta is exactly `gates/L3/l33` moving red under my new gate. |

---

## 1. `24GROUND-P3` — what I gated, and why not the law the code declares

The prover's row says the landed fix's own comment is false. **It is, and I re-measured both halves rather than
inheriting them.** The mechanism is three lines wide:

- `CitableID` admits **any non-blank id** — a decision `24GROUND-P1` made *on purpose*, restated in
  `services/guard/citation.go`, and still the right one (an appliance that can only cite corpora it wrote
  itself has no reason to hold one).
- Therefore **`CiteLabel`'s domain and codomain OVERLAP**: `[X]` is at once the label of chunk `X` and a
  perfectly legal bare id of some other chunk.
- Therefore both branches of `ResolveCitation` fire on one input, and **branch 1 wins**.

MEASURED at `04e223d0`, and the fourth row is the one that makes the first three matter:

```
--- FAIL  a_citation_is_not_redirected_to_a_chunk_the_model_never_named
          claim "…nominal pressure of 47.3 bar." footnoted to "[d45c2858…]", whose text says
          "…nominal pressure of 3.0 bar."   Class:"measured".  grounding.Validate: 0 violations.
--- FAIL  normalisation_does_not_collapse_one_admitted_id_onto_another
          cited " 4f1a " -> record ships "4f1a"
--- FAIL  the_report_site_does_not_redirect_either
          the line KEEPS ITS DRAFTED TEXT under somebody else's source
--- PASS  the_known_set_can_really_hold_both_ids
          guard.CorpusChunkForContext(plant) -> admitted=true, label=plant
```

**The regression half, measured differentially and not read.** `rsync -a` copy of the tree, detached at the
parent `5fd631a3`, one throwaway probe, copy destroyed:

```
PARENT 5fd631a3:  cited " 4f1a "     -> emitted [" 4f1a "]     (correct)
HEAD:             cited " 4f1a "     -> emitted ["4f1a"]        (REDIRECTED)
PARENT 5fd631a3:  cited "[d45c2858]" -> emitted ["[d45c2858]"]  (also wrong — PRE-EXISTING)
```

So: **the whitespace collision is NEW at `beae5378`; the bracket collision is not.** What is new about the
bracket half is that the code now swears it cannot happen. Both statements are now in the contract.

**What I froze, and where.** Obligation **L3.3-6** (injective or refuses) is frozen **on the RESOLUTION**, not
on the known-set builder — the same recorded choice amendment 1 made, and for the same reason: it is the site
that holds alone whatever corpus the known-set came from. Defence in depth at `verbs.go`/`CorpusChunkForContext`
is welcome and is **not sufficient**. Obligation **L3.3-7** is the landed law **with its precondition inside the
sentence**, because a gate written to the unconditional version passes on every well-formed known-set and
certifies something that does not hold. That was the prover's explicit warning to me and it was correct.

**Why every existing gate was silent, and it is mine:** every citation assertion in `gates/L3/l33` is
membership-or-presence — `!contains(kept,"real-1")`, `contains(kept,"ghost-9")`, `len(got.Citations)!=0`. **Not
one asks WHICH known chunk.** `G-L3.3e`, the gate I wrote *for* the "reachable without leaving `known`" shape,
varied the id and never the known-set. Second occurrence of the same shape, same predicate, same two sites.

---

## 2. THE COLLATERAL — five mutants rotted, and only one instrument could see it

`--verify-applies` on the three units touching the changed line:

```
gates/L3/l33            g-l33a-emit-dangling-citations.sh        ROTTED
                        g-l33e-blank-is-only-the-empty-string.sh ROTTED
                        g-l33e-membership-is-sufficient.sh       ROTTED
gates/L3/l34            g-l34b-emit-dangling-citation.sh         ROTTED
gates/verbs-substance   gvsub-b-membership-removed.sh            ROTTED
```

**All five rotted AT `beae5378`, measured across three revisions rather than assumed:**

| rev | `answer.go` anchor | `report.go` anchor | `strings.` uses in `grounding.go` |
|---|---|---|---|
| `5fd631a3` (parent) | 1 | 1 | 1 |
| `beae5378` | **0** | **0** | **4** |
| `HEAD` | 0 | 0 | 4 |

Four rotted because the fix rewrote the line they anchor on; the fifth (`g-l33e-blank`) because it *removed the
`strings` import*, which was correct when `CitableID` was its only user and is a build break now.

**This is not a criticism of the builder's diligence, and the distinction matters.** Its report says *"No rot:
`gates/L3` 5/5 · `gates/SPINE` 6/6 … all ok"* — **that is true, and it is about gate GREENS.** Mutant
applicability is a different question that only `--verify-applies` answers, and `docs/03` §3 puts the answer in
the reviewer's lane. **Five gates stood certified by nothing and nothing in the round would have said so.** This
is r34's law recurring — *the pending fix rots the mutant* — and it is now the second time.

Re-authored, and one of them twice:

- **`g-l33e-membership`'s anti-vacuity guard had to be re-anchored.** It grepped for `kept = append(kept, cite)`
  as proof the drop loop survived — **a line the re-authored mutation now writes itself.** A guard satisfied by
  its own mutation has stopped guarding. Pinned on the enclosing loop instead.
- **`g-l33e-blank` applied cleanly and RED NOTHING** — `--apply-all` reported it **GREEN (VACUOUS)**. Cause,
  measured: `beae5378`'s `ResolveCitation` normalises whitespace *before* it asks `Citable`, so weakening
  `CitableID` alone changes no outcome the gate observes. **The property is now doubly defended at the class
  decision.** Re-authored to the property's real perimeter (both normalisation sites); RED on **arm 3 alone**,
  arms 1/2 and the anti-vacuity control still passing — I applied it standalone and read the arms.

  **Said plainly because it is a GAP and not a win:** weakening `CitableID` alone *is* still a real defect one
  layer out — `guard.CorpusChunkForContext` admits a whitespace-only chunk id, so `known[" "]` is set and a
  whitespace label is offered to the model as an invitation to cite — **and no gate in the tree observes that.**
  That is L3.3-5's named id-space residual, now with a measurement attached instead of a prediction. Recorded
  in the contract; not gated this round, because siting it is a `verb-cite`/`L2.2` question and not this row's.

---

## 3. THE MUTANT PASS, verbatim

`gates/L3/l33` — 8 mutants, including the 2 new ones for `G-L3.3g`:

```
  g-l33a-emit-dangling-citations.sh: RED  (gate TestGL33a_DanglingCitationNeverEmitted caught it, -tags 'gate'; GREEN before the mutation)
  g-l33b-skip-uncited-measured-downgrade.sh: RED  (gate TestGL33b_UncitedMeasuredDowngradedNotLaundered caught it, -tags 'gate'; GREEN before the mutation)
  g-l33c-refuse-ungrounded-answer.sh: RED  (gate TestGL33c_UngroundedAnswerIsReturnableNotRefused caught it, -tags 'gate'; GREEN before the mutation)
  g-l33d-handset-prompt-version.sh: RED  (gate TestGL33d_PromptVersionStampedAndDerived caught it, -tags 'gate'; GREEN before the mutation)
  g-l33e-blank-is-only-the-empty-string.sh: RED  (gate TestGL33e_ACitationMustBeAnIdentifier caught it, -tags 'gate'; GREEN before the mutation)
  g-l33e-membership-is-sufficient.sh: RED  (gate TestGL33e_ACitationMustBeAnIdentifier caught it, -tags 'gate'; GREEN before the mutation)
  g-l33g-drop-the-resolver.sh: RED  (gate TestGL33g_TheProductAcceptsTheFormItRenders caught it, -tags 'gate'; GREEN before the mutation)
  g-l33g-unwrap-with-its-own-delimiters.sh: RED  (gate TestGL33g_TheProductAcceptsTheFormItRenders caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

`gates/L3/l34` — 4/4 RED. `gates/verbs-substance` — 9/9 RED. Both `MUTANT PASS`. **21/21 across three units.**

**RIGHT-REASON RED, checked by applying each new mutant standalone and reading the arms** (a RED is not evidence
until the failing line is read):

| mutant | arms RED | arms still GREEN | matches its EFFECT line |
|---|---|---|---|
| `g-l33g-drop-the-resolver` | 1 (the assembly site) | 2, 3, 4 | yes — arm 3 tests `api/grounding` directly, which this mutant does not touch |
| `g-l33g-unwrap-with-its-own-delimiters` | 1 and 3 (both label paths) | 2, 4 | yes |
| `g-l33e-blank` (re-authored) | arm 3 only | 1, 2, control | yes |

`--verify-coverage gates/L3/l33` reports `MISSING mutants for: TestGL33f_…` — **correct and intended.**
`G-L3.3f` is red at HEAD; it carries no mutant until the fix lands.

---

## 4. THE TWO DECISIONS THE QUEUE PUT TO ME

### (a) The landed half: ACCEPTED, conditionally, and the condition is now discharged

It fixes a real, measured defect (four character-exact ids dropped, an answer downgraded against a corpus
containing it), the anti-vacuity direction holds, and `G13g`/`G13i` confirm it did not widen grounding into
laundering. **It is accepted as a fix and rejected as a statement.** `G-L3.3g` certifies the property that is
actually true; the false comment is product code and therefore the builder's to correct — recorded as an owed
correction in `gates/L3/CONTRACT.md` amendment 2, not made by me.

**The row `24GROUND-P2` stays OPEN.** `G1.3m` is RED 3/9 and a partial fix is not an accepted row.

### (b) The owed L1.3 mutant: still owed, and it CANNOT be written yet

`gates/L1.3/CONTRACT.md` requires a mutant that takes `TestG13m` RED for a **minority** of observations.
**`G1.3m` is RED at HEAD.** A mutant must take a GREEN gate to RED or it certifies nothing — the instrument
says so itself (`a gate was ALREADY RED before its mutant (INCONCLUSIVE)`), and livegate mutants are DEFERRED by
`--apply-all` besides. It stays owed until the fix lands.

**What I could do instead, and did:** the same fix has a *deterministic* half, and I discharged that one with
two mutants `--apply-all` genuinely certifies. **This does not discharge the L1.3 obligation** and I am not
recording it as though it does — the L1.3 mutant is about what the fix relies on to hold ACROSS DRAWS, and mine
are about what it relies on to hold at all.

### (c) The F1 residual: NOT reviewer-dischargeable, and here is why for each route

The builder's three remediations, judged in my lane rather than deferred as a group:

1. **A second, narrow attribution turn** — *needs operator sanction and I decline to buy it with a gate.* It
   adds an architectural component `docs/` does not name. A reviewer who freezes a gate for it has authorised
   the architecture by the back door, which is the same act the builder correctly refused to take unilaterally.
2. **Provisioning a stronger reason-model** — *operator act, and independently blocked.* The 32B cites 4/4 but
   is sunk by `H-b38-4` (the mixed-answer MEET), which turns on a whole-answer class rule `docs/` **does not
   pin**. Freezing that rule would be inventing architecture (this contract's own §0). **It cannot be evaluated
   until that rule is decided, and deciding it is not mine.**
3. **State the bound in `REPORT-COMPLETION.md`** — the honest-edge deliverable, and **the only route that
   invents nothing**. It is a write to a file that is not mine.

**So the residual routes to the operator, and `24INTENT-Q4` is where it should be read alongside.** What is
mine, and what I have done: **`G1.3m` is not weakened.** I did not soften it to a rate a 7B can meet. A gate
relaxed to fit the measurement is a gate that has stopped measuring.

### (d) The builder's contract correction: LANDED

`G1.3m`'s failure message told the next round that mixed-within-a-row means *"sampling, or a retrieval threshold
on a knife edge"*. **Both were measured and refuted** — `store.Retrieve` 12/12 identical, the engine
deterministic at `temperature: 0` (24/24 uniform with the prompt bytes held). The actual cause is a third thing
neither phrase covers. **Landed because measurement refuted my text**, with the dose-response and the
do-not-re-run note carried into the message so a later round reads a shortlist that has been measured.
Assertion, fixture, controls and boot path all unchanged. Change-logged.

---

## 5. THE BUILDER'S `## HOLES`, each resolved or deferred

| hole | disposition |
|---|---|
| **`H-b38-1`** the contract's shortlist missed the fence token | **RESOLVED** — §4(d), the third branch is in the message and the two refuted ones are marked as refuted. |
| **`H-b38-2`** the product injects entropy into its own prompt and no doc says it may | **DEFERRED, OPERATOR lane, and I think it is the most under-rated line in the report.** `guard.Spotlight` is documented purely as a security boundary; that it also makes every `/v1/ask` a different question is a consequence no doc, contract or gate acknowledges, and it is now known to be load-bearing on a `docs/00` §2 invariant. It belongs in `docs/01` as a `[MEASURED]` item. I cannot write `docs/`. Recorded here and in the `G1.3m` message so it cannot be lost. |
| **`H-b38-3`** `ResolveCitation` prefers exact over unwrap, so `known` holding both `x` and `[x]` resolves `[x]` to `[x]` | **RESOLVED AS A DEFECT, and the builder found it independently — see §6.** Its reachability judgement (*"unreachable with the sanctioned ingester's 64-hex sha256"*) is the one part I overturn: that is the standing `24GROUND-P1`/`24CITE-P1` precondition, established reachable four times by the `24STAGE` family, and the product's own `guard/citation.go` declares the corpus id attacker-controlled. Now `G-L3.3f` arm 1. **The "deliberate and stated" precedence is exactly what makes it a defect rather than an accident: it is stated, and what it states is wrong.** |
| **`H-b38-4`** the mixed-answer MEET | **DEFERRED, OPERATOR lane.** §4(c) route 2. An unfrozen rule with measured operator harm; both readings defensible; freezing it here would be inventing architecture. **It now blocks a remediation, which is new information and raises its priority above "recorded hole".** |
| **`H-b38-5`** a live gate on a sampled model cannot be certified from one execution, **and it cuts both ways** | **ACCEPTED AND ADOPTED.** A green `G1.3m` will be a one-sample claim about a distribution exactly as the red one is. The acceptance rule in `gates/L1.3/CONTRACT.md` already requires reading `-v` output rather than an exit code; the builder is right that a single future green is not proof either, and whoever accepts this row must run it more than once. This is the builder correcting the reviewer's own `H-r37-4` from the other side. |
| **`H-b38-6`** six pre-existing unformatted product files | **CONFIRMED, NOT SWEPT.** Re-measured this round: `gofmt -l` also lists two pre-existing **`gates/`** files (`g_l33e_citation_identifier_test.go`, `g13e_engine_effect_test.go`) — my lane, and I left them for the same reason the builder left its six: a formatting sweep inside a round about grounding is a diff nobody can review. Extends `H-r37-6`. My own new file is formatted. |
| **`H-b38-7`** `TestG13a` fails ~half the time and that is the defect, not a regression | **CONFIRMED AND CARRIED.** Any future reading of the L1.3 suite must not treat a `TestG13a` red as new. |
| **`H-b38-8`** five untracked `drive-unmanned-*.log` at the repo root | **STILL THERE, still untracked, still not mine to sweep** (`H-r37-7`, Q7 datum). Re-measured: five at root, two tracked elsewhere in the tree. |

---

## 6. WHAT THE BUILDER WAS RIGHT ABOUT — and this round it was right about the finding itself

**This channel is load-bearing and it earned its keep twice this round.**

1. **`H-b38-3` IS `24GROUND-P3`'s bracket half, found independently and recorded before the prover's pass.** The
   builder wrote the fix, found the hole in its own fix, and wrote it down rather than leaving it. It got the
   reachability call wrong; it got the *defect* right, unprompted, in its own code. That is the eighth time this
   channel has caught something, and the first time it has caught the round's own headline finding.
2. **Its proposed mutant was phrased precisely and the queue's shorthand was not.** The builder wrote: perturb
   the delimiters *"so that `CiteLabel` and `ResolveCitation` **disagree**"*. The queue had compressed this to
   *"perturb the SHARED delimiters"*, and the prover correctly warned that perturbing the shared **declaration**
   keeps both directions in agreement and reds nothing. **Both are right about different sentences.** The
   builder's mutation is real and is now `g-l33g-unwrap-with-its-own-delimiters`, RED. I have said so in the
   mutant's own header so the distinction survives the next compression.
3. **Five candidate fixes measured and refuted, two of them worse than baseline, all recorded so no later round
   re-runs them** — including its own leading hypothesis. That is *measure the mutation, never reason it*
   applied to the builder's own beliefs, and `spikes/ground-probe/` is committed so it is re-runnable rather
   than taken on trust.
4. **It refused to fake F1** and gave the reason in the right currency: `G1.3m`'s third control exists to catch
   exactly the mechanism that would have greened it. *Greening a gate by satisfying the letter of the control
   designed to stop you is not a fix.*
5. **Its `## HOLES` are the highest-signal artefact in the round.** `H-b38-5` in particular is the builder
   handing the reviewer a correction to the reviewer's own instrument law.

---

## 7. MY OWN ERRORS, NAMED

1. **`G-L3.3e` is mine, it was written *for* the "reachable without ever leaving `known`" shape, and it missed
   the second instance of that exact shape.** It varied the *id* across four degenerate forms and never varied
   the *known-set*. The axis I did not vary is the axis the defect lives on. `24GROUND-P1` and `24GROUND-P3` are
   the same predicate at the same two sites, ten days apart.
2. **Every citation assertion I have ever written in `gates/L3/l33` is membership-or-presence.** Six of them.
   Not one asks *which* chunk. "Is the citation in `known`" is the question I kept asking because it is the
   question the code makes easy, and *"a citation names the RIGHT source"* is the property the product is for.
3. **I nearly gated the false law.** The queue instructed me to accept the landed half and write its mutant, and
   the mutant the queue named would have applied cleanly, red nothing, and been recorded as certification. The
   prover's row is what stopped me — specifically its closing note that a gate written to the stated property
   *"will pass on well-formed known-sets and certify something that does not hold"*. **I would have shipped it.**
4. **My first `--verify-applies` invocation was wrong** (`gates/L3` instead of `gates/L3/l33`) and returned *"no
   mutants directory"* — an answer that reads like *nothing to check* rather than *you asked the wrong question*.
   Worth noting because the tree-wide `just mutants` would have hidden the rot as a `MISSING` line at best.
5. **I did not gate the id-space residual** that §2 measured (a whitespace label offered as an invitation to
   cite). It is a `verb-cite`/`L2.2` siting question and this row is not it — but that is a reason for *when*,
   not a reason it is fine, and I am recording it as owed rather than as considered-and-closed.

---

## 8. QUEUE

**HEAD stays `24GROUND-P2`** — the row is OPEN, `G1.3m` RED 3/9, and its residual is now routed:
`H-b38-2` and `H-b38-4` are **OPERATOR-lane** and `H-b38-4` **blocks** remediation route 2, so it is no longer
merely recorded. **`24GROUND-P3` is now gated and is BUILDER work** — `G-L3.3f` is RED and states the property;
the fix must make it green *without* redding `G-L3.3g`, which is the whole difficulty and is why both gates
exist. Its mutant is owed at ITS acceptance, and the shape is named in `gates/L3/CONTRACT.md` amendment 2.

Reviewer lane after that, unchanged from `REVIEW-24RUN-P13-accept.md` §8: **`H-r37-2`** → `24EXAM-P4` →
`24RUN-P14` → `24INTENT-P1` → `24SEC-12` → `24SEC-10` (with `24SEC-13` folded in as arm 2) → `24SEC-9` →
`24SEC-11` → `H-24SEC-8-5` → `H-r29-4` → Q7 runner snapshot-scope → `H-r27-1`/`-6`/`-5` → `24TRIP-P13` →
`24MUT-P14` arm B → …

**New holes this round:**

- **`H-r38-1`** — **`--apply-all` cannot distinguish "the gate is vacuous" from "the mutant no longer expresses
  a defect because the property gained a second defence".** It reported `g-l33e-blank` as *VACUOUS*; the gate
  was fine and the product had got *stronger*. The verdict is the correct action either way (re-author), but
  the diagnosis is wrong, and a wrong diagnosis in an instrument this project reads as evidence is worth a row.
- **`H-r38-2`** — **no gate in the tree observes the citation-invitation side of the id space**: a
  whitespace-only (or otherwise degenerate) chunk id admitted by `guard.CorpusChunkForContext`, keyed into
  `known`, and rendered to the model as a label it is invited to quote. Measured this round, §2.
- **`H-r38-3`** — **mutant rot is discoverable only by a per-unit `--verify-applies`, and nothing in a round
  requires one after a product change.** Five gates were uncertified for a full pass and every green was
  honest. A product diff touching a line any mutant anchors on should force the sweep.
- **`H-r38-4`** — the owed `G1.3m` mutant is **unwritable while its gate is red**, which means the acceptance
  rule as written can never be satisfied in the same round as the fix. Not wrong, but it should say so.
