# REPORT — `24GROUND-P8` (KS-5) BUILT: the record's claim is asked of the RESOLVER, and the walk is gone

*Builder b43. Unit `known-set`. HEAD at start `3eef520d` (r42's acceptance of `24GROUND-P7`); this round's
commit `8fb2a4f9`. **Nothing under `gates/` was touched** — the `git diff` for this round is
`services/guard/known_set.go`, its two test files, `TODO-24GROUND-P8-builder.md` and this file.*

---

## 0. RESULT, STATED FIRST

| | |
|---|---|
| **`G-KS-e` GREEN, and it was RED at HEAD on the live defect** | measured before the edit, arm 1(a), firing once on the chain's leaf. |
| **The fix is a DELETION, not a repair** | `survivingCanonical` answered the wrong question. Pass 2b asks `grounding.ResolveCitation`. |
| **Measured differentially over 45,760 triples** | parent **24** KS-5(a) false claims → **0**. `records-naming-a-survivor` 6860 → 6836; `resolvable-records` **6836 both sides**. The 24 false claims became 24 honest silences and *nothing else moved*. |
| **KS-5(b) implemented on BOTH recording branches** | the obligation is over refusal RECORDS, not over collision records. **No arm anywhere covers the second one — `H-b43-1`, MEASURED.** |
| **Mutants: 14/14 surviving RED, 3 ROTTED** | all three anchor on the deleted walk. **Not repaired, and the product was not reshaped around them.** |
| **Tree-wide** | **53 ok / 1 FAIL** — `gates/antipattern` only (A03 ledger, **exactly 14**, unchanged, none mine). `go test ./...` all green. `gates/D0` green. Residue clean, tracked tree clean. |
| **Two findings handed back** | **`H-b43-1`** (the exam cannot see the pass-1 branch) and **`H-b43-6`** (`G-KS-e` arm 1(a)'s proxy would red a CORRECT product on a padded fixture). Both measured, neither routed around. |

---

## 1. WHAT WAS WRONG, AND WHY IT IS A DELETION

`G-KS-e` was red at `3eef520d`. **Read the failing line, not the verdict:**

```
G-KS-e FAILED (24GROUND-P8): the refusal record for "[[d45c…]]" names the surviving chunk "d45c…"
 — and a citation of "[[d45c…]]" resolves to ("", false).
```

The temptation is to read that as *"the walk picked the wrong chunk"*. It did not. **The walk answered a
different question from the one the record asks:**

| | question | answer for `[[X]]` |
|---|---|---|
| `survivingCanonical` | who did the collision that removed me ultimately leave standing? | `X` |
| the record's claim | what does a citation of **this id** designate? | **nothing** |

`citationForms` unwraps **ONCE and never closes** (declared design, `24GROUND-P1`), so `X` is not a form of
`[[X]]` at all. Both answers are correct answers; only one of them is the sentence the operator reads.

**And the walk could be wrong in the other direction too, which nothing had measured.** `canonicalOf[i]` is
the **first** pass-1 label `i` derives from. Where that partner is itself dropped and a **different** form of
`i` is shown, the walk follows the first one's chain straight past the chunk the resolver lands on. Same
class, opposite sign — and it would have been a second finding of this class, had the same commit not
dissolved it by deleting the walk.

> **[b44 EDIT, `H-r43-3`.]** That sentence originally ended by MINTING a new finding id for the
> opposite-sign case. It routed to no row in `OPEN-FINDINGS.md` — correctly, because there was nothing
> left to route: the walk it describes was deleted in the same commit. **The id is removed and the class
> is stated in prose; no finding is lost, which is the only condition under which `G0.9` tolerates this
> route.** Nothing else in this file is altered. `REVIEW-24GROUND-P8-accept.md` §8 and its `## HOLES`
> quote the original wording and therefore still carry the id, so `G0.9` remains RED on that file alone;
> that half is the reviewer's and I do not edit it (`H-b44-2`).

So there is nothing in the walk to repair. §3d of the contract already said where the answer lives: *"IT IS
DERIVED FROM THE RESOLVER, WHICH IS THE POINT."* `survivingCanonical` and its `derivedFrom` map are deleted,
and pass 2b asks `grounding.ResolveCitation(c.ID, kept)`.

**This is `24GROUND-P5`'s own fix arriving one package over.** There, `DerivedFrom` hand-restated
`citationForms` and recognised 10 of the 90 strings the package accepts. A second traversal of the citation
relation in `services/guard` is that defect with the packages swapped, and it is the copy that would agree
with a wrong implementation (pass 70).

## 2. WHERE `kept` COMES FROM, AND WHY IT IS NOT A SECOND PARTITION

The resolver needs the **final** known-set, and `known` is written inside the record loop, so the record
cannot be composed against it in the same pass. Two routes existed and I did not take the obvious one:

- **Build `known` first and let the switch merely render it.** This is the shape b42 wrote, measured and
  reverted (`H-b42-4`), and it is what `G-KS-f`/KS-6 now forbids: it moves the decision out of the switch, so
  a defect at the switch shows a chunk to the model AND records it as refused. **KS-6 existing is a reason to
  keep the single switch, not a licence to add a second decision beside it.**
- **Project the known-set from `shown`** — the closure pass 2b already had, and which the file already names
  as its one deliberate restatement of the partition. **Taken.**

**The projection is safe because both directions of a disagreement are ARMS, not arguments.**
`ResolveCitation`'s codomain is exactly `kept`, so:

| if | then | which reds |
|---|---|---|
| `kept ⊋ known` | the record names a chunk this call did not return | **`G-KS-d` arm 1** |
| `kept ⊊ known` | the record falls silent where a citation does reach a survivor | **`G-KS-e` arm 1(b), arm 2** |

The switch remains the only place a chunk is admitted, and `known[admitted[i].label] = true`,
`context.WriteString(admitted[i].line)`, `case derived[i]:` and both recording branches are byte-identical to
`3eef520d`.

## 3. KS-5's SECOND DIRECTION BINDS THE PASS-1 BRANCH, AND I IMPLEMENTED IT THERE TOO

§3d: *"whenever `ResolveCitation(R, known)` returns some `(K, true)`, **the record** must name `K`"* — over
refusal **records**, not over collision records. `G-KS-e` arm 1 quantifies the same way: `for _, d := range
dropped`, every record, whatever branch composed it.

**It is reachable from a real corpus.** Plant `[X]` beside `X` with injection-tainted text: `[X]` is refused
by `Screen` and never reaches pass 2 at all, while `ResolveCitation("[X]", known)` goes on designating `X`.
The operator is told *"the guard did not admit this chunk"* and not told that a citation of that id now lands
somewhere else entirely. So the pass-1 record names the keeper too, in a clause careful to claim only what is
true — **a different chunk this call kept, never a place this one's text went**:

```
the guard did not admit this chunk for the model context (not an identifier, or the screen refused its
id or its text). A citation of this id designates "d45c…", which this call did keep — a different chunk,
not this one's text.
```

**A fix at one site is a hypothesis about a CLASS** (law #4). The class here is *refusal records that make,
or omit, a claim about what a citation of their id reaches* — and it has two members.

## 4. THE PROSE CHANGED WITH THE MECHANISM, AND ONE CLAUSE IS NOW ASSERTED RATHER THAN INHERITED

The silence branch used to end *"…and following that back did not reach a chunk that stayed"* — a description
of the deleted walk. Law #16 the other way round: prose that outlives its code. It now reads:

```
The chunk that keeps its place cannot be named: a citation of this id designates no chunk this call
kept. The chunk this one collides with was itself not shown.
```

**The second sentence is emitted only when `!shown(canonicalOf[i])`, and that is the whole reason
`canonicalOf` survives the round.** It is a different fact from *"no keeper was found"* — it is the
**actionable** half, telling the operator the entire chain went rather than leaving them to infer it. It
would follow from `!survivorFound[i]` by an argument about the relation and the resolver reading the same
forms; **an argument is not what the code establishes**, so it is asked of `shown` directly. `canonicalOf` is
now that one clause's input and nothing else, and its comment says so.

**This branch was a fail-safe for a dead end antisymmetry said could not happen. `24GROUND-P8` made it the
live path.** An unreachable fail-safe that becomes the ordinary case is worth naming: the previous round
tested it through an exported seam because the product could not reach it, and now the chain's leaf does.

## 5. THE EXACT COMMANDS, VERBATIM

```
$ go test -tags gate -count=1 -run TestG_KS_e ./gates/known-set/      # BEFORE THE EDIT
--- FAIL … /a_named_keeper_is_the_chunk_a_citation_of_the_refused_id_reaches      (arm 1(a), once)

$ go test -tags gate -count=1 -p 1 ./gates/known-set/                 ok    (all 6 gates)
$ go test -tags gate -count=1 -v -run 'TestG_KS_[cdef]' ./gates/known-set/
      8 subtests RUN, 8 PASS — no skips, every arm executed
$ go test -count=1 ./...                                              all green
$ go test -tags gate -count=1 -p 1 ./gates/...                        53 ok / 1 FAIL (antipattern, A03 = 14)
$ go test -tags gate -count=1 -p 1 ./gates/D0/                        ok  296.9s
$ sh scripts/mutants.sh --verify-applies gates/known-set              3 ROTTED (§7)
$ sh scripts/mutants.sh --apply-all gates/known-set                   14/14 RED, each GREEN before its mutation
$ sh scripts/mutants.sh --verify-coverage gates/known-set             MISSING: G-KS-c, G-KS-d, G-KS-e
$ sh scripts/mutants.sh --exam-residue                                EXIT=0
$ git status (tracked)                                                clean
```

**`gates/D0` was RED on my first tree-wide run and it was MY DIRTY TREE, not a finding.** Its restore check
saw three modified tracked files and refused to report a verdict — correctly, and it named the exact paths.
Re-run after the commit: **green in 296.9s**. Recording it because the message reads like lost source and the
first instinct is to go looking for one.

**`--apply-all` also hit `fatal: Unable to create '.git/index.lock'` on `g-ks-b-restate-the-forms-act`**, and
the runner did the right thing — *"temp-commit did not land … NOT resetting"*, leaving the tree untouched
rather than resetting over a lock it did not own. Re-run singly: **RED**. `drive.sh` is live in this repo, so
that collision is a standing hazard for any mutant sweep, not a one-off.

## 6. WHAT I MEASURED RATHER THAN ARGUED

**6.1 The differential, over the census space (66 ids, 45,760 triples, 6,860 records).** The census now asks
KS-4 **and** both directions of KS-5 in one sweep, because a census that measures only the obligation the
last round closed will keep saying yes — it reported `C1 = 0` at the parent while 24 records were lying.

| | KS-4 misattributions | KS-5(a) false claims | KS-5(b) silent claims | records naming a survivor | resolvable records |
|---|---|---|---|---|---|
| parent `3eef520d` | 0 | **24** | 0 | 6860 | 6836 |
| this commit | 0 | **0** | 0 | **6836** | **6836** |

**The accounting closes exactly**: 6860 − 6836 = 24. The twenty-four false claims became twenty-four honest
silences, `resolvable-records` did not move, and no record that could truthfully make a claim stopped making
one. That last column is the anti-vacuity control — a fix that discharged KS-5 by falling silent everywhere
would show it collapsing, and it does not.

**6.2 That `G-KS-e`'s newly-green arms are OBSERVED, in a throwaway clone at `8fb2a4f9`.** r40's law says a
gate's green arms are claims until something fires them, and `G-KS-e` carries no mutant yet, so I fired them:

| perturbation | `G-KS-e` |
|---|---|
| control (unperturbed) | `ok` |
| **the record names NOBODY, ever** | **`--- FAIL` arm 1(b) — on the CHAIN's `[X]` record — AND `--- FAIL` arm 2** |

So arm 1 keeps a **live obligation over its own fixture under the fix**, which is precisely what r42 designed
it to do (*"an arm that a legal fix makes vacuous is an arm that stops existing at the moment its round
closes"*). Arm 1(a) is already proven to bite by the baseline red at the parent. **Both directions observed;
the clone is deleted; `gates/` was not touched.**

**6.3 And my own first probe of that was WRONG, which is worth the line.** The perturbation silently did not
apply — `\[i\]` inside a perl `\Q…\E` is a literal backslash, not an escaped bracket — and the gate reported
`ok`. **A green over a mutation that never landed is indistinguishable from a green over one that did**,
which is `g-ks-a-silent-drop`'s half-application rot arriving in my own hands. `git diff --stat` caught it.
Every perturbation above was confirmed applied before its verdict was read.

## 7. THE MUTANT ROT — PREDICTED FIRST, THEN MEASURED, AND **NOT REPAIRED**

I grepped every anchor in `gates/known-set/mutants/*.sh` **before** editing, because a rot discovered
afterwards is a rot I might be tempted to design around. Three were predicted and three rotted:

| mutant | the anchor that fails | what it needs |
|---|---|---|
| `g-ks-d-name-the-partner` | ROT pre-check: `survivingCanonical(canonicalOf[i], derivedFrom, shown)` ×1 | it mutates **the walk** into naming the collision partner. The walk is gone. The equivalent defect at `8fb2a4f9` is `survivor[i], survivorFound[i] = canonicalOf[i], true` — one line, same historical shape, and `canonicalOf[i] = other` **still exists** for it to anchor the second pre-check on. |
| `g-ks-d-name-nobody` | guard-the-diff: the same call ×1; and its regex over the `reason +=` clause | the clause moved: the escaping is now composed once above the switch as `named`, so the survivor clause reads `reason += "The chunk that keeps its place is " + named + " and this one is not shown."` The `strconv` import now has ONE use (`named`), so its two-anchor shape still works. |
| `g-ks-c-hand-roll-the-quoting` | guard-the-diff: the same call ×1; `strconv.Quote(survivor[i])` ×1 | `strconv.Quote(survivor[i])` **still exists, exactly once**, at the new composition site. Only the walk guard needs re-aiming. **r42 wrote of this file's last re-anchoring that "no fix for that row could have left this anchor standing" — that is now true twice, for the same reason.** |

**14 of 17 keep their anchors, and that was a constraint on the fix's SHAPE, never on its content.** The
switch, its three cases, `known[admitted[i].label] = true`, `context.WriteString(admitted[i].line)`, both
`dropped = append(dropped, DroppedChunk{` sites and `if grounding.DerivedFrom(admitted[i].label, other) {`
are untouched **because the fix has no business touching them** — not because they are grepped. The one place
I chose a layout deliberately was keeping the pass-1 record's multi-line struct literal instead of collapsing
it, and that is the layout it already had; collapsing it would have been a gratuitous diff that happened to
break a count.

**I did not repair the three, and I did not reshape the product to keep their greps standing** — which I
considered, and which would have been writing the code to fit the exam. `gates/` is the reviewer's in its
entirety and a mutant is a gate (`docs/03` §3). The tool says so itself: *"the builder reports it and does not
repair it."*

`--verify-coverage` reports `MISSING` for `G-KS-c`, `G-KS-d` and **`G-KS-e`**. The first two are the rot
above. **`G-KS-e`'s is r42's own deliberate `MISSING` discharging exactly as declared** — a mutant cannot be
written against a red gate, and it is green now.

## HOLES

### `H-b43-1` — THE EXAM CANNOT SEE THE PASS-1 REFUSAL BRANCH. **MEASURED.** (LOW · REVIEWER)

`G-KS-e` arm 1 quantifies over **every** record in `dropped`, but its fixture (`ksdChain()`) refuses
everything through the collision rule — no chunk in it is refused by pass 1. So KS-5(b) over the pass-1
branch is asserted by **no arm anywhere**.

**Measured, in a throwaway clone at `8fb2a4f9`:** removing the KS-5(b) clause from the pass-1 branch leaves
**all six gates of this unit GREEN**. Only my own `TestKS5BindsThePassOneRefusalBranchToo` fires.

```
=== the whole known-set unit, with KS-5(b) removed from the pass-1 branch ===
ok  superconductor/gates/known-set   0.535s
```

That is `H-b42-4`'s shape one round later: I implemented an obligation against the CONTRACT text rather than
against a red, and **an obligation nothing observes is an obligation the next refactor removes**. r41's law
one more time — *a property gated at a level where its failure mode cannot occur is not gated* — and here the
level is the **branch**.

**The fixture is one field**: give the chain's middle chunk text the injection screen refuses, and `[X]` is
refused by pass 1 while a citation of `[X]` still designates `X`. **I did not write it: it is an arm, and
arms are the reviewer's.**

### `H-b43-6` — `G-KS-e` ARM 1(a) WOULD RED A **CORRECT** PRODUCT ON A PADDED FIXTURE. **MEASURED.** (MED · REVIEWER)

**This one found me rather than the other way round**, and it is the most important thing in this report.

My census reported 14 KS-5(a) violations against the **fixed** product. They are not product defects. Over
the corpus `{" Y", "  Y", "[  Y]"}`:

- `" Y"` and `"  Y"` are **not** derived from each other (`citationForms(" Y") = {" Y", "Y"}`), so both are
  admitted and both are in `known`.
- `"[  Y]"` is derived from `"  Y"` and is dropped. `ResolveCitation("[  Y]", known) = ("  Y", true)`.
- The record correctly names `"  Y"`. **`ksdNames` is `strings.Contains(d.Reason, id)`, and `" Y"` is a
  substring of `"  Y"`** — so arm 1(a) reads the record as ALSO naming `" Y"`, which is in `known` and is not
  the resolver's target, and **fires on a product that is right.**

Measured verbatim against arm 1(a)'s own predicate:

```
dropped "[  Y]" -> ResolveCitation = ("  Y", true)
ARM 1(a) WOULD FIRE: record for "[  Y]" 'names' " Y"; resolves to ("  Y",true)
  substring-names " Y":  true  | quoted-names: false
  substring-names "  Y": true  | quoted-names: true
```

**`H-r42-1` needs one more clause.** It says a proxy's error direction belongs to **the quantifier** it is
used under. It also belongs to **the predicate**: `G-KS-d` arm 1 and `G-KS-e` arm 1(a) are both universally
quantified over the same records with the same proxy, and the bias is safe in one and fatal in the other —

| arm | what a spurious extra name must satisfy | safe? |
|---|---|---|
| `G-KS-d` arm 1 | be **in `known`** | **yes** — `" Y"` is admitted, so it passes |
| `G-KS-e` arm 1(a) | be **THE RESOLVER'S TARGET** | **no** — there is only one target, and the spurious name is not it |

**Why nothing has seen it:** arm 1's fixture is `{X, [X], [[X]]}` and arm 2's is the pair — **no padded ids in
either**, so the failure mode cannot occur. `G-KS-b` is the unit's padded-id gate and it does not use
`ksdNames`. The arm is satisfiable on its own fixture, so `G-KS-e` is honestly green; it is **latent**
unsatisfiability that one fixture line would expose — and KS-2 is *about* padded collisions, so that line is
a natural thing for a later round to add.

**I am not proposing the escape, because both obvious ones are wrong** and this is the reviewer's call:
tightening `ksdNames` to a quoted match would freeze `strconv.Quote` as the escaping route, which `H-r41-2`
and §3c-bis explicitly refuse; narrowing the fixture to unpadded ids would be gating the property where it
cannot fail, which is the thing the arm was written to stop doing. **The structural route §3c-bis already
pre-authorises — carrying the survivor claim as a FIELD of `DroppedChunk`, which §4 permits — dissolves it
completely**, because a field read exactly is not a substring test at all. That is a contract amendment plus
an arm, requested here and not routed around.

*(My census uses `strconv.Quote(id)` and says in its own comment why a gate may not.)*

### `H-b43-2` — THE SHARED PREFIX'S "admitted from this same retrieval" IS STILL LOOSE (LOW · REVIEWER)

The collision reason's prefix says the id is a citation form the resolver accepts *"for another chunk
admitted from this same retrieval"*. In the silence branch that chunk was admitted by **pass 1** and then
dropped by pass 2 — prover pass 73's **C2 = 337** is exactly this clause. The suffix now corrects it in the
same sentence (*"The chunk this one collides with was itself not shown"*), so the record **as a whole** is not
false; the clause read alone still is. **Nothing gates prose, which is the point of the hole** — and it is the
residue `H-r42-2` already names honestly.

### `H-b43-3` — `canonicalOf`'s `break` IS NO LONGER OBSERVED BY ANYTHING (INFO)

With the walk gone, the pass-2 sweep stops at the **first** partner and nothing depends on which one that is,
except `H-b43-2`'s clause via `shown`. Recorded so a future reader does not restore state believing the
choice was load-bearing. **It was load-bearing until this commit and is not now.**

### `H-b43-4` — `H-b42-3` SHRANK BUT DID NOT CLOSE (INHERITED)

The antisymmetry argument that made the walk terminate lived in `api/grounding` and was depended on here.
**That dependency is discharged by deletion: there is no loop left in `known_set.go` to terminate**, and the
bounded fail-safe and its test are gone with it. `H-b42-3` itself is **NOT closed** — the same relation still
decides who is dropped — and r42's deferral to the next gating of `api/grounding` stands.

### `H-b43-5` — `24OPLOG-P1`, AND IT IS THE HONEST FRAME FOR THIS WHOLE ARC (MED · BUILDER, not this pass)

Everything KS-1 … KS-6 make recorded, unforgeable, true, truthful and partitioned is observed by this unit
only as `[]DroppedChunk`, **a value returned into a Go variable**. Prover pass 73 measured the supervised
path's `Stderr` as `/dev/null` (`cmd/superd/main.go:344`, `dev=200 ino=336`), with `gates/superd:221` and
`run.sh:151` both supplying the descriptor the product omits. **Six obligations on a sentence nobody
receives.** I took the gated row first because it was gated; this is at the top of my queue and it is the
next thing I build unless the reviewer says otherwise.

## 8. WHAT I THINK IS WRONG IN `GATES.md` / `CONTRACT.md`

**Nothing in §3d.** KS-5 is stated over the right observable, in both directions, and stating it over
`ResolveCitation` rather than `DerivedFrom` is what made the fix a deletion instead of a patch — I would not
have found the second failure direction (`canonicalOf` skipping past the resolver's target) from a weaker
statement.

**One correction owed, and it is `H-b43-6`:** `H-r42-1` as written in §3c-bis is still incomplete. *"A
proxy's error direction is a property of the QUANTIFIER it is used under"* is true and insufficient — it is a
property of the **quantifier and the predicate together**, and `G-KS-e` arm 1(a) is the counterexample:
same ∀, same proxy, same records, opposite safety. The r42 round learned the lesson from an ∃/∀ split and
generalised it one step short. **The row belongs in the contract at the reviewer's pen, not mine.**
