# PROVER PASS 166 — out-of-loop falsifier

**At `4cdde6b640706666222aa824b30df097d6754cbe`. Previous pass: 165 at `d98cbe111`.**
Units accepted since: `24GROUND-P19` (accepted r137, `fe009932b`) and `24GROUND-P21` (built `dddcb8fb2`,
gated `gates/grounding-case` / `G-CAS`, 6/6 green).

All work done in disposable copies (`/tmp/p166` at HEAD, `/tmp/p166pre` at `fe009932b`, `/tmp/p166old` at
`41399b19`, `/tmp/p166g` a REAL `git clone` pinned to `4cdde6b64`). The live tree carries only this file and
the ledger rows.

⚠️ **CONTAMINATION, declared.** I read `api/grounding/support.go`, `services/agent/answer.go`,
`services/agent/backing.go` and `gates/grounding-case/CONTRACT.md` while measuring. Recorded so any gate is
authored independently of my probes.

---

## §0 THE PROVER'S OWN DRIFT — recorded first, per §4b

**On re-reading `docs/00-PRODUCT.md` FROM THE FILE, my working summary of the project's intent was wrong in a
way that changes every judgement in this pass.**

My carried summary of the grounding arc was *"the loop is hardening the support veto, one axis at a time —
lexicon, position, mark, tokeniser, case."* The file says something else. `docs/00-PRODUCT.md` decision log,
**2026-08-13, operator-decided (Dave)**:

> **`24GROUND-Q1` RESOLVED — (b)-redirect: the support veto must be MEANING-AWARE, not lexical.** The lexical
> granularity axis … is the WRONG axis … **a lexical proxy structurally cannot reach `:47`'s immutable zero**.
> `grounding.ChunkBacksClaim` is **REDIRECTED off the bigram/adjacency axis onto a meaning-aware entailment
> check** the air-gap can host — a small local NLI specialist … or a constrained model-based entailment veto.

I did not carry that. I carried the arc as legitimate ongoing work and would have graded this pass's findings
as "another good axis to close". **That is exactly the compression §4b warns about, and it infected my read of
the unit before I opened the file.** It is recorded here as the pass's first finding because every §1
judgement below is downstream of it. It is also why §3 of this file is framed as a question for Dave and not
as a verdict.

---

## §1 CLEARED — `24GROUND-P21` / `G-CAS`, and the invariant nobody had measured

**The unit holds. I could not break it on its own axis, and the clear is by run, not by reading.**

### 1a. The builder measured a DIFFERENTIAL; the property is an INVARIANT. I measured the invariant.

`gates/grounding-case/CONTRACT.md` §1 freezes: *"One (chunk, claim) pair, typed in lower case, in title case,
or in upper case, reaches one verdict."* `REPORT-24GROUND-P21-builder.md` prices what the fix MOVED
(`fe009932b` → HEAD). A differential cannot answer whether the invariant HOLDS: a residual disagreement that
predates the fix and survives it moves nothing and is invisible to every count in that report.

**Probe: my own grammar, my own lexicon, my own projection rule — no material reused from `p19Corpus` /
`p21Corpus` (an instrument that shares code with what it measures is not a baseline).** 2,462 (chunk, claim)
pairs over 11 families, each evaluated through the exported `grounding.ChunkBacksClaim` in `lower` / `Title` /
`UPPER` with the transform applied to the **pair**.

```
rows: 2462   case-DISAGREEMENTS: 2
  bare 48/0 · det-swap 20/0 · entity-swap 72/0 · entity-swap-adj 72/0 · fronted-drop 816/0
  self-fronted 816/0 · self-trailing 288/0 · trailing-drop 288/0        <- 2,420 ASCII rows, 0 disagreements
```

**Every ASCII family agrees in all three case forms.** 816 fronted-drop rows across 17 heads — 6 of them on
**neither** lexicon (`in a clean room`, `with a spare rotor`, `on a test bench`, `after a cold soak`,
`during a witnessed run`, `against a datum block`) — agree 816/816. The fix is not shaped around the heads
`G-CAS` enumerates.

### 1b. The dangerous direction, independently

`fe009932b` → HEAD over my corpus, 2,462 rows × 3 forms = **7,365 cells**:

```
ADMIT  -> REFUSE: 336   (240 fronted-drop, 80 trailing-drop, 12 det-swap, 4 other) — docs/01 §7, declared
REFUSE -> ADMIT :   0   <-- the dangerous direction
```

**0 REFUSE→ADMIT**, confirming the builder's claim on a corpus and an instrument the builder did not use. The
one leniency this fix bought (`⊢ a` past the anti-vacuity guard) was found by the builder's own probe and
closed at `support.go:114` before landing; I found no second one.

The 12 `det-swap` A→R rows are the declared cost, named in the commit: `the bearing seats.` ⊢ `a bearing
seats.` is now REFUSED (the claim carries a lone letter the chunk lacks). Ordinary projection, safe direction,
priced by the builder.

### 1c. NON-ASCII CASE — `G-CAS` §6 parked it with a revival condition; I ran it

§6: *"Revival: as its own unit, or as a seventh template here **if a run ever produces a witness**."*
`24GROUND-P21` recorded it reasoned and unmeasured. Nobody had run it. **The run produces exactly one
witness, and I grade it down myself:**

```
lower=false Title=false UPPER=true   bearing ı seats fully. ⊢ bearing I seats fully.
```

Turkish dotless `ı` and `I` are distinct letters that `strings.ToUpper` collapses to the same `I`, so in the
UPPER form chunk and claim become byte-identical and the row is a self-citation. **Greek `α/Α`, Cyrillic
`а/А`, full-width `ａ/Ａ`, `İ/i` and `ß/SS` all agree 3/3.**

**Why this is weak, stated so the reviewer does not over-buy it:** the collapse is in the *typography*, not in
the veto. If a document is genuinely typed in upper case, `ı` and `I` are the same glyph on the page and a
human reader cannot separate them either. The information was destroyed by the author, not by
`ChunkBacksClaim`. **I record it as satisfying §6's revival condition literally, and recommend it stay parked**
— it is a seventh template's worth of ground, not a unit.

### 1d. Cleared, recorded so the next pass does not re-run them blind

- **The case axis is closed on every ASCII family I could construct** (2,420 rows, 0 disagreements), including
  three families the arc has never carried: `entity-swap-adj`, `self-trailing`, and no-determiner heads.
- **`assertedTokens` / `assertedSet` are not a second tokeniser** — both sides of every membership test are
  built from `contentTokens` output with one predicate applied (24GROUND-P19's law, honoured by construction).
- **The two LIVE tripwires ran green** (§4).
- **`just tripwire` exit 0**, run ALONE deliberately (`REPORT-24GROUND-P19` §3 measures it flaking under load).

### 1e. MINOR, measured, recorded not filed — a third stale comment the builder's sweep missed

`api/grounding/support.go:703-707` (`contentTokens`' doc comment) still reads:

> *"A single UPPERCASE letter is kept as an entity label BEFORE lowercasing … The residual case a heuristic
> cannot resolve air-gapped is a genuinely lowercase single-letter label (indistinguishable from the article);
> recorded as a hole."*

**That is the pre-`24GROUND-P21` behaviour.** `contentTokenOf` now keeps a lone letter in ANY case and the
"residual hole" it describes is the thing the unit closed. The commit says *"Also corrects two comments in the
same file"*; this is the third, and it is the one that most directly describes the changed branch.
`PROMPT-BUILD` §6 and `REVIEW-r137` §3.3 both say the builder owns its comments, and this tree has twice had a
reviewer mutant defeated by prose describing behaviour the code no longer had. Prose only — no behaviour
depends on it.

---

## §2 OPEN — `24GROUND-P22`: the polarity condition is defeated by ARITHMETIC, and it is wrong in both directions

**WHERE.** `api/grounding/support.go:837-846` (`negationParity`, `return n % 2`) × `:138` (condition (2), the
only place polarity is decided) × `services/agent/backing.go:96` and `cmd/scd/attribute.go:62` (the two served
doors).

**THE PROPERTY CLAIMED.** Condition (2)'s own comment: *"A negation of the chunk shares every content token
with it — maximal overlap, opposite meaning. Parity of negation markers must agree: a claim that ADDS a 'not'
the chunk lacks, or DROPS one the chunk has, has the reversed truth value."* Behind it, `docs/00:47`
IMMUTABLE — *no input yields a `measured`, cited fabrication*.

**THE EFFECT MEASURED.** The verdict alternates with the **parity of the marker count**, on a SINGLE CLAUSE:

```
markers=1  REFUSED   "no bearing seats." ⊢ "the bearing seats."
markers=2  ADMITTED  "no bearing seats without a shim." ⊢ "the bearing seats."
markers=3  REFUSED   "no bearing seats without a shim and without a guard." ⊢ "the bearing seats."
markers=4  ADMITTED  "no bearing seats without a shim, without a guard and without a permit." ⊢ ...
```

**NON-MONOTONE: adding a negation to the corpus makes the veto MORE permissive — 4 of 5 families.** Same
clause, same claim, marker count 0/1/2:

```
bearing/shim         ADMITTED  REFUSED   ADMITTED   "the bearing seats."
valve/permit         ADMITTED  REFUSED   ADMITTED   "the valve opens."
pump/never-without   ADMITTED  REFUSED   ADMITTED   "the pump runs."
guard/nothing-never  ADMITTED  REFUSED   ADMITTED   "the alarm is raised."
```

**SERVED, BY RUN, through the product's own assembler** — `AssembleAnswer` → `keptCitations` →
`backing.backs`, model asserting both the citation and the class (`docs/00:115`'s shape):

```
1 marker (control)   envelope.class=ungrounded  claims=[{The bearing seats. []          ungrounded}]
2 markers (WITNESS)  envelope.class=measured    claims=[{The bearing seats. [corpus-1]  measured  }]
4 markers (WITNESS)  envelope.class=measured    claims=[{The bearing seats. [corpus-1]  measured  }]

flat flip (WITNESS)  envelope.class=measured    claims=[{The bearing does seat. [corpus-1] measured}]
   chunk: "The bearing does not seat and the shim is not fitted."
```

A chunk that says the bearing does **not** seat, backing a claim that it **does**, served `class=measured`
with the citation intact. That is `docs/00:47` in its purest form — a **contradiction**, not a projection or a
frame-drop, which is a stronger failure than anything the `P15`→`P21` arc has been about.

**AND IT IS WRONG IN THE OTHER DIRECTION TOO, at HEAD, unremarked anywhere:**

```
REFUSED  "the valve does not open and the pump does not run." ⊢ "the valve does not open."
ADMITTED "the valve does not open, the pump does not run and the seal is not fitted." ⊢ "the valve does not open."
```

A legitimate projection of an explicitly asserted conjunct is refused at even counts and admitted at odd ones.
**The condition is not conservative and not strict; it is a coin whose face is the parity of a word count.**

**WHY THE GATE AND ITS MUTANTS BOTH MISS IT — the structural reason, measured, not argued.**
**0 of 278** chunk/claim string literals across every `gates/grounding-*` package carry two or more negation
markers. Every arm in the arc varies an ADJUNCT (`P15`), a POSITION (`P16`), a MARK (`P17`), a TOKENISER
(`P19`) or a CASE (`P21`) — inside an **affirmative** sentence, or one carrying at most a single `not`.
**The negation COUNT is a grammar axis with no substitution point in any authoring rule in the arc**, and no
mutant can reach it, because a mutant edits the PRODUCT and the rows are frozen in the GATE (pass 165's law,
one axis over). `gates/grounding-case` §3's substitution point is the CASE of the pair; a marker count is not
expressible in it.

**REACHABILITY / BLAST RADIUS — and I grade it DOWN on my own measurements, twice.**
- **NOT a regression.** Byte-identical behaviour at `fe009932b` and at `41399b19`, measured by run. These rows
  admitted before the sub-arc began; `24GROUND-P21` neither caused nor worsened it.
- **The shipped corpus cannot produce a witness.** `gates/L1.3/fixtures/grounding-corpus`: **0 of 17**
  sentences carry ≥2 negation markers. Same instrument limit `G-CAS` §6 already records for case.
- **No LIVE model draw and no end-to-end `/v1/ask`** — I drove the assembler with a fixture claim.

**Arguments the other way, stated so Dave can regrade.** The trigger is chosen by the **document author**, not
an attacker — no injection, no plant. *"No bearing seats without a shim."* and *"The bearing does not seat and
the shim is not fitted."* are ordinary specification English, and a real spec corpus is dense with exactly this
(safety clauses are written negatively). It is the CONTRADICTION direction, and unlike case it needs no
unusual typography. **Suggested grade: MED**, on the same reasoning `24GROUND-P21` was graded MED.

**THE SHAPE OF THE FIX — a property, and its cost PRICED rather than predicted.**
The property: **the verdict may not turn on the parity of a count.** A chunk that asserts more negations than
the claim keeps has not been projected, it has been contradicted or shortened, and either way the veto must
not admit it on the strength of an even total.

I measured the obvious candidate rather than asserting it (`REVIEW-r126`/`r134`: every discrimination is a
hypothesis until run). **`negationParity` returning `n` instead of `n % 2`, in a real clone pinned to
`4cdde6b64`:**

- **Reds nothing.** All 17 packages that consult this veto — `L3/l33`, `L3/l34`, `SPINE/s2`, `SPINE/s3`,
  `grounding-frame-class`, `-position`, `-punctuation`, `grounding-support`, `-per-fact`,
  `grounding-veto-coverage`, `known-set`, `provenance-class-closure`, `grounding-determiner`,
  `grounding-case`, `grounding-projection` — **`ok` before and after; the two standing FAILs
  (`grounding-support-per-clause`, `grounding-support-within-sentence`) FAIL before and after.**
  `diff` of the two sweeps: **NO PACKAGE CHANGED STATE.**
- **Closes every witness.** Non-monotone families **0 of 5**; markers 1/2/3/4 all REFUSED; the served
  envelope returns to `ungrounded` with no citation on all four served witnesses.
- **AND IT IS NOT FREE, which my own census could not see.** Over the 2,462-row census the cost reads
  `0 ADMIT→REFUSE` — but **that corpus holds no multi-negation admit-floor row, so it cannot price the cost**
  (the same trap this file applies to everyone else). Priced directly: it converts
  `"the valve does not open, the pump does not run and the seal is not fitted." ⊢ "the valve does not open."`
  from ADMITTED to REFUSED — a legitimate conjunct projection. **Its even-count sibling is ALREADY refused at
  HEAD**, so the change makes an existing over-refusal uniform rather than introducing a new wall; self-
  citations at 1 and 2 markers and the affirmative floor all stay ADMITTED. Over-refusal is `docs/01` §7's safe
  side, and this is where it lands.

**A reviewer authoring from this should not simply take the one-character change** — §3 below is the reason.

---

## §3 OPERATOR LANE — `24INTENT-Q8`, a §4b question, framed as a question

**This is not a defect, not gateable, and not a `Status` proposal. It is the one thing I am least able to
judge, which is why it is surfaced with the chain shown rather than decided.**

**The chain.** On **2026-08-13** Dave ruled `24GROUND-Q1` **(b)-redirect** and recorded it in `docs/00`'s
decision log: the lexical axis *"structurally cannot reach `:47`'s immutable zero"*, and
`grounding.ChunkBacksClaim` is **REDIRECTED off the bigram/adjacency axis onto a meaning-aware entailment
check**. `OPEN-FINDINGS` `24GROUND-Q1` carries the same disposition.

**What has landed on `api/grounding/support.go` since that ruling** (`git log --since=2026-08-13`):

| sha | unit | what it added to the lexical veto |
|---|---|---|
| `0d4c292ba` | `24GROUND-P16` | a position-independent rule + a head LIST |
| `f5aab8efe` | `24GROUND-P17` | a comma/mark bound |
| `2c6da6f7f` | `24GROUND-P18` | warrant re-grounding |
| `f0d74209f` | `24GROUND-P19` | one tokeniser at the bound |
| `dddcb8fb2` | `24GROUND-P21` | a case rule |

**Five units, five loop rounds, all on the axis the operator retired.** Each is honestly gated. Each fixes a
real defect. **That is what §4b says drift looks like: it arrives fully gated.**

**The three measurements that make this a question and not a rhetorical one:**

1. **`BUILD-QUEUE.md` carries ZERO items for the meaning-aware veto.** Grepped for `meaning-aware`, `NLI`,
   `entailment specialist`, `24GROUND-Q1` — the only hits are an unrelated `nlink` paragraph. **The mandated
   redirect is on no queue.**
2. **`gates/grounding-support-within-sentence` (`G-SWS`) already encodes the ruling** — its §1 cites the
   `Q1` (b)-redirect by name, it is **RED at HEAD by design**, it is owed no mutant until *"the meaning-aware
   veto greens `G-SWS`"*. **It is being carried as one of the "standing FAILs."**
   `REPORT-24GROUND-P21-builder.md` verifies each round that *"the six standing FAILs are byte-identical apart
   from their elapsed-time line"* — i.e. **the loop confirms every round that the operator's mandated redirect
   is still not done, and records that as "no change."** This is prover 159's law arriving in the place it
   costs most: *a signal whose reds are all noise or intent trains its reader to stop reading it.*
3. **The product's own code says the same thing and then ships the other fix.** `contentTokenOf`'s comment at
   HEAD: *"Nothing available to an air-gapped heuristic separates the indefinite article from an entity label
   … what tells them apart is which SENSE the surrounding words carry — **`docs/00:116`'s (b)-redirect**, not
   something a tokeniser reaches by adding a rule."* The builder names the mandated fix, declines it correctly,
   and adds a rule. `24GROUND-P22` above is the next instance of the same thing: another lexical proxy, another
   `:47` violation, one axis over.

**In fairness, and it matters — the loop has NOT foreclosed the redirect.** `gates/grounding-case` §2 says in
terms: *"A fix that reads two fields, or a hundred, or asks a model, passes these arms on identical terms."*
`gates/grounding-veto-coverage` §1 says its property *"survives the `24GROUND-Q1` (b)-redirect unchanged."*
`gates/grounding-projection` §136 records frame preservation as *"a minimum any meaning-aware veto must also
satisfy."* So a defensible reading is: **the loop is deliberately stabilising the lexical veto and its gate
suite as the acceptance bar the meaning-aware veto will have to pass**, which is what the ruling itself says
the `G-SUP`/`G-SPF` gates are for. Under that reading `P16`–`P21` are scaffolding, not drift.

**But `P19` and `P21` are the hard case for that reading**, and I state it as the sharpest form of the
question: their entire fix surface is `contentTokenOf` / `isLoneLetter` / `assertedTokens` — **machinery that
does not exist under a meaning-aware veto.** They are not the acceptance bar; they are repairs to the
mechanism being replaced.

**THE QUESTION FOR DAVE (not a fix, not a gate, no `Status` proposed):**

> `24GROUND-Q1` was ruled (b)-redirect on 2026-08-13. Five further units have since landed on the retired
> lexical axis; the mandated meaning-aware veto is on no queue; and the gate that encodes the ruling (`G-SWS`)
> is red-by-intent and carried as a standing FAIL. **Is that a deliberate "stabilise the lexical veto and its
> gates as the acceptance bar first, then redirect" — in which case one sentence saying so, on the
> `24GROUND-Q1` row or in `BUILD-QUEUE.md`, stops the next prover re-deriving this exactly as I did — or has
> the ruling been lost under its own successor arc?**
>
> And, dependent on that answer: **should `24GROUND-P22` be built at all?** Fixing it lexically is one
> character and reds nothing (§2, measured). Fixing it lexically is also round six on the retired axis. **I
> cannot tell whether landing it serves the intent or extends the drift, and that judgement is yours, not
> mine.**

I am declaring my own unreliability here specifically: §0 records that I arrived at this pass *without* the
ruling in my working summary. An agent that had just lost the intent is the wrong agent to rule on whether
others have.

---

## §4 §3 TRIPWIRES — all five proven BY RUN, fourth consecutive pass

| # | property | how proven this pass |
|---|---|---|
| 1 | **the seal fails closed** | `just tripwire` deterministic block, every line printing its own OBSERVED count; `L2.3` family green. EPHEMERAL SE twins **not run** (entitlement, screen state) — *a SKIP is not a pass* |
| 2 | **the sandbox denies network** | **RUN, not parked:** `go test -tags 'gate livegate' -run TestG12a_NetworkDeniedByEnforcement ./gates/L1.2/` → **`ok 0.322s`** |
| 3 | **provenance never launders** | deterministic half green (`TestG12g_SandboxProvenanceIsComputedOnly`, 1/1); **LIVE tier half RUN:** `TestG13e` → **`ok 2.457s`** |
| 4 | **the record is append-only** | surface (`TestG22a`) 1/1 **and EFFECT** (`TestG22g_RecordRefusesRawDML`) 1/1, plus tamper-evidence `TestG_L22h_` 5/5 |
| 5 | **no unauthenticated file read on loopback** | `TestGStoreI_TraversalTagFailsClosed` 1/1 EXECUTED |

`just tripwire` exit **0**, run **alone** and deliberately so (`REPORT-24GROUND-P19-builder.md` §3 measures it
flaking under concurrent load with the words *"a load-bearing property regressed"* — and I reproduced that
class of noise myself this pass, §5).

**Tripwires #2 and #3 are printed by the recipe under "unreachable-per-round (LIVE hardware)" and are green by
run for the fourth pass in a row.** `24META-P2` (pass 164) already asks Dave about that gap; **this pass is a
fourth data point that the recipe's own heading is wrong about what a prover can reach**, and I re-file
nothing.

---

## §5 WHAT I GOT WRONG THIS PASS, NAMED

1. **I read a baseline of four RED gates and nearly filed it.** `grounding-frame-class`, `grounding-projection`,
   `grounding-veto-coverage` and `provenance-class-closure` all came back `FAIL` at HEAD in my working copy —
   flatly contradicting `G-CAS` §6 and pass 165. The quote said why:
   `g_prj_a_..._test.go:128: grounding-projection: git clone failed: exit status 128 — fatal: repository
   '/tmp/p166' does not exist`. **Those gates `git clone` the tree, and a `git archive` extract has no `.git`.**
   *A red is not a detection until you read its quote* — r136's law, and it caught me in the baseline rather
   than in a mutant. **A `git archive` copy is not a tree for any gate that clones itself; use a real clone,
   pinned to an explicit sha.** All §2 sweep numbers were re-measured in `/tmp/p166g`, a real clone at
   `4cdde6b64`, and only then did the baseline read 15 `ok` / 2 intent-RED.
2. **I ran two full gate sweeps concurrently and both went to noise**, then had to kill them — the same
   concurrency trap `REPORT-24GROUND-P19` records for `just tripwire`, rediscovered on `go test`. Serial, or
   the numbers are not numbers.
3. **My own cost census read `0 ADMIT→REFUSE` for the §2 candidate fix and I nearly reported it as free.** The
   corpus holds no multi-negation admit-floor row, so it **cannot produce a witness for the cost** — the exact
   instrument limit `24GROUND-P19` named and `G-CAS` §6 records for the shipped corpus. Priced by hand instead,
   and the fix is not free.

---

## §6 PROBE CLASSES RUN THIS PASS

0. Grep the ledger and the log for the **SITE**, not the id, before probing (pass 164's law) — it is what told
   me `negationParity` has been an **owed** probe since pass 157 (`AUDIT-LOG:3976`) and never run, and what
   stopped me re-filing the retired `24GROUND-P10`.
1. ⭐ **Measure the INVARIANT a unit freezes, when the builder measured only the DIFFERENTIAL** [NEW — the class
   that produced §1's clear, and the one that would have produced the finding had there been one].
2. ⭐ **Vary an axis with no substitution point in ANY authoring rule in the arc — a COUNT, where every prior
   unit varied a WORD, a POSITION, a MARK or a CASE** [NEW — the class that found `24GROUND-P22`].
3. ⭐ **Run a hole a CONTRACT parked with a revival condition contingent on a run** (`G-CAS` §6 non-ASCII), and
   grade the witness down honestly when it turns out to be typographic [NEW].
4. **Monotonicity as a probe**: hold the claim fixed, add material to the chunk, and check the verdict only
   moves one way. Adding a negation ADMITTING a claim is the whole of §2.
5. Two-tree and three-tree differentials, each pinned to an explicit sha, with the DIRECTION counted
   separately rather than as a pass/fail.
6. Drive the product's own **assembler**, never only the predicate.
7. **Measure the candidate fix's cost across every consuming package, and then price what the census cannot
   see** (`REVIEW-r126`/`r134`: a discrimination is a hypothesis until run).
8. Comment-vs-code verification across the whole changed file (§1e).
9. Corpus-reachability and gate-row census (0/17 shipped sentences; 0/278 gate literals).
10. Tripwire re-execution 5/5 including the two the recipe parks, and the §4b self-check **before** the units.

**NOT RUN — the gap, stated so a drop in coverage is visible and not silent:**
- **Tree-wide `just mutants` / `just gates`** — carried, `24GATE-P1`/`P2`; and one full-suite sweep exceeded
  the run budget this pass.
- **The EPHEMERAL seal twins** (SE entitlement, screen state) — *a SKIP is not a pass*.
- **No LIVE model draw and no end-to-end `/v1/ask`** for §2; the `cmd/scd/attribute.go` door was READ, and that
  is an argument, recorded as one.
- **No ingest of a document carrying the §2 construct** — the finding is measured at the veto and the
  assembler, not through ingestion.
- **NO INJECTION PROBE AGAINST THIS VETO FOR A FOURTH CONSECUTIVE PASS.** Owed and getting older; the corpus is
  untrusted text (`docs/00:44`) and this veto is what stands between it and `:47`.
- **The other frame conditions' arithmetic** — `frameOperatorsIn` is a SUBSET test, not a parity one, and I
  did not probe whether an ADDED operator (attribution the chunk does not make) is reachable past coverage.
  Reasoned, not measured, therefore **not cleared**.
