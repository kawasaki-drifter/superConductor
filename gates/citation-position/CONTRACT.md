# gates/citation-position — G-CPB

**Finding:** `OPEN-FINDINGS.md` → `24TRIP-P21` (MED). *The census cannot see a citation that begins at
column 1, and its twelve arms cannot see the rule that decides it.*

**Authority:** `docs/03-METHOD.md` §2 (the lane rule) and §3 (*ask of every gate what a defect it cannot see
looks like, then gate that*); `docs/04-ANTIPATTERNS.md` #3 (a name that points at nothing). The declaration
form and the census interface are frozen in `gates/citation-routing/CONTRACT.md` §2–§3 and are **not**
restated here — this unit adds one axis to them and changes nothing else.

**Authored r135.** The unit under exam already exists, which is not the ordinary gate-first shape, so §0
states exactly what was read and what every arm depends on.

---

## 0. WHAT I READ, AND WHAT THE ARMS DEPEND ON — stated first, because it is the method's own risk

**I did not open `scripts/citations.sh`.** Every fact in this contract was obtained by **driving the shipped
census as a black box** — `sh scripts/citations.sh --check --root <tree>` over constructed trees whose answer
I fixed before running it — and every arm below does the same. **No arm names an internal, a line number, a
function, or a language.** A rewrite of the census in another tool passes or fails these arms on the same
terms.

**Two implementation facts reached me anyway and cannot be un-read:** `24TRIP-P21`'s row quotes
`scripts/citations.sh:137` and `:122-125` by number and describes a hand-rolled word-boundary test. **They are
recorded here so a later reader can check the claim rather than trust it: no arm below is shaped by either.**
The arms were derived from the *property* — a citation is recognised by its bytes, not by its offset — and
then the grid was **swept by execution** (§1's tables are measurements, not predictions).

**What this buys, and it is the reason the unit is separate rather than bolted onto `G-CIT`:** the shape of
the defect is that a *whole position was unreachable by the authoring rule*, so the remedy has to be a
contract that can speak that position. See §2.

---

## 1. The property this unit freezes

> **A citation is recognised by its BYTES AND ITS NEIGHBOURS, never by its OFFSET IN THE LINE. The
> boundary rule that decides whether an id-shaped token is a citation must give the same answer when the
> neighbour on either side is ABSENT as it gives for every other non-word neighbour.**

`G0.9` and the census both decide *is this token a citation* by asking what sits beside it. **The start of a
line and the end of a line are the two places where nothing sits beside it**, and that is not a third answer —
it is the same answer as a space.

### MEASURED at HEAD `8f28f99b`, by execution, before a line of this contract was written

**The leading neighbour, one constructed tree per row, everything else byte-identical:**

| byte before the id | census |
|---|---|
| space · tab · backtick · `(` · `"` · `,` · `/` · `:` · `*` · `>` · `-` · `\|` | **cited** (12/12) |
| a letter · a digit · an underscore | **not cited** (3/3) — correct |
| **NOTHING — the id is the first byte of the line** | **NOT CITED** |

**The trailing neighbour, same method:**

| byte after the id | census |
|---|---|
| space · backtick · `.` · `,` · `)` · `/` · `:` · `\|` | **cited** (8/8) |
| **NOTHING — end of line**; **NOTHING — end of file, no final newline** | **cited** (2/2) |
| two letters · an underscore | **not cited** — correct |

**One cell of that 2×2 is wrong, and it is the cell where the neighbour is absent on the leading side.**

**The live cost, three measurements:**

1. **The same undeclared citation, twice.** Mid-line ⇒ `UNROUTED …:2`, `violations=1`, exit **1**. At column 1
   ⇒ `cited` drops by one, `violations=0`, exit **0**. One space of indentation flips it back.
2. **The composite `G-CIT-e` was authored to catch.** A declared id plus a second, undeclared citation of it
   later in the same file — with that second citation at column 1: **census `violations=0` exit 0, which I
   ran.** The other half of the composite — that `G0.9` is `ok` over the same tree — is **the prover's
   measurement, not mine, and is marked as such**: `G0.9` resolves its root from its own working directory
   and cannot be pointed at a constructed tree, which is also §6's reason for deferring the differential. It
   is *derivable* from `G0.9`'s own declaration reader, whose comment states it resolves at FILE granularity,
   so once a declaration exists anywhere in a file every citation in that file is licensed. **A derivation is
   not a run and is labelled here rather than blended into the table above.** Taking the two together: the
   per-site scope that is this mechanism's entire added value over `G0.9` is unenforced at that position.
3. **The anti-vacuity floor is reachable through the same hole.** A tree citing 20 distinct ids, every one at
   column 1, and nothing else: `CENSUS: CANNOT ANSWER — only 0 distinct finding id(s) cited anywhere under
   this root, floor 20`. One leading space on each line: `cited=20`, exit 0. **The mechanism that exists to
   stop a census reporting success over an empty input set is itself blinded by the position.**

**The live tree is honest today and this contract does not assume it.** Measured at `8f28f99b` over the
census's own window: **36 lines begin with an id-shaped token, carrying 26 distinct ids, and every one of the
26 has a ledger row.** So the fix adds no violation to the standing corpus — the trap
`gates/citation-routing/CONTRACT.md` hit at r133 was checked for here **before** anything was frozen.

> **The prover's figures are 35 sites / 25 ids and mine are 36 lines / 26 ids; they are the same measurement
> counted in different units and the reconciliation is exact.** `memory/prover-pass4-c794fa6-tripwires-green-ddl-open.md:12`
> carries a column-1 id **and repeats that same id later on the same line**, so the census sees the id on that
> line by its second occurrence: the line is a column-1 line, and the *site* is not in the set the census
> misses. One line, one id, in both directions. **Re-derived rather than carried** — a number quoted round
> after round that nobody re-derives is `24TRIP-P6`, and `REVIEW-r134` §7 has one of those open already.

### Both halves, and neither alone is the property

- **(i) ABSENT IS NOT A WORD CHARACTER.** A citation at the first byte of a line is a citation; at the last
  byte of a line, and at the last byte of a file with no final newline, it is a citation.
- **(ii) THE BOUNDARY STILL BINDS.** A token embedded in a longer word is still not a citation, on either
  side. *Half (i) alone is bought by deleting the boundary check, which is the cheapest green available and
  is a real defect someone could ship: it would make every version string and every date a citation.*

---

## 2. FROZEN — the authoring rule, and why it is in the contract rather than in a comment

`gates/citation-routing/CONTRACT.md` §2 forbids writing a literal id-shaped token anywhere in that unit,
because the unit lives inside the census's own scan window and a literal would be a REAL citation. The rule is
right and stays. **It is also, exactly, why not one of that unit's twelve arms could place a citation at column
1:** every fixture id arrives as an assembled Go string, so every citation line acquires a prose lead-in —
`"carried forward from "`, `"an undeclared citation of "`. **Including `G-CIT-g`, the arm authored to vary the
grammar across nine admit forms and five near-misses.** The rule that stops the gate citing itself is the same
rule that guaranteed no arm tested the first column.

**So this unit states the technique that makes the position speakable, and freezes it:**

> **A fixture line whose citation is at column 1 is built by CONCATENATION, with the assembled id FIRST:**
> `id + " is carried forward here as an undeclared citation.\n"`. **The written line begins with the id; the
> source file contains no id-shaped literal.** The two constraints are compatible, and nothing but habit made
> them look otherwise.

**The corrected form of the rule, which is what the arms obey:** *no literal id-shaped token that has no
ledger row.* `gates/citation-routing/g_cit_citation_routing_test.go`'s header states it absolutely — *"NO
ID-SHAPED TOKEN IS WRITTEN AS A LITERAL IN THIS FILE"* — and that file then names four ids literally in its
own prose. All four have rows, so the file is correct and its sentence is not. **That sentence is the
reviewer's, from r133; it is corrected here rather than in the frozen file** (see §7).

---

## 3. FROZEN — what the census must do

**Nothing new in its interface.** No flag, no output field, no mode. Every arm drives
`sh scripts/citations.sh --check --root <dir>` and reads the violation lines and the summary line already
frozen in `gates/citation-routing/CONTRACT.md` §3. **This unit adds one axis to an existing contract and buys
no surface** — a fix that needed a new flag would be a fix nobody could reach.

The verdict classes, the four counts, the exit codes and both anti-vacuity floors are that contract's and are
**unchanged**. What changes is the set of sites the census must see before it applies any of them.

---

## 4. Gates (executable, `//go:build gate`)

`gates/citation-position/g_cpb_citation_position_test.go`. Every arm drives the **real census** over a
**constructed** tree whose answer was fixed before the census was run. **No arm reads the live tree's
verdict** — pass 154's law: *a census graded on a tree that happens to be clean is graded on nothing.*

| arm | what it observes | at HEAD |
|---|---|---|
| **`G-CPB-a`** | **THE ANSWER IS INVARIANT UNDER OFFSET.** The same citation on the same line number at four offsets — column 1, indented one space, after prose, ending the line — must yield the **identical** verdict: same class, same id, same path, same line, and the same four counts | **RED** |
| **`G-CPB-b`** | **COLUMN 1 IS A SITE, BOTH DIRECTIONS.** Undeclared at the first byte of line 2, and of line 1 ⇒ `UNROUTED` at that line, exit 1. **And**: a declaration on the line above ⇒ exit 0, `declared >= 1`, that line not reported | **RED** (refuse half) |
| **`G-CPB-c`** | **THE LEADING BOUNDARY IS ONE RULE.** Refuse: a letter, a digit, an underscore before the id ⇒ not a citation, and the id appears nowhere in the output. Admit: **twelve** non-word bytes **and the absence of any byte** ⇒ a citation, every one | **RED** (the absent-byte case only) |
| **`G-CPB-d`** | **THE TRAILING BOUNDARY IS ONE RULE.** Refuse: two letters, a lowercase letter, an underscore after the id. Admit: **eight** non-word bytes, **end of line**, and **end of file with no final newline** | green — and **uncertified**, which §5 fixes |
| **`G-CPB-e`** | **THE COMPOSITE, BOTH WAYS ROUND.** A declaration covering one site, plus a second undeclared citation of the same id later in the same file — once with the second citation at column 1, once with the *covered* citation at column 1 ⇒ `UNROUTED` at the uncovered line and nothing at the covered one | **RED** |
| **`G-CPB-f`** | **THE FLOOR COUNTS COLUMN 1 TOO.** Exactly 20 distinct ids cited, every one at column 1, nothing else in the tree ⇒ the census **ANSWERS** (`cited = 20`, never exit 2). Its control at the boundary: 19 ⇒ exit **2**, `CANNOT ANSWER`, **no summary line** | **RED** (the 20 half) |

**`G-CPB-a` and `G-CPB-b` are not the same arm.** A census uniformly blind at column 1 in *both* directions
satisfies invariance by answering nothing anywhere; `G-CPB-b` names the site. A census that reported every
column-1 token as a violation would satisfy `G-CPB-b`'s refuse half and die on its admit half. **Each half of
each pair exists because the other half is passable by a defect.**

**`G-CPB-f` is a floor tested AT the boundary in the ADMITTING direction**, which is the only direction a
floor can be wrong in silently: 20 must answer. The 19 control is green at HEAD *for the wrong reason* — at
HEAD every column-1 tree is below the floor — and is stated as a pair with the 20 case for exactly that
reason. It is the half that stops the fix being *"delete the floor"*.

---

## 5. Owed at acceptance — the certifying mutants

Written against the census once the fix exists. Each must be a defect someone could ship. **The finding's
second fix property is that the recogniser be CERTIFIED AT ALL — today the whole `G-CIT` gate stays `ok` with
the leading check deleted, the trailing check deleted, both deleted, and with the check corrected — so the
mutants below are half the point of this unit and not a formality.**

1. **the leading boundary check is deleted** — any id-shaped token is a citation wherever it sits ⇒ `G-CPB-c`
   RED (refuse half).
2. **the trailing boundary check is deleted** ⇒ `G-CPB-d` RED (refuse half). *Owed separately from 1: the
   finding measured that deleting either, or both, reds nothing today.*
3. **the leading check treats an absent neighbour as a word character** — the shipped defect, reproduced ⇒
   `G-CPB-a`, `G-CPB-b`, `G-CPB-c`, `G-CPB-e`, `G-CPB-f` RED. **Recorded as the one mutant expected to red
   more than one arm, because it is the defect this unit was filed about; its discrimination is to be
   MEASURED at acceptance and written down, never predicted.**
4. **the trailing check treats an absent neighbour as a word character** — the mirror, which works today only
   as a side effect ⇒ `G-CPB-d` RED (end-of-line and no-final-newline halves).
5. **the boundary rule is widened by one byte class** — the ASCII hyphen, or the backtick, counted as a word
   character ⇒ `G-CPB-c` and/or `G-CPB-d` RED in the admit direction. *A matcher wrong in one direction only
   passes a corpus that exercises the other, which is `G-CIT`'s §5 mutant 4 one axis over.*
6. **the per-site window is applied to the covered line but not to a column-1 line** ⇒ `G-CPB-e` RED.
7. **the cited-id floor is counted before the position fix is applied** — the census sees column-1 sites when
   reporting but not when counting ⇒ `G-CPB-f` RED with `G-CPB-b` GREEN. *This is the shape where a fix lands
   in the reporter and not in the extractor, and it is invisible to every arm but `f`.*

**Not owed, recorded now so a later round does not spend a pass discovering it:** no mutant of this unit can
certify an arm by editing `gates/citation-position/` — `scripts/mutants.sh:apply_one` refuses a mutation of
the unit under certification (rc 3, `REVIEW-r132` §2). Every mutant above patches `scripts/citations.sh`.

---

## 6. Out of scope — recorded rather than buried, each with a revival condition

- **THE TWO-EXTRACTOR DIFFERENTIAL — `24TRIP-P21`'s third fix property, DEFERRED, and this is the weakest
  point of this unit.** The census's header claims its window and recogniser are *identical to `G0.9`'s, and
  the census is the stricter of the two*; the finding's remedy is an arm that runs **both** extractors over
  one constructed tree and requires the sets to be equal. **Not gated here, for a stated reason:** `G0.9`
  resolves its root from the test's own working directory and cannot be pointed at a constructed tree, so the
  arm needs either a frozen-gate amendment to `G0.9` or a **third** hand-maintained extractor living in the
  exam — and a third implementation that must agree with two others is `24TRIP-P6`, the shape
  `gates/citation-routing/CONTRACT.md` §1 invokes to refuse a registry file. **What this unit gives instead,
  and it is not the same thing:** every arm fixes ground truth in a fixture authored blind to *both*
  implementations, which is better evidence about the census than agreement with a second unverified
  implementation would be — **but it does not close drift between the two, and after the fix the header's
  sentence is still a claim rather than a check.** *Revival: when a round can afford the `G0.9` root-override
  amendment (a frozen-gate edit, needing its own recorded reason), or when the divergence is measured non-zero
  in the direction the header forbids for a second time.*
- **THE WINDOW DIVERGENCE AT A SYMLINK.** `24TRIP-P21` records — *not filed* — that the census's walk skips a
  symlinked file that `G0.9` follows, and measures the live tree at **zero** symlinks, so reachability is nil.
  It is the same false sentence as the one above and belongs with it, not with the position axis. *Revival:
  with the differential, or on the first symlink in the tree.*
- **PORTABILITY OF THE BOUNDARY TEST ACROSS `awk` IMPLEMENTATIONS.** The finding records that only one `awk`
  exists on this host and that POSIX does not settle the behaviour the defect turns on. **Not gated as an
  interpreter rule** — that is `24PROV-P7`'s shape (`G-POI`) and would freeze a tool this contract has
  deliberately not named. §1's property is asserted **at the boundary, behaviourally**, so an implementation
  that does not rest on undefined behaviour passes it on any interpreter and one that does fails it on the
  interpreter it is run with. *Revival: a second `awk` on the box makes a same-tree cross-interpreter arm
  cheap; it is worth adding then.*
- **RENUMBERING THE SIX COLLIDING LEDGER IDS** (`24LEDGER-P2`). Adjacent — it is the other way a citation
  resolves to the wrong subject — and **not this unit's**: its own row states the remedy must be a person
  renumbering, never a machine, and its `Status` cell is empty. *Revival: when it is laned.*

---

## 7. Change log — the receptacle (`docs/06` §3)

| date | change | reason |
|---|---|---|
| 2026-08-15 (r135) | unit authored. `G-CPB-a`, `-b`, `-c`, `-e`, `-f` RED at HEAD by run; `-d` green and uncertified until §5 mutant 2/4 | `24TRIP-P21`. The census the exam gained at r134 is blind at one position and its recogniser is uncertified in every direction — including with the check **corrected**, which is the part that says the twelve accepted arms measured nothing about it. |
| 2026-08-15 (r135) | **§2 corrects a sentence in `gates/citation-routing/g_cit_citation_routing_test.go`'s header without editing it.** That file's *"NO ID-SHAPED TOKEN IS WRITTEN AS A LITERAL IN THIS FILE"* is false of its own prose (four literals, all with rows). The operative rule — *no literal id-shaped token that has no row* — is what the file actually obeys and what this unit obeys. **The correction is recorded and the frozen file is left byte-identical:** it is an accepted unit with twelve certifying mutants, its header comment is `G0.7`-adjacent evidence, and an unnecessary edit to a frozen file to fix a sentence is a worse precedent than the sentence. Reviewer's own error, from r133. |

## 8. Findings receptacle

*(empty — the builder writes what it finds wrong in a frozen file here, or in its `## HOLES`.)*
