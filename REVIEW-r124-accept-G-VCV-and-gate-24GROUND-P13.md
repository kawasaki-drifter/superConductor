# REVIEW r124 — `G-VCV` ACCEPTED (4/4 RED), and `24GROUND-P13` gated as `G-PCC`

**HEAD at start:** `e8e9245b`. **Two phases in one pass, and the ORDER was forced.**

`gates/grounding-veto-coverage` was green with an empty `mutants/` (§2 phase A ⇒ acceptance), and
`OPEN-FINDINGS` `24GROUND-P13` was `OPEN`, REVIEWER lane, gate-first — against **the same seam**. Acceptance
requires reading `services/agent/backing.go`, `answer.go`, `report.go` and `cmd/scd/verbs.go`; those are
exactly the files a `24GROUND-P13` gate must be authored *without*. Reading them first would have disqualified
me from the gate (`REVIEW-r107`/`r110`'s recorded rule, and `r112` is the precedent for the fix: **gate the
next finding black-box FIRST, then accept**). So:

1. **§4 — `24GROUND-P13` gated** as the new unit `gates/provenance-class-closure` (`G-PCC`), RED by run at
   HEAD, authored without reading the seam.
2. **§3 — `G-VCV` accepted**: four mutants written against the now-existing implementation and RUN.

---

## 1. The new unit — `gates/provenance-class-closure` (`G-PCC`), commit `ee0699cf`

**`PCC-1`** — every provenance class the product serves, on each **claim**, on the **envelope** and on the
**record row**, is exactly one of `docs/07` §4's four canonical tokens, **byte for byte**. A claim whose class
the product did not recognise is served with a canonical class and **without a citation**.
**`PCC-2`** — the citation census selects on ***carries a citation***, never on ***class == `measured`***: a
claim that dodges the selector is a census **failure**, not a census **exclusion**.

Seven arms over three served surfaces, one boot of the real fixture-tagged binary from a clean clone:
`w` premise+anti-refusal · `a` class census · `b` citation census (the corrected selector) · `c` answer floor ·
`d` report half · `e` report floor · `f` the record, via `GET /v1/transparency`.

**§2 freezes the disposition the finding left open: DOWNGRADE, not refusal.** `docs/07` §3 is explicit that an
answer with nothing to cite terminates `ungrounded`, **never a 4xx**; repairing a provenance defect into an
availability one is `docs/01` §7's over-refusal wall, not an escape. `G-PCC-w` enforces it — the witness must
still reach the operator, as text.

### RED at HEAD — and RED at stage two, MEASURED rather than predicted

`REVIEW-r123` recorded its stage-two red as a *prediction* (`RED once the fixture exists`) and left the
builder to reproduce it. I did not want to hand over another prediction, so I measured both stages.

**Stage 1 — HEAD, working tree, `go test -tags gate ./gates/provenance-class-closure/`:**

```
--- FAIL: GPCCw_the_frozen_witness_reaches_the_wire        (the §4 fixture does not exist yet)
--- PASS: GPCCa / GPCCb / GPCCc / GPCCd / GPCCe
--- FAIL: GPCCf_the_record_carries_only_canonical_classes  (INCONCLUSIVE, vacuous: 2 rows, 10 class
                                                            tokens adjudicated, none carrying the witness)
```

**Stage 2 — a DISPOSABLE clone of HEAD with the CONTRACT §4 fixture pair applied AND NOTHING ELSE**, committed
there (the gate boots from a clean clone, so an uncommitted fixture is invisible to it), run, and the clone
destroyed. **No product change entered this repository.**

```
--- PASS: GPCCw_the_frozen_witness_reaches_the_wire
--- FAIL: GPCCa_every_served_class_is_canonical              class "Measured" served
--- FAIL: GPCCb_every_cited_claim_is_adjudicated             citation under an unrecognised class
--- PASS: GPCCc_a_backed_claim_still_serves_measured
--- FAIL: GPCCd_report_the_miscased_line_is_UNKNOWN          drafted prose, not UNKNOWN
--- PASS: GPCCe_report_the_backed_line_survives
--- FAIL: GPCCf_the_record_carries_only_canonical_classes    row #0 body carries "Class":"Measured"
```

The record row is worth quoting, because it is the finding's own shape and I had only read about it:

```
"class":"ungrounded"   ← the envelope
body → [ … {"Text":"Once provisioned, the appliance is never air-gapped and serves over the public
             internet.","Citations":["fixture-known-1"],"Class":"Measured"} … ]
```

**The envelope says `ungrounded` and the claim inside the append-only record says `Measured`, carrying a
corpus footnote, on the operator's own transparency surface.** Four floors held green in the same run, so this
is not a gate that reds at everything.

### The fixture is a ONE-VARIABLE differential, deliberately

CONTRACT §4 freezes the witness as **`G-VCV`'s witness with one capital letter** — same text, same citation,
same chunk, same veto verdict, `Class: "Measured"` instead of `"measured"` — plus one canonical `ungrounded`
sibling. `G-VCV` already proves that pair is refused *and* that the product downgrades it when the token reads
lowercase, so nothing else can explain a divergence. The sibling is frozen because `24GROUND-P13` measured the
door: a non-canonical claim **alone** is refused, and beside a genuine `measured` one it is refused — it is
served only beside a canonical **non-`measured`** one, which is the ordinary shape of a real answer. Depending
on what the standing claims happen to ground out to would have made this unit's arms hostage to another
unit's fixture.

### What I deliberately did NOT do

- **I did not edit `G-VCV-a`'s selector.** It is the frozen gate of a unit being accepted in this same pass;
  `gates/README.md` makes editing an accepted exam a recorded exception, not a repair. The corrected census is
  a **new arm in a new unit with its own mutants**, which is strictly more evidence than an edit. The
  consequence is stated plainly in both contracts: **`G-VCV` alone does not certify the reach it appears to
  certify; `G-VCV` + `G-PCC-b` do.**
- **I did not gate `meet()`.** It is unexported, so no gate can call it and I must not read it to gate it. It
  is covered by effect (`G-PCC-a` asserts the envelope's own class on the same response) and the residual is
  recorded in CONTRACT §5 rather than left implicit.
- **I did not gate the engine's response schema.** `24GROUND-P13` measured that `enum` holding on 2/2 roster
  models; asserting a dependency's behaviour would go green over exactly the product gap this unit exists for.

---

## 2. `G-VCV` ACCEPTED — the mutant pass, verbatim

Four mutants written against the implementation (read for the first time at this step, which is where
`gates/README.md` says it is safe), committed at `721612ca`, then:

```
$ sh scripts/mutants.sh --apply-all gates/grounding-veto-coverage
  gvcv-a-restore-the-citation-carrying-skip.sh: RED  (gate TestGroundingVetoCoverage/GVCVa_veto_governs_every_served_measured_citation caught it, -tags 'gate'; GREEN before the mutation)
  gvcv-b-downgrade-every-self-cited-claim.sh: RED  (gate TestGroundingVetoCoverage/GVCVb_a_backed_self_cited_claim_still_serves_measured caught it, -tags 'gate'; GREEN before the mutation)
  gvcv-c-veto-answer-only.sh: RED  (gate TestGroundingVetoCoverage/GVCVc_report_the_unbacked_line_is_UNKNOWN caught it, -tags 'gate'; GREEN before the mutation)
  gvcv-w-second-backing-test.sh: RED  (gate TestGroundingVetoCoverage/GVCVa_veto_governs_every_served_measured_citation caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --verify-coverage gates/grounding-veto-coverage
  all 4 recorded mutant(s) in gates/grounding-veto-coverage still apply
  all gates in gates/grounding-veto-coverage have a recorded mutant that still applies

$ sh scripts/mutants.sh --exam-residue        # exit 0
$ git status --porcelain                      # clean
```

**`gates/grounding-veto-coverage` is DONE.**

### The arm matrix, measured separately — because `--apply-all` does not check what §6 predicts

Each `.gate` names ONE arm, so the runner certified four single assertions. CONTRACT §6 predicts **secondary**
reds, and an unchecked prediction in a contract is the same species as an unrun gate. Measured in a disposable
clone, each mutation committed and reverted:

| mutant | `w` | `a` | `b` | `c` | `d` | §6 said |
|---|---|---|---|---|---|---|
| `gvcv-a-restore-the-citation-carrying-skip` | PASS | **RED** | PASS | **RED** | PASS | `a` RED ✓ (and `c`, as the builder measured) |
| `gvcv-c-veto-answer-only` | PASS | PASS | PASS | **RED** | PASS | `c` RED **while `a` stays green** ✓ |
| `gvcv-b-downgrade-every-self-cited-claim` | PASS | PASS | **RED** | PASS | **RED** | `b` **and** `d` RED ✓ |
| `gvcv-w-second-backing-test` | PASS | **RED** | PASS | **RED** | PASS | `a` RED ✓ |

**Item for item, this is also the table the builder reported from its own hand-run.** It ran the mutant shapes
before handing over, having no obligation to, and every row of its report matched what the runner and the
matrix then measured. That is worth saying plainly.

### Two mutant-authoring traps I hit, and what they teach

1. **Three of the four mutations make a binding or an import unused, so the package would not COMPILE — and a
   gate red for a compile error certifies nothing.** `envelope` is used at exactly one site in `backing.go`
   (the veto condition); `back` is used at exactly one site in `report.go`; `text` at one site in
   `backing.backs`. Each mutant therefore makes the same edit a compiler-following developer would make, and
   **asserts it** in its post-conditions. A vacuous mutant is the failure mode this runner exists to catch,
   and the compile-error red is its subtlest form: it looks like the strongest possible RED.
2. **Every mutant leaves its sibling check standing and asserts that too** — `ResolveCitation` survives
   `gvcv-a` and `gvcv-b`, the ANSWER arm survives `gvcv-c`, the `supplied` guard survives `gvcv-w`. Without
   that, a RED cannot attribute to the veto rather than to a wider demolition.

I checked all four apply-and-compile in a throwaway clone before committing them, precisely because
`--apply-all` costs minutes per arm and a broken mutant is the reviewer's classic (three of the first ten
were, one of which mutated nothing and reported success).

---

## 3. The builder's `## HOLES` — each resolved or deferred, with a reason

**The builder was right four times this round, twice about my own contract, and both corrections were
MEASURED before it acted rather than reported.** That channel is load-bearing; here it is, itemised.

**HOLE 1 — the seam is fail-open when no `Backing` is supplied.** *Deferred, accepted as a recorded residual.*
It cannot be made mandatory without reding three frozen, accepted, mutant-certified units at COMPILE time
(`gates/L3`, `gates/known-set`), which is a red gate and not a fix. Within a supplied backing the rule IS
fail-closed. **What the builder said protects it — a served-surface gate over the product's two call sites —
is now true twice**: `G-VCV` and, as of this pass, `G-PCC` boots the same path and censuses every cited claim.
The builder named it rather than taking the second-home trade unilaterally, which was the right call.

**HOLE 2 — `inferred` and `computed` citations are unvetoed, by design.** *Deferred; OPERATOR /
`24GROUND-Q1` lane.* `docs/` does not freeze what a citation on a non-`measured` claim means, and the
builder's argument is sound (a chunk reasoned FROM does not state the inference, so the veto would strip the
operator's route back to the basis). **It is now a recorded ceiling in a gate rather than a report line** —
`G-PCC` CONTRACT §3 and `G-PCC-b`'s comment both name it, and `PCC-1` is what makes the exemption safe: a
class exemption over the canonical four can no longer be reached by a token the product failed to recognise.

**HOLE 3 — `G-VCV` §5 names the wrong arm, and its resolution 2 is not available as written.** *RESOLVED, and
the builder is right on both halves.* §5 predicted the collision would red `G-GO-cite-b`; it reds
`G-GO-cite-a` (`cite-b` asks about the appliance posture and the CITE-3 claim is convoy-scoped, so `cite-b`
never sees it). §5's resolution 2 told the builder to edit the CITE-3 claim's text — which
`gates/record-wiring/CONTRACT.md` §4 freezes as `G-REC-a2`'s discriminator, so doing it literally reds
`G-REC-a` INCONCLUSIVE. **My error, and the class is new and worth naming: one fixture claim was frozen by
two units for two different properties, and neither contract could see the other.** The builder measured the
red both ways round, split the claim instead of substituting it, and edited neither frozen text. **Three
contract change-log rows landed in this pass** (HOLE 7): `grounding-veto-coverage` #2, `verb-cite`, and
`record-wiring`.

**HOLE 4 — the fix makes the lexical veto's Wall-B over-refusal visible on the served surface for the first
time.** *SURFACED, not resolved — OPERATOR lane, and I cannot decide it.* Measured on the box, one word-order
apart, both true and both stated by the corpus: `'The rated flow of the QX-1187 pump is 220 litres per
minute.'` → `ungrounded`, uncited; `'The QX-1187 pump has a rated flow of 220 litres per minute.'` →
`measured`, cited. The builder is right that the trade is on the right side (`docs/00:47` is IMMUTABLE and
over-refusal is a recorded, visible, honest failure mode) and right not to soften the veto to avoid it —
`VCV-1` says the veto is ASKED, never what it should answer. **The operator-facing statement it wants seen,
repeated here so it is not only in a report: with `VCV-1` landed and the `24GROUND-Q1` (b)-redirect deferred
(`G-SWS` BLOCKED), the appliance is measurably more honest and measurably less useful than it was
yesterday.** I cannot edit `OPEN-FINDINGS`; this paragraph is the channel I have.

**HOLE 5 — `attribute()`'s veto is now the second consultation on its path.** *Deferred; I agree with the
builder's disposition and with its reason.* The outcome is identical, it stops a wrong citation being created
rather than created-then-dropped, and deleting the finding's own named call site while landing its fix "reads
as a repair and behaves as a regression". If one consultation is ever wanted, the builder is right that the
one to keep is the assembler's — it is the one a served-surface gate can see.

**HOLE 6 — `gates/L3` and `gates/known-set` certify the pre-veto behaviour only, so the reach is certified by
exactly one unit.** *RESOLVED by this pass, in the direction the builder asked for.* It named the
concentration as "exactly the concentration that let `24GROUND-P12` live for five passes in the other
direction" and asked for a reviewer's eye. `24GROUND-P13` then proved the point from the other side, and the
reach is now certified by two independent units whose censuses have **different selectors** — which is the
part that matters, because two units sharing a blind selector would be one unit twice.

**HOLE 7 — no contract row landed by the builder.** *RESOLVED.* Three rows landed, all reviewer-pen, none
touching an assertion:
- `gates/grounding-veto-coverage/CONTRACT.md` #2 (the landed `assembleInput`/`Backing` shape, §5's two
  corrections) and #3 (this acceptance, the arm matrix, and the `G-VCV-a` selector consequence).
- `gates/verb-cite/CONTRACT.md` — §4 item 3 is now discharged by TWO claims; the requirement is unchanged and
  unweakened (it froze the citation surviving, never the words).
- `gates/record-wiring/CONTRACT.md` — §4's discriminator sentence is unchanged and still discriminates, but
  the claim now carries it `ungrounded` and uncited; `G-REC-a2` correlates on TEXT, and a vetoed claim keeps
  its text, so nothing in that unit moves.

---

## 4. My own errors, named

1. **`G-VCV` CONTRACT §5 was wrong twice** — the wrong arm, and a resolution that another unit's freeze made
   unavailable. I predicted a collision without checking which arm sees the fixture, and offered a repair
   without checking who else had frozen the sentence. Corrected in the change log, not quietly.
2. **`G-VCV-a`'s census selector is the defect's own predicate**, and I wrote it — `class != "measured" ||
   len(citations) == 0 → continue`, in the very gate whose job was to catch citations nobody vetoed. The
   prover's sentence is the right one and I am recording it verbatim: *a served-surface gate certifies the
   reach only over the rows its selector ADMITS.* `r123`'s lesson with one more turn on it, and the turn was
   mine to take and I did not take it.
3. **`REVIEW-r123` left its stage-two red as a prediction.** I have measured this unit's, in a disposable
   clone, rather than asking the builder to discover it. A predicted red is a report, and reports are not
   evidence.

---

## 5. What the builder should build next, and the one thing to check first

`gates/provenance-class-closure` is RED and routed to the BUILDER lane. **Supply the CONTRACT §4 fixture pair
FIRST and run the unit before changing any product code** — the stage-two matrix above is what you should see,
and if you do not, the fixture is wrong and not the product. The disposition is frozen (§2): downgrade to
`ungrounded`, **text intact, citation dropped**, on both verbs and in the record; refusing the answer is
forbidden and `G-PCC-w` will red on it. The four owed mutants are recorded in §6 and are mine to write at
acceptance.

**Commits:** `ee0699cf` (gate), `721612ca` (mutants), plus this review and the three contract rows.
