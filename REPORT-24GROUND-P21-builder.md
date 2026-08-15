# REPORT — `24GROUND-P21` / `gates/grounding-case` (`G-CAS`) — builder

**Built at `dddcb8fb2`, from `fe009932b`.** Every measurement below is pinned to an explicit SHA, never
`HEAD` (`REVIEW-r136` §4: `gates/D0` commits its mutations, so this repository's HEAD is not quiescent for
six minutes per run — and `gates/D0` was run alone in this pass for that reason).

**`gates/` is untouched.** The only changes are `api/grounding/support.go`, one new builder probe, one
scratch sweep script, and my `TODO`/`REPORT`.

---

## 1. THE HEADLINE

| | |
|---|---|
| **`G-CAS`** | **6/6 GREEN.** `-a` (6 subtests), `-b` (2), `-c` (2), `-d`, `-e`, `-f`. RED at `fe009932b` on `-a`, `-b`, `-c`, `-e`, exactly as `CONTRACT` §4 froze |
| whole-tree sweep | **38 packages, count printed.** Exactly ONE changed state: `grounding-case` FAIL → ok. The six standing FAILs are byte-identical apart from their elapsed-time line |
| SHIPPED corpus | 1,464 admitted spans at `fe009932b` → 1,463. **0 REFUSE → ADMIT. 1 ADMIT → REFUSE** (`Nm in a`) |
| constructed corpus × 3 case forms | 112,632 projections: 555 ADMIT → REFUSE, 144 REFUSE → ADMIT — and **all 60 distinct pairs behind those 144 had their LOWER-CASE TWIN ALREADY ADMITTED at `fe009932b`**, checked by run |
| `gates/D0` | **ok, 364.077s, run ALONE**, tree clean after, HEAD unchanged |
| `just tripwire` | **deterministic subset GREEN, rc 0, first run, run ALONE** |
| citations | `cited=275 resolving=270 declared=0 violations=0`, rc 0 — unchanged from r137 |
| `mutants.sh --exam-residue` | rc 0 |
| ⭐ **the thing I did not expect** | **the fix bought a leniency and my own probe caught it, not a gate.** §4 |
| ⭐ **the thing the reviewer needs before r138** | **nine of my ten hand-run mutants leave `G-CAS-a` and `-b` GREEN.** Only the FULL revert reds them. §5 |

---

## 2. WHAT I BUILT

### 2.1 The defect, read off the code rather than off the finding

`contentTokenOf` classified a lone letter **by the case it was typed in**: a capital was an entity label, a
lowercase letter fell through to the stopword table. That is not a fact about the sentence; it is a fact
about the **typography of the document**, which whoever wrote the corpus chose (`docs/00`:44). It shipped a
false ADMIT in **both** directions and neither is a corner of the other:

| | what the letter is | what the code called it | what it cost |
|---|---|---|---|
| `On A Bench Rig, A Valve Closes.` ⊢ `A Valve Closes.` | ARTICLE | entity label ⇒ content | the article was "material the claim kept", so a **dropped** frame read as a **shortened** one — 26 of the finding's 28 flips, in a sentence that names nothing at all |
| `the alarm is raised by pump b.` ⊢ `… pump a.` | NAME | article ⇒ stopword | the claim's `a` never had to be covered — a substituted-entity fabrication, `class=measured`, cited, in ordinary lower-case prose |

### 2.2 The fix: it stops classifying

**NO NEW LIST, NO NEW POSITION, NO NEW MARK.** The arc reads `24GROUND-P15` (closed a lexicon),
`P16` (closed a position), `P17` (closed a mark), `P19` (closed a tokeniser), `P21` (closed a case). The
obvious fix here — *"a lone letter is a label iff the word before it is a noun"* — needs a preposition list
to answer *"is that a noun?"*, and would have been the next row in that column: `by a manual override` and
`through a bypass line` are already outside `structuralStopwords`, so the very witnesses in `G-CAS-a` would
have needed two new entries and the sixth head would have been red the day someone wrote `beneath a cracked
seal`. **`24GROUND-P21`'s fix property (4) says a builder must not invent the discriminator. I did not
invent one. I removed the need for one.**

> **A lone letter is an entity label or the indefinite article, and nothing available to an air-gapped
> heuristic decides which.** So the two questions it feeds are answered conservatively, each in the direction
> that cannot ship a fabrication.

1. **COVERAGE treats it as a NAME.** `contentTokenOf` returns a lone ASCII letter as content **in any case**.
   If it is a name, a claim that swaps it is a substituted-entity contradiction and coverage refuses it. If
   it is an article, requiring the chunk to carry one too refuses a projection that swapped a determiner — a
   refusal, visible and honest (`docs/01` §7), never an invention.
2. **THE ADJUNCT BOUND treats it as NOT material the claim kept** (`assertedTokens` / `assertedSet`, one
   predicate, both sides of every membership test — `24GROUND-P19`'s law). If it is an article, the claim's
   article says nothing about the adjunct. If it is a name, the noun it labels sits inside the same phrase
   and carries the survival on its own.
3. **THE ANTI-VACUITY GUARD asks what the string ASSERTS**, not how many content tokens it has. §4.

**Neither of (1) and (2) is the fix alone, and that is why they are one change.** Measured, not asserted:
§5 mutant row `1b` restores half (1) alone and reds only `-e`; rows `C` and `D` revert half (2) at one site
each and red only `-c`.

**Two comments corrected in the same file**, both flagged rather than smuggled:

- `dropsScopeAdjunct`'s *"recorded ceiling"* paragraph described a behaviour the code lost at `24GROUND-P17`
  (19,860 firings, 0 from the phrase body). I filed that against myself in `REPORT-24GROUND-P19-builder.md`
  §4 item 2 and `REVIEW-r137` §3.3 row 2 handed it back by name — *"the builder owns its own comments"*. The
  real ceiling is stated in its place.
- **`"a"` is removed from `structuralStopwords`**, where `isLoneLetter` now shadows it. **Proven
  behaviour-neutral by run** (the P19 and P21 probes' full ADMITTED lists are byte-identical across the
  edit), and removed rather than left dead so that narrowing `isLoneLetter` later fails loudly instead of
  that row silently restoring what shipped.

---

## 3. EVERY COMMAND I RAN, AND WHAT IT SAID

```
$ go test -tags gate -count=1 ./gates/grounding-case/            → ok (6/6; RED on 4 arms at fe009932b)
$ bash scripts/zz-p21-sweep.sh                                   → swept 38 package(s); 6 FAIL, all standing
$ diff <before> <after>  × 6 standing FAILs                      → identical but for the elapsed-time line
$ go test -count=1 -v -run 'TestP17Cost|TestP19Cost|TestP21Cost' → §4
$ go test -tags gate -count=1 ./gates/D0/                        → ok  364.077s  (run ALONE)
$ just tripwire                                                  → deterministic subset GREEN, rc 0 (ALONE)
$ sh scripts/citations.sh --check                                → cited=275 resolving=270 violations=0
$ sh scripts/mutants.sh --exam-residue                           → rc 0
$ go build ./... ; go vet ./api/grounding/                       → clean
$ git status --short                                             → empty
```

**The sweep prints its count**, because `REVIEW-r137` §7.3 records a reviewer sweep that measured **one**
package and printed `FAIL`: `zsh` does not word-split an unquoted `$PKGS`, so fifteen paths reached
`go test` as one argument. `scripts/zz-p21-sweep.sh` is a `bash` array and prints `swept 38 package(s)`.
**`gates/D0` is deliberately absent from it** and run alone — sweeping a package that commits mutations
beside 38 others measures those 38 against a tree being rewritten underneath them.

**The six standing FAILs, diffed and not assumed:** `antipattern`, `grounding-support-per-clause`,
`grounding-support-within-sentence` (the three `REPORT-24GROUND-P19-builder.md` §2 records) plus
`provision`, `provision-owns-its-ingestor`, `provision-owns-its-interpreter`. **The last three are not new
reds** — they match `grounding` in prose, not in an import, so they were outside the P19 sweep's frame. All
six are byte-identical before and after.

---

## 4. ⭐ THE FIX BOUGHT A LENIENCY, AND MY OWN PROBE CAUGHT IT — NO GATE DID

**This is the most useful thing in the pass and it is against me.**

Making `a` a content token made the **claim `a`** non-empty. The anti-vacuity guard had been refusing it for
free, because the article was a stopword and the claim tokenised to nothing. With the fix's first draft:

```
Valve A is a relief valve rated to 900 hours.  ⊢  a          false -> TRUE
the alarm is raised by pump a.                 ⊢  a.         false -> TRUE
valve a closes at 300 psi.                     ⊢  a          false -> TRUE
```

**17 rows, in every case form, in the REFUSE → ADMIT direction — the only direction that can ship a
fabrication.** The gate did not see them: `CONTRACT` §5 mutant row `X` below reverts the guard and **all six
arms stay green**. Nothing in `gates/` grades a claim that is one word long.

**I found it because I wrote a probe that prints both directions and diffed two trees.** A probe reporting a
single total would have shown `58767 → 58446` and read like a clean over-refusal cost. The fix is that the
guard is asked what the string **asserts** — the same question the rest of the change asks, with the same
answer.

### 4.1 The rest of the cost, in both directions

**SHIPPED corpus** (`gates/L1.3/fixtures/grounding-corpus`, per sentence AND per paragraph, `ChunkBacksClaim`
run in a worktree pinned to `fe009932b` and in this tree, 1,464 admitted spans diffed):

```
REFUSE -> ADMIT : 0
ADMIT  -> REFUSE: 1     chunk "Bolt B-449 (main housing) torques to 12.7 Nm. … each torque to 15.0 Nm in a
                               star pattern. Over-torquing B-449 past 14 Nm risks cracking the housing boss."
                        span  "Nm in a"
```

**And that zero is still worth little, for the reason two rounds have now recorded**: the shipped corpus
holds no title-cased line and no standalone capital, so it cannot produce a witness of the construct
(`gates/grounding-case/CONTRACT.md` §6, `gates/grounding-determiner` §6, `REVIEW-r136` §7 item 4). *A census
that cannot produce a witness is not evidence, however honest its zero.*

**Constructed corpus × three case forms** (`zz_p21_case_cost_probe_test.go`, 806 sentences × 3 forms,
112,632 projections):

```
ADMIT  -> REFUSE: 555
REFUSE -> ADMIT : 144   — every one of them Title or UPPER; ZERO in lower case
```

**And the 144 are the differential closing, not a new leniency — measured, not argued.** Reduced to their 60
distinct (chunk, span) pairs and lower-cased, **60 of 60 were ALREADY ADMITTED at `fe009932b` in lower
case.** They are rows like `Valve A Closes Under A Sustained Overpressure Condition.` ⊢ `Sustained
Overpressure Condition.` — the claim taking the adjunct and dropping the main clause, which the product
admitted in lower case before this pass and refused in title case only because the article was counted as a
label. **The fix makes them agree at the verdict the product already gave.** That the veto admits a bare
noun phrase at all is a standing ceiling and HOLE 4 below.

### 4.2 🚨 THE P17 COST PROBE'S "BEFORE" ARM IS NOT INDEPENDENT OF `contentTokenOf`

`zz_p17_punctuation_cost_probe_test.go`'s header says *"the fixture below records the verdict each span got
BEFORE the fix"*. **It does not.** `chunkBacksClaimBeforeP17` → `sentenceBacksClaimBeforeP17` calls
`contentTokens` — the function this pass changed — so its baseline moved with my fix, and its reported delta
shrank (`NEWLY REFUSED` 17 → 15 per paragraph) while the true refusal count **rose**. Chasing those two rows
cost me a pass: `a QX-1187` and `pump has a` are REFUSED before **and** after (traced through
`sentenceBacksClaim` per sentence, both trees), and they left the probe's list only because its *reference*
moved.

**This is `PROMPT-BUILD` §6's rule about my own instrument** — the probe is not a gate, so nothing catches
it, and the next builder to change the tokeniser will read a delta that under-reports. **The true delta has
to be taken by running `ChunkBacksClaim` in two trees and diffing**, which is what §4.1's shipped-corpus
figures are. I have not edited the P17 probe: it is a different unit's instrument and its assertion (`NEWLY
ADMITTED must be ZERO`) is still sound for the question it was built for.

---

## 5. ⭐ THE OWED MUTANTS, MEASURED IN ADVANCE — AND FOUR OF `CONTRACT` §5's SIX PREDICTIONS DO NOT HOLD

*`REVIEW-r125`: a prediction about a gate's reach is worth nothing until it is run. `REVIEW-r134`: measure
each mutant's discrimination, never predict it. `REVIEW-r137` §7.2: run every row you are about to call a
control.*

**Ten mutations, hand-run in a worktree pinned to `dddcb8fb2`, each verified to LAND (`git diff` non-empty)
and to BUILD before its arms were read.** Discarded results are labelled as such; none were.

| | the mutation | `-a` | `-b` | `-c` | `-d` | `-e` | `-f` |
|---|---|---|---|---|---|---|---|
| — | **UNMUTATED** | green | green | green | green | green | green |
| **E** | **FULL REVERT of every line this fix touched** | **RED** | **RED** | **RED** | green | **RED** | green |
| 1a | the case-keyed branch restored, alone | green | green | green | green | green | green |
| 1b | the case-keyed branch **and** `"a"` back in `structuralStopwords` | green | green | green | green | **RED** | green |
| 1c | `"a"` back in `structuralStopwords`, alone | green | green | green | green | green | green |
| 2a | `dropsFrontedAdjunct` reverted (fronted site not fixed) | green | green | **RED** | green | green | green |
| 2b | `dropsScopeAdjunct` reverted (bound not fixed) | green | green | **RED** | green | green | green |
| C | 2a **+** `"a"` a stopword again | green | green | **RED** | green | green | green |
| D | 2b **+** `"a"` a stopword again | green | green | **RED** | green | green | green |
| 3 | levelling DOWN — both adjunct conditions deleted | green | green | **RED** | green | green | green |
| 4 | levelling UP — refuse anything typed with a capital | green | green | green | **RED** | green | green |
| 5 | **no lone letter names anything** (the third degenerate) | green | green | green | green | **RED** | green |
| 6 | keyed to the label — `a` is always an article, other letters names | green | green | green | green | **RED** | green |
| A | `assertedTokens` keeps every lone letter | green | green | green | **RED** | green | green |
| X | **the anti-vacuity guard reverted** (§4's leniency) | green | green | green | green | green | green |

**READ ROW E FIRST. It is `CONTRACT` §5 mutant 1's exact predicted signature** — `-a`, `-b`, `-c` and `-e`
RED with `-d` and `-f` GREEN — **and `-f`'s green while four arms are red is the whole of `-f`'s
certification** (`CONTRACT` §5 mutant 1's own words). So the unit IS certifiable and the reviewer has the
edit.

**NOW READ EVERY OTHER ROW. Nine mutations, and not one reds `G-CAS-a` or `G-CAS-b`.**

**WHY, AND IT IS A PROPERTY OF THE FIX RATHER THAN OF THE ARMS.** `-a` and `-b` grade AGREEMENT across the
three case forms. After this fix, case-blindness is a property of the **tokeniser**: `contentTokenOf` returns
the same token for `a` and `A`, and `assertedTokens` drops both. So a *partial* defect can no longer make one
case form disagree with another — it makes all three agree at the **wrong** verdict, which `-c`, `-d` and
`-e` catch. Disagreement needs the classifier itself back, and the classifier now has **two halves**
(the `isLoneLetter` branch AND the absence of `"a"` from `structuralStopwords`) — rows 1a and 1c show either
half alone is a no-op, and row 1b shows both halves together still only reach coverage, because the adjunct
sites no longer consult the letter at all.

**FOUR OF `CONTRACT` §5'S SIX PREDICTIONS ARE FALSIFIED AGAINST THIS FIX, AND THE ARGUMENT IS THE TABLE:**

| §5 | predicted | measured |
|---|---|---|
| 1 | `-a -b -c -e` RED, `-d -f` green | **HOLDS — as row E**, i.e. only if "the shipped defect reproduced" means every line this fix touched. Row 1b, the natural single-branch reading, reds `-e` alone |
| 2 | *"the fronted site closed and the bound not ⇒ `-b` RED with `-a` GREEN"* | **FALSE.** Rows 2a/2b/C/D: **`-c` RED, `-a` and `-b` GREEN**, in both directions. Conditions (5) and (6) both reach the fronted site (a fronted adjunct headed by `under` is found by (6) at offset 0), so a one-site revert is caught by the other and the residue is a levelling-down |
| 3 | levelling down ⇒ `-c` RED with `-a -b` GREEN | **HOLDS** (row 3) — but it is **indistinguishable from mutant 2**, which produces the same column. Mutants 2 and 3 cannot be told apart by these six arms |
| 4 | levelling up ⇒ `-d` RED | **HOLDS** (row 4), and cleanly: `-d` alone |
| 5 | no lone letter names anything ⇒ `-e` RED with all five others GREEN | **HOLDS EXACTLY** (row 5). The reviewer measured this one in advance and it survives the fix |
| 6 | keyed to the entity label ⇒ **`-a` RED** on `on-a-bench-rig`, labelled templates green | **FALSE.** Row 6 reds **`-e` and nothing else**. `on-a-bench-rig` still AGREES across the three forms, because `a`-is-always-an-article is itself case-blind |

**AND ROW X IS THE ONE THE UNIT CANNOT SEE AT ALL.** Reverting the anti-vacuity guard restores §4's
leniency — `Valve A is a relief valve rated to 900 hours.` ⊢ `a` ADMITTED — and **every arm stays green.**
I fixed it because a probe found it, not because the gate asked. **That is a hole in the unit, stated by a
run, and it is HOLE 3.**

**I have not written any of these into `gates/grounding-case/mutants/`.** A mutant is the reviewer's to
record at acceptance (`PROMPT-BUILD` §3, §4); the table above is evidence for that pass, not a substitute
for it. The exact `perl` edits are reproducible from this file and were run at `dddcb8fb2`.

---

## 6. WHAT I THINK IS WRONG IN THE FROZEN FILES, WITH THE ARGUMENT

**None of it is acted on. `gates/` decides done and I do not write it.**

1. **`CONTRACT` §5 mutants 2, 3 and 6 are not separable against a case-blind tokeniser** — §5 above, by run.
   Not a defect in the arms: it is the reviewer's own law that a discrimination is a hypothesis until
   measured, and this is the measurement, taken before the acceptance pass rather than during it. §5 was
   authored against a fix whose two consumers would each decide the letter's reading; a fix where **neither**
   does collapses three of its rows into one column. **The separable set I measured is {E, 3, 4, 5} — four
   mutants covering `-a -b -c -e`, `-c`, `-d`, `-e` respectively**, and row A (`-d` alone, by a route
   different from row 4's) if a second `-d` witness is wanted.
2. **`G-CAS-a` and `-b` are certified only by the FULL revert**, so their green is bought by exactly one
   mutant in my ten. That is weaker than `G-DET`'s position at acceptance (`REVIEW-r137` §2.1, where four
   mutants between them touched five arms) and the reviewer should know it before writing four and finding
   two columns empty.
3. **`CONTRACT` §1's second table is right and the finding's fix property (4) is wrong about where the
   degenerate is caught** — already recorded by `REVIEW-r137` §6, and row 5 above reproduces it from the
   other side: with the fix in place, `-e` is still the **only** arm that reds when a lone letter names
   nothing. The arm earns its place.
4. **`CONTRACT` §6 offers the operator one arm to park (`G-CAS-e`).** I built it. Recorded here so the choice
   is visible rather than assumed: parking it would leave `the alarm is raised by pump b.` ⊢ `… pump a.`
   ADMITTED, and row X shows nothing else in the tree grades that direction.

---

## HOLES

**Everything the docs and the contract did not answer.**

1. **⭐ THE VETO ADMITS A BARE NOUN PHRASE, AND THIS PASS MADE THAT AGREE ACROSS ALL THREE CASE FORMS.**
   60 distinct (chunk, span) pairs went REFUSE → ADMIT in Title and UPPER (§4.1), every one of them already
   ADMITTED in lower case at `fe009932b`. They are the claim taking the **adjunct** and dropping the **main
   clause**: `Valve A Closes Under A Sustained Overpressure Condition.` ⊢ `Sustained Overpressure
   Condition.` **Nothing in `sentenceBacksClaim` asks whether the claim is a PROPOSITION** — conditions (1)
   to (6) all ask what was dropped, none asks what is left. `docs/00`:47 is about a *measured, cited
   fabrication*, and a noun phrase asserts nothing to be false; but the anti-vacuity guard exists precisely
   because a claim that asserts nothing must not be laundered, and it currently only catches the empty case.
   **I did not widen it**: "is this a proposition" is a grammar question and inventing an answer is what
   `24GROUND-P21` fix property (4) forbids. **This is the same shape as the finding I was given, one axis
   over, and I am deliberately minting no id** (`REPORT-24GROUND-P19-builder.md` §4's rule, and
   `REVIEW-r133`'s accident is what happens when a builder allocates one).
2. **🚨 THE P17 COST PROBE'S BASELINE SHARES THE TOKENISER IT IS SUPPOSED TO BE A BASELINE FOR.** §4.2, by
   run. Its header claims a recorded fixture and it recomputes through `contentTokens`. It is a probe and not
   a gate, so nothing catches it, and it under-reported this pass's delta by 2 rows in the direction that
   looks safe. **Not repaired here** — it belongs to `24GROUND-P17`'s unit and a builder editing another
   unit's instrument mid-pass is how a green arrives that nobody measured.
3. **`G-CAS` CANNOT SEE THE LENIENCY THIS FIX BOUGHT AND THEN REMOVED.** Row X: the anti-vacuity guard
   reverted, all six arms green. The unit grades what a claim DROPS and never what it CONTAINS, so a claim
   one word long passes every arm. Related to HOLE 1 and probably the same row.
4. **NO LIVE MODEL DRAW AND NO END-TO-END `/v1/ask` IN THIS PASS.** `CONTRACT` §6 rules it out of scope
   (`gates/grounding-veto-coverage`'s `G-VCV` owns the veto's reach to the served wire, accepted r124), and
   `24GROUND-P21` itself drove `AssembleAnswer` → `keptCitations` → `backing.backs` rather than the wire.
   **So this pass's evidence stops at the exported veto, exactly as the previous three did.** The finding
   also records *"no injection probe against this veto for a third consecutive pass"* — this is the fourth.
5. **NON-ASCII CASE IS STILL UNMEASURED, AND I NARROWED THE BRANCH DELIBERATELY.** `isLoneLetter` is ASCII —
   `len(s) == 1` is a byte test and the case comparison is byte-wise. A Turkish dotless `ı`, a Greek capital,
   a full-width Latin `Ａ`: none is exercised. Widening to `unicode.IsLetter` would silently claim ground
   nobody has run, so the narrowing is written into the function's comment rather than left implicit.
   `CONTRACT` §6 keeps it out with a revival condition and I have honoured that.
6. **THE SHIPPED CORPUS STILL CANNOT PRODUCE A WITNESS — THIS IS THE THIRD ROUND.**
   `gates/L1.3/fixtures/grounding-corpus` holds zero title-cased lines and zero standalone capitals, so the
   arc's monotonicity differential and the P17 probe are both instruments that cannot fail for the right
   reason. `REVIEW-r137` §8.2 has it at the top of the r138 queue. **Every "0 REFUSE → ADMIT" in §4.1 is
   worth exactly what that fixture is worth**, which is why §4.1 also reports a constructed corpus that
   *can* produce one, and why I said so before the number rather than after it.
7. **`gates/antipattern` FAILS AT 14 ENTRIES, TWO OF THEM IN `api/grounding`.** Unchanged, byte for byte,
   before and after. Not this unit's business and not touched — named rather than stepped over, as in the
   previous two passes.
8. **`gates/provision`, `-owns-its-ingestor` and `-owns-its-interpreter` FAIL at `fe009932b` and at
   `dddcb8fb2`, identically.** They match `grounding` in prose, not in an import, so the previous round's
   sweep did not frame them and they are **not** new reds. Recorded because a standing-FAIL list that grows
   between rounds without anybody noticing is how a red stops meaning anything — the same shape
   `REVIEW-r137` §8.3 records for `24GROUND-P20`'s subject.
9. **`just tripwire` was GREEN on its first run this pass, with nothing else running.** That is a third data
   point for `REPORT-24GROUND-P19-builder.md` HOLE 3 and `REVIEW-r137` §3.3 row 3: both green runs were
   solitary, the one red run was under load. **I ran `gates/D0` and `just tripwire` alone deliberately**, so
   this pass is evidence about the constraint and not about the flake. Still OPERATOR lane; still nothing in
   the tree says these checks assume they are the only thing running.
10. **NO NEW SURFACE, SO NO `/v1/status` ROW.** `CONTRACT` §2 freezes that this unit buys no interface, and
    the fix adds no exported name. `PROMPT-BUILD` §3's *"`/v1/status` says `exercised`"* has nothing to bind
    to here, and I have not invented a seam so that it would.

---

## 7. WHAT I GOT WRONG IN THIS PASS, NAMED

1. **I shipped the anti-vacuity leniency in the first draft and only the probe caught it.** I reasoned about
   coverage, bigrams, both adjunct conditions and the floor by hand, row by row, before writing a line — and
   the guard four lines above all of them never entered the analysis, because I was thinking about which
   tokens *match* and not about which strings *assert*. **It was in the REFUSE → ADMIT direction.** The
   reason it was caught is that the probe prints both directions and I diffed two trees instead of reading a
   total.
2. **I spent a measurement chasing two rows that never moved.** `a QX-1187` and `pump has a` left the P17
   probe's `NEWLY REFUSED` list and I read that as my change admitting them. It was the probe's *baseline*
   moving (§4.2). The lesson is the tree's own and I had to relearn it: **an instrument that shares code with
   the thing it measures is not a baseline** — I should have read `chunkBacksClaimBeforeP17` before trusting
   its delta, and it took a per-sentence trace in two trees to find out.
3. **My first mutant-1 was a no-op and I nearly recorded its green.** Restoring the case-keyed branch alone
   left all six arms green, which reads exactly like "the gate cannot see the shipped defect". It is
   `REVIEW-r131`'s law in a new costume: the classifier's second half had moved into the *absence* of a row
   from a table, so an anchor-faithful mutation reproduced nothing. **Rows 1a/1b/1c exist because I checked
   instead of reporting the first result.**
