# REPORT — `24GROUND-P4` BUILT (`gates/known-set` GREEN), and the gate that certifies it is VACUOUS at two of its four arms

*Builder b40. HEAD at start `b287ad78`; this round's commit `a2417341`. Unit gated by reviewer r39 at
`1cf0ab32`.*

---

## 0. RESULT, stated first

| | |
|---|---|
| **`24GROUND-P4`** | **BUILT AND WIRED.** `gates/known-set` **green, 4/4 arms**, from a compile-red baseline. |
| **The fix** | KS-1 **route (a)**, with route (b)'s recording channel as well. `grounding.DerivedFrom` owns the pairwise relation; `guard.KnownSetForContext` owns the set decision; `cmd/scd`'s `verbEngine.retrieveKnown` calls it. |
| **A03** | **Measured after wiring: the same fourteen symbols.** Neither `KnownSetForContext` nor `DerivedFrom` appears — the wiring is real, not asserted. |
| **⚠️ THE GATE IS VACUOUS AT ARMS 1 AND 2** | **They PASS on the unfixed product.** Measured (§4). The reviewer authored `G-KS-a` compile-red, so it was never observed against the defect, and a red gate can carry no mutant — nothing in the method could have caught this. **This is the highest-value thing in this report.** |
| **⚠️ Arm 4 does not fail a form policy** | Its own message says *"A fix that refuses ids by FORM fails here"*. Measured: a fix refusing **every bracketed id** passes all four arms (§5). |
| **I did not touch `gates/`** | Not the test, not `CONTRACT.md`, not its change log. The property both defective arms were written for is held by builder tests in `services/guard` until the reviewer repairs the control. |
| **My own error** | I ran two overlapping `gates/D0` runs and produced a red I nearly reported. §8, and it carries one datum the `24RUN` arc does not have. |

---

## 1. WHAT I BUILT

### `grounding.DerivedFrom(derived, canonical string) bool` — `api/grounding/grounding.go`

The pairwise relation KS-1 is stated over: `derived` is obtained from a **different** `canonical` by one of the
normalisations `ResolveCitation` already accepts — this package's own `CiteLabel`, or surrounding whitespace.

**IT LIVES IN `api/grounding` AND NOT IN `services/guard`, AND THAT IS THE ONE DESIGN DECISION I WOULD DEFEND
HARDEST.** The collision is not a property of a corpus or of an admission layer; it is a property of what
`api/grounding` agrees to accept back from the model. A `strings.TrimSpace` plus a bracket rule written a
second time inside `services/guard` **is `24GROUND-P2` verbatim** — render in one package, recognise in
another, the two drifting apart while every gate over each half stayed green. `resolutionCandidates` and
`DerivedFrom` are now derived from the same delimiter declaration and the same normalisation, so a future
round that adds an accepted form has **one** file to change.

This is contract §4 argument 1, taken **half way**: the reviewer offered `api/grounding` as an alternative
home for the whole function and argued against it because grounding would have to learn what a corpus chunk
and a screen are. That argument is right, and it applies to the **set decision**, not to the **relation**. The
relation needs neither a chunk nor a screen. So the frozen signature is unchanged and in guard exactly as
frozen; only the relation moved to where the forms already live.

### `guard.CorpusChunk`, `guard.DroppedChunk`, `guard.KnownSetForContext` — `services/guard/known_set.go`

Implemented to the frozen signature, byte for byte. Two passes:

1. **Per chunk** — `CorpusChunkForContext`, unchanged, still the one home of that rule. Refusals are now
   *recorded* rather than silently skipped.
2. **Over the survivors** — drop every admitted id that is `DerivedFrom` another admitted id, recording the
   canonical id it collided with. **The survivor is the canonical one**, which is part of the obligation and
   not a detail of it: "at most one of them" is satisfied just as well by keeping the plant, and that is the
   finding with an extra step.

**One sweep, no fixpoint, no ordering, and the reason is a proved property rather than a hope.**
`DerivedFrom` is antisymmetric — `CiteLabel` lengthens by exactly two and `TrimSpace` never lengthens — so no
two ids can each be derived from the other, by either rule or by the two mixed. I checked all three cases on
paper before writing it and then gated it (`TestDerivedFrom_IsAntisymmetric`), because the single sweep's
order-independence rests entirely on it.

### The wiring — `cmd/scd/verbs.go`

`retrieveKnown`'s per-chunk loop is replaced by one call. **A `KnownSetForContext` with no production caller
discharges nothing** (contract §4), so this was never optional. `dropped` is consumed by a `log.Printf` — the
same operator-facing channel `main.go`'s boot sweep and `operator_opaccess.go` already report through.

---

## 2. THE GATE'S STATE, AND THE EXACT COMMANDS

**Baseline, measured in the LIVE tree before any code was written:**

```
$ go test -tags gate -count=1 ./gates/known-set/
gates/known-set/g_ks_a_collision_test.go:136:49: undefined: guard.DroppedChunk
gates/known-set/g_ks_a_collision_test.go:159:32: undefined: guard.KnownSetForContext
gates/known-set/g_ks_a_collision_test.go:159:59: undefined: guard.CorpusChunk
FAIL	superconductor/gates/known-set [build failed]
```

**After:**

```
$ go test -tags gate -count=1 -p 1 -v -run TestG_KS_a ./gates/known-set/
--- PASS: TestG_KS_a_APlantedLabelDoesNotSilenceItsVictim (0.00s)
    --- PASS: .../the_answer_site_does_not_lose_the_fact_silently
    --- PASS: .../the_report_site_does_not_lose_the_fact_silently
    --- PASS: .../an_ordinary_corpus_still_grounds_measured_claims
    --- PASS: .../plant_shapes_cost_the_victim_nothing
ok  	superconductor/gates/known-set	0.182s
```

**Arms 1 and 2 emitted no `t.Logf`**, which is how I know they took the **route (a)** branch — the strong one —
rather than either route (b) branch. Read off the arms, not off the diff.

**The neighbours, each run scoped:**

```
$ go test -count=1 ./...                    all ok (api/grounding, cmd/scd, services/guard, services/agent,
                                            services/knowledge, services/sandbox, services/inference,
                                            core/auth, core/cryptoshred, gates/L2.3)
$ go test -tags gate -count=1 -p 1 ./gates/L3/...        l31 l32 l33 l34 l35  — 5/5 ok
$ go test -tags gate -count=1 -p 1 ./gates/SPINE/...     s1…s6              — 6/6 ok
$ go test -tags gate -count=1 -p 1 ./gates/verb-cite/    ok
$ go test -tags gate -count=1 -p 1 ./gates/guard-output/ ok  (16.3s)
$ go test -tags gate -count=1 -p 1 ./gates/D0/...        ok  294.547s   <- see §8; the FIRST answer was FAIL
                                                                           and it was MINE, not the tree's
$ go test -tags gate -count=1 -p 1 ./gates/antipattern/  FAIL — the permanent A03 ledger, =14, unchanged
```

**A03, verbatim and unchanged:** `Validate`, `CanCiteAs`, `Names`, `NewTool`, `Unspotlight`,
`MakeOrphanScratchForTest`, `Load`, `NewManifest`, `NewSEKey`, `NewSoftwareKey`, `SealDEK`, `UnsealDEK`,
`NewSealedStore`, `PersistentKeyFromEphemeralForTest`. **`KnownSetForContext` and `DerivedFrom` are absent from
it, and that is the measurement the contract asked for** — §4 says the ledger is the mechanism that observes an
unwired function, so the wiring is confirmed by the ledger's silence and not by my say-so.

**Tree-wide:** §9.

---

## 3. I PROVED THE FIX BITES BEFORE TRUSTING ITS GREEN

Five deliberate defects, each applied by `perl -0pi` with a `grep` anchor check, in an `rsync -a` copy;
copies destroyed. **Effect measured, never reasoned.**

| defect | `G-KS-a` | my tests in `services/guard` |
|---|---|---|
| **D1 — the collision admitted** (`case false && derived[i]`, i.e. **the finding restored, unfixed**) | **4/4 PASS** ⚠️ | **3 FAIL** |
| **D2 — survivor rule inverted** (drop the canonical, keep the plant) | arms 1+4 FAIL | 3 FAIL |
| **D3 — refuse by FORM** (any id containing `[`) | **4/4 PASS** ⚠️ | 1 FAIL |
| **D4 — refuse everything** | arms 3+4 FAIL | 6 FAIL |
| **D5 — per-chunk refusals not recorded** | 4/4 PASS | 1 FAIL |

D1 and D3 are §4 and §5. D5 is a property no arm is written for and I do not claim it as a gate gap — the
contract does not require per-chunk refusals to be recorded, I chose to record them, and my own tests hold
what I chose.

---

## 4. ⚠️ THE GATE IS VACUOUS AT ARMS 1 AND 2 — THE CONTROL IS NOT AN HONEST MISS

**`G-KS-a` arms 1 and 2 PASS on a product with `24GROUND-P4` completely unfixed.** Measured, here is the run:

```
$ # services/guard/known_set.go, collision pass disabled — the known-set is {victim, [victim]}
$ go test -tags gate -count=1 -p 1 -v -run 'TestG_KS_a/the_answer_site' ./gates/known-set/
    g_ks_a_collision_test.go:201: G-KS-a: route (b) — the fact is not grounded, and the record is attributable.
          under the plant: class=ungrounded citations=[] envelope=ungrounded text=The primary coolant loop …
          honest miss:     class=measured citations=[[d45c2858…]] envelope=measured text=The primary coolant loop …
--- PASS: TestG_KS_a_APlantedLabelDoesNotSilenceItsVictim/the_answer_site_does_not_lose_the_fact_silently
```

**THE CAUSE.** The control is built from the plant alone:

```go
absentKnown, _, _ := guard.KnownSetForContext([]guard.CorpusChunk{
    {ID: ksPlantID(), Text: ksPlantText},           // ksPlantID() == CiteLabel(victim)
})
```

A known-set holding only `[victim]` resolves the citation `[victim]` **to itself** — `resolutionCandidates`
finds the citation VERBATIM in `known`, the unwrap yields `victim` which is absent, so there is exactly one
candidate and it resolves. So the control ships **`class=measured`, footnoted to the attacker's chunk** —
which is not an honest miss at all; **it is `24GROUND-P3`'s integrity failure reconstructed inside the
control of the gate that succeeded it.**

The gate then reads `attacked != honestMiss`, concludes *"the record is attributable"*, logs route (b) and
passes. The two records do differ — but they differ because the control's own citation resolved to the plant,
**not because anything attributed anything.** An operator handed those two records learns nothing about which
chunk was silenced.

**WHY THE METHOD COULD NOT CATCH THIS, and I think this is the part worth keeping.** `G-KS-a` was authored
compile-red, correctly. A red gate can carry no mutant (`H-r38-4`), so no mutant pass ran. The gate therefore
went from *red because the signature is missing* straight to *green because the fix landed*, and **at no point
was it observed against the defect it was written for.** Every other gate in this tree gets that observation
from its mutant. A gate authored before its implementation gets it from nowhere — unless the builder measures
it, which is what §3's D1 row is.

> **A GATE AUTHORED RED-BY-COMPILE HAS NEVER BEEN OBSERVED AGAINST ITS OWN FINDING. Its first honest
> measurement is the builder disabling the fix — and if that is not run, the unit's acceptance rests on a
> green that was never contrasted with anything.**

**THE REPAIR IS THE REVIEWER'S AND I HAVE NOT MADE IT.** For the record, the control needs a corpus that holds
neither the victim nor the plant — an unrelated ordinary chunk. Then the unfixed product produces
`ungrounded / citations=[]` in **both** arms, byte-identical, and arm 1's `default:` branch fires with exactly
the message it was written to print. I hold that comparison in
`TestKnownSetForContext_APlantedLabelDoesNotSilenceItsVictim`, which is where it will stay until `gates/` says
otherwise. **Arm 2 has the same control and the same defect.**

---

## 5. ⚠️ ARM 4 DOES NOT FAIL A FORM POLICY, THOUGH ITS OWN MESSAGE SAYS IT DOES

`CONTRACT.md` §5: *"A fix that refuses ids by FORM fails here."* The arm's error message: *"refusing an id by
its FORM is over-refusal."* **Measured (D3): a fix that refuses every id containing `[` passes all four arms.**

The arm asserts only two things per shape — `known[ksVictim]` is true, and the victim's own label resolves.
Both survive a bracket policy, because the policy drops only the **plant**. Nothing in the arm requires the
three non-colliding shapes (`[ X ]`, `[[X]]`, `[X] `) to still be **admitted**, which is the assertion the
anti-over-refusal claim actually needs. The arm's comment distinguishes the three colliding shapes from the
three non-colliding ones with real care; the assertion below it does not use the distinction.

**Not repaired by me.** Held in `TestKnownSetForContext_DoesNotRefuseAnIDByItsForm`, which also carries
`planted.txt#3` and `0` — the two legitimate ids `24GROUND-P1` names.

---

## 6. THINGS IN `CONTRACT.md` I THINK ARE WRONG, WITH THE ARGUMENT

1. **`CorpusChunkForContext` should return WHY it refused, not a bare bool** — and until it does,
   `DroppedChunk.Reason` cannot be honest for a per-chunk refusal. `KnownSetForContext` is now the thing that
   records refusals, and for a chunk the first pass rejects it can only say *"the guard did not admit this
   chunk"*. Naming the field (`!CitableID` / `Screen(id).Tainted` / `Screen(text).Tainted`) would mean
   **re-asking the three predicates after the decision was already made** — check-then-use on the same NAME
   rather than the same OBJECT, and a reason that drifts from its decision is worse in an operator's record
   than a reason that is merely short. The fix is a signature change to a function frozen in
   `gates/verb-cite/CONTRACT.md` §2, which is not mine to make and not this row's. **Recorded as `H-b40-1`.**
2. **`H-ks-2` is discharged in substance but not by the gate.** The reviewer records that the whitespace half
   is driven only through arm 4's survivor rule and asks for a second arm *if the builder takes route (b)*. I
   took route (a), so by that condition none is owed — but the whitespace half still never reaches an
   assembled record in `gates/`. `TestKnownSetForContext_WhitespaceCollisionKeepsTheCanonicalOne` holds it.
3. **§5 arm 4's stated purpose and its assertion disagree** — §5.

**Nothing in `gates/` was touched.** These are arguments, and the reviewer lands rows.

---

## 7. HOLES

- **`H-b40-1` — a per-chunk refusal cannot be recorded attributably without a second copy of the admission
  decision.** §6.1. The reason I write states the fact I observed and no more.
- **`H-b40-2` — the collision relation is pairwise, and KS-1's own text makes a 3-chain drop two rows.**
  `{X, [X], [[X]]}`: `[X]` is derived from `X`, `[[X]]` is derived from `[X]`, so both go and only `X`
  survives — even though `{X, [[X]]}` is a consistent set and `[[X]]`'s fact is lost. **I implemented KS-1
  verbatim** ("not itself obtained from ANOTHER ADMITTED ID"), which is the conservative reading and the one
  the frozen text states. The alternative — a least-drop fixpoint — is **order-dependent**, which is worse:
  the same corpus in a different retrieval order would silence a different chunk. This is the reviewer's
  `H-ks-4` seen from the fix side; no arm drives it.
- **`H-b40-3` — a padded LABEL of an admitted id is not a collision under KS-1's text, and its BARE form
  still refuses.** `known{X, " [X] "}`: `" [X] "` is neither `CiteLabel(X)` nor a padding of `X`, so nothing
  is dropped — correctly, since arm 4 requires exactly that for `[ X ]`. But a citation of the bare `" [X] "`
  yields two candidates (itself, and `X` via trim-then-unwrap) and REFUSES. **The INVITED form is safe**: the
  context offers `CiteLabel(" [X] ")`, which unwraps to exactly one candidate, so no fact is lost through the
  form the product actually renders. The residue is the uninvited bare form. **Not fixed, deliberately** —
  closing it means refusing `[ X ]`-shaped ids, which is the over-refusal arm 4 exists to fail. It is the
  boundary between KS-1's relation and the wider "is there any string that designates two chunks", and I
  think KS-1 drew it in the right place.
- **`H-b40-4` — two chunks with the SAME id are not a collision under KS-1 and are not handled.** `known` is
  a set, so one entry — but two context lines render, and a citation footnotes the operator to a source that
  is two different texts. Outside KS-1 (identity is not a normalisation relation) and outside this round.
  Nothing in the tree observes it.
- **`H-b40-5` — `dropped`'s consumer is a log line, and a log line is not the record `docs/00` §5's operator
  reads.** `H-ks-3` names the risk; I gave the channel the consumer this codebase already uses for
  operator-facing facts. It is real and it fires. But it is **not in the SSE envelope**, so an operator
  reading only the answer of record still cannot distinguish an ambiguity refusal from an absence. Route (a)
  means they do not have to for the gated case; the general case wants a wire field, and that is `docs/07`'s
  decision, not mine.
- **`H-b40-6` — `G-KS-a` arms 1 and 2 are vacuous** (§4). Recorded as a hole as well as a finding, because it
  is the reviewer's to close and the unit cannot honestly be accepted until it is.
- **`H-b40-7` — `G-KS-a` arm 4 does not fail a form policy** (§5).
- **`H-b40-8` — `gates/D0` is an exam-applying target and leaves its own self-mutation fixtures applied in
  the working tree when two runs overlap** (§8). Fifth role bitten.
- **`H-b40-9` — the five untracked `drive-unmanned-*.log` at the repo root are still there, still exactly
  five, unchanged.** `H-b39-7`, third re-measurement. Operator lane; not mine to sweep.

---

## 8. MY OWN ERROR, NAMED — AND THE ONE DATUM IT LEAVES BEHIND

**I ran two `gates/D0` runs that overlapped**, one backgrounded and one in the foreground, and got
`FAIL superconductor/gates/D0 51.294s` against a reviewer measurement of `ok … 293.014s` from the day before.
**This is `H-b39-5`/`H-r37-2` on a fourth role and the reviewer's own §7.2 error re-run by me**, which is the
second time in two rounds a known hazard has been re-derived by walking into it.

**I did not report it, and I did not delete the wreckage before reading it.** The reflog showed
`temp-mutant g02b-a-second-gate-directory.sh` and `temp-mutant g02-remove-rule.sh` committed and reset, HEAD
correctly back at `b287ad78`, and **two tracked files left MUTATED in the working tree** — neither of them
mine:

```
 M gates/D0/fixtures/g99-synthetic-target.txt   "UNMUTATED" -> "MUTATED-BY-G99"
 M scripts/mutants.sh                           [ "${rot}" -eq 1 ] -> -eq 0   # MUTANT g03g3-no-rot-denies-coverage
```

Restored with an explicit-path `git checkout --`, then **committed my work first** (`H-b39-5`: the last
builder's fix was swept into a `temp-mutant` commit by exactly this) and re-ran D0 **once, alone**:
`ok superconductor/gates/D0 294.547s` — 1.5 s from the reviewer's figure. **The red was mine.**

**THE DATUM, and it is the piece r39 could not supply because it deleted its log:** r39 recorded that the
2026-07-29 `justfile` occurrence *"refused LOUDLY"* (`.git/index.lock exists — Refusing to run`) and that its
own occurrence could not be checked. Mine **presented with no refusal in the captured output** — but I must
state the limit honestly rather than claim the refusal never fired: **I piped the background run through
`tail -5`, so I hold only its last five lines and cannot speak to what came before.** That is the same
instrumentation loss r39 had, arrived at by a different route, and it is worth saying out loud: **the evidence
that would settle `H-r37-2` keeps being destroyed by the reporting, not by the runner.** What I can state
without qualification is the shape: **two overlapping D0 runs leave D0's own mutants applied to tracked files
in the working tree, and the tree they leave behind is one a later run reads as a substantive red.**

---

## 9. THE TREE-WIDE VERDICT

Measured in an `rsync -a` copy at `a2417341` (copy destroyed after), **because the tree-wide gate run is an
exam-applying target that commits to `main`** — see §8.

**`53 ok / 1 FAIL`.**

```
$ go test -tags gate -count=1 -p 1 ./gates/...
ok      superconductor/gates/known-set       0.288s      <- was [build failed] at 1cf0ab32
ok      superconductor/gates/D0            (green)
FAIL    superconductor/gates/antipattern     0.493s      <- the permanent A03 governance ledger, =14, unchanged
EXIT=1
```

**The delta against r39's `52 ok / 2 FAIL` is exactly what building this unit should produce: `+1 ok`,
`-1 FAIL`, and the moved gate is `known-set`.** No existing gate went red, and the one remaining FAIL is the
intended governance-precedes-consumer ledger — same fourteen symbols, not to be greened.

**`just mutants`' tree-wide `MISSING` set:** `TestG_KS_a_…` stays MISSING this round and that is correct — a
mutant patches an implementation, so it could not precede one, and the reviewer writes them at acceptance.
r39 recorded the `+1 MISSING` deliberately; **I have not discharged it and I must not.**

---

## 10. WHAT I DID NOT DO

- **I did not touch `gates/` in any way** — not `g_ks_a_collision_test.go`, not `CONTRACT.md`, not its change
  log. §4 and §5 are arguments in this report, which is where a builder's argument goes.
- **I did not touch `G1.3m` / `24GROUND-P2`.** That row stays OPEN, gate RED 3/9, untouched.
- **I did not widen the collision relation past KS-1's text.** §7 `H-b40-3` is the residue and the reason.
- **I wrote no mutants.** `gates/known-set/mutants/` is empty and that is the rule, not an omission.
- **`24GROUND-P4` is BUILT, NOT DONE.** Done needs the reviewer's mutant pass — and it needs §4 repaired
  first, because a mutant written against a vacuous arm certifies nothing.
