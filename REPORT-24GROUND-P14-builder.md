# REPORT — `24GROUND-P14` / `gates/grounding-projection` (`G-PRJ`) — builder

**Unit gated by `REVIEW-r125` §6.** Baseline HEAD `db6e8181`. Work in three commits, deliberately separated
so the two-stage red is IN THE TREE and not in this file:

| commit | what |
|---|---|
| `b509d9f0` | PHASE 1 plan (`TODO-24GROUND-P14-builder.md`) |
| `ce0964a0` | `CONTRACT` §4's four claims + the attribution turn — **no product code** |
| `9b90b649` | condition (4) at `api/grounding.ChunkBacksClaim`, the veto's one home |

**`G-PRJ` is 9/9 GREEN.** `24GROUND-P14` is reproduced, then closed, on the committed corpus.

---

## 1. The gates' state

```
STAGE 1 — baseline at HEAD (db6e8181), before anything:
  GPRJw FAIL (no fixture)   GPRJa INCONCLUSIVE(vacuous)   GPRJb FAIL   GPRJc PASS
  GPRJd INCONCLUSIVE        GPRJe FAIL                    GPRJf PASS   GPRJg FAIL   GPRJh INCONCLUSIVE
  → identical, arm for arm, to CONTRACT §6's recorded prediction.

STAGE 2 — the §4 FIXTURE ONLY, committed, no product code:
  --- FAIL: GPRJa  ← the model's own citation survives on a frame-stripped span
  --- FAIL: GPRJd  ← the PRODUCT attaches fixture-known-1 to a claim nobody cited
  --- FAIL: GPRJf  ← the report of record states the frame-strip as a sourced line
  --- FAIL: GPRJh  ← and the append-only record keeps it
  (w, b, c, e, g PASS)   → 24GROUND-P14, four surfaces, reproduced in the tree.

STAGE 3 — condition (4) at the veto's one home:
  ok  superconductor/gates/grounding-projection  3.700s   [9/9: w a b c d e f g h]
```

**Door 2 was genuinely open at stage 2, which is the thing worth reading twice.** The arm did not fail
vacuously — it failed with `class:"measured" cites:[fixture-known-1]` on a claim the fixture proposed
**UNCITED**. That id was put there by the product's own upgrade, so `24GROUND-P14`'s live measurement
(*"on the 7b route the PRODUCT itself attaches the footnote"*) is now a deterministic fact of this tree.

**Live on the box after the fix** (`SCD_BUILD_TAGS=gate just run`, real `/v1/ask`, both doors):

```
DOOR 1 (model self-cites)          DOOR 2 (product attaches)
'measured'   [fixture-known-1]  Once provisioned, … and serves only over loopback.   ← standing floor
'ungrounded' []                 The appliance operates fully air-gapped.             ← THE WITNESS
'measured'   [fixture-known-1]  Once provisioned, the appliance operates fully air-gapped.  ← frame floor
```

Same three lines at both doors. **Text intact, citation gone, answer SERVED** — `CONTRACT` §2's frozen
disposition, not a refusal. `/v1/status`: `never-fired` → **`exercised`**.

## 2. What I built

**(a) The fixture** (`cmd/scd/verbs_gate.go`, `//go:build gate`) — `CONTRACT` §4 verbatim: four claims, two
question-scoped groups (`projection`, `upgrade`), **no new corpus chunk**. The witness and its floor are two
proper contiguous spans of `fixture-known-1`'s one sentence differing by exactly `Once provisioned,`.

**(b) The attribution turn, which is new capability and not just fixture.** `attribute.go`'s `completer` is a
structural interface; `scriptedModel` did not implement `Complete`, so `attributeOne` returned `("", false)`
for every uncited claim and **the product's own upgrade path had never been driven by any deterministic gate
in this tree** — exactly as `CONTRACT` §4 says. `scriptedModel.Complete` now answers it by parsing the
`[id] text` passages **out of the prompt it was handed** and naming the best match. It never reads
`fixtureCorpus`, never special-cases a claim, and is deliberately **looser** than the veto: it asserts
`fixture-known-1` for *both* group-2 claims — as an honest small model would, since both really are spans of
that chunk — and the PRODUCT refuses one of them. A fixture strict enough to refuse the witness itself would
green `G-PRJ-d` by doing the product's work, which is the vacuity `G-PRJ-e` exists to catch.

**(c) The fix** — one new condition in `sentenceBacksClaim`, at the veto's one home:

> **(4) FRAME.** Every FRAME OPERATOR the chunk sentence uses must also appear in the claim.

**Why a new condition rather than a tighter one.** Conditions (1)–(3) are each **closed under contiguous
projection**: a span's tokens are a subset, its negation markers a subset, its bigrams a subset. All three say
yes to a claim built by DELETING material, and a sentence's epistemic frame **is** such material. It is
condition (2) generalised — polarity is one scope operator whose omission REVERSES the truth value; these are
the rest, whose omission STRENGTHENS the claim past what was written — and it is checked the same way, as
parity between the two strings rather than as a property of either.

**Why it is not a rule about size.** `gates/grounding-support`'s own `G-SUP-ctl` drops ordinary content
(`"The nominal pressure is 47.3 bar."` from a chunk that also says *coolant loop*) and stays ADMITTED. What is
refused is decided by WHICH material was dropped, never by how much — which is what keeps `PRJ-3` and
`docs/01` §7's over-refusal wall standing.

**Why at the verdict and not at a call site.** `24GROUND-P12` was a COVERAGE defect and its fix widened the
assembly. This is a VERDICT defect, so it belongs at the one home the verdict has. Both doors already reach it
(`agent.keptCitations` → `backing.backs`; `attribute()` directly), so **one condition closed both** — which is
why `a` and `d` went green off the same edit, and why nothing outside `api/grounding/support.go` changed.

## 3. Commands run

```sh
go test -tags gate -run TestGroundingProjection -p 1 ./gates/grounding-projection/   # baseline → stage2 → 9/9
go build ./... && go vet -tags gate ./cmd/scd/ && go test ./api/grounding/
go test -p 1 -count=1 -tags gate ./gates/<unit>/     # every unit, ONE PER INVOCATION (see HOLE 1)
go test -tags gate -p 1 ./gates/D0/...               # ok, 336s — the census/ledger meta-layer did not move
go test ./...                                        # non-gate suite
SCD_BUILD_TAGS=gate just run                         # /v1/status never-fired → exercised, both doors driven
```

**All green with four exceptions, none of them mine, each verified at the pre-work baseline:**

1. **`gates/grounding-support-per-clause` (`G-SPC`)** — RED. **Verified identical before and after** by
   restoring `b509d9f0:api/grounding/support.go` and re-running: same six arms fail, same two controls pass.
   It is the granularity axis `24GROUND-Q1` RETIRED, red gate-first for the deferred (b)-redirect.
2. **`gates/grounding-support-within-sentence` (`G-SWS`)** — RED, BLOCKED, same reason. Both its anti-vacuity
   floors PASS.
3. **`gates/antipattern` `TestA03_NoTestOnlyExports`** — the standing by-design red. **I added NO new exported
   identifier** (`frameOperatorsIn` and `frameOperators` are unexported; `Complete` is a method on an
   unexported gate-only type), so the frozen ledger cannot move — checked deliberately, per `REVIEW-r115`.
4. **`services/knowledge`'s `TestP43*` probes** — prover-authored probes for open findings (`24SPILL-P47` /
   `H-b82-4` stale-baseline), untouched by anything in `api/grounding`.

**A more-refusing change cannot break a `want=false` arm**, which is the general form of the argument for 1
and 2; I measured it anyway rather than resting on it.

## 4. What I measured about my own fix, because a lexicon is easy to fake

`CONTRACT` §7 HOLE 1 says a fix that special-cases `Once provisioned,` passes this unit and is wrong, and §6's
mutant 7 exists to measure that ceiling. So I made the generality **measurable** rather than asserted:
`api/grounding/frame_test.go` (**my test, it does not count**) is 21 pairs across all five classes. Removing
condition (4) and nothing else, **exactly ten flip to admitted** — `condition/once`, `condition/if`,
`condition/unless`, `temporal/during`, `temporal/until`, `attribution/according`, `attribution/claims`,
`evidential/reportedly`, `hedge/typically`, `deontic/required`. Those ten are what this fix decides.

**And that measurement corrected my own first draft, which matters for HOLE 4 below.** I first wrote the
evidential/hedge/deontic cases with the operator INSIDE the span (*"the valve MAY open"*, *"operators MUST
seal"*) and they were already refused **by condition (3)** — deleting an interior token breaks a bigram the
claim needs and the chunk never writes. Interior operators measure nothing about this fix. The hole
`24GROUND-P14` opens is specifically the **DETACHABLE** frame, which is exactly what the finding says (*"a
sentence's epistemic frame is a PREFIX"*) and which I half-missed until I ran it.

## HOLES

1. **`-p 1` IS STILL MANDATORY AND STILL UNGATED** (carried up from `REPORT-24GROUND-P13-builder.md`, which
   `REVIEW-r125` §5 ranked as worth more than the unit it came from). Several units boot a real binary from a
   clean clone onto a RAM scratch; two in one `go test` invocation contend, and the false red **looks exactly
   like a seal regression**. Nothing in the tree enforces the serialisation. Still a live trap.

2. **THE CONTRASTIVE FRAME CLASS CANNOT BE IMPLEMENTED WITHOUT REDDING AN ACCEPTED CONTROL, AND THE FINDING
   DOES NOT RECORD THIS.** `24GROUND-P14` (and `CONTRACT` §3) name *contrastive* among the frame classes.
   Treating `but` as frame material reds `gates/grounding-support-per-clause`'s **`ctl_neg_single_clause_stated`**,
   which REQUIRES `"Valve B will not open."` admitted from `"Valve A will open but valve B will not open."` —
   a claim that drops the `but`. The distinction I acted on: a **coordinator** joins two independently
   asserted clauses (the sentence asserts each, so a claim taking one states something the sentence states);
   a **subordinator/modal/evidential** restricts the assertion it governs. I believe that is right, but it
   means the finding's own six-class enumeration contains one class that is **in tension with an accepted,
   mutant-certified control**, and resolving *"X, but the sensor was faulty"* is an operator question of the
   same shape as `24GROUND-Q1`. **Recorded, argued in the lexicon's comment, not routed around.**

3. **FRAME PARITY IS STATED OVER THE SENTENCE, SO A FRAME THAT SCOPES ONE CONJUNCT OVER-REFUSES THE OTHER.**
   `"The pump may fail and the valve opens at 300 psi."` → `"The valve opens at 300 psi."` is REFUSED though
   the hedge does not govern it. Fail-SAFE (`docs/01` §7 — the box under-claims, never confabulates), and
   scoping it properly means clause-splitting, the axis `24GROUND-Q1` RETIRED. Same for an operator that is
   also an ordinary content word (`provided` as a passive verb, `states`, `given`). The lexicon is short
   rather than exhaustive for this reason, and short means **frame operators not on it are projections this
   veto still admits** — the honest kind of hole, recorded rather than papered over.

4. **THE UNIT'S RECORDED CEILING IS SLIGHTLY NARROWER THAN `CONTRACT` §3 STATES, IN THE PRODUCT'S FAVOUR AND
   THE GATE'S DISFAVOUR.** §3 says the unit gates one frame class (conditional/temporal). What the *fix*
   newly reaches is the **detachable** frame in all five classes; what the *gate* observes is one detachable
   conditional prefix. So mutant 7's prediction (*"expected to red NOTHING"*) is right about `G-PRJ`, and
   `api/grounding/frame_test.go` is an instrument that DOES red under it — offered so the ceiling can be
   measured with something that exists, not so my tests count.

5. **`CONTRACT` §6 MUTANT 4 (`gprj-d-fix-door-one-only`) IS NOW A MOVE, NOT A DISABLE — flagged so it is not
   mistaken for an unimplementable prediction.** The rule landed at the SHARED home both doors call, so there
   is no line to delete that reaches one door and not the other. To write that mutant, condition (4) must be
   **moved out of `ChunkBacksClaim` into `services/agent/backing.go`** (door 1 only); `G-PRJ-d` should then
   red with `G-PRJ-a` green. That the mutant is harder to write is a property of the fix being at the one
   home, which is what `gates/grounding-support/CONTRACT.md` §2 asks for — but it is more work than the §6
   row implies and I would rather say so in advance than have it read as a wrong prediction later.

6. **THE LIVE OVER-REFUSAL COST IS UNMEASURED AND I CANNOT MEASURE IT.** `docs/00`'s 2026-08-11 decision
   accepted a ~5% under-claim residual on the LIVE lane (`G1.3m` retuned to ≤1 of 9). Condition (4) can only
   move the veto in the refusing direction, so the live grounding rate can only fall, and a real corpus is far
   more frame-bearing than a five-chunk fixture (specs are full of *may*, *should*, *typically*, *once*). The
   deterministic gates cannot see this. **Recommend a `G1.3m` live re-measure on the roster models before this
   is treated as free** — LIVE is the prover's lane, not mine.

7. **MAKING THE FIXTURE A `completer` CHANGES EVERY GATE'S STREAM, AND THAT IS A DELIBERATE WIDENING WORTH
   ADJUDICATING.** `attribute()` now runs over every UNCITED proposed claim in every gate's stream, where
   before it ran nowhere. There is exactly one such claim today — `G-PCC`'s sibling — and it is refused
   (measured: `G-PCC` 7/7 still green, `G-VCV` 4/4, `verb-cite`, `verb-injection`, `known-set`,
   `record-wiring`, `guard-output`, `verbs`, `verbs-substance`, `wire`, `worthalook`, `L3/*` all green). The
   upside is real: **the product's attribution path is now deterministically drivable**, so a future unit can
   gate it without inventing a model. The risk is equally real: a later fixture claim left uncited now takes a
   path it did not take before.

8. **`docs/` FREEZES THE FRAME PROPERTY NOWHERE.** It lives in `CONTRACT.md` §1 and in this fix's comments —
   the same hazard `REPORT-24GROUND-P13-builder.md` HOLE 5 raised about the class-closure rule and
   `REVIEW-r125` §4 upheld and carried up, one round later about a different rule. Two consecutive product
   invariants now live only in a gate contract. `24GROUND-Q1`'s (b)-redirect is the operator decision this fix
   is a down-payment on; I did not touch `docs/`.

## 5. On `GATES.md` / `CONTRACT.md` — one omission, no disagreements

`gates/grounding-projection/` has **no `GATES.md`** (only `CONTRACT.md`), unlike most units. §3's table is
unambiguous as the definition of done, so this cost nothing — but the builder rule says `GATES.md` is the
definition of done, and here it does not exist. Noting it so the next round is not looking for a file.

**Everything else in the contract held exactly as authored.** §4's fixture was implementable verbatim; §6's
two-stage red prediction was arm-for-arm correct; §1's measured veto table reproduced (`"The appliance serves
only over loopback."` is still refused, and now for two independent reasons). I have no contract correction to
propose beyond HOLES 4 and 5 above, which are sharpenings and not disagreements.
