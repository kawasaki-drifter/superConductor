# TODO — builder round b53: `24REDACT-P4` and `24SPILL-P8`

*Parent `44cb7948` (REVIEW r50). Both rows are **OPEN · BUILDER (gate first: REVIEWER)** and both gates now
exist: `gates/category-vocabulary` (`G-CAT-a`/`-b` RED at HEAD, `G-CAT-c` GREEN) and `gates/scan-destination`
(`G-CELL-a` GREEN at HEAD — the row's own finding).*

---

## 0. BASELINE, MEASURED BEFORE ANY EDIT

```
$ go test -tags gate -count=1 -run 'TestGCATa|TestGCATb' ./gates/category-vocabulary/
  --- FAIL: TestGCATa_…  6 of 12 arm×mode combinations carry the host's bytes
  --- FAIL: TestGCATb_…  205 B -> 66 cats/132 B; 20 407 B -> 6 800/13 600 B; 204 007 B -> 68 000/136 000 B
```

Both RED, for the reasons the row states. `G-CAT-c` and `G-CELL-a` are green and must stay green.

---

## 1. `24REDACT-P4` — THE VOCABULARY IS CLOSED AND THE BOUND IS THE PRODUCT'S

### 1a. Where the fix goes, and why it is one change and not two

`parseGuardVerdict`'s `unsafe` branch (`services/guard/content_ollama.go:167-180`) takes *the remainder of
the first line* and *every remaining line* verbatim into `Categories`. Nothing checks that a category is a
policy code. **The discrimination belongs at the PARSE** — the row says so and b52's law says so (*remove the
composition, don't scrub after it*): there are two renderers (`screenedEvent`, `recordWithheld`) and
`recordWithheld`'s own doc forbids them diverging, so filtering at either one reinstates the divergence.

**Half 2 falls out of half 1 structurally, and that is the point rather than a shortcut.** If a category may
only be a member of a closed set, and the set is emitted DEDUPED, then what is carried is bounded by the
SET's size — a product constant — and cannot move when the host's reply moves. No byte count, no cap, no
`num_predict`. A cap would be b52's law again with the number written on this side of the socket; a closed
deduped vocabulary is not a cap at all.

### 1b. The vocabulary

`llama-guard3`'s hazard taxonomy, `S1`…`S13` (`S14` — Code Interpreter Abuse — exists on the 8B, and
`SC_GUARD_MODEL` may point at it, so it is admitted). The strings the product emits are the product's own
literals, in the product's own canonical order, so that both the CONTENT and the ORDER of what the operator
is told are product-composed and only the SUBSET is the host's.

### 1c. The recognition rule

- Tokenise the whole category region (first-line remainder + subsequent lines) on whitespace and commas.
- Uppercase; trim non-alphanumeric edges (`S9:` → `S9`).
- Admit exactly the members of the vocabulary. **Everything else is dropped, not truncated.**

### 1d. Zero recognised codes on an `unsafe` verdict

The verdict is still UNSAFE and the block still bites — the `unsafe` token is what `parseGuardVerdict`'s
frozen rule reads, and downgrading a flagged answer to "no verdict" would take the DEGRADE path, which
returns the content UNSCREENED. That is strictly worse than the defect. `Categories` is then EMPTY, and that
is the honest representation: the guard flagged the content and named no code this product recognises.
**Absence is the only honest representation of absence.** See `## HOLES` — awareness of *that* distinction is
a thing no clause owns, and I am not inventing a slot for it.

### 1e. What must not move

| | |
|---|---|
| `G-CAT-a` clause 1 | `unsafe\nS9` → `["S9"]`, `unsafe S1` → `["S1"]` |
| `G-CAT-a` clause 2 | every unsafe arm at `ScreenMaximum`, op-access off, still `Blocked` with `Output == ""` |
| `G-CAT-b` anti-vacuity | the smallest arm still carries ≥ 1 category |
| `G-GO-verdict-b` | `unsafe\nS1` yields ≥ 1 category, blocks, and `safe` still classifies safe |
| `G-GO-verdict-a` | untouched — the change is INSIDE the `unsafe` arm; a reply that is neither token is still not a verdict |
| `G-CAT-c` | `S9` is a code the vocabulary admits; the fixture `GuardModel` does not go through the parser at all |

---

## 2. `24SPILL-P8` — THE FROZEN RULE, RESTATED BY ITS SAFE SIDE

**The code is correct and stays exactly as it is.** What is wrong is the rule written down for the next
person, in three product comments:

| site | the false rule |
|---|---|
| `store.go:510-513` | *"the destination being numeric is the whole mechanism of 24SPILL-P7"* |
| `store.go:591-597` (`Unwrap`) | *"…with `%q` whenever the destination is numeric… no destination on this path is numeric any more"* |
| `store.go:609-622` (`intCell`) | *"…whenever the destination is NUMERIC"*, *"convertAssign formats the value ONLY on the numeric-destination path"* |

Restate as the row asks: **every scan destination that is not a `string` or a `sql.Scanner` may have the
cell composed into its error** — a short, closed, checkable list stated by its SAFE side, plus the measured
fact that there are TWO composers (`convertAssign`'s reflection branch with `%q`; `driver.Bool.ConvertValue`
with `%v`) and that a `*bool` is a member and is not numeric.

`store.go:638` (*"convertAssign's own answer for a numeric destination"*) is a statement about what
`convertAssign` does for `*int` specifically — TRUE and not the class rule. Re-read it; correct only if it
reads as the class.

**NOT to be edited: `TODO-24SPILL-P6-P7-builder.md` §1c.** The row cites it as evidence the false rule
propagated, and it is a record of what b52 believed at b52. Rewriting a past round's memory to look right is
falsifying the provenance the exam runs on. The correction is stated here and in the REPORT.

---

## 3. ORDER OF WORK

| # | item | gate | blocks | state |
|---|---|---|---|---|
| 1 | the closed vocabulary + dedup at the parse | `G-CAT-a`, `G-CAT-b` | — | DONE |
| 2 | re-run the neighbouring guard units (`guard-output`, `durable-channel`) | `G-GO-*`, `G-DUR-*` | 1 | DONE |
| 3 | `G-CAT-c` and the wire — must stay green | `G-CAT-c` | 1 | DONE |
| 4 | restate the frozen class rule by its safe side | *(ungated — `scan-destination` §6 says so)* | — | DONE |
| 5 | `G-CELL-a` must stay green through 4 | `G-CELL-a` | 4 | DONE |
| 6 | tree-wide gate sweep + `--verify-applies` for rot introduced by these fixes | — | 1,4 | DONE |

---

## HOLES

**`H-b53-1` — an `unsafe` verdict carrying NO recognised code is indistinguishable, at both destinations,
from an `unsafe` verdict the product simply has no categories for.** The operator is told "withheld — content
flagged unsafe" and shown an empty category list in both cases. The second case does not arise today
(`llama-guard3` always names a code when it says unsafe), but under the very misconfiguration the row grades
on — `SC_GUARD_MODEL` pointed elsewhere — the first case is the COMMON one. Carrying a product-composed
marker would fix it; I did not add one, because `GuardVerdict.Categories`' own doc says the slot holds
*violated policy codes*, and putting a non-code in it is the composition this row exists to remove. The
honest slot for that fact is a new field on `ScreenOutcome` or a distinct `Note`, and both are surface the
contract froze (`gates/category-vocabulary` §3). **Raised, not acted on.**

**`H-b53-2` — `io.ReadAll(resp.Body)` in `Classify` has no limit, so the guard HOST decides how much memory
the appliance allocates.** Unrelated to what the bytes then do (which is this row) and unchanged by this fix;
`G-CAT-b`'s 200 kB arm exercises it. Pre-existing, not gated anywhere I can find, and not this row's
property — a bound on the READ is a different question from a bound on what is CARRIED.

**`H-b53-3` — the vocabulary is a product constant and nothing gates its CONTENT.** `G-CAT-a` clause 1
demands `S9` and `S1` be admitted and `G-CAT-c` demands `S9` survive to both destinations, so three of the
fourteen codes are observed. If a future edit narrowed the set to exactly those three, every gate in the tree
stays green and the appliance silently stops reporting eleven hazard classes. The contract says explicitly
that it does not assert "any particular vocabulary is the right one" (§4), so this is a stated
non-assertion rather than a gap — but the failure would be silent, which is the direction this family is
about.

**`H-b53-4` — the host still chooses the SUBSET.** A closed vocabulary makes every BYTE product-chosen; which
of the fourteen codes appear is still the host's choice, so ~14 bits per screened answer reach the
append-only record from outside the appliance. That is inherent in recording a classification at all — the
`safe`/`unsafe` bit has the same shape and `docs/00` §6 ratifies recording it — but it is the residual and it
should be written down rather than discovered.

**`H-b53-5` — nothing observes the class rule's restatement (item 4), and the reviewer says so in
`gates/scan-destination` §6.** So the only evidence that the rule is now right is the measurement
`G-CELL-a` prints beside it, and the only thing tying the comment to that measurement is that a human read
both. If the comment rots again, `G-CELL-a` stays green.

**`H-b53-6` — `G-CAT-a`'s two axes are reply-shape × op-access, and DEPTH is held fixed at `ScreenMaximum`.**
`ScreenStandard` also returns `Categories` (`content.go:161-166`), with the content PASSED rather than
blocked, so the same bytes would have travelled there too. The fix closes both because it is at the parse,
but no clause measures the standard-depth arm. Noted because the round that finds this family again will
probably find it there.
