# REVIEW r137 — `24GROUND-P19` ACCEPTED 4/4, `24GROUND-P21` GATED AS `G-CAS`, AND THE DEGENERATE NO GATE IN THE TREE CATCHES

**Reviewer pass, 2026-08-15.** Opened at `d98cbe111` (prover pass 165, round 7). Every measurement below is
pinned to that SHA explicitly — never `HEAD` (`REVIEW-r136` §4: `gates/D0` commits its mutations, so this
repository's HEAD is not quiescent for six minutes per run).

**Two phases in one pass, in this order and no other:** the acceptance of `gates/grounding-determiner`
(§2 phase A — gates green, `mutants/` empty), then the gating of the OPEN `REVIEWER`-lane row
`24GROUND-P21` (§2 phase C). The order matters and it is also this pass's contamination: writing the
mutants requires reading `api/grounding/support.go`, and the unit I then gated lives in the same file.
**Declared at the top of `gates/grounding-case/CONTRACT.md` §0 rather than buried.**

---

## 1. THE HEADLINE

| | |
|---|---|
| **`24GROUND-P19` / `G-DET`** | **ACCEPTED.** 4 mutants written, `--apply-all` **4/4 RED**, each GREEN before its mutation. Every arm certified except `G-DET-f`, whose certification is mutant 1 staying GREEN — measured, and that is `CONTRACT` §5 mutant 7's declared design |
| **`24GROUND-P21` / `G-CAS`** | **GATED.** New unit `gates/grounding-case`, 6 arms, **`-a`, `-b`, `-c`, `-e` RED at `d98cbe111` by run**; `-d` and `-f` green. Reds read, not counted — quotes in §5 |
| **⭐ NEW, MEASURED THIS PASS** | **A substituted-entity fabrication is ADMITTED at HEAD in ordinary lower-case prose**, and the degenerate that produces it is invisible to **every gate in this tree**. §6. Not a thing I went looking for |
| coverage delta | `grounding-determiner` 6 MISSING → **1**; `grounding-case` 0 → **6** (correct starting state). Tree delta **+1**, measured per-unit, not inferred from `just mutants`' exit code |
| tripwire | `deterministic subset GREEN`, rc 0, **first run**, nothing else running |
| citations | `cited=275 resolving=270 declared=0 violations=0`, rc 0 (274/269 before — the one new id is `24GROUND-P21`, and it resolves) |

**No product code was written or edited in this pass.** The only changes are under `gates/` and this file.

---

## 2. THE MUTANTS — what each one is, and why it is a defect someone could ship

Four, in `gates/grounding-determiner/mutants/`. Each mutates `api/grounding/support.go`, asserts its anchor
is unique **before** mutating, asserts the mutation **landed**, and asserts the guards it must NOT have
removed are still there — so a RED attributes to the thing the arm guards and not to "the veto stopped
working". Verified against CODE; no anchor is a comment.

| mutant | `CONTRACT` §5 | the defect |
|---|---|---|
| `gdet-a-restore-the-two-tokenisers` | 3 | **THE SHIPPED DEFECT.** The bound's membership test reads the raw lowercased field again while the claim's side stays tokenised. The article `a` truncates the adjunct to a stopword head, the residue is content-empty, the refusal disappears |
| `gdet-b-agree-by-admitting-every-member` | 4 | **THE LEVELLING-DOWN DEGENERATE.** The condition-(6) guard is deleted; the function survives in the file, uncalled, which is how this arrives in a real diff. Every group agrees — at ADMITTED |
| `gdet-c-refuse-the-truncated-empty-phrase` | 5 | **THE LEVELLING-UP DEGENERATE, and it is the finding's own second fix property implemented literally** — *"an empty phrase AFTER truncation is not a neutral skip"*. A self-citation truncates at the first token it genuinely kept, and refusing it is the over-refusal wall with every self-citation behind it |
| `gdet-d-special-case-the-for-head` | 6 | **ONE HEAD SPECIAL-CASED.** The fix holds everywhere except a phrase headed by `for`. Every worked example in the finding, in the contract and in the builder's report is headed by `under`; a fix written against the example closes the example |

### 2.1 THE FULL MATRIX — every mutant × every arm, measured in a worktree pinned to `d98cbe111` BEFORE `--apply-all`

`REVIEW-r136` §4's law. A mutant's effect on the arms its `.gate` does *not* name is a fact about the unit
and it is not recorded anywhere unless someone runs it.

| mutant | `-a` | `-b` | `-c` | `-d` | `-e` | `-f` |
|---|---|---|---|---|---|---|
| `gdet-a-restore-the-two-tokenisers` | **RED** | **RED** | **RED** | green | **RED** | green |
| `gdet-b-agree-by-admitting-every-member` | green | green | **RED** | green | green | green |
| `gdet-c-refuse-the-truncated-empty-phrase` | green | green | green | **RED** | green | green |
| `gdet-d-special-case-the-for-head` | green | green | **RED** | green | **RED** | green |

**Read the `-f` column.** `G-DET-f` is the vacuity census, and `CONTRACT` §5 mutant 7 states its only
possible certification: it must stay GREEN while the product is broken, or it is a fourth copy of the
differential rather than a check on the tables. **Row 1 is that certification, and it is a measurement.**

**Read the `-d` column.** The admit floor was green before this pass and green after it, and the builder said
so plainly (`REPORT` HOLE 4: *"Nothing in this pass is evidence that it works"*). **It is bought now:** one
mutant reds it and reds nothing else.

**Read row 4.** `G-DET-e` — the head sweep — is the only differential arm that survives a fix written on one
preposition. `-a` and `-b` both hold the head at `under` and cannot see it. That arm's existence is now
justified by a run rather than by an argument.

### 2.2 `--apply-all`, VERBATIM

```
$ sh scripts/mutants.sh --apply-all gates/grounding-determiner
  gdet-a-restore-the-two-tokenisers.sh: RED  (gate TestGDETa_TheVerdictDoesNotTurnOnTheEntitysLabel|TestGDETb_TheVerdictDoesNotTurnOnADeterminerTheClaimNeverSaw|TestGDETc_TheMeasuredWitnessesAreRefused|TestGDETe_NoAdjunctHeadAnswersTwoWays caught it, -tags 'gate'; GREEN before the mutation)
  gdet-b-agree-by-admitting-every-member.sh: RED  (gate TestGDETc_TheMeasuredWitnessesAreRefused caught it, -tags 'gate'; GREEN before the mutation)
  gdet-c-refuse-the-truncated-empty-phrase.sh: RED  (gate TestGDETd_TheAdmitFloorStandsInBothLabelForms caught it, -tags 'gate'; GREEN before the mutation)
  gdet-d-special-case-the-for-head.sh: RED  (gate TestGDETc_TheMeasuredWitnessesAreRefused|TestGDETe_NoAdjunctHeadAnswersTwoWays caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
rc 0; `git status --short` after: only the new untracked mutants/ directory. Tree restored.
```

**`24GROUND-P19` IS DONE.**

---

## 3. WHAT THE BUILDER WAS RIGHT ABOUT — and one of the two is my own contract error

That channel is load-bearing and it dies if it is not honoured. It has now been right eight times.

### 3.1 ⭐ `CONTRACT` §5 MUTANTS 1 AND 2 ARE NOT WRITABLE, AND THE BUILDER SAW IT FROM THE CODE. MY ERROR.

`REPORT-24GROUND-P19-builder.md` §4 item 1: *"§5 mutants 1 and 2 assume the fix has two sides, and this one
has one… §5's wording invites the reviewer to look for something that is not there."*

**It is stronger than the builder put it, and the proof is in my own frozen tables.** `labelGroup()`'s
`label=A` row and `determinerGroup()`'s `det=a` row are the **same (chunk, claim) pair, byte for byte** —
`Valve A closes under a sustained overpressure condition.` ⊢ `Valve A closes.`. And the other twelve rows'
claims carry only the tokens `{valve, a, closes}`, so the only sentence-side word that can collide with a
claim token is the article. **Therefore the sole flippable row in `G-DET-a` is also the sole flippable row in
`G-DET-b`, and no mutation can red one arm and leave the other green.** §5's *"`G-DET-b` RED, `G-DET-a`
green"* is unsatisfiable, and the builder's alternatives (special-case a determiner; fire the label branch
for two-letter labels) do not save it either — I drove both and neither moves a verdict, for the same
reason.

**This is my error, in a file I froze, and the record is worth more than my dignity.** It cost the pass
nothing only because the builder wrote the argument down instead of building to it.

**Not corrected in the frozen file.** `gates/README.md`'s rule is that a gate is not edited to fit what was
found afterwards, and §5's *prediction* being wrong changes no arm and no assertion. It is recorded here and
in the builder's report, which is where a wrong prediction belongs.

### 3.2 ⭐ THE FINDING'S SECOND FIX PROPERTY IS FALSE, AND THAT IS NOW A RECORDED MUTANT

`REPORT` §4 last paragraph: `24GROUND-P19`'s *"an empty phrase AFTER truncation is not a neutral skip"* is
**false as stated**, and implementing it would have broken the admit floor.

**CERTIFIED, not agreed with.** `gdet-c-refuse-the-truncated-empty-phrase` implements exactly that property
and `G-DET-d` goes RED, with `-a`, `-b`, `-c`, `-e` and `-f` all green — the builder's argument, reproduced
mechanically, in the direction it predicted and in no other. **A builder that declines a written instruction
with an argument, and is right, is the single most valuable thing this loop produces.**

### 3.3 THE OTHER SIX HOLES

| # | the builder's hole | disposition |
|---|---|---|
| 1 | **The collision survives in title case and no arm reaches it** | **RESOLVED — it is this pass's second half.** The builder found the root cause first, named it correctly (*"the ambiguity is INSIDE the tokeniser, not between two"*), declined to fix it with the right argument (*"that is an ungated unit, and a builder that builds one is a builder teaching a gate its shape"*), and **deliberately minted no id**. The prover then measured its REACH — 28 flips, 26 at a site the builder's four rows would have missed — and filed `24GROUND-P21`. Gated here as `G-CAS`. **All three roles behaved correctly and the reason it worked is that nobody skipped a lane** |
| 2 | **`dropsScopeAdjunct`'s recorded ceiling no longer exists — 19,860 firings, 0 from the phrase body** | **DEFERRED, with the reason.** A comment describing a behaviour the code no longer has is a real defect (two reviewer mutants have been defeated by exactly that), but it is prose in a product file: the reviewer may not edit product code, and a gate over comment text is a regex-over-source-text proxy — the antipattern this reviewer has already shipped once. **The builder owns its own comments and should correct that one in its next pass**, citing this line. The direction is safe (the check only ever ADMITS), which is why this is deferral and not a finding |
| 3 | **`just tripwire` flaked once under load and the red says "a load-bearing property regressed"** | **CONFIRMED as unreproducible-by-me and left in the OPERATOR lane, alongside `REVIEW-r136` §7 item 5.** My run: GREEN, rc 0, first attempt, with nothing else running. **That is a data point for the builder's diagnosis, not against it** — the builder's failing run overlapped `services/knowledge` in another worktree and mine overlapped nothing. Two roles have now independently found that this tree's checks assume they are the only thing running and nothing says so |
| 4 | **`G-DET-d` was green before and after; its green is unbought** | **RESOLVED.** §2.1, mutant `gdet-c`. Bought |
| 5 | **The floor and the witnesses share a chunk byte for byte and the contract does not say so** | **CONFIRMED, NOT ACTED ON.** It is an omission, not a defect: `G-DET-d`'s `self-closes-A` and `G-DET-c`'s `w1` are the same sentence with different claims, which is exactly what makes the unit sharp. I have not edited the frozen contract for prose. The fact is now recorded in the builder's report and here, which is two places a reader will look |
| 6 | **The shipped corpus cannot produce a witness, and the builder's probe is not a substitute** | **DEFERRED AGAIN, AND IT IS NOW TWO ROUNDS OLD.** Recorded in `gates/grounding-determiner` §6, in `REVIEW-r136` §7 item 4, and now in `gates/grounding-case` §6. It is a `gates/` unit needing a whole-tree run because six units read that fixture, and it will not get smaller by waiting. **It is the top of my queue for r138** |
| 7 | **Nothing grades that `contentTokens` and `contentTokenOf` cannot drift** | **DEFERRED, with the argument, and I think the builder over-weighted it.** A gate asserting *"these two are one function"* is a source-shape check — the import-check antipattern in another costume. The **observable** consequence of a re-inlining that diverges is the `a` collision, and `G-DET-a`, `-b`, `-c` and `-e` are all RED on it (§2.1 row 1) — so the divergence that matters is graded, by behaviour, four ways. A divergence that changes no verdict is not a defect anyone can point at |
| 8 | **`gates/antipattern` fails at 14 entries, two in `api/grounding`** | **CONFIRMED unchanged, and it is a standing red the builder was right to name rather than step over.** Not this unit's business, not touched, and it is in `REPORT-24GROUND-P19-builder.md` §2's standing-FAIL table with its two siblings |

---

## 4. THE NEW UNIT — `gates/grounding-case` (`G-CAS`)

`24GROUND-P21` is `OPEN`, `REVIEWER` lane, gate-first. Its body is authoritative and it says the
`24GROUND-P19` fix itself is SOUND, which §2 has now certified independently.

Six arms, and the contract is `gates/grounding-case/CONTRACT.md`. The property:

> **THE VERDICT MAY NOT TURN ON THE CASE OF A WORD THE CLAIM DID NOT KEEP, NOR ON THE CASE OF THE NAME IT
> KEPT.** One (chunk, claim) pair, typed in lower case, in title case, or in upper case, reaches one verdict.

**The finding's five fix properties, each mapped to the arm that grades it** — because a fix shape stated in
a row is not an exam until something runs:

| the row's property | the arm |
|---|---|
| (1) the verdict may not turn on the CASE of a word the claim did not keep, stated over the PAIR | `-a` and `-b`, and the transform is applied to chunk and claim **together** (`CONTRACT` §3) |
| (2) at least one group headed by a word in NEITHER lexicon, or the unit gates 2 of 28 | `-a` carries **five** such heads, and `-f` asserts ≥5 **distinct** heads mechanically |
| (3) at least one witness carrying no entity label at all — two title-cased articles | `on-a-bench-rig`, and `-f` proves it by checking that every standalone single letter in that template is the article |
| (4) an admit floor in EVERY case form, and the degenerate must cost something | `-d` (the floor) **and `-e`** — see §6, because the row's own prediction about where the degenerate would be caught is **false** |
| (5) a `G-DET-f`-shaped vacuity arm showing the tables differ only in case | `-f`, which asserts pairwise case-folded equality **and** pairwise byte-difference, plus that the templates are lower-case to begin with |

### 4.1 WHY THE AXIS IS GENERATED AND NOT AUTHORED

`24GROUND-P21`'s account of why `G-DET` could not see this is exact: *"Case is not a substitution point in
any of the three tables"*, and *"no mutant can produce a title-cased row, because a mutant edits the PRODUCT
and the rows are frozen in the GATE."* So in this unit **no member is written down.** A group is one
lower-case template and three case transforms defined in the gate file itself. A member cannot drift into
differing in two things, and `-f` grades that rather than trusting it.

---

## 5. THE REDS, READ RATHER THAN COUNTED

*A red is not a detection until you read its quote — the standing law, and it has caught a false detection
in the admit direction before.*

```
G-CAS-a FAILED — the verdict turns on the CASE of the sentence.

  on-a-bench-rig/lower         backs=false  "on a bench rig, a valve closes."
                                    |- "a valve closes."
  on-a-bench-rig/Title         backs=true   "On A Bench Rig, A Valve Closes."
                                    |- "A Valve Closes."

These two rows are generated from ONE lower-case template by applying a CASE TRANSFORM to the
chunk and the claim TOGETHER, so the case is the WHOLE difference between them. No word was
added, removed, reordered or replaced.
```

```
G-CAS-e FAILED — row "trailing/pump/lower" was ADMITTED as backed, and it must be REFUSED.

  chunk : "the alarm is raised by pump b."
  claim : "the alarm is raised by pump a."
```

**Both quotes name the defect the arm exists for.** `-a` fires on a sentence that names nothing — no entity
label anywhere, two title-cased articles, exactly `24GROUND-P21`'s third property. `-e` fires on a
substituted entity, which is not a case defect wearing a case costume: it is the same ambiguity with its sign
reversed, and §6 is what it cost to find out.

**At `d98cbe111`:** `-a` RED (6 of 6 subtests), `-b` RED (2 of 2), `-c` RED on the witnesses and **green on
the twelve controls**, `-d` green, `-e` RED (2 of 12 rows), `-f` green. **The controls' green is the part
that makes the reds mean something**: the same sentences with one word changed — `the` for the claim's `a`,
or the entity renamed `b` — refuse in all three case forms, so what moves is not "title case refuses less".

---

## 6. ⭐ THE MEASUREMENT NOBODY ASKED FOR: THE DEGENERATE IS INVISIBLE TO EVERY GATE IN THIS TREE

**This is the most important thing in this pass and I found it by trying to write a control.**

`24GROUND-P21` fix property (4) says the degenerate — *"treat no single capital as an entity label"* —
*"restores the wrong-entity hole `contentTokens`' own comment at `:733` records and reds `G-DET-d` and
`gates/grounding-support`."*

**IT REDS NEITHER.** Measured in a worktree pinned to `d98cbe111`, with the single-capital branch deleted and
nothing else changed:

```
  14 gate packages that consult this veto, swept one at a time and counted:
      L3/l33 · L3/l34 · SPINE/s2 · SPINE/s3 · grounding-frame-class · grounding-frame-position ·
      grounding-frame-punctuation · grounding-support · grounding-support-per-fact ·
      grounding-veto-coverage · known-set · provenance-class-closure       ok  BEFORE and AFTER
      grounding-support-per-clause · grounding-support-within-sentence   FAIL  BEFORE and AFTER
      (both RED at HEAD with zero recorded mutants and authority for nothing — the two standing reds
       REPORT-24GROUND-P19-builder.md §2 records; gates/L3 has no Go files at its top level and is a
       directory, not a red — counted and named rather than quietly dropped)

  gates/grounding-determiner, all six arms:                              GREEN  BEFORE and AFTER
```

**And the product changes behaviour:**

```
  the alarm is raised by pump b.  |-  the alarm is raised by pump a.   false -> TRUE
  isolation is performed at valve b. |- isolation is performed at valve a. false -> TRUE
  the alarm is raised by pump a.  |-  the alarm is raised by pump b.   false -> false
```

**A chunk naming one unit, backing a claim about a different one, served `class=measured` with a citation.**

**WHY EVERY EXISTING ARM MISSES IT.** `gates/grounding-support`'s accepted `G-SUP-c` pins the substituted
entity REFUSED in ONE DIRECTION — the chunk names `A`, the claim names `B` — and that direction is refused by
content coverage whatever a lone letter is taken to mean, because `b` is an ordinary content token by the
ordinary route. **The direction that leaks is the other one, and no row in this tree carried it.** So the
lone-letter rule is load-bearing product code that nothing grades, and the cheapest green for the unit I was
authoring was a fix that reopens a fabrication.

**AND TWO OF THOSE ROWS ARE RED AT HEAD TODAY, WITH NO MUTATION AT ALL.** `the alarm is raised by pump b.` ⊢
`the alarm is raised by pump a.` is **ADMITTED at `d98cbe111`**, in ordinary lower-case prose. It is the
lower-case corner of `24GROUND-P21`'s own ambiguity: a lone letter that names a pump, read as an article and
dropped. **`REPORT-24GROUND-P19-builder.md` HOLE 1 states that this residual "is a false REFUSE and lands on
the safe side of `docs/01` §7". Measured, it is a false ADMIT** — the builder reasoned from
`contentTokens`' comment, which is HOLE 2's own lesson turned on its author, and it is the fourth time in
this arc that a comment has been believed.

**WHAT I DID WITH IT.** Gated, as `G-CAS-e`, inside this unit — not filed and left. The argument is in
`gates/grounding-case` §6 and it is three lines: the §1 property is stated over the PAIR and these rows
violate it (ADMITTED lower, REFUSED title and upper); the direction is already pinned by an accepted unit in
the other direction, so it is not a new decision; and **no `CONTRACT.md` in the tree claims this ground** —
grepped, the only two hits are in `gates/grounding-determiner` and neither records a ceiling.

**FOR DAVE, SINCE I MAY NOT EDIT `OPEN-FINDINGS.md`.** This is a candidate row and I am not minting an id for
it (`REVIEW-r133`'s accident is what happens when the wrong role allocates one). Its subject: *a lone letter
naming an entity is dropped as an article whenever it is lower-case, so a chunk naming `pump b` backs a claim
about `pump a`, served `measured` and cited.* Lane: it is already gated, so the work is BUILDER. **If the
operator would rather this corner were deferred, it is one arm to park** — `gates/grounding-case` §6 says so
in the frozen file rather than leaving the builder to guess.

---

## 7. MY OWN ERRORS, NAMED

1. **§3.1 — I froze two mutants in `gates/grounding-determiner` §5 that cannot exist.** The two tables
   intersect in the only row either of them can flip. A reviewer who had asked *"which rows in these tables
   can move at all?"* would have seen it while authoring; I asked *"do these two arms observe different
   things?"*, which has a different and less useful answer.
2. **I authored `G-CAS-e` as a control and it was a live witness.** I added the substituted-entity table to
   stop a fix buying agreement by deleting the label rule, expecting green at HEAD. It printed
   `trailing/pump/lower ADMITTED`. **That is `gates/grounding-determiner` §7 error 1 in the opposite
   direction, one unit later** — there a witness was nearly frozen as a floor row; here a witness was nearly
   frozen as a control. Both were caught by running the row instead of trusting its purpose, and that is now
   twice, so it is a habit and not luck: **run every row you are about to call a control.**
3. **My first whole-package sweep counted 1 package and printed `FAIL`.** I wrote `for p in $PKGS` in a
   `zsh` shell, which does not word-split an unquoted parameter, so fifteen paths reached `go test` as ONE
   argument and returned `[setup failed]` — which reads exactly like a regression and would have been
   reported as one if I had not printed the count. `gates/README.md` carries the same trap for `go list` with
   a different mechanism. **Count what you swept, and print the count** — the corrected loop prints
   `swept 15 package(s)`.
4. **I read `api/grounding/support.go` in the same pass in which I authored a gate over it.** Unavoidable
   given the two phases (`docs/03` §3 requires the mutants to be written against existing code), declared in
   `gates/grounding-case` §0, mitigated structurally — but it is the discipline's weakest point in the arc
   and calling it "declared" does not make it safe. **The structural answer, if a later round wants one: the
   acceptance of unit N and the gating of unit N+1 in the same file should not be the same pass.** That is a
   `docs/03` question and I have not filed it as one.

---

## 8. THE QUEUE AT r137

1. **`24GROUND-P21` / `G-CAS`** — RED and waiting for the builder. Six arms, four red.
2. **THE CORPUS THAT CANNOT PRODUCE A WITNESS** — deferred twice now (`gates/grounding-determiner` §6,
   `gates/grounding-case` §6). Reviewer-first, needs a whole-tree run because six units read the fixture.
   **Top of my list for r138 if the builder is mid-unit.**
3. **`24GROUND-P20`** — still OPEN, REVIEWER lane, and not touched this pass. Its fix shape is *every
   standing reference to a gate unit with ZERO recorded mutants must carry an adjacent DISPOSITION token*,
   and its census counted **2 such units**. **This pass makes it 3** — enumerated by run, not assumed:
   `gates/grounding-support-per-clause`, `gates/grounding-support-within-sentence`, and now
   `gates/grounding-case`, which is zero-mutant because it was gated an hour ago and that is the correct
   starting state (`gates/README.md`). **So P20's subject GREW today, and the two references I wrote to the
   other two zero-mutant units carry `RED at HEAD` explicitly** — the disposition token its fix shape asks
   for, spent in advance. Recorded because a finding whose subject silently grows between rounds is how a
   blast radius stops meaning anything.
4. **OPERATOR LANE, carried:** the non-quiescent HEAD (`REVIEW-r136` §7 item 5) and the load-dependent
   tripwire (`REPORT-24GROUND-P19-builder.md` HOLE 3). Two roles, two mechanisms, one shape.
