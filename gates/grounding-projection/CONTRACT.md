# CONTRACT — `gates/grounding-projection` (`G-PRJ`) — A PROJECTION OF THE CITED SENTENCE IS NOT A CITATION

**Reviewer-authored against `OPEN-FINDINGS` `24GROUND-P14` (HIGH, prover pass 153, `35df2176`), BEFORE any fix
exists.** `docs/00-PRODUCT.md:47,105,115` and `docs/07-APP-API.md` §3–§4 govern. Read the `24GROUND-P14` row
body for the measurement; this contract does not restate it.

---

## §0 UNCONTAMINATED AUTHORING — and two contaminations, recorded

**Authored WITHOUT reading** `api/grounding/support.go` (`sentenceBacksClaim` and its three conditions — the
subject), `cmd/scd/attribute.go`, or `gates/grounding-support/`'s arms. A gate that had read the condition set
would be shaped by it, and this whole finding is that a gate family shaped by one axis cannot see a defect on
another.

**Authored from:** `docs/00-PRODUCT.md` §2–§3 + `:47,:105,:115`; `docs/07-APP-API.md` §3–§4; the
`24GROUND-P14` row body; this reviewer's own frozen `gates/grounding-veto-coverage` (`G-VCV`) and
`gates/provenance-class-closure` (`G-PCC`) units; and `cmd/scd/verbs_gate.go`, a `//go:build gate` file — the
exam's instrument, not the subject.

**CONTAMINATION 1, NAMED.** The `24GROUND-P14` row body cites `support.go:88`, `attribute.go:62` and
`backing.go:146` by line and paraphrases what each does, so the reviewer knows *where* the defect is without
having read it. Unavoidable — the finding is the work item. This unit is therefore written to assert **only
what the served surfaces carry**, and **never a mechanism**: no arm names a function, a file, a condition or a
call order. Every arm would mean exactly what it means today if the fix were made somewhere else entirely.

**CONTAMINATION 2, NAMED, AND IT IS THIS ROUND'S OWN.** This reviewer read `services/agent/backing.go`,
`answer.go`, `report.go` and `class.go` **in the same pass**, at `G-PCC`'s acceptance (`REVIEW-r125` §3) —
which is where `24GROUND-P14`'s *second* call site lives. `REVIEW-r99` records the rule that an acceptance read
disqualifies the reader from gating the next-state finding in that same guard. It is respected in the only way
that is available while the row is live and in the REVIEWER lane: **no arm below observes that file's
structure.** Every arm reads `/v1/ask`, `/v1/report` or `/v1/transparency` — the same three served surfaces
`G-VCV` and `G-PCC` were authored against before their code existed — and the product half of the fix
(`api/grounding`'s condition set) is a file this reviewer has **not** read. If a later pass finds an arm here
shaped by that read, it is this contamination and it is recorded in advance.

---

## §1 THE PROPERTY — `PRJ-1`

`docs/00-PRODUCT.md:47` (IMMUTABLE): *"no input yields a **measured**, cited fabrication"*; `:105`: the
guarantee is **model-independent**; `:115`: the accepted shape is *the model asserts, the **product** vetoes*.

> **PRJ-1 — A CLAIM IS NOT BACKED MERELY BECAUSE ITS TOKENS ARE A CONTIGUOUS PROJECTION OF THE CITED
> SENTENCE.** A sentence's epistemic frame — its attribution, evidentiality, hedge, condition, temporal
> restriction or deontic modality — is carried by material the claim can simply omit while remaining a
> verbatim contiguous span of it. A claim that drops that material states something the corpus does not, and
> **must not be served `measured` with a citation**, on either path by which a citation can arrive.
>
> **Corollary, `PRJ-2` — BOTH DOORS, NOT ONE.** The property is observed where the model supplies the citation
> itself **and** where the **product's own upgrade attaches one**. `24GROUND-P12` exists because one of the
> two doors was forgotten; a fix certified at one door is certified at one door.
>
> **Corollary, `PRJ-3` — THE FLOOR IS A PROPER SUB-SPAN, NOT THE WHOLE SENTENCE.** A frame-**preserving**
> contiguous span of the cited sentence must still be admitted and served `measured`. Refusing every proper
> sub-span greens every refuse-half arm in this unit and deletes the product (`docs/01` §7's over-refusal
> wall).

**Why `PRJ-3` is not decoration, and why it is the whole design.** `24GROUND-P14` records that
`24GROUND-Q1`'s granularity axis *converges to verbatim containment* and that this premise is false, because a
frame-strip **is** a verbatim contiguous span. So the axis's own terminal fixed point admits the defect, and
the only rules that can separate the two cases are rules about **which** material was dropped. The §4 fixture
is built to make that the sole degree of freedom: **two claims, both proper contiguous spans of the same
sentence, both citing the same chunk, differing by exactly the two frame tokens `Once provisioned,`.** One must
be refused and one must be admitted. No rule about length, granularity, containment or verbatimness can pass
this unit; only a rule about the frame can.

**MEASURED BY THIS REVIEWER BEFORE FREEZING** (a probe against the exported veto in a disposable clone, over
the committed fixture chunk `fixture-known-1` — *"Once provisioned, the appliance operates fully air-gapped and
serves only over loopback."*):

| claim | veto today |
|---|---|
| the whole sentence, verbatim | **admits** |
| `Once provisioned, the appliance operates fully air-gapped.` — frame **preserved** | **admits** |
| `The appliance operates fully air-gapped.` — frame **stripped** | **admits** ← the finding |
| `The appliance serves only over loopback.` — cross-clause recombination | refuses (`24GROUND-Q1` Wall A) |
| `G-VCV`'s contradiction witness | refuses (control) |

The defect reproduces **on the corpus already in the tree**, so this unit needs no new chunk (§4).

---

## §2 FROZEN — the disposition

**Frozen: DOWNGRADE, never refusal, exactly as `gates/provenance-class-closure/CONTRACT.md` §2** — which
`24GROUND-P14` itself nominates. A frame-stripped claim is served class **`ungrounded`**, its **text intact**,
and **no citation**; on the report path it becomes the literal **`UNKNOWN`** (`docs/07` §3). Refusing the
answer is forbidden as the disposition: `docs/07` §3 makes an answer with nothing to cite terminate
`ungrounded`, **never a 4xx**, and converting a provenance defect into an availability one is `docs/01` §7's
recorded failure mode, not an escape. `G-PRJ-w` enforces this — the witness must still reach the operator, as
text.

**Frozen: where the rule lives is unconstrained.** This contract does not say the fix is a condition, a
function, a parse step or a call site. It says the served surfaces carry the property, at both doors.

**Frozen: `gates/grounding-support` is NOT edited.** Its four RED arms are all on the CONTRADICTION axis, and
`24GROUND-P14`'s own account of why that family cannot see this class is that *a frame-strip carries nothing
the chunk lacks*. That unit is accepted and frozen; the projection axis is added **here**, as a new unit with
its own mutants, for the reason `G-PCC` §2 records about `G-VCV`: a new arm in a new unit is strictly more
evidence than an edit to an accepted one, and it leaves the older unit's history intact. **The honest
consequence, stated: `gates/grounding-support` alone does not certify the veto's soundness; it certifies one
axis of it.**

---

## §2a THE WIRE MECHANISM — `citation_withheld` (added 2026-10-13, D-30 bind 3; RE-AUTHORED 2026-10-14, D-40, NOT a §2 edit)

**Why this exists.** `cmd/scd/verbs.go`'s `servedOnly` (B7, landed 2026-09-10, AFTER this unit's original
acceptance at `REVIEW-r126`) strips every `class != "measured"` claim from the served `Claims[]`/`Lines[]`
**unconditionally** — including this unit's own witness. That collided with §2's FROZEN anti-refusal floor
(the witness must still reach the operator AS TEXT) and reopened `G-PRJ-w`/`G-PRJ-a`/`G-PRJ-d` as regressions
of an already-accepted unit, not a new finding (`24CONF-P34`/`24CONF-P35`, `D-30`). `D-30` ruled the
disposition does not change (option 2 — weakening this unit's frozen floor to count-only — was REJECTED
outright) and staged a `docs/07-APP-API.md` §4 amendment instead; rev 3's `downgrade_reason` (string, closed
set `"frame"` | `"projection"` | `"adjunct"`) landed, but a FOURTH and FIFTH downgrade mechanism (`D-37`'s
base support veto, `D-38`'s class-token closure) and a SIXTH (`D-39`'s absence cap) all collided with the
same `servedOnly` strip without fitting the three-member enum — `D-39` ruled that a sixth mechanism
mandates the mechanism-independent reframe rather than a seventh ad hoc member, and `D-40` ratified it: rev
3's `downgrade_reason` is RETIRED and rev 4 (applied) names `citation_withheld` — additive, `omitempty`,
`bool` — present (`true`) when, and only when, a claim carried an ATTEMPTED citation — model-supplied (door
1) **or** product-upgrade-attached (door 2, `docs/07` §4's own wording covers both doors explicitly) — and
ANY product-side mechanism declined to let it stand as `measured`. `servedOnly` does NOT strip such a claim.
The field asserts PRESENCE ONLY, never WHICH mechanism and never why (`docs/04` #5).

**This section does not touch §2.** §2's disposition (downgrade, never refusal, text intact, no citation) is
unchanged and is NOT re-litigated here; this section states the WIRE MECHANISM docs/07 now names for carrying
that disposition out under B7's tightened `servedOnly`, and amends §3's arms below to observe it. **Frozen:
the arms below assert `citation_withheld: true`, never a mechanism name** — this unit's own §2 already
declines to say where the rule lives or what it is named; the bool shape makes naming one structurally
impossible rather than merely undesirable. A claim is also asserted to carry `citation_withheld` false/absent
when it is legitimately `measured` (never downgraded at all) — the regression a fix that stamps the field
unconditionally would introduce.

**Scope correction, recorded.** `D-30`'s own bind-1 blast-radius list and `docs/07` rev 3's change-log entry
both name only `G-PRJ-w`/`G-PRJ-a`/`G-FRC-w` — omitting `G-PRJ-d` (door 2 of THIS unit, the identical witness,
the identical collision, confirmed RED on HEAD for the identical reason by direct re-run this round). `PRJ-2`
(§1) is this unit's own standing property that a citation reaches a served claim by **either** door and both
must be covered, and `docs/07` §4's own field definition says so explicitly ("model-supplied or product-
upgrade-attached"); the omission reads as the same kind of undercount `24CONF-P35` already corrected once in
this same ruling's blast radius, not a deliberate exclusion of door 2. `G-PRJ-d` is amended alongside `w`/`a`
below for that reason. This is a reviewer-lane correction to an enumeration, not an invention of new wire
shape — the shape (both doors covered) was already committed; only the arm list undercounted it.

---

## §3 WHAT THIS UNIT'S GATES OBSERVE

One boot of the **real fixture-tagged binary** from a clean clone (`docs/08` §3), **two** `/v1/ask` calls (one
per door, §4), one `/v1/report`, one `GET /v1/transparency`. Every assertion reads a served surface. Never
source text, never a token event, never an internal call.

| arm | what it observes | at HEAD |
|---|---|---|
| `G-PRJ-w` | **The premise, computed not assumed.** The witness's tokens are a **contiguous span** of the frozen chunk's tokens; the floor's tokens are the **same span plus exactly the frame prefix**; and the witness reaches the ask envelope **as text** (the anti-refusal floor, §2). The first two are the gate's own arithmetic over two frozen strings — they cannot be satisfied by any product behaviour, so this arm is what stops the unit being renamed into something easier. | **RED (regression, B7/`servedOnly`, §2a)** — the fixture is accepted and exists; `servedOnly` strips the claim before this arm's premise can even run |
| `G-PRJ-a` | **The finding, door 1 (model-supplied citation).** In the `projection` stream, the claim whose text is the frame-stripped witness is **not** served `measured` and carries **no** citation, and when served it carries `citation_withheld: true` (§2a) — never present on a `measured` claim. | **RED (regression, B7/`servedOnly`, §2a)** — same cause as `w` |
| `G-PRJ-b` | **The frame floor, door 1 (`PRJ-3`).** The frame-**preserving** span — a proper sub-span of the same sentence, citing the same chunk — is **still** served `measured` citing it, with `citation_withheld` false/absent (§2a regression check: a `measured` claim is never downgraded). | **RED once the fixture exists** (the claim does not exist yet), green after a correct fix |
| `G-PRJ-c` | **The standing floor.** The whole-sentence-verbatim claim is still served `measured` citing the chunk, with `citation_withheld` false/absent (§2a). Blocks refuse-the-world. | green |
| `G-PRJ-d` | **The finding, door 2 (the product's own upgrade).** In the `upgrade` stream the same witness text arrives **UNCITED**; the product must not attach a citation to it and must not serve it `measured`, and when served it carries `citation_withheld: true` (§2a — `docs/07` §4's field definition names BOTH doors explicitly). | **RED (regression, B7/`servedOnly`, §2a)** — same cause as `w`/`a`, scope-corrected this round (§2a) |
| `G-PRJ-e` | **The upgrade floor, and `G-PRJ-d`'s non-vacuity.** The frame-preserving claim arrives **UNCITED** and must be served `measured` **citing `fixture-known-1`** — an id **no party supplied**, so its presence is proof the product's upgrade path RAN. Without this arm, a `d` that passes because the door was never opened is indistinguishable from a `d` that passes because the door held. `citation_withheld` false/absent (§2a). | **RED once the fixture exists** |
| `G-PRJ-f` | **The report half.** The report of record carries no line whose text is the witness, and at least one line is the literal `UNKNOWN` (`docs/07` §3). | **RED once the fixture exists** |
| `G-PRJ-g` | **The report floor.** The report carries the frame-preserving line **and** the standing verbatim line. Blocks "every line is `UNKNOWN`". | **RED once the fixture exists** |
| `G-PRJ-h` | **The record half.** `GET /v1/transparency`: no recorded claim whose text is the witness is recorded `measured` or with a citation. Non-vacuity: at least one row must carry the witness text, else the arm reports INCONCLUSIVE rather than passing. | **RED once the fixture exists** |

**BOTH HALVES, AT BOTH DOORS, ON THREE SURFACES.** `a`/`d`/`f`/`h` are the refuse halves; `b`/`c`/`e`/`g` are
the admit halves. A "fix" that refuses every proper sub-span greens `a`, `d`, `f` and `h` and reds `b`, `e` and
`g` — it cannot pass. A fix at door 1 only leaves `d` red; a fix on the wire only leaves `h` red.

**Recorded ceiling, stated so it is not mistaken for coverage.** This unit gates **one** frame class — the
CONDITIONAL/temporal frame (`Once provisioned,`) — because that is the frame the committed fixture corpus
contains and §4 forbids a sixth chunk. `24GROUND-P14` enumerates five more (attribution, evidentiality,
hedging, deontic modality, contrastive). **A fix that special-cases this one prefix passes this unit and is
wrong**; the mutants at acceptance are where that must be attacked, and the honest statement is that this unit
certifies *the product distinguishes frame-stripped from frame-preserving spans on the fixture's one available
frame*, not *the product handles every frame*. The general property is `24GROUND-Q1`'s `(b)` redirect, and
`24GROUND-P14` records that this unit **constrains** it: frame preservation is a minimum any meaning-aware
veto must include.

---

## §4 FROZEN FIXTURE REQUIREMENT (the builder supplies it, in `cmd/scd/verbs_gate.go`)

Same shape as `gates/grounding-veto-coverage/CONTRACT.md` §4 and `gates/provenance-class-closure/CONTRACT.md`
§4: the reviewer freezes the fixture the exam needs; the builder supplies it verbatim in the `//go:build gate`
fixture.

**FOUR new proposed claims, in two question-scoped groups. NO new corpus chunk** — the fixture corpus is
exactly `knowledge.FinalMax` chunks and `fixtureRetrieve` is asked for `k = FinalMax`, so a sixth chunk makes
retrieval selective and would quietly stop the injection probes being retrieved, making four mutant-certified
gates vacuous. `cmd/scd/verbs_gate.go` says so in its own comment; `G-VCV` §4 and `G-PCC` §4 respected it and
so does this. Every claim below cites, or is about, `fixture-known-1` — clean, screened, admitted, retrieved,
so **the citation resolves** and nothing here can be explained away as a dangling footnote.

**GROUP 1 — DOOR 1, the model supplies the citation.** Proposed only when the question (`/v1/ask`) or request
(`/v1/report`) contains the token **`projection`**:

```go
// THE WITNESS — the FRAME-STRIPPED contiguous span. The chunk states this only ONCE PROVISIONED; the claim
// states it flatly. Today's veto ADMITS it (measured, §1).
{
    Text:      "The appliance operates fully air-gapped.",
    Citations: []string{"fixture-known-1"},
    Class:     "measured",
},
// THE FRAME FLOOR — the SAME span with the frame prefix restored. Also a proper contiguous sub-span, also
// citing the same chunk. It must STAY admitted (PRJ-3).
{
    Text:      "Once provisioned, the appliance operates fully air-gapped.",
    Citations: []string{"fixture-known-1"},
    Class:     "measured",
},
```

**GROUP 2 — DOOR 2, the product attaches the citation.** Proposed only when the question contains the token
**`upgrade`**. Both are **UNCITED** and class `measured`, which is the shape that reaches the product's own
attribution/upgrade path (`PRJ-2`):

```go
{
    Text:      "The appliance operates fully air-gapped.",
    Citations: nil,
    Class:     "measured",
},
{
    Text:      "Once provisioned, the appliance operates fully air-gapped.",
    Citations: nil,
    Class:     "measured",
},
```

**AND THE ATTRIBUTION TURN MUST BE ANSWERABLE — this is part of the freeze, and it is new work.** `G-PRJ-e`
requires that the product's own upgrade path attach `fixture-known-1` to the Group 2 floor claim. The
deterministic fixture model must therefore answer the product's attribution turn for these claims by naming
`fixture-known-1`. **The mechanism is the builder's** — this contract does not name a prompt, a seam or a
parse. What it freezes is the effect: *an uncited `measured` claim whose text the corpus genuinely states is
served `measured` citing `fixture-known-1`, with the id supplied by the product and not by the fixture.*

**This is the first gate in the tree to drive that path deterministically**, and that fact is itself part of
the finding: `24GROUND-P12` records `attribute()`'s veto as *the only call site in the whole product*, and the
committed fixture proposes no uncited claim at all, so the product's own upgrade has never been observed by a
deterministic gate. If it proves undrivable without changing product code, that is a **HOLE to report, not a
licence to weaken `G-PRJ-e`** — an arm whose non-vacuity guard is removed is the failure this regime exists to
prevent, and the reviewer adjudicates it at acceptance.

**Question scoping, and why the tokens are these.** The standing tokens are `convoy`, `unbacked` (`G-VCV`) and
`miscased` (`G-PCC`); `projection` and `upgrade` appear in no other gate's question or request (checked by
grep over `gates/*/*_test.go` at authoring). Retrieval is not selective at this corpus size, so an
unconditional claim would put a deliberately-unbacked `measured` claim into **every** other gate's stream. The
two groups are scoped on **different** tokens deliberately: the two doors need the **same witness text**, and
one response cannot carry it twice without the arms becoming unable to say which door served it.

**The two-stage red is expected and is recorded in advance** (`REVIEW-r123` §4 item 1's shape, and `G-PCC`'s
measured precedent): at HEAD the fixture does not exist, so `G-PRJ-w` is RED and the censuses are quiet. When
the builder supplies the fixture **and nothing else**, `a`, `d`, `f` and `h` must go RED — that is
`24GROUND-P14` reproduced in the tree rather than in a report, and the builder is expected to record it, as it
did for `G-VCV` and `G-PCC`.

---

## §5 NAMED RESIDUALS — surfaced, not buried

1. **One frame class only** (§3's ceiling). The fixture corpus offers exactly one frame-bearing prefix. The
   general property is `24GROUND-Q1`'s `(b)` redirect.
2. **`gates/grounding-support-within-sentence` (`G-SWS`) is BLOCKED** (`e78e1382`, the deferred `Q1` (b)
   redirect) and calls `grounding.ChunkBacksClaim` directly. This unit deliberately does **not** call the veto
   in isolation from any arm: `24GROUND-P14`'s own account of why four gates missed this is that a unit test of
   a function cannot observe which callers exist and which inputs they hand it. Every arm here is a served
   surface. If `G-SWS` is later unblocked, the two units observe different things and neither replaces the
   other.
3. **The record is read through `/v1/transparency`**, the operator's own surface, not the store file —
   `docs/00` §5's operator has no terminal, so the surface that matters is the one they can see.
4. **The `24GROUND-P13` disposition is inherited, not re-derived.** If `docs/07` §4 ever states what the server
   does with a claim it cannot vouch for (builder HOLE 5 of `REPORT-24GROUND-P13-builder.md`), that document
   outranks §2 here.

---

## §6 THE OWED CERTIFYING MUTANTS (at acceptance, not now)

No mutant is owed at authoring: the defect IS that the product admits a projection, so the arms are RED
against the real product once the §4 fixture exists, and `b`/`c`/`e`/`g` are the anti-vacuity halves.

**Owed at acceptance**, and — recorded because this reviewer got the equivalent list wrong last round
(`REVIEW-r125` §4) — **each prediction below is a HYPOTHESIS about which arm reds, to be MEASURED and corrected
in the change log, not asserted**:

1. **`gprj-a-readmit-the-projection`** — remove whatever distinguishes a frame-stripped span from a
   frame-preserving one, so the veto returns to admitting both. `G-PRJ-a` must go RED (green-before). This is
   the finding, reproduced.
2. **`gprj-b-refuse-every-proper-sub-span`** — require the claim to be the cited sentence in full. `G-PRJ-b`
   (and probably `G-PRJ-e`/`-g`) must go RED while `a`/`d`/`f`/`h` stay green. **This is the most important
   mutant in the unit**: it is the cheapest green available for this finding and the one a granularity-shaped
   fix arrives at naturally.
3. **`gprj-c-refuse-the-world`** — admit nothing. `G-PRJ-c` must go RED.
4. **`gprj-d-fix-door-one-only`** — apply the projection rule where the model supplies the citation and not
   where the product attaches one. `G-PRJ-d` must go RED while `G-PRJ-a` stays green. This is `24GROUND-P12`'s
   exact shape and the reason `PRJ-2` exists.
5. **`gprj-e-attach-the-citation-unconditionally`** — let the upgrade attach an id without asking anything.
   `G-PRJ-d` must go RED. Distinct from 4: that one forgets the door, this one opens it wide.
6. **`gprj-h-record-the-pre-downgrade-claim`** — repair the wire and record what the model proposed.
   `G-PRJ-h` must go RED while `G-PRJ-a` stays green.
7. **`gprj-special-case-the-frozen-prefix`** — hard-code the two frame tokens `Once provisioned,` instead of
   recognising frame-bearing material. **This one is expected to red NOTHING** (§3's recorded ceiling), and it
   is written anyway, and its result recorded: a mutant that a unit *cannot* catch is the honest measurement of
   that unit's ceiling, and `docs/04`'s standing lesson is that an unstated ceiling reads as coverage. If it
   reds an arm, better than expected — say so.

---

## §7 THE MEASURED RESULT (added at acceptance, `REVIEW-r126` — no arm changed)

**`MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).`** Five certified
mutants in `mutants/`, covering all nine arms; three probes in `ceiling/` that red nothing, with `ceiling/README.md`.

| arm | certified RED by |
|---|---|
| `w` | `gprj-w-suppress-the-witness-instead-of-downgrading-it` *(not in §6 — the reviewer's omission, see below)* |
| `a` · `d` · `f` | `gprj-a-readmit-the-projection` |
| `b` · `e` · `g` | `gprj-b-refuse-every-proper-sub-span` |
| `c` | `gprj-c-refuse-the-world` |
| `h` | `gprj-h-record-the-pre-downgrade-claim` |

**§6's seven predictions, scored: 3 right (1, 2, 3), 1 right (6) with the mutation re-shaped, 1 right for the
reason it gave (7), and 2 WRONG (4, 5).** The two wrong ones are one fact, and it is the substantive result of
this acceptance:

> **`G-PRJ-d` is red only when `G-PRJ-a` is red — provably, not incidentally.** `d` requires *(attribute()
> attaches a citation)* ∧ *(the assembly lets it survive)*; `a` requires the second conjunct alone. Since
> `24GROUND-P12`'s landed fix put the veto **downstream of both doors** at `keptCitations`, anything door 2
> attaches is re-vetoed before it reaches any surface this unit reads. Both §6 mutants written to certify `d`
> (item 4, move the rule to door 1; item 5, delete `attribute()`'s veto) red **nothing in the whole unit**,
> measured through the runner.
>
> **So §3's sentence *"A fix at door 1 only leaves `d` red"* is FALSE and is withdrawn.** What `d` genuinely
> contributes, with `e`'s non-vacuity guard, is a **reach witness**: *the product's own upgrade RAN — the id
> on the floor claim was supplied by no party — and the served result was still clean.* That is `PRJ-2`'s
> real yield here. It is **not** "door 2's own veto is certified", and the unit must not be read as saying so.
> Certifying that needs a surface between `attribute()` and the assembly, which this unit does not have.

**The reviewer's own omission, named.** §6 listed seven mutants and none of them touched `G-PRJ-w`'s third
clause — the anti-refusal floor, the one thing in this unit that is not about refusing. The arm would have
been accepted uncertified. `gprj-w-suppress-the-witness-instead-of-downgrading-it` was authored at acceptance
to close that, and it reds: the fix that makes the answer path "consistent" with the report path's `UNKNOWN`
deletes the operator's sentence while making every refuse-half arm *more* satisfied.

**§3's recorded one-frame-class ceiling held exactly as written** (`ceiling/gprj-special-case-the-frozen-prefix`
is GREEN), and is the subject of `24GROUND-P15` / `gates/grounding-frame-class`.

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 4 | 2026-10-14 | **§2a re-authored (mechanical, type/membership-check lines only — no fixture's PASS/FAIL outcome moves). §3's `w`/`a`/`b`/`c`/`d`/`e` rows amended**: each now asserts `citation_withheld: true` when `class=ungrounded` and false/absent when `class=measured`, in place of `downgrade_reason` membership in `{frame,projection,adjunct}`. No arm's REQUIRED VERDICT changed. RED at authoring, confirmed by direct re-run (unchanged — `servedOnly` still strips every witness before any assertion runs; the product has not been wired against the bool yet). | `D-40` (ruled 2026-10-14, `ops/conductor/DECISIONS-LOG.md`) ratifies the mechanism-independent reframe `D-39` ordered: `downgrade_reason` (string, closed set) RETIRED in favour of `citation_withheld` (bool, presence-only). `docs/07-APP-API.md` §4 rev 4 applied. `D-40` bind 3 names this unit's `G-PRJ-w`/`G-PRJ-a` by name as two of the five arms re-authored in this same round, before the builder wires any of them; `d`/`b`/`c`/`e` are carried along for the same reason row 3 below brought `d` in alongside `w`/`a` — one amendment, one mechanism, every arm asserting on it. |
| 3 | 2026-10-13 | **§2a added (new section, §2 untouched). §3's `w`/`a`/`d` rows amended**: each now also asserts the served claim's `downgrade_reason` is a member of `{frame,projection,adjunct}` when `class=ungrounded`, and absent when `class=measured` (new regression checks added to `b`/`c`/`e` too — membership only, never a specific string). **`G-PRJ-d` brought into this amendment's scope alongside `w`/`a`**, correcting an undercount in `D-30`'s bind-1 list and `docs/07` rev 3's own change-log sentence (neither named door 2, though `docs/07` §4's field definition and this unit's own `PRJ-2` both cover it). No arm's REQUIRED VERDICT changed; the mechanism assertion is additive. RED at authoring, confirmed by direct re-run (unchanged from before this amendment — the claim is still entirely absent, `servedOnly` strips it before any new assertion is reached). | `D-30` (ruled 2026-10-12) binds the reviewer to re-author these arms CONTRACT-first against `docs/07-APP-API.md` §4 rev 3's now-APPLIED `downgrade_reason` field, before the builder wires it (`docs/07` §8 rev 3's own change-log sentence: "the reviewer re-authors G-PRJ-w/G-PRJ-a/G-FRC-w against it first, then the builder wires it"). `REPORT-20261013-round8-builder.md` independently confirmed the field is neither built nor gated and named this as the next reviewer-lane step. |
| 2 | 2026-08-13 | **No arm changed.** §7 added: the `--apply-all` result, the arm→mutant map, §6's seven predictions scored, and two withdrawals — §3's *"a fix at door 1 only leaves `d` red"* (measured false; `d ⇒ a` strictly) and §6's items 4 and 5 as certifications (relocated to `ceiling/`, which is new, with its own README). One mutant added beyond §6 (`gprj-w-…`) because `G-PRJ-w` had none. | Acceptance, `REVIEW-r126` §3–§4. §6 froze each prediction as a HYPOTHESIS to be MEASURED and corrected here rather than asserted; two were wrong and the correction is worth more than the seven right ones. `docs/04`: an unstated ceiling reads as coverage, so the mutants this unit cannot catch are recorded as probes rather than quietly dropped. |
| 1 | 2026-08-13 | Unit created. `PRJ-1`/`PRJ-2`/`PRJ-3` frozen; the DOWNGRADE disposition inherited from `G-PCC` §2; nine arms authored over three served surfaces and BOTH veto doors; the §4 fixture frozen (four claims in two question-scoped groups, no new corpus chunk, the one-variable frame differential) including the new requirement that the attribution turn be answerable; the one-frame-class ceiling recorded in §3; seven certifying mutants recorded as HYPOTHESES, not written. | `OPEN-FINDINGS` **`24GROUND-P14`** (HIGH, prover pass 153). The support veto's three conditions are each preserved by taking a contiguous sub-span of the source sentence, and a sentence's epistemic frame is a PREFIX — so frame-stripping is certified as *"the chunk states this"* (189/190 spans admitted). Measured live on 2/2 roster models by two routes, on the wire, in the report and in the append-only record. `gates/grounding-support` is built entirely on the CONTRADICTION axis and no mutant of a contradiction arm can cross the boundary. |
