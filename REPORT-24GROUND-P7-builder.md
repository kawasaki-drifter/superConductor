# REPORT — `24GROUND-P7` (KS-4) built, and `G-KS-d` arm 1 handed back with the measurement

*Builder b42. Unit `known-set`. HEAD at start `2a0c634a` (r41); this round's commits `4dd59ad8` →
`bd5018f1`. Obligation frozen at `gates/known-set/CONTRACT.md` §3c; gate `G-KS-d` authored RED by r41.*

---

## 0. RESULT, stated first

| | |
|---|---|
| **KS-4 built** | The refusal record names the chunk that **really survived**, resolved by walking the derivation chain. |
| **Measured, not reasoned** | Census over **66 ids / 45,760 triples** through the real assembly: **6,164 dropping, 6,860 records, misattributions 24 → 0** against the parent over the identical space. |
| **The drop policy is untouched** | Same census, both sides: **dropping and record counts IDENTICAL (6,164 / 6,860)**. Only the naming moved. `H-b40-2` is not reopened. |
| **`G-KS-a`/`b`/`c`** | **all 15 arms GREEN**, unchanged. |
| **Mutants** | **11 of 11 applicable RED**, each GREEN before its mutation. Two `g-ks-c-*` **ROT** — intrinsic to KS-4, §5. |
| **`G-KS-d` arm 2** | **GREEN.** |
| **`G-KS-d` arm 1** | **STILL RED, AND NOT FOR THE FINDING.** `ksdNames` projects the refused chunk's OWN `ID`, and `[[X]]` contains `[X]` as a substring. **The arm is unsatisfiable without reopening `H-b40-2`.** `H-b42-1`, measured three ways in §3. |
| **I wrote no gate** | Not one byte under `gates/`. The one-term experiment in §3 ran in a throwaway clone. |
| **Tree-wide** | **52 ok / 2 FAIL** — `gates/antipattern` (A03 ledger, **exactly 14, unchanged**) and `gates/known-set` (`G-KS-d`). No new failure anywhere. |

---

## 1. THE DEFECT, RE-MEASURED BEFORE ANYTHING WAS TOUCHED

`canonicalOf[i]` is the first **pass-1** label `i` derives from, and pass 1's `labels` still holds the chunks
pass 2 is about to drop. Over the chain `{X, [X], [[X]]}` the record for `[[X]]` named `[X]` as the chunk that
*"keeps its place"* — on the line below the record saying `[X]` went too. Both claims false; `X`, which really
did survive, was named nowhere.

`G-KS-d` was read at its **arms**, not its verdict: arm 1 red on the misnamed survivor, arm 2 green.

## 2. WHAT I BUILT

**Pass 2b — the survivor is resolved before a single refusal is written down.** `survivingCanonical` walks
`label → canonical label` until it reaches a chunk that is shown, and reports **whether it got there**.

**THREE THINGS ABOUT IT ARE DELIBERATE.**

1. **The sentence had to change with the id, or the fix swaps one false claim for another.** *"this id is a
   citation form the resolver accepts for the admitted chunk `X`"* is **false** of `[[X]]`: it is a form of
   `[X]` and **never** of `X` — `citationForms`' own declared property, *ONE UNWRAP, NEVER A CLOSURE*. So the
   record now **describes** the collision partner and **names** the keeper. In a pair they are the same chunk;
   in a chain they are not, and the old sentence could not tell the difference.
2. **The dead end is a REFUSAL TO CLAIM, not a guess.** Nothing reaches it today — the relation is
   antisymmetric by strict length decrease — but that argument lives in `api/grounding` and is depended on in
   `services/guard`, and a record is the one place in this unit where being wrong is silent. The walk is also
   **bounded**, so a broken invariant cannot hang the call. **The fail-safe is REACHABLE FROM A TEST and is
   tested** (cyclic and dead-end relations), which is why `shown` is a parameter rather than re-derived: an
   untested fail-safe is a comment.
3. **`context` and `dropped` stay in input order**, byte-for-byte, so `24INJ`/`verb-cite`'s fence properties
   over the context string are untouched.

**MY OWN TESTS DO NOT COUNT AND ARE LABELLED SO** — `services/guard/known_set_internal_test.go` and
`known_set_census_test.go`. They exist for the two things a gate could not do this round: prove the fail-safe
bites, and measure the handback instead of asserting it.

## 3. `H-b42-1` — `G-KS-d` ARM 1 IS UNSATISFIABLE, AND THE REASON IS IN THE GATE

**This is the finding of the round and it is handed back, not routed around.** `gates/` is the reviewer's pen
in its entirety; I changed nothing there.

```go
func ksdNames(d guard.DroppedChunk, id string) bool {
	return strings.Contains(d.Reason, id) || strings.Contains(d.ID, id)
}
```

`d.ID` is **the refused chunk's own id**. In the row's own fixture the leaf is `[[X]]`, and **`"[[X]]"`
contains `"[X]"` as a substring** — characters 1..3. So for the record `d.ID = [[X]]` and the chunk
`c.ID = [X]`, `ksdNames` reports *"the record names `[X]`"*, `known[[X]]` is false, and the arm fails —
**however the record is composed, including if `Reason` were empty.**

The only ways out are to put `[X]` in `known` (the drop policy `H-b40-2` adjudicates and this row explicitly
does not reopen) or to stop handing `ID` on unaltered (which `§4` requires and KS-1(b) needs). **There is no
implementation of KS-4 that greens this arm.**

### Measured three ways, in a throwaway clone, so this is not an assertion

| | |
|---|---|
| **A — gate as authored, at my HEAD** | `--- FAIL` … *names the corpus id `[X]`* |
| **B — the single term `\|\| strings.Contains(d.ID, id)` removed, at my HEAD** | **`ok superconductor/gates/known-set`** — both arms green |
| **C — that same one-term gate, at the PARENT `2a0c634a`** | **`--- FAIL`, on the finding, with the intended message** |

**B and C together are the whole argument: minus that one term the gate is exactly right — green on the fix,
red on the defect it was written for.** The term is the only thing standing between the gate and its own
finding.

And in my own test file, the same thing without a clone:
`Reason-projection violations=0, ID-projection violations=1`.

### Why I think the term was included, and why it does not do that job

The gate's comment justifies the `{ID, Reason}` projection so that *"a route that carried the id as a new
field of `DroppedChunk`"* would still be seen. **`ID` is not that field** — it is the refused chunk's id, set
to `c.ID` in both recording branches, and it never carries a claim about a survivor. A hypothetical survivor
field would be neither `ID` nor `Reason`, so the term protects nothing and forbids a fixture. The comment's
own safety argument — *"a spurious extra name can only make the assertion harder to satisfy, never easier"* —
is true, and **here "harder" turns out to be "impossible"**, which is the case that argument does not cover.

**I am not asking for the obligation to move.** KS-4 as frozen in §3c is right, is what I built to, and is
discharged (§0). This is one term in one helper.

## 4. THE EXAM CAUGHT MY FIRST SHAPE, AND THAT IS WORTH MORE THAN THE FIX

**My first cut split the loop in two** — build `known` and `context` first, compose records second — on the
argument that a record's set-level claim should be checked against **the map the call returns**, not against a
second copy of the predicate that builds it. It passed every test I had, including the full census.

**`--apply-all` refuted it: `g-ks-a-refuse-by-form` went GREEN — VACUOUS.**

That mutant rewrites `case derived[i]:` to `case derived[i] || strings.Contains(c.ID, "["):` — the cheap
form-policy fix. With the decision moved out of that switch **the mutation stops refusing anything**: it emits
a refusal record for a chunk that is still shown to the model and still in `known`. Arm 4 asks the plant to be
admitted; it is. So a certified mutant certified nothing.

**The split had traded a structural impossibility for a redundancy that nothing guards.** Reverted
(`bd5018f1`): the switch is the single decision point again and the walk moved above it. The partition is
restated exactly once, in `shown` — **and that is the copy `G-KS-d` itself watches**, because if `shown` and
the switch disagree the record names a chunk not in `known`, which is precisely what KS-4 forbids. The
duplication I removed was guarded by nothing; the one I kept is guarded by this round's own gate.

*Measure the mutation, never reason it.* I reasoned it, at length and in a comment, and the runner knew
better.

## 5. THE MUTANT PASS, VERBATIM

```
$ sh scripts/mutants.sh --apply-all gates/known-set
  g-ks-a-admit-collision-report.sh: RED   g-ks-a-admit-collision.sh: RED
  g-ks-a-collide-everything.sh:     RED   g-ks-a-drop-the-victim.sh:   RED
  g-ks-a-refuse-by-form.sh:         RED   g-ks-a-silent-drop.sh:       RED
  g-ks-b-close-the-relation.sh:     RED   g-ks-b-narrow-the-axis.sh:   RED
  g-ks-b-refuse-the-padded.sh:      RED   g-ks-b-restate-the-forms-act.sh: RED
  g-ks-b-restate-the-forms.sh:      RED         (11/11, each GREEN before its mutation)
  g-ks-c-empty-the-reason.sh:       ROTTED — the collision reason is not where this mutant expects it
  g-ks-c-hand-roll-the-quoting.sh:  ROTTED — the escaped canonical id is not where this mutant expects it

$ sh scripts/mutants.sh --exam-residue     EXIT=0     $ git status --porcelain  (tracked: clean)
$ go test -tags gate -count=1 -p 1 ./gates/...  →  52 ok / 2 FAIL  (antipattern A03 = 14; known-set = G-KS-d)
```

**BOTH ROTS ARE INTRINSIC TO KS-4 AND I DID NOT REPAIR THEM — mutants are gates.**
`g-ks-c-hand-roll-the-quoting` anchors `strconv.Quote(canonicalOf[i])`; the whole finding is that
`canonicalOf[i]` is the **wrong id**, so that anchor cannot survive a fix. `g-ks-c-empty-the-reason` anchors
the reason as one composite string literal inside the struct; KS-4 needs a branch, so it is composed above the
literal. **Both mutations remain writable against the new source** — the escaping is still one
`strconv.Quote` call and the reason is still one assembled string with the same `"strconv"` import to delete.

**Ten of the eleven grep anchors the nine `known_set.go` mutants share are at their expected counts**, checked
before the run and re-checked after the revert; only `strconv.Quote(canonicalOf[i])` is gone.

## 6. COMMANDS RUN

```
go build ./...                                            go vet ./services/guard/
go test -count=1 ./...                                    (all green)
go test -tags gate -count=1 -v ./gates/known-set/         (15/16 arms green; G-KS-d arm 1 = H-b42-1)
go test -tags gate -count=1 -p 1 ./gates/...              (52 ok / 2 FAIL)
go test -tags gate -count=1 -v -run A03 ./gates/antipattern/   (14 entries, unchanged, none mine)
sh scripts/mutants.sh --verify-applies gates/known-set    (2 ROT, named above)
sh scripts/mutants.sh --apply-all gates/known-set         (11/11 applicable RED)
sh scripts/mutants.sh --exam-residue                      (EXIT=0)
```

The census differential ran in `/tmp/sc-ks4`, a fresh clone, at the parent and at HEAD.
The one-term gate experiment (§3 B/C) ran in the same clone and **never in the live tree**.

## 7. HOLES

- **`H-b42-1` — `G-KS-d` arm 1 is unsatisfiable; `ksdNames`'s `d.ID` term.** §3, measured three ways.
  **Reviewer's file.** Everything else in the gate is right and B/C prove it.
- **`H-b42-2` — in a chain the operator is no longer told WHICH chunk it collided with, only which one kept
  its place.** Naming the intermediate truthfully — *"a form of `[X]`, which was itself refused; the chunk
  that keeps its place is `X`"* — is strictly more informative and satisfies KS-4 **as §3c states it**, but
  arm 1 forbids naming a dropped id in **any** role, not only in the survivor role. That is a proxy wider than
  the obligation. If `H-b42-1` is fixed by removing the `ID` term, this stays: it is worth deciding
  deliberately rather than inheriting from a substring test. **Disclosed, not routed around** — I built to the
  gate.
- **`H-b42-4` — KS-4's DUAL is unasserted, and I have a measurement for it.** *A chunk recorded as refused
  must not be in the known-set the same call returns.* Under my rejected shape (§4) the product showed a chunk
  to the model **and** recorded it as refused, and **all sixteen arms stayed green**. Today that state is
  unreachable by construction — one switch — which is why I reverted rather than asked for a gate. But
  "unreachable by construction" is exactly what `24GROUND-P4` was told about the set-level decision, and the
  next person to tidy this function will not know. It is KS-4's own sentence pointing the other way.
- **`H-b42-3` — nothing asserts the walk's termination argument at the place it is stated.** Antisymmetry is
  proven in `api/grounding`'s prose and depended on by `services/guard` for a loop bound. The code is
  fail-safe if it breaks, and `24GROUND-P5` is what happens when a relation's declared domain and its real one
  drift. A cross-package obligation with no home is the `24CITE-P1` shape one more time.
- **`H-b42-5` — `chunkOf` keeps the FIRST chunk for a duplicated label and nothing observes the second.**
  Same precondition as `H-b41-4`, which prover pass 72 measured **structurally unreachable** (`TEXT PRIMARY
  KEY` in `store.go:180` and byte-identically in `ingestion/corpus.py:22`). Recorded because my diff now has a
  *second* place that assumes label uniqueness, so the deferral's blast radius grew by one site.

## 8. WHAT I DID NOT DO

- **No gate, no contract, no change-log row, no mutant.** `git diff 2a0c634a..HEAD -- gates/` is empty.
- **I did not repair the two rotted mutants**, and I did not reshape the product to keep their greps happy —
  which I considered, and which would have been writing the code to fit the exam.
- **I did not touch `OPEN-FINDINGS.md`.** Dave sets `Status`.
- **I did not touch the five untracked `drive-unmanned-*.log`** (`H-b41-7`, operator lane). Still exactly
  five; every commit this round names its paths.
- **I did not reopen `H-b40-2`.** Drop counts are identical, both sides, over 45,760 triples.
