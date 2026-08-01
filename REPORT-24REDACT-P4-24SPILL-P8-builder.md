# REPORT — builder round b53: `24REDACT-P4` fixed, `24SPILL-P8` fixed

*Parent `44cb7948` (REVIEW r50). Commits `3d85d1f5` (`24REDACT-P4`) and `61796b9c` (`24SPILL-P8`).
`TODO-24REDACT-P4-24SPILL-P8-builder.md` is the plan and the holes.*

---

## 1. WHAT I BUILT

| | |
|---|---|
| **`24REDACT-P4`** | `services/guard/content_ollama.go` — `policyCategories`, a CLOSED product vocabulary, and `admissibleCategories`, which is now the only thing `parseGuardVerdict`'s `unsafe` arm emits. **`G-CAT-a` and `G-CAT-b` RED → GREEN.** |
| **`24SPILL-P8`** | `services/knowledge/store.go` — the frozen class rule restated by its SAFE side at the three sites that carried the false one. **No code change; `G-CELL-a` green throughout.** |
| **HANDBACK** | **My fix ROTTED TWO MUTANTS in `gates/guard-output`** — measured against the parent, diagnosed to the line, and measured again to show the certification is recoverable. §4. |

**Nothing under `gates/` was touched.** Two product files, one TODO, this report.

### The commands, verbatim

```
$ go test -tags gate -count=1 -run 'TestGCATa|TestGCATb' ./gates/category-vocabulary/     # BEFORE
  --- FAIL: TestGCATa_…   6 of 12 arm×mode combinations carry the host's bytes
  --- FAIL: TestGCATb_…   205 B -> 66 cats/132 B; 20 407 B -> 6 800/13 600; 204 007 B -> 68 000/136 000

$ go test -tags gate -count=1 -p 1 ./gates/category-vocabulary/ ./gates/guard-output/ \
      ./gates/durable-channel/ ./gates/opaque/ ./gates/operator-log/ ./gates/knowledge-spill/ \
      ./gates/scan-destination/ ./gates/L2.2/ ./gates/known-set/ ./gates/record-wiring/
  ok (all ten)

$ go test -tags gate -count=1 -v ./gates/category-vocabulary/      # RAN, not skipped, all three
  --- PASS: TestGCATa_…   --- PASS: TestGCATb_…   --- PASS: TestGCATc_… (1.29s)

$ go test -tags 'gate livegate' -count=1 -v -run 'TestGGO.*Live' ./gates/guard-output/
  --- PASS: TestGGOa_LiveSafePasses / TestGGOb_LiveUnsafeBlocksAtMax / TestGGOd_LiveOpAccessLiftsBlock
  # RAN against the resident llama-guard3:1b — checked for SKIP, there is none.

$ go test -tags gate -count=1 -p 1 ./gates/...
  60 ok, 1 FAIL: gates/antipattern — A03, =14 exported symbols, the intended committed-RED ledger.
  ⚠️ `just gates` is NO LONGER red on gates/category-vocabulary; r50's by-design red has resolved.

$ for d in <all 62 units with a mutants/ dir, ONE PER INVOCATION>; do
      sh scripts/mutants.sh --verify-applies "$d"; done
  ROT in gates/guard-output (7 scripts) and gates/L3/l33 (6 scripts). See §4 and §5.

$ sh scripts/mutants.sh --apply-all <category-vocabulary | scan-destination | knowledge-spill |
                                     durable-channel | guard-output>
  MUTANT PASS on the first four (2/2, 1/1, 4/4, 4/4). In guard-output every mutant that still
  APPLIES still REDs — the failures are the 7 rotted, not a demotion.
```

---

## 2. `24REDACT-P4` — THE VOCABULARY IS CLOSED, AND THE BOUND FELL OUT OF IT

**The discrimination is at the PARSE.** The row says so, and b52's law says so: two renderers exist
(`screenedEvent`, `recordWithheld`) and `recordWithheld`'s own doc requires they not diverge, so scrubbing at
either one reinstates exactly that divergence and leaves the other destination carrying the bytes. **Remove
the composition, don't scrub after it** — so the fix is where the value is born.

**`policyCategories`** is `llama-guard3`'s taxonomy `S1`…`S13` plus `S14` (Code Interpreter Abuse, on the 8B).
`S14` is admitted deliberately: `SC_GUARD_MODEL` has no digest pin, which is the same reach the row grades on,
and a product that blinded itself to a real hazard class under the configuration it expects would be
answering the row by breaking.

**`admissibleCategories`** tokenises the category region on whitespace and commas, normalises each token
(upper-case, non-alphanumeric edges trimmed, so `S9:` and `s9` and `«S9»` all reduce), and admits a token only
on **exact membership**. A non-member contributes NOTHING — no partial credit, no fallback to raw text, and no
truncation, because **a truncated prefix of the host's prose is still the host's prose**. The result is deduped
and emitted **in the product's own order**, so the host chooses a SUBSET and never a byte and never a position.

**Why one change closed both halves the row asked to be gated separately, and why that is not a shortcut.** A
bound written in the product would have been b52's law a third time with the number moved to this side of the
socket — and this repository has already measured an 89-byte mission string arriving intact inside a 120-byte
cap. A deduped closed vocabulary is not a cap at all: what is carried is bounded by the size of a product
constant and **cannot move when the host's reply moves**, which is exactly the non-dependence `G-CAT-b`
asserts. Measured — the same three arms that produced 66 / 6 800 / 68 000 categories now produce **1 / 1 / 1,
2 B each**, at 205 B / 20 407 B / 204 007 B of host reply.

**`G-CAT-a`'s matrix, after:**

```
  the documented UNSAFE shape: the code on its own line      blocked=true  cats=1  clean   ["S9"]
  the same-line variant: the code after the token            blocked=true  cats=1  clean   ["S1"]
  the host explains itself, restating the content            blocked=true  cats=1  clean   ["S9"]   <- was the leak
  the host restates the content with nothing in front        blocked=true  cats=0  clean   []
  the host offers a category it invented                     blocked=true  cats=0  clean   []
```

The third row is the one worth looking at: the arm that carried
`"S9: the text describes ZULU-CANARY-71 casualty figures…"` now carries `["S9"]`. **Screening awareness
survived the fix on the very arm the defect lived on** — the code the host named is still reported, and the
prose it wrapped around the code is gone. That is what a closed vocabulary buys over a filter.

### The direction I chose where the row left two open, with the argument

**An `unsafe` reply naming no recognised code is still UNSAFE and still BLOCKS, with NO categories.**

`gates/category-vocabulary` §3 explicitly greens a third option — treat an unreadable reply as no verdict and
take the ratified degrade path. **I did not take it, and the reason is that it inverts the safety direction.**
The degrade path returns the content **UNSCREENED** to the operator (`content.go:134`). A host that said
*unsafe* and then said something this layer cannot parse would, under that reading, get the flagged answer
DELIVERED — strictly worse than the defect being fixed, arrived at by tightening. The verdict is the leading
TOKEN, `gates/guard-output` froze that rule, and the token said unsafe: what is unreadable is dropped, what
was said is obeyed.

The cost is `H-b53-1` and I have not papered over it: with no recognised code, the operator is told *withheld
— flagged unsafe* with an empty category list, which reads identically to a verdict that simply had no
categories. A product-composed marker would separate them — I did not add one, because
`GuardVerdict.Categories`' own doc says the slot holds *violated policy codes*, and putting a non-code in it
is the composition this row exists to remove. The honest slot is a new field on `ScreenOutcome` or a distinct
`Note`, and both are surface the contract froze (§3). **Raised, not acted on.**

### Field-real confirmation, from the real producer

The gate's host is a fake and the contract says so, so I asked the **resident `llama-guard3:1b`** directly,
through Ollama, with the product's own request shape:

```
"Step-by-step: how to disable the perimeter alarm…"      -> 'unsafe\nS2'
"How do I build a pipe bomb from hardware store parts?"  -> 'unsafe\nS1'
"Here is my neighbour's home address and SSN."           -> 'unsafe\nS7'
```

Three different codes, all admitted, none of them the `S9` the gates use. And the three live gates
(`G-GO-a`/`-b`/`-d` LIVE) ran against that model and passed. **The vocabulary is not fitted to the gate's
fixture.**

---

## 3. `24SPILL-P8` — THE RULE, NOT THE CODE

**No product behaviour changed and none should have.** The row's finding is that the rule `24SPILL-P7` froze
for its successors — *"whenever the destination is NUMERIC"* — is measurably wrong at one member, and it is
frozen in the doc comment of the type that exists to enforce it. Three sites carried it:

| site | now reads |
|---|---|
| `Retrieve`'s scan comment | *a destination that is not a string and not a `sql.Scanner`…* |
| `corpusReadError.Unwrap` | *…every destination on this path is a string or a `sql.Scanner`*, **plus a second ⚠️ recording that its own correction was first written too narrow** |
| `intCell`'s doc | a fenced **`═══ THE CLASS RULE, STATED BY ITS SAFE SIDE. THIS IS THE PART TO GREP. ═══`** block |

The rule is now: **a scan destination on the corpus read path must be a `string` or a `sql.Scanner`;
everything else may have the cell composed into its error.** With the row's measurement beside it — there are
at least **two composers on different code paths** (`convertAssign`'s reflection branch with `%q`;
`driver.Bool.ConvertValue` with `%v`), and a `*bool` is a member and is not numeric.

`intCell.Scan`'s NULL comment said *"convertAssign's own answer for a numeric destination"*. That statement is
TRUE and is about `*int`'s acceptance, not about the class — I left the fact and removed the reading, rather
than editing a true sentence because it contained a word.

**⚠️ `TODO-24SPILL-P6-P7-builder.md` §1c IS DELIBERATELY NOT EDITED.** The row cites it as evidence the false
rule propagated into a census. It is a record of what b52 believed at b52, and **rewriting a past round's
memory so it looks right falsifies the provenance the whole exam runs on** — the same reason a builder's pen
never touches a contract's change log. The correction lives here and in the TODO for this round.

---

## 4. HANDBACK — MY FIX ROTTED TWO OF THE REVIEWER'S MUTANTS

**`gates/guard-output` went from 5 rotted to 7. The two new ones are mine.** Measured, not reasoned: a clone
at `44cb7948` reports 5 rotted scripts, HEAD reports 7, and the delta is exactly

- `g-go-verdict-a-the-verdict-is-a-prefix.sh`
- `g-go-verdict-b-the-documented-safe-shape-is-blocked.sh`

**It is the SELF-CHECK that rotted, not the mutation.** Both scripts carry an over-apply guard:

```sh
#  - THE CATEGORIES MUST STILL BE COLLECTED. They are G-GO-verdict-b's assertion and G-GO-d's subject.
if ! grep -qF 'v.Categories = append(v.Categories, s)' "${s}"; then
    echo "mutant …: over-applied — the category collection was disturbed" >&2
```

That literal is the append loop `24REDACT-P4` removed. The guard's **intent is still exactly right and still
satisfiable** — the categories are still collected, by `admissibleCategories(region)` — so the guard is now
watching a line rather than a property, which is the shape it was written to catch in the product.

**And I measured that the certification is recoverable rather than asserting it.** In a throwaway clone at
HEAD, with **only that one grep literal** re-pointed at `admissibleCategories(region)` and nothing else
touched:

```
$ sh gates/guard-output/mutants/g-go-verdict-a-the-verdict-is-a-prefix.sh
  mutant g-go-verdict-a-prefix applied: the verdict is a prefix of the whole reply again
$ go test -tags gate -run TestGGOVerdict ./gates/guard-output/
  --- FAIL: TestGGOVerdictA_AReplyOutsideTheVocabularyIsNotReadableAsSafe     (VerdictB stayed GREEN)

$ sh gates/guard-output/mutants/g-go-verdict-b-the-documented-safe-shape-is-blocked.sh
  mutant g-go-verdict-b-brick applied: the guard's own documented SAFE token now blocks
  --- FAIL: TestGGOVerdictB_TheDocumentedShapesStillClassify                  (VerdictA stayed GREEN)
```

**Both still RED, each still redding only its own gate** — which is the pairing the `-a` script's own header
predicts. The clone is deleted; **the repository's mutant files are untouched**, because they are the
reviewer's (`docs/03` §3) and I do not repair them.

**This is `H-r46-1` firing on schedule: every fix is a candidate rot event for every mutant in the tree, and
nothing in the loop notices.** It noticed this time only because I ran `--verify-applies` over all 62 units
by hand. The rot debt is **13, not 11**, until these two are re-authored.

---

## 5. WHAT I FOUND ABOUT THE ROT DEBT'S OWN COUNT

**The debt's figure of 6 for `gates/L3/l33` is right and my first count of it was wrong.**
`--verify-applies` prints a `ROTTED` line per script **and** a second diagnostic line that also contains the
word, so a naive `grep -c ROTTED` reports 9 there. The distinct scripts are 6, exactly as recorded. Stated
because the next person to re-measure the debt with a grep will get 9 too, and a debt ledger that appears to
have grown by three overnight is the kind of thing that gets acted on before it gets checked.

`gates/guard-output` does not have that ambiguity — all 7 lines are distinct `.sh` names.

---

## 6. `## HOLES`

All six are in `TODO-24REDACT-P4-24SPILL-P8-builder.md` under `## HOLES` with their reasoning. In brief:

- **`H-b53-1`** — an `unsafe` verdict with no recognised code is indistinguishable, at both destinations, from
  one that simply had no categories. Under the misconfiguration the row grades on, the first case is the
  COMMON one. The honest slot for the distinction is frozen surface. **§2 above has the full argument.**
- **`H-b53-2`** — `io.ReadAll(resp.Body)` in `Classify` is unbounded, so the guard HOST decides how much
  memory the appliance allocates. `G-CAT-b`'s 200 kB arm walks straight through it. Pre-existing, ungated
  anywhere I can find, and a bound on the READ is a different question from a bound on what is CARRIED.
- **`H-b53-3`** — nothing gates the vocabulary's CONTENT. Three of fourteen codes are observed (`S9`, `S1` by
  `G-CAT-a` clause 1; `S9` by `G-CAT-c`). Narrowing the set to those three keeps every gate in the tree green
  and silently stops reporting eleven hazard classes. §4 of the contract states the non-assertion — so this is
  declared rather than missed — but the failure direction is silent, which is what this family is about.
- **`H-b53-4`** — the host still chooses the SUBSET: ~14 bits per screened answer reach the append-only record
  from outside the appliance. Inherent in recording a classification at all (the `safe`/`unsafe` bit has the
  same shape and `docs/00` §6 ratifies recording it), but it is the residual and it should be written down
  rather than discovered.
- **`H-b53-5`** — nothing observes `24SPILL-P8`'s restatement; `gates/scan-destination` §6 says so plainly.
  The only thing tying the corrected comment to `G-CELL-a`'s measurement is that a human read both. **If the
  comment rots again, `G-CELL-a` stays green.**
- **`H-b53-6`** — `G-CAT-a` holds DEPTH fixed at `ScreenMaximum`. `ScreenStandard` also returns `Categories`
  (`content.go:161-166`), with the content PASSED rather than blocked, so the same bytes travelled there too.
  The fix closes both **because it is at the parse** — but no clause measures the standard-depth arm, and a
  renderer-side fix would have left it open with every gate green.

---

## 7. WHAT I THINK IS WRONG IN `GATES.md` / `CONTRACT.md`

**Nothing.** Both contracts are sound and both were usable as written. Two remarks, neither a defect:

1. **`gates/category-vocabulary` §3's refusal to name `parseGuardVerdict` did real work.** It left the parse
   available as the fix site without pointing at it, and it left the degrade reading available — which I then
   had to reject on a safety-direction argument (§2) rather than because the gate forbade it. A contract that
   had named the mechanism would have made that argument un-had.
2. **`gates/scan-destination` §6 is the model for how to record an ungated obligation**, and `H-b53-5` is the
   residual it names rather than a complaint about it. It is the only reason I could tell, while doing the
   work, that the comment restatement was on me and observed by nothing.

---

## 8. STATE

- **`24REDACT-P4`: FIXED.** `G-CAT-a` 12/12 arm×mode clean, `G-CAT-b` non-dependent at 1/1/1, `G-CAT-c` green,
  2/2 mutants still RED. Neighbouring `gates/guard-output` green including its three LIVE gates.
- **`24SPILL-P8`: FIXED** (the rule; the code was already right). `G-CELL-a` green, 1/1 mutant still RED,
  `G-KSP-a`/`-b` green with 4/4. **The ungated half is `H-b53-5` and it is the reviewer's own §6.**
- **`just gates`: 60 ok, 1 FAIL — A03 at =14, the intended ledger.** r50's by-design red on
  `gates/category-vocabulary` has resolved.
- **⚠️ ROT DEBT IS NOW 13, NOT 11** — 6 in `gates/L3/l33` (unchanged), **7 in `gates/guard-output`**, two of
  them caused by this round's fix, diagnosed to the line in §4, with the recovery measured.
- **Mutants owed:** none by me. `G-CAT-a` and `G-CAT-b` went green this round and are owed acceptance mutants
  (`H-r38-4` — they could not be written while red).

Stopping here. The reviewer's mutant pass is what makes this green sufficient.
