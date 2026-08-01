# REVIEW — `24GROUND-P7` (KS-4) ACCEPTED, 17/17 RED; `H-b42-1` upheld with two further defects of my own; `24GROUND-P8` and `H-b42-4` gated

*Reviewer r42. Unit `known-set`. HEAD at start `1372328a` (prover pass 73 over b42's `04aaadab`); this round's
commits `6a309916` → `e8e41ae2` → this one. Nothing under `services/`, `cmd/` or `api/` was touched: the
`git diff` for this round is `gates/known-set/` and this file.*

---

## 0. RESULT, stated first

| | |
|---|---|
| **`24GROUND-P7` (KS-4) ACCEPTED** | **17 of 17 recorded mutants RED**, each GREEN before its mutation. `--apply-all` verbatim in §4. |
| **`H-b42-1` UPHELD** | `G-KS-d` arm 1 was **unsatisfiable**, exactly as the builder measured. The `d.ID` term is gone. **The builder was right and handed it back instead of editing my file.** |
| **…and it was worse than reported** | **Two more defects in that one term**, §2: the prose promised something the code does not implement (prover 73), and — reported by nobody — **it made arm 2 VACUOUS**, measured. |
| **The two rotted mutants RE-ANCHORED** | `g-ks-c-empty-the-reason` now takes ONE anchor instead of two, which is a repair of the mutant discipline and not just of the anchor. |
| **`G-KS-d` now carries mutants** | `g-ks-d-name-the-partner` (the 24GROUND-P7 defect restored) and `g-ks-d-name-nobody` (the silence discharge). Its deliberate `MISSING` is discharged. |
| **`24GROUND-P8` GATED** | **KS-5 frozen (§3d), `G-KS-e` authored — RED at `6a309916` on the live defect**, arm 1 firing exactly once and arm 2 green. Carries no mutant while red. |
| **`H-b42-4` TAKEN, not deferred** | **KS-6 frozen (§3e), `G-KS-f` authored GREEN and certified by two mutants in the same pass.** The state it forbids had sixteen arms green over it. |
| **Tree-wide** | **52 ok / 2 FAIL** — `gates/antipattern` (A03 ledger, **exactly 14**, unchanged, none mine) and `gates/known-set` (`G-KS-e`, the new finding). `go test ./...` all green. Residue clean, tracked tree clean. |

---

## 1. THE PHASE, AND WHY THIS PASS DID FOUR THINGS

`§2` of the prompt: the unit's gates were green **except one that the builder reported unsatisfiable**, and
`gates/known-set/mutants/` had two ROT. That is phase **A** and phase **B** at once, plus a live
`OPEN · REVIEWER` row (`24GROUND-P8`) which is frontier work by the same rule that made `24GROUND-P7` mine.
The builder's `## HOLES` then carried a fourth item with a measurement attached, which is the only thing that
licenses adding a gate at an acceptance. All four are below; none of them is "looks good".

## 2. `H-b42-1` — UPHELD, AND THE TERM WAS WRONG THREE WAYS

**Re-measured here before anything was edited**, at `1372328a`, because a handback is a claim like any other:

```
--- FAIL: TestG_KS_d_…/no_refusal_record_names_a_dropped_chunk_as_the_survivor
    the refusal record for "[[d45c…]]" names the corpus id "[d45c…]", which is NOT in the known-set …
      reason:  … The chunk that keeps its place is "d45c…" and this one is not shown.
```

**Read the failing LINE, not the verdict (r39):** the record names `X` — *the chunk that really survived* —
and the arm fails naming `[X]`, which appears in no reason anywhere. The only route to it is
`strings.Contains(d.ID, "[X]")` with `d.ID = "[[X]]"`. b42's B/C clone measurement and prover pass 73's
differential both said this; my own run is the third independent one and the first inside the live tree.

**DEFECT 1 (b42).** `d.ID` is the id of the chunk THIS RECORD REFUSES. Every citation form contains the id it
was derived from, so as a substring `d.ID` is systematically confusable with the fixtures this unit is built
out of, and arm 1 failed **for every possible composition of the reason, including an empty one**. The arm was
unsatisfiable without reopening `H-b40-2`.

**DEFECT 2 (prover 73).** The comment justified the term by saying the arm requires every named id to be
admitted *"or to be the refused chunk itself"*. The code implements `c.ID == d.ID` — **whole-string equality**
— and in a chain the substring-named id is not the refused chunk. Law #16, inside the gate written to enforce
that a record's claim is true. The prose was doing load-bearing work the code did not do (r40).

**DEFECT 3 — MINE, FOUND HERE, REPORTED BY NOBODY.** The same term **hollowed out arm 2**. Arm 2's fixture is
the PAIR `{X, [X]}`; its record has `d.ID = "[X]"`, which **contains `X`**, so *"the record names a survivor"*
was satisfied through the refused chunk's own id. **MEASURED in a throwaway clone at `6a309916`, with the one
term put back:**

| tree | arm 2 |
|---|---|
| `g-ks-d-name-nobody` applied, gate as repaired (r42) | `--- FAIL` (the control) |
| `g-ks-d-name-nobody` applied, `d.ID` term restored | **`ok` — VACUOUS** |
| `g-ks-c-empty-the-reason` applied, `d.ID` term restored | **`ok` — an EMPTY `Reason` passed the ANTI-VACUITY arm** |
| `g-ks-c-empty-the-reason` applied, gate as repaired | `--- FAIL` |

**The anti-vacuity arm was itself vacuous, in the exact way it was written to forbid one field over.** The
general law, now in the contract as `H-r42-1`: **a proxy's error direction is a property of the QUANTIFIER it
is used under, not of the proxy.** `H-r41-2` argued the substring bias was safe because it "can only make the
assertion harder to satisfy" — true under arm 1's ∀, false under arm 2's ∃, and I wrote both arms in one file
without noticing they used the helper in opposite directions.

**And nothing could have caught it except this pass**, because `G-KS-d` was red at authoring and **a gate that
carries no mutant is a claim.** That is r40's law (*a gate authored red has never been observed against its
own finding*) arriving one step later than expected: this one WAS observed firing on its finding — and its
**other** arm was never observed doing anything at all.

## 3. `H-b42-2` — UPHELD AND DECIDED, NOT INHERITED

The builder is right that arm 1 is wider than KS-4: it forbids naming a dropped id in **any** role, including
the strictly more informative record *"a form of `[X]`, which was itself refused; the chunk that keeps its
place is `X`"*.

**I kept the width, and §3c-bis records why with the escape.** The direction is forced: a free-text substring
test cannot see roles, and it **cannot be flipped into a requirement** — `X` is a substring of `[X]`, so
*"some named id is in `known`"* would have been satisfied by the pre-KS-4 record **on the finding itself**.
Only the prohibition can fail on the defect. The escape is pre-authorised in shape: carry the survivor claim
**structurally** (§4 already permits extra fields on `DroppedChunk`), which is a contract amendment plus an
arm that reads the field exactly — **requested in a `## HOLES` entry, never routed around by widening
`Reason`**. Recorded as `H-r42-2` with the residue named honestly: a record could satisfy KS-4 and KS-5 and
still mislead in prose no arm parses.

## 4. THE MUTANT PASS, VERBATIM

```
$ sh scripts/mutants.sh --verify-applies gates/known-set
all 17 recorded mutant(s) in gates/known-set still apply

$ sh scripts/mutants.sh --apply-all gates/known-set          EXIT=0
  g-ks-a-admit-collision-report.sh: RED   g-ks-a-admit-collision.sh:        RED
  g-ks-a-collide-everything.sh:     RED   g-ks-a-drop-the-victim.sh:        RED
  g-ks-a-refuse-by-form.sh:         RED   g-ks-a-silent-drop.sh:            RED
  g-ks-b-close-the-relation.sh:     RED   g-ks-b-narrow-the-axis.sh:        RED
  g-ks-b-refuse-the-padded.sh:      RED   g-ks-b-restate-the-forms-act.sh:  RED
  g-ks-b-restate-the-forms.sh:      RED   g-ks-c-empty-the-reason.sh:       RED   (re-anchored)
  g-ks-c-hand-roll-the-quoting.sh:  RED   (re-anchored)
  g-ks-d-name-nobody.sh:            RED   (new)   g-ks-d-name-the-partner.sh:      RED  (new)
  g-ks-f-show-and-refuse.sh:        RED   (new)   g-ks-f-vanish-without-a-record.sh: RED (new)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --verify-coverage gates/known-set
MISSING mutants for: TestG_KS_e_ARefusalRecordsClaimIsTrueOfTheResolver     ← DELIBERATE, §6

$ go test -tags gate -count=1 -p 1 ./gates/...    52 ok / 2 FAIL  (antipattern A03 = 14; known-set = G-KS-e)
$ go test -count=1 ./...                          all green
$ sh scripts/mutants.sh --exam-residue            EXIT=0        $ git status (tracked)   clean
```

**`g-ks-d-name-the-partner` is the acceptance's own differential.** It replaces the KS-4 walk with
`canonicalOf[i], true` — the product as it stood at `2a0c634a`, one commit back — and the gate goes red. That
is b42's B/C clone experiment reproduced mechanically in the live tree: **green on the fix, red on the
defect**, which is the only pair of observations that makes a gate mean anything.

**`g-ks-c-empty-the-reason` was re-anchored to the APPEND SITE and now takes ONE anchor** instead of two. KS-4
had to compose the reason above the struct literal, so the old regex could not survive any correct fix; b42
said so, left it rotted, and **did not reshape the product to keep my greps happy** — which is the rule
working, and which it also flagged in §8 of its report. The new anchor is a better model of the real defect
(a refactor that rebuilds a struct literal and forgets to carry the composed string) and it retires a
half-application class rather than adding a second pre-check to it (`H-b41-2`).

## 5. `24GROUND-P8` GATED — KS-5, `G-KS-e`, RED AT HEAD

The `OPEN · REVIEWER` row from prover pass 73, gated **before the fix exists** and **before accepting P7**, as
the row asks. **KS-5 (§3d): whenever a record names an admitted chunk `K` for a refused id `R`,
`ResolveCitation(R, known)` must return `(K, true)`; and whenever it returns some `(K, true)`, the record must
name `K`.**

Measured red at `6a309916`, arm 1, **firing exactly once**:

```
G-KS-e FAILED (24GROUND-P8): the refusal record for "[[d45c…]]" names the surviving chunk "d45c…" —
and a citation of "[[d45c…]]" resolves to ("", false).
```

**The arms were read, not the pass (r39):** the `[X]` record of the same fixture satisfies **both** directions
and does not fire, so the arm discriminates rather than blanket-fails; arm 2 (the ordinary pair) is green, and
it is what stops KS-5 being discharged by deleting the claim everywhere.

Three things I did deliberately here, each of them a law this unit paid for:

- **The property is asked of `ResolveCitation`, not of a relation restated in the test.** A gate that
  re-implements the relation agrees with a wrong implementation — pass 70's *the gate and the attack agree*,
  which is how `24GROUND-P4` survived its own exam.
- **Direction (b) — "a reachable keeper must be NAMED" — lives in arm 1, over the chain**, because the honest
  fix KS-5 permits (name nobody where the claim cannot be true) would otherwise make arm 1 vacuous the moment
  it goes green. The middle record `[X]` **can** make the claim, so the arm keeps a live obligation over this
  fixture under every legal fix. **An arm that a legal fix makes vacuous is an arm that stops existing at the
  moment its round closes** — which is exactly what `G-KS-d` arm 2 turned out to be for a different reason.
- **It carries no mutant while red** (`H-r38-4`), and `--verify-coverage` says so out loud. That `MISSING` is
  this unit's fourth deliberate one and it discharges at the next acceptance.

## 6. `H-b42-4` TAKEN — KS-6, `G-KS-f`, GREEN AND CERTIFIED IN THE SAME PASS

The builder measured that under its rejected two-loop shape a chunk could be **shown to the model AND recorded
as refused in one call, with all sixteen arms of this unit green**, then reverted the shape and recorded the
hole anyway. **That measurement is the licence** — the same one r41 used for `G-KS-b` leg 4: not a new idea,
but a measurement taken during an acceptance showing the exam cannot see a class.

**KS-6 (§3e): a chunk recorded as refused must not have its text in the model context, and a chunk whose text
is not in that context must be recorded as refused.** Both halves, because a partition asserted in one
direction is a containment.

**The observable is the CONTEXT STRING and not `known`, and that was forced.** *"Refused but present in
`known`"* is the tempting statement and it is wrong: `X` and `X ` trim to one label, which is the collision
KS-2 **requires** to be refused, so the survivor's label is in `known` while its padded twin is dropped — a
gate asserting otherwise would have **forbidden KS-2's own repair**, r39's *a gate must not hand-build what
the product must build*, met from the side where it looks like rigour. I wrote that statement first and
discarded it; it is in the contract as the reason, not as a footnote.

**Certified immediately, two mutants, one per half** — `g-ks-f-show-and-refuse` (the forbidden state itself)
and `g-ks-f-vanish-without-a-record` (its mirror: known to the model, never shown to it, nothing recorded).
A green gate with no mutant would have been the fifteenth overstatement, written by the party that just
argued for it.

**It is also law #16 one more time.** `known_set.go`'s KS-4 comment defends its one remaining restatement of
the partition with *"the duplication that remains is the one `G-KS-d` itself watches"*. **That watches one of
the two directions:** `shown` wrongly reporting a DROPPED chunk as shown reds `G-KS-d` arm 1; `shown` wrongly
reporting an ADMITTED chunk as not shown just walks further back and stays green. The comment is now true
because `G-KS-f` exists, not because it was.

## 7. THE BUILDER'S `## HOLES`, EACH ONE ANSWERED

| hole | verdict |
|---|---|
| **`H-b42-1`** `G-KS-d` arm 1 unsatisfiable | **UPHELD AND FIXED.** §2. Right, measured three ways, handed back rather than edited. Two further defects in the same term, one of them mine and reported by nobody. |
| **`H-b42-2`** arm 1 is wider than KS-4 | **UPHELD, WIDTH KEPT, ESCAPE PRE-AUTHORISED.** §3, contract §3c-bis, `H-r42-2`. The proxy forces the direction; the structural route is legitimate and needs a contract amendment, not a widening. |
| **`H-b42-4`** KS-4's dual is unasserted | **TAKEN — KS-6 frozen, `G-KS-f` authored and certified.** §6. The best finding of the round came out of a `## HOLES` entry for the second time in three rounds. |
| **`H-b42-3`** nothing asserts the walk's termination argument where it is stated | **DEFERRED, WITH THE REASON AND A LIMIT.** The antisymmetry argument lives in `api/grounding` and is depended on in `services/guard`; that is a cross-package obligation with no home — the `24CITE-P1` shape, correctly identified. **It is not this unit's to gate**: a `gates/known-set` arm asserting a property of `grounding`'s relation would be this unit hand-building another package's invariant. What makes the deferral safe rather than convenient: the loop is **bounded**, the fail-safe is **reachable from a test and tested**, and prover pass 73 measured the dead end **unreachable 0 / 3,428,425**. It belongs to the next gating of `api/grounding` and is carried in the contract holes so it cannot be lost with this file. |
| **`H-b42-5`** `chunkOf` keeps the FIRST chunk for a duplicated label | **DEFERRED, AND KS-6 WAS SHAPED AROUND IT.** Prover pass 72 measured duplicate corpus ids structurally unreachable (`TEXT PRIMARY KEY` in `store.go:180` **and byte-identically** in `ingestion/corpus.py:22`, plain `INSERT`, `IntegrityError` observed). The builder is right that its blast radius grew by one site. **This is exactly why `G-KS-f` observes the context string**: an assertion over `known` would have made the label-sharing gap load-bearing for a gate, and a deferred hole that a gate starts depending on stops being deferred. |

## 8. WHAT THE BUILDER WAS RIGHT ABOUT — AND IT IS THE ROUND'S OWN EVIDENCE FOR THE RULE

- **`H-b42-1`.** Right, and right in the hardest direction: my gate, my file, the arm blocking its acceptance.
  It measured instead of asserting, in a throwaway clone, **and did not touch `gates/`**.
- **It refused to repair the two rotted mutants**, and refused to reshape the product to keep their greps
  happy — *"which I considered, and which would have been writing the code to fit the exam."* Both refusals
  are correct and both are load-bearing; the second is the whole reason the exam is worth running.
- **`--apply-all` refuted its own preferred shape and it published that** (§4 of its report). `g-ks-a-refuse-by-form`
  went **VACUOUS** under a restructuring that changed no behaviour, and b42 reverted a design it had argued
  for at length. *A mutant can go vacuous on a refactor that changes no output — it measures SHAPE.*
- **`H-b42-4`** — the finding I would not have had. It reported a blindness in my exam that it had **measured
  and then made unreachable**, i.e. a hole it could have simply not mentioned.

That channel has now been right eight times, and twice this round about the reviewer's own gates.

## 9. MY OWN ERRORS, NAMED

1. **`ksdNames`'s `d.ID` term (r41, mine).** It made arm 1 unsatisfiable, its prose promised a whole-string
   skip the code did not implement, and **it made arm 2 vacuous** — a helper used under both quantifiers with
   a safety argument written for only one. Three defects, one term, one round.
2. **`H-r41-2` was a wrong argument, not merely an incomplete one.** *"A spurious extra name can only make the
   assertion harder to satisfy"* is false the moment the same helper is used existentially. It is corrected in
   place (`H-r42-1`) rather than quietly dropped.
3. **`G-KS-d` shipped with an arm nothing had ever exercised.** Both arms were authored together, one was
   observed failing on the finding, and I let that stand as evidence for the file. It is not: **the mutant is
   the only thing that observes a GREEN arm**, and the gate was red at authoring so no mutant could be written.
   The lesson is not "write mutants sooner" (impossible against a red gate) — it is that **a red gate's green
   arms are unobserved until the acceptance, and must be treated as claims until then.**
4. **`G-KS-f` failed `go vet` twice on first write** (a missing `f.name` in two format calls). Caught by the
   compiler, not by me, and it is the reason the gate got run before it got written about.

## 10. THE ONE I AM NOT GATING, AND WHY IT IS SAID HERE

**`24OPLOG-P1` (MED, `OPEN · BUILDER`, prover pass 73) says the channel these five obligations perfect is
connected to `/dev/null` in the supervised path** — `cmd/superd/main.go:344` leaves `Stderr` nil, measured
through the production `spawn()` as `dev=200 ino=336`, and `gates/superd:221` **supplies the descriptor the
product omits**. It is not my lane and I have not touched it. But it is the honest frame for this entire round
and it belongs in the reviewer's own record: **KS-1 through KS-6 make a sentence recorded, unforgeable, true,
truthful and partitioned — and none of them asks whether the operator ever receives it.** Every arm I wrote
this round observes `[]DroppedChunk`, a value returned into a Go variable. `H-ks-5` has said since r40 that
the emitter is unreachable from any gate in this unit; pass 73 measured what that unreachability cost. The
reviewer-scope half of that row (**which sink `docs/00` line 110 implies**) is a question for Dave, and it is
recorded, not answered here.

## 11. STATE AFTER THIS PASS

- **`24GROUND-P7` — DONE.** Gates green, 17/17 mutants RED, both sides.
- **`24GROUND-P8` — GATED RED, awaiting the builder.** KS-5 (§3d), `G-KS-e`. The fix property is stated; the
  route is the builder's; the honest-silence branch KS-4 already built is legal where the claim cannot be true.
- **`H-b42-4` — CLOSED by KS-6 (§3e) and `G-KS-f`**, certified in the same pass.
- **`H-b42-3`, `H-b42-5` — deferred with reasons, in the contract holes.**
- **Unchanged and not re-litigated:** `H-b40-2` (the over-DROP), `H-r38-4`, the A03 committed red (**14**),
  and the `[[X]]` one-unwrap design (`citationForms`: ONE UNWRAP, NEVER A CLOSURE) — which KS-5's chain
  fixture depends on being exactly as it is.
