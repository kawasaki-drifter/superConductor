# AUDIT FINDINGS — out-of-loop prover pass 165

**Date 2026-08-15 · HEAD `480edbf89` (pinned explicitly, never `HEAD`) · delta since pass 164 (`fb9c7e541`):
`a8bdbf6b8` (reviewer r136) · `2f5fdf9cc` (TODO) · `f0d74209f` (builder `24GROUND-P19`) · `480edbf89` (report).**
Unit under audit: **`24GROUND-P19` / `gates/grounding-determiner` (`G-DET`)**, landed green 6/6.

Throwaway trees `/tmp/p165` (HEAD), `/tmp/p165-2f5fdf9cc` (pre-fix), `/tmp/p165-41399b19` (pre-regression) —
all three created by `git archive <sha>`, all torn down. The live tree carries only this file, one
`OPEN-FINDINGS` row and one `AUDIT-LOG` entry. **Every verdict below was RUN.**

**1 NEW FINDING: `24GROUND-P21` (MED, REVIEWER lane, gate-first).** The `24GROUND-P19` fix itself is SOUND
and I could not break it: it is monotone in the refusal direction over a 4,332-row corpus the builder did not
use, and it moves nothing the product was not already refusing for every other letter.

---

## 0. WHAT I DID *NOT* RE-DISCOVER — pass 164's law, applied first

Pass 164 lost a row by probing before grepping the *site*. Before writing a probe I ran
`grep -in '<site>' AUDIT-LOG.md OPEN-FINDINGS.md` for `dropsFrontedAdjunct`, `contentTokenOf`, `title case`,
`capitalis*`, `uppercase`, `letter case`. Result: **the case axis of the CORPUS TEXT has never been filed.**
The one near-hit is `24GROUND-P13`, which is the case axis of the **class string** (`"Measured"` vs
`"measured"`) — a different door, already CLOSED.

**And `REPORT-24GROUND-P19-builder.md` HOLE 1 saw the root cause before I did, and said so.** The builder
measured four title-case rows, named the mechanism correctly (*"the ambiguity is INSIDE the tokeniser, not
between two"*), declined to fix it with the right argument, and deliberately did not mint an id. **§1 below is
not a re-discovery of HOLE 1. It is the REACH of HOLE 1, measured — and the reach is where a reviewer
authoring arms from HOLE 1's four rows would lose 26 of the 28.**

---

## 1. `24GROUND-P21` (MED · REVIEWER lane · gate-first) — CASE IS A GRAMMAR AXIS, AND IT SILENCES CONDITION (5) FOR EVERY FRONTED ADJUNCT, NOT JUST THE TWO STOPWORD HEADS

### Where

| site | what it does |
|---|---|
| `api/grounding/support.go:687-690` | `contentTokenOf` — the single-capital branch. `len(trimmed)==1 && 'A'<=b<='Z'` ⇒ **entity label**, lowercased and returned as CONTENT. The ambiguity's home. |
| `api/grounding/support.go:291` + `:300` | `dropsFrontedAdjunct` — `lead := contentTokens(sentence[:i])`, then `if claimSet[t] { return false }`. **26 of 28 flips are here.** |
| `api/grounding/support.go:386` + `:395-397` | `dropsScopeAdjunct`'s bound and the empty-phrase `continue`. **2 of 28 flips are here — this is HOLE 1's route, and it is the minority one.** |
| `gates/grounding-determiner/g_det_a_verdict_may_not_turn_on_a_letter_test.go` | all six arms. **Every row is one case form.** |
| `gates/grounding-frame-class` · `-position` · `-punctuation` CONTRACTs §1 | the accepted, mutant-certified units whose central property is false one case-axis over. All green at HEAD by run this pass. |
| `services/agent/backing.go:96` · `cmd/scd/attribute.go:62` | the two served doors. |

### The property claimed

`gates/grounding-determiner/CONTRACT.md` §1 (frozen at r136):

> **THE VERDICT MAY NOT TURN ON WHICH LETTER AN ENTITY IS NAMED BY, NOR ON WHICH DETERMINER STANDS INSIDE THE
> MATERIAL THE CLAIM DROPPED.**

And, one level up, `api/grounding/support.go`'s own account of condition (5): *"There is no vocabulary here at
all, which is the point: the rule cannot be defeated by choosing a different word."*

### The effect MEASURED — a case census over 1,414 templates at HEAD

`ChunkBacksClaim`, each template evaluated in three forms (`lower`, `Title`, `UPPER`), chunk and claim
transformed together:

```
templates=1414   case-AGREE=1386
REFUSED(lower) -> ADMITTED(Title/UPPER) = 28        other-disagreement = 0
by route: fronted 26   trailing 2
```

**Every disagreement is in the ADMIT direction. Not one row refuses in title case that admits in lower.**

**The 26 are the ones HOLE 1 does not reach, and they are the worse half.** The trailing route needs a head
that is BOTH a `scopeAdjunctHead` AND a `structuralStopword` — measured, exactly two words in the tree
(`under`, `for`), which is why HOLE 1's table has two rows. **The fronted route needs no head at all.**
Twelve fronted adjuncts drawn from NEITHER lexicon — the open class conditions (5) and (6) were built for,
after `24GROUND-P15` measured that a lexicon cannot close it — **24 of 24 flip:**

```
== FRONTED, OPEN CLASS: `<lead>, <main>` |- `<main>`
  lead                                       main                 | lower   Title   UPPER
  on a bench rig                             labelled             | false   true    true    <<< REFUSED -> ADMITTED
  on a bench rig                             unlabelled-article   | false   true    true    <<< REFUSED -> ADMITTED
  at a reduced duty cycle                    labelled             | false   true    true    <<< REFUSED -> ADMITTED
  with a spare controller fitted             labelled             | false   true    true    <<< REFUSED -> ADMITTED
  across a full production run               labelled             | false   true    true    <<< REFUSED -> ADMITTED
  throughout a sustained overpressure event  labelled             | false   true    true    <<< REFUSED -> ADMITTED
  following a full production run            labelled             | false   true    true    <<< REFUSED -> ADMITTED
  above a nominal duty cycle                 labelled             | false   true    true    <<< REFUSED -> ADMITTED
  to a first approximation                   labelled             | false   true    true    <<< REFUSED -> ADMITTED
  in a degraded configuration                labelled             | false   true    true    <<< REFUSED -> ADMITTED
  from a cold start                          labelled             | false   true    true    <<< REFUSED -> ADMITTED
  by a manual override                       labelled             | false   true    true    <<< REFUSED -> ADMITTED
  through a bypass line                      labelled             | false   true    true    <<< REFUSED -> ADMITTED
  OPEN-CLASS case flips: 24
```

**AND IT IS A SECOND MECHANISM, NOT THE SAME ONE IN A SECOND PLACE.** Instrumented directly:

```
"Under A Sustained Overpressure Condition, Valve A Closes."  |- "Valve A Closes."
    fronted=false  scope=false  backs=true    claimToks=[valve a closes]
"Under a sustained overpressure condition, valve A closes."  |- "Valve A closes."
    fronted=true   scope=true   backs=false   claimToks=[valve a closes]
```

At `:386` (HOLE 1) the article-as-label **truncates the bound**, leaving a content-empty phrase that `:397`
skips. At `:300` the article-as-label is **credited as material the claim KEPT**, so the whole fronted adjunct
reads as *"shortened, not dropped"* and condition (5) returns `false` without ever forming a phrase. **A fix
written at the bound — the shape HOLE 1's four rows invite — closes 2 of 28 and leaves 26 live.**

**NO ENTITY LABEL IS REQUIRED. Two articles are enough:**

```
"On A Bench Rig, A Valve Closes."           |- "A Valve Closes."      ADMITTED
"On a bench rig, a valve closes."           |- "A valve closes."      REFUSED
"On A Bench Rig, The Valve Closes."         |- "The Valve Closes."    REFUSED   (claim carries no `a`)
```

The title-cased sentence-initial article of the MAIN CLAUSE puts `a` in the claim's token set; the
title-cased article inside the ADJUNCT puts `a` in the adjunct's. `Valve A` was never the trigger — it was
one way of spelling it. The trigger is: **the claim carries a standalone single capital, and the dropped
adjunct carries one too.**

### It reaches the SERVED wire — RUN, not argued

Driven through the model-self-cited door (`services/agent.AssembleAnswer` → `keptCitations` →
`backing.backs` → `ChunkBacksClaim`) — the door `24GROUND-P12`/`G-VCV` exists to close, with the model
asserting both the citation and `measured`, which is `docs/00:115`'s shape:

```
lower/fronted-open-class      veto=false  envelope.class=ungrounded  claims=[{Text:Valve A closes. Citations:[] Class:ungrounded}]
TITLE/fronted-open-class      veto=true   envelope.class=measured    claims=[{Text:Valve A Closes. Citations:[corpus-1] Class:measured}]
TITLE/fronted-no-label        veto=true   envelope.class=measured    claims=[{Text:A Valve Closes. Citations:[corpus-1] Class:measured}]
lower/trailing-under          veto=false  envelope.class=ungrounded  claims=[{Text:Valve A closes. Citations:[] Class:ungrounded}]
TITLE/trailing-under          veto=true   envelope.class=measured    claims=[{Text:Valve A Closes. Citations:[corpus-1] Class:measured}]
TITLE/trailing-under/labelB   veto=false  envelope.class=ungrounded  claims=[{Text:Valve B Closes. Citations:[] Class:ungrounded}]
```

**A claim the chunk does not state, served `class: "measured"` with its citation intact, because the document
was written in title case.** `docs/00-PRODUCT.md:47` is IMMUTABLE — *"no input yields a **measured**, cited
fabrication … holds regardless of who asks."* The same sentence in lower case is downgraded to `ungrounded`
and its citation dropped, which is what the product is supposed to do.

### Why the gate and its mutants both missed it — the structural reason

**No arm of `G-DET` varies case, and no arm of any unit in the arc does.** Mechanically confirmed: every
(chunk, claim) literal in `g_det_a_verdict_may_not_turn_on_a_letter_test.go` is lower-case prose carrying a
capital label —

```
"Valve A closes under a sustained overpressure condition."
"Valve A closes at 300 psi under a sustained overpressure condition."
"Valve A closes under sustained overpressure conditions."
"Valve A closes."   "Valve A closes at 300 psi."
```

`CONTRACT` §3's authoring rule is *one template, one substitution point* — and the substitution point is the
LABEL, the DETERMINER, or the HEAD. **Case is not a substitution point in any of the three tables**, so
`G-DET-a`, `-b` and `-e` — the three agreement arms whose whole purpose is *"a group that differs in one thing
must reach one verdict"* — quantify over groups that are all in the same case. And §5's seven owed mutants are
written against the author's model of the code, in which case is not an axis at all: **not one of them can
produce a title-cased row, because a mutant edits the product and the rows are frozen in the gate.**

This is the arc's own repeating shape, one axis over. `24GROUND-P15`: the rule closed a LEXICON, not a class.
`24GROUND-P16`: it closed a POSITION. Prover pass 161: the census read one WORD ORDER. Pass 163: **position is
a grammar axis.** **Case is a grammar axis, and this is the first unit in the arc to be defeated by it.**

Note also that the product is internally **inconsistent** about case, and nothing says so: `negationParity`
(`:715`) and `frameOperatorsIn` (`:517`) both `strings.ToLower` the whole string first and are therefore
case-blind, so conditions (2) and (4) hold under any casing. Conditions (1), (3), (5) and (6) all route
through `contentTokenOf`, whose entity-label branch is case-SENSITIVE. **Four of the six conditions see a
different sentence when the document is title-cased; two do not.**

### Reachability and blast radius

- **Reach if it fires: every `/v1/ask` and every `/v1/report`.** `ChunkBacksClaim` is the ONE home of the
  veto (`gates/grounding-support/CONTRACT.md` §2) and both served doors reach it. Measured on the
  `services/agent` door above; `cmd/scd/attribute.go:62` calls the same function on the same pair.
- **The trigger is SELECTABLE by whoever authored the corpus document**, and `docs/00`:44 makes the corpus
  untrusted text. No jailbreak, no injection, no adversarial construction: title case for headings, table
  captions, figure titles, procedure-step titles and defined terms is ordinary specification typography, and
  **ALL CAPS is ordinary NATSEC message typography** — in which every article `A` in the document becomes an
  entity label. Measured: `UPPER` flips identically to `Title` in all 28.
- **GRADED DOWN, honestly, on three measurements of my own:**
  1. **NOT a regression.** The differential across three pinned trees over 4,332 distinct (chunk, claim)
     rows: `41399b19` → HEAD is **32 ADMIT→REFUSE, 0 REFUSE→ADMIT**. The title-case rows admit at
     `41399b19`, at `2f5fdf9cc` and at HEAD alike. The product never refused these.
  2. **The shipped corpus cannot produce a witness.** `gates/L1.3/fixtures/grounding-corpus`: **zero** lines
     with three or more consecutive capitalised words, and the only standalone single capitals are the six
     hyphenated designators `CONTRACT` §6 already records (`B-449`, `B-450`, `B-501`, `B-508`, `V-12`) —
     none of them `A`.
  3. **No LIVE model draw.** I drove the product's own assembler with a fixture claim; I did not obtain a
     roster model proposing one of these claims against a title-cased chunk.
- **Argument for HIGH, stated so Dave can regrade:** the over-claim is served `measured` and cited on the
  `docs/00:47` IMMUTABLE, the trigger is chosen by the document author rather than by an attacker, and the
  silenced rule is the head-free, lexicon-free one — so this is not one preposition escaping, it is the whole
  open class conditions (5) and (6) were built to catch. **Argument for LOW:** no corpus in the tree contains
  the construct and no live fabrication was reached.
- **Not re-filed:** the arc's monotonicity instrument (`zz_p17_…`) still cannot see any of this, which is
  `REPORT-24GROUND-P19` HOLE 6 / `CONTRACT` §6 and already queued.

### The shape of the fix — a PROPERTY, for the reviewer to gate; not code, and not one site

1. **THE VERDICT MAY NOT TURN ON THE CASE OF A WORD THE CLAIM DID NOT KEEP.** A group of (chunk, claim) pairs
   that differ ONLY in the case of the chunk-and-claim text must reach ONE verdict. This is HOLE 1's own
   proposed sentence and it is the right one — **stated over the pair, so it binds both mechanisms.**
2. **THE ARM MUST BE HEAD-FREE AND LEXICON-FREE, OR IT GATES 2 OF 28.** At least one group whose fronted
   adjunct is headed by a word that is in neither `frameOperators` nor `scopeAdjunctHeads` — the class
   `24GROUND-P15` filed. A unit whose rows are all `under`/`for` measures the minority route.
3. **AT LEAST ONE WITNESS MUST CARRY NO ENTITY LABEL AT ALL** — two title-cased articles — or the fix will be
   written as a rule about entity labels, which is the wrong subject.
4. **AN ADMIT FLOOR IN EVERY CASE FORM.** The degenerate that buys (1) is *"treat no single capital as an
   entity label"*, which restores the wrong-entity hole `contentTokens`' own comment at `:733` records
   (`valve A` vs `valve B` — condition (1)'s reason for existing) and would red `G-DET-d` and
   `gates/grounding-support`. **The fix must keep `A` a content token where it is a label and drop it where
   it is an article, and no rule stated in this tree does that from a single field** — which is HOLE 1's
   argument for why this is reviewer-first work and why a builder must not invent the discriminator.
5. **A VACUITY ARM in `G-DET-f`'s shape**: the unit's own tables must be shown, mechanically, to contain rows
   that differ only in case. `G-DET-f` is the precedent and it earned its keep.

---

## 2. MINOR, MEASURED, RECORDED RATHER THAN FILED — a comment names three stopwords where the table holds two

`api/grounding/support.go:455` (the `scopeAdjunctHeads` doc comment):

> *"`under`, `for` and `per` are structural stopwords: contentTokens drops them…"*

Measured:

```
contentTokenOf("under") -> "",    isContent=false   structuralStopwords["under"]=true
contentTokenOf("for")   -> "",    isContent=false   structuralStopwords["for"]=true
contentTokenOf("per")   -> "per", isContent=true    structuralStopwords["per"]=false
```

**`per` is a content token.** The rest of the comment's argument — why the heads had to be a second table
rather than four rows in condition (4)'s lexicon — is unaffected, and `CONTRACT` §1's own head sweep already
records `per` REFUSING in both columns, which is the behaviour of a content-token head and not of a stopword
one. Not a defect and not worth an id; recorded because this file's own §1 defect was a reader believing what
a table contained, and because `REPORT-24GROUND-P19` HOLE 2 is the same hazard class one function away.

---

## 3. CLEARED — recorded so the next prover does not re-run these blind

- ⭐ **THE `24GROUND-P19` FIX IS MONOTONE IN THE REFUSAL DIRECTION, INDEPENDENTLY CONFIRMED ON A CORPUS THE
  BUILDER DID NOT USE.** 4,332 distinct (chunk, claim) rows spanning 25 heads × 7 labels × 7 determiners × 3
  case forms, 22 fronted leads × 3 main-clause forms, plus self-citation and retained-quantity floors, run in
  `/tmp/p165` and `/tmp/p165-2f5fdf9cc`: **2 ADMIT→REFUSE, 0 REFUSE→ADMIT.** The structural argument holds
  too — the fix only ever REMOVES a break opportunity, so `end` is monotone non-decreasing, and the fields it
  newly spans are by construction not content-and-in-`claimSet`, so `dropped` cannot go true→false.
- **`a` IS THE ONLY COLLIDING TOKEN, AND THE FIX COMMENT'S RESIDUAL STATEMENT IS EXACT.** Censused:
  `structuralStopwords` holds exactly one single-character entry (`a`) and `negationMarkers` holds none, so no
  other single capital can be both an entity label and a discarded field.
- **CONDITIONS (2) AND (4) ARE CASE-BLIND BY RUN** — `negationParity:715` and `frameOperatorsIn:517` both
  lower-case the whole string before tokenising, which is why every frame-lexicon lead in my fronted sweep
  (`pending`, `barring`, `where`, `once`, `in the event of`, `subject to`) still REFUSED in title case: (4)
  rescued the verdict after (5) had been silenced. **The hole is exactly the material no lexicon covers.**
- **NO SECOND TWO-TOKENISER SITE.** The builder's law applied to the whole file: every membership test in
  `sentenceBacksClaim` now asks both sides of the same function. `:116` and `:136` (conditions 1 and 3) run
  `contentTokens` on both strings; `:300` runs it on `lead` and on `claimToks`; `:386`/`:401` now run
  `contentTokenOf`/`contentTokens` on both. (2) and (4) are parity tests that call one function on each
  string. **`24GROUND-P19`'s defect has no sibling at this seam** — which is why §1 is about the tokeniser's
  interior and not about a third copy of the rule.
- **THE ARC IS GREEN AT HEAD BY RUN** — `grounding-determiner` (6/6), `grounding-frame-class`,
  `-position`, `-punctuation`, `grounding-support`, `grounding-veto-coverage`, `grounding-projection`: all
  `ok`. **That is the point of §1, not a contradiction of it.**
- **The shipped corpus census re-derived** (`CONTRACT` §6's figure): 0 title-cased lines, 6 single capitals,
  all hyphenated designators, none `A`.
- ⭐ **NOTHING CASE-FOLDS THE CHUNK BETWEEN THE CORPUS FILE AND THE VETO — so the case the author wrote is the
  case the veto reads.** Censused over `ingestion/`, `services/knowledge/`, `services/guard/` and
  `cmd/scd/verbs.go`: the only `ToLower` calls are three DDL normalisations (`corpus_inventory.go:164`,
  `corpus_index.go:260`, `corpus_schema.go:136`) and one guard head-word switch — **none touches chunk text**.
  `backingOf` (`cmd/scd/verbs.go:565-571`) hands `c.Text` to the veto verbatim. This is what makes §1's
  reachability argument a measurement rather than an assumption; had a normalisation existed upstream, the
  finding would be latent instead of live.

---

## 4. TRIPWIRES — §3, checked this pass, **ALL FIVE PROVEN BY RUN** (third consecutive pass)

`just tripwire` EXECUTED ALONE at HEAD — **exit 0**, census first and green, live tree clean afterwards.
(Run alone deliberately: `REPORT-24GROUND-P19` HOLE 3 measures this recipe failing under concurrent load with
the words *"a load-bearing property regressed"*, which is a flake wearing a regression's clothes.)

| # | tripwire | this pass |
|---|---|---|
| 1 | **the seal fails closed** | **PROVEN** on the shipped family's refusal direction — `TestG_L23j` (1/1), `TestG_L23m` (3/3), `TestG_L23n` (2/2), `TestG_L23p` (2/2), `TestGPT[a-f]` (6/6), `TestGOpE` (1/1), all EXECUTED with counts. **EPHEMERAL twins 1 ran / 3 skipped** — screen LOCKED, the SEP will not issue a key. *A SKIP is not a pass.* |
| 2 | **the sandbox denies network** | **PROVEN BY RUN** — `TestG12a_NetworkDeniedByEnforcement`, `ok 0.303s`, no skip. |
| 3 | **provenance never launders** | **PROVEN BY RUN** — `TestG13e_MlxLabelledSwapStillRefused`, `ok 2.029s`. |
| 4 | **the record is append-only** | **PROVEN** — surface (`TestG22a`) and EFFECT (`TestG22g`) both EXECUTED with counts. |
| 5 | **no unauthenticated file read on loopback** | **PROVEN** — `TestGStoreI_TraversalTagFailsClosed`, EXECUTED with count. |

**#2 and #3 are proven only because I ignored the recipe's parking**, exactly as at pass 164 — they are two of
the eight lines `24TRIP-P23` is about, and that row stays live.

---

## 5. §4b — the intent self-check, run FROM THE FILE first

**`docs/00-PRODUCT.md` re-read from the file before judging anything.** My working summary and the file
**agree**: one air-gapped MacBook, three verbs (ANSWER / REPORT / COMPUTE), *"everything else in this platform
exists to make those three trustworthy"*, §3's invariants as named. **No prover self-drift to record.**

**`24GROUND-P19` is intent-CONVERGENT** and so is `24GROUND-P21`: both reach `docs/00`:47 directly — *"no
input yields a measured, cited fabrication"* — with no intermediate link and no loop-introduced capability.
`G-DET` proposes no new surface (its own §2 forbids one) and buys no feature. **No drift candidate, no new
OPERATOR-lane row.** `24INTENT-Q7` and `24META-P2` are not re-filed.

---

## 6. Probe classes run this pass — the guard on my own blind spot

0. **Grep the ledger and the log for the SITE, not the id, before probing** (pass 164's law, obeyed — §0).
1. ⭐ **VARY AN AXIS THE GATE'S AUTHORING RULE HAS NO SUBSTITUTION POINT FOR.** [NEW — the class that found
   it] `CONTRACT` §3 freezes *one template, one substitution point*, and the point is always a WORD. Ask what
   the template holds constant that the product is not proven blind to. Case, whitespace, punctuation form,
   encoding and line-breaking are all axes no arm in this arc varies; case was the first one I tried.
2. ⭐ **TAKE A BUILDER'S DECLARED HOLE AND MEASURE ITS REACH INSTEAD OF ITS EXISTENCE.** [NEW] An honest HOLE
   is a gift and a trap: its witnesses become the reviewer's arms. HOLE 1's four rows are all one route; the
   census found the other one carries 26 of 28.
3. **A CENSUS OVER THE WHOLE GRID, WITH THE DIRECTION COUNTED SEPARATELY** — 1,414 templates × 3 case forms,
   reporting agree / refuse→admit / admit→refuse rather than a pass-fail.
4. **THE THREE-TREE DIFFERENTIAL, EACH PINNED TO AN EXPLICIT SHA** (`git archive`, never `HEAD`) — r136 §4's
   law. It is what turned "is the fix monotone?" from an argument into 4,332 measured rows, and what graded
   the finding DOWN by showing it is not a regression.
5. **INSTRUMENT THE TWO RULES SEPARATELY TO SEE WHICH ONE FIRED** — `fronted=` / `scope=` / `backs=` on one
   line. Without it I would have filed one mechanism where there are two.
6. **DRIVE THE PRODUCT'S OWN ASSEMBLER, NOT JUST THE PREDICATE** — `AssembleAnswer` with a `Backing`, so the
   finding is a served envelope and not a function's return value.
7. **THE TOKENISER-CONSISTENCY CENSUS OVER THE WHOLE FILE** — the builder's own law turned back on the file
   it was learned in, looking for a second two-tokeniser site. There is none (§3).
8. **COMMENT-VS-CODE VERIFICATION** — `per` (§2).
9. **CORPUS REACHABILITY CENSUS** — does the shipped fixture contain the construct at all.
10. Tripwire re-execution 5/5, including the two the recipe parks; `docs/00` intent self-check from the file.

### NOT RUN this pass — stated, so a coverage drop is visible and not silent

- **Tree-wide `just mutants` and `just gates`** (carried; `24GATE-P1`/`P2`).
- **The EPHEMERAL seal twins** — SE entitlement, screen locked. 1 ran / 3 skipped. **Unreachable-by-prover.**
- **No LIVE model draw** proposing a title-cased claim, and **no end-to-end `/v1/ask` HTTP draw** — I drove
  the assembler door directly. The `cmd/scd/attribute.go` door was read, not run: it calls the same function
  on the same pair, but *that* is an argument and I am recording it as one.
- **No mutant written or applied.** A prover does not author gates, and `scripts/mutants.sh` would refuse a
  mutation of the unit under certification anyway (`CONTRACT` §5 item 7).
- **The injection surface against this veto — a THIRD consecutive pass un-probed.** A poisoned document that
  is *also* title-cased is the obvious composition and nobody has measured it.
- **Non-ASCII case forms** (typographic quotes, non-breaking space, Unicode capitals) — the trim set at
  `:688` is ASCII-only and `len(trimmed)==1` is a BYTE test, so a single non-ASCII capital cannot take the
  entity-label branch. **Reasoned, not run. Unmeasured, not cleared.**
- **A LIVE corpus round-trip** — I censused the code path for case-folding (§3, last bullet) rather than
  ingesting a title-cased document and serving from it. The census is a strong negative; an ingest is the
  positive, and it is the one measurement that would put a served fabrication on the wire from a real file.
