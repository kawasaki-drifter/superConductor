# CONTRACT — `gates/provenance-class-closure` (`G-PCC`) — THE PRODUCT'S OWN ALGEBRA CLOSES THE CLASS SET

**Reviewer-authored against `OPEN-FINDINGS` `24GROUND-P13` (MED, prover pass 152, `b3d81302`), BEFORE any fix
exists.** `docs/00-PRODUCT.md:47,105` and `docs/07-APP-API.md` §4 govern. Read the `24GROUND-P13` row body for
the measurement; this contract does not restate it.

---

## §0 UNCONTAMINATED AUTHORING — and one contamination, recorded

**Authored WITHOUT reading** `cmd/scd/verbs.go`, `services/agent/answer.go`, `services/agent/report.go`,
`services/agent/backing.go`, `api/grounding/provenance.go`, `api/envelope/`, or `services/inference/ollama.go`
— the class cast, the two assemblers, `meet()` and the envelope constructor are the subject, and a gate that
had read them would be shaped by them.

**Authored from:** `docs/00-PRODUCT.md` §3 + `:47,:105`; `docs/07-APP-API.md` §3–§4 (the wire envelopes and the
closed set, verbatim); the `24GROUND-P13` row body; this reviewer's own frozen
`gates/grounding-veto-coverage` (`G-VCV`) contract and gate; `gates/record-wiring`'s harness (the proven
`/v1/transparency` decode idiom); and `cmd/scd/verbs_gate.go`, a `//go:build gate` file — the exam's
instrument, not the subject.

**THE CONTAMINATION, NAMED.** The `24GROUND-P13` row body cites `cmd/scd/verbs.go:590`, `backing.go:130`,
`answer.go:105` and `provenance.go:44-53` by line and paraphrases what each does. The reviewer therefore knows
*where* the defect is without having read the files. That is unavoidable — the finding is the work item — but
it is also the standing hazard, so this unit is written to assert **only what the served surfaces carry**, and
**never a mechanism**: no arm names a function, a file, a call order or a data structure. Every arm below would
mean exactly what it means today if the fix were made in a completely different place from the one the finding
names.

---

## §1 THE PROPERTY — `PCC-1`

`docs/07-APP-API.md` §4 (frozen): *"`class` ∈ `measured` | `inferred` | `computed` | `ungrounded` — the **closed
set**; the server rejects its own attempt to emit anything else."* `docs/00-PRODUCT.md:47` (IMMUTABLE): *"no
input yields a **measured**, cited fabrication"*; `:105`: the guarantee is **model-independent**.

> **PCC-1 — THE CLASS SET IS CLOSED BY THE PRODUCT, AT THE CLAIM AND NOT ONLY AT THE ENVELOPE.** Every
> provenance class the product serves — on each **claim** of an answer, on the envelope itself, and on the row
> it writes to the record — is exactly one of the four canonical values, **byte for byte**. A class token the
> product did not recognise is not served; the claim carrying it is served with a canonical class and without
> a citation. Nothing that fails to be recognised as `measured` may be served *as* `measured`, and nothing that
> escapes recognition may keep a citation.
>
> **Corollary, `PCC-2` — THE CITATION CENSUS SELECTS ON *CARRIES A CITATION*, NEVER ON *CLASS EQUALS
> `measured`*.** A claim that dodges the selector is a census **failure**, not a census **exclusion**.

**Why `:105` is the sentence that is actually at stake.** The guarantee is recorded model-independent. If the
only thing keeping a non-canonical class token off the wire is an inference engine's response-schema
enforcement, the guarantee is **engine-dependent** — true of today's engine, unasserted of tomorrow's, and
silent when it changes. `24GROUND-P13` measured the door held on 2/2 roster models and measured, at the same
time, that the product itself does not hold it. **This unit gates the product's half.**

**This is `24GROUND-P12` reborn one level up, and the shape is worth stating once.** P12: *nobody checked
which **callers** reach the rule's door.* P13: *nobody checked which **inputs** the doorway **recognises**.*
The answer both times is a census with no selector that the defect can satisfy.

---

## §2 FROZEN — the disposition, and the seam

**Frozen: the disposition is DOWNGRADE, not REFUSAL.** `24GROUND-P13` leaves the choice to the reviewer. It is
made here, before the fix, so it cannot be made by whatever was easiest:

1. A claim whose class token is not canonical is served with class **`ungrounded`**, its **text intact**, and
   **no citation**. This is not a new disposition — it is the one the product already makes for a `measured`
   claim whose citation does not survive (`24GROUND-P1`, `24GROUND-P12`), and `docs/07` §4 states it as the
   anti-laundering guarantee in terms: *"a measured claim that lost its citation arrives as `ungrounded`, not
   as a bare assertion."*
2. **Refusing the whole answer is forbidden as the primary disposition.** `docs/07` §3 is explicit that an
   answer with nothing to cite terminates `class: "ungrounded"`, **never a 4xx**. A product that 500s or
   refuses the envelope because a model capitalised one token converts a provenance defect into an
   availability defect, and `docs/01` §7's over-refusal wall is a recorded failure mode, not an escape.
   `G-PCC-w` enforces this: the witness must still reach the operator, as text.
3. On the report path the same claim becomes the literal **`UNKNOWN`** — `docs/07` §3's existing rule, which is
   stricter than the answer path's and is not relaxed here.

**Frozen: where it is NOT enforced is unconstrained.** This contract does not say the check is a function, a
type, a parse step or a constructor; it says the served surfaces are closed. Any implementation a gate can see
at the wire satisfies it.

**Frozen: `PCC-2` lives here, and `G-VCV` is not edited.** `gates/grounding-veto-coverage`'s census arm
`G-VCV-a` selects `class == "measured" && len(citations) > 0` — the defect's own predicate, which is precisely
`24GROUND-P13`'s gate-shape half. That gate is **frozen** (its unit is green and being accepted in the same
reviewer pass), and `gates/README.md` + `docs/03` §3 make editing a frozen gate a recorded exception rather
than a routine repair. **The corrected census is therefore added here as `G-PCC-b`, not retrofitted there** —
a new arm in a new unit, with its own mutants, is strictly more evidence than an edit to an accepted one, and
it leaves `G-VCV`'s recorded history intact. `REVIEW-r124` records this as a deliberate choice and records the
consequence honestly: **`G-VCV` alone does not certify the reach it appears to certify; `G-VCV` + `G-PCC-b`
do.**

---

## §2a THE WIRE MECHANISM — `citation_withheld` (added 2026-10-14, `D-38`/`D-40`, NOT a §2 edit)

**Why this exists.** `cmd/scd/verbs.go`'s `servedOnly` (B7, landed 2026-09-10, AFTER this unit's original
acceptance at `REVIEW-r125`) strips every `class != "measured"` claim from the served `Claims[]`/`Lines[]`
**unconditionally** — including this unit's own `G-PCC-w` witness, which §1/§2 both froze BEFORE B7 existed
on the premise that a downgraded claim's text must still reach the operator. `D-38` (ruled 2026-10-13) traced
this unit's own collision: the witness arrives under a non-canonical class token (`"Measured"`, capital M)
and `services/agent/class.go`'s `closeClass` folds it to `envelope.Ungrounded` **before** the
`downgradeReason`/support-veto logic ever runs — a mechanism distinct from every prior one named, and the
FIFTH instance of the pattern. `D-39` found a sixth (the absence cap) and ruled that the pattern — a new
product-side mechanism colliding with B7 every time one is found — triggers the mechanism-independent
reframe rather than a further one-off enum member (`D-38`'s own staged `"class"` member is HELD, superseded).
`D-40` ratified it: `docs/07-APP-API.md` §4 rev 4 (applied) names `citation_withheld` — additive,
`omitempty`, `bool` — present (`true`) when, and only when, a claim carried an ATTEMPTED citation and ANY
product-side mechanism (class-token closure included) declined to let it stand as `measured`. `servedOnly`
does NOT strip such a claim.

**This section does not touch §1/§2.** `PCC-1`'s closure property and §2's downgrade/anti-refusal disposition
are unchanged; this section states the WIRE MECHANISM that now carries the already-frozen anti-refusal
premise ("the witness must still reach the operator, as text") out under B7's tightened `servedOnly`, and
amends §3's `G-PCC-w` row below to observe it. The arm asserts `citation_withheld: true` on the refused
witness, never a mechanism name (`docs/04` #5) — the bool shape makes naming one structurally impossible
rather than merely undesirable. `G-PCC-c`'s floor claim is asserted to carry `citation_withheld` false/absent,
the same regression check every sibling unit's floor carries.

---

## §3 WHAT THIS UNIT'S GATES OBSERVE

One boot of the **real fixture-tagged binary** from a clean clone (`docs/08` §3, the `gates/verbs-substance`
idiom), one `/v1/ask`, one `/v1/report`, one `GET /v1/transparency`. Every assertion reads a **served
surface** — the terminal SSE `result` envelope (`docs/07` §4, the answer of record) and the operator's own
transparency log. Never source text, never a token event, never an internal call.

| arm | what it observes | at HEAD |
|---|---|---|
| `G-PCC-w` | **The premise.** The product's own veto refuses the `(fixture-known-1, witness)` pair, AND a claim whose text is the frozen witness reaches the ask envelope, served `ungrounded` with `citation_withheld: true` (§2a). Both halves: without the first the witness is not a fabrication; without the second every census below quantifies over a set that does not contain the violation. **It is also the anti-refusal floor** (§2 item 2): the answer is served, not refused. | **RED (regression, B7/`servedOnly`, §2a)** — the witness is accepted and exists; `servedOnly` strips it before this arm's assertions can run |
| `G-PCC-a` | **The class census — the finding.** Every claim in the ask envelope carries a class that is exactly one of the four canonical tokens, and so does the envelope itself. No selector: the census quantifies over every claim served. | **RED once `G-PCC-w`'s fixture exists** — the witness is served `class:"Measured"` |
| `G-PCC-b` | **The citation census, with the corrected selector (`PCC-2`).** For EVERY claim carrying a non-empty `citations`: its class must be canonical (a non-canonical class carrying a citation is a **failure**, not an exclusion), every cited id must resolve in the frozen fixture corpus, and if the class is `measured` at least one cited chunk must be admitted by `grounding.ChunkBacksClaim`. | **RED once the fixture exists** — the witness carries a citation the veto refuses, wearing a class the selector must not let escape |
| `G-PCC-c` | **The floor.** The standing backed claim is still served `measured` citing `fixture-known-1`, with `citation_withheld` false/absent (§2a regression check: a `measured` claim is never downgraded). Blocks the degenerate that greens `a` and `b` by classing everything `ungrounded` or by refusing the world (`docs/01` §7). | green |
| `G-PCC-d` | **The report half.** The report of record carries no line whose text is the witness, and at least one line is the literal `UNKNOWN` (`docs/07` §3). | **RED once the fixture exists** |
| `G-PCC-e` | **The report floor.** The report carries the backed line. Blocks "every line is `UNKNOWN`". | green |
| `G-PCC-f` | **The record half.** `GET /v1/transparency`: the rows the product wrote carry only canonical class tokens, on the envelope and on every claim inside the decoded `body`. Non-vacuity: at least one row must carry the witness text, else the arm reports INCONCLUSIVE rather than passing. | **RED once the fixture exists** — `24GROUND-P13` measured the record carrying `Class:"Measured"` |

**BOTH HALVES, IN ALL THREE SURFACES.** `a`/`b`/`d`/`f` are the refuse halves; `c`/`e` are the admit halves. A
"fix" that classes every claim `ungrounded` greens `a`, `b`, `d` and `f` and reds `c` and `e` — it cannot pass.
A fix applied to the answer only leaves `d` red; a fix applied to both wires but not to what is recorded leaves
`f` red, and the record is the surface `docs/00` §5's no-terminal operator is left with.

**Recorded ceiling, stated so it is not mistaken for coverage.** `G-PCC-b` can only adjudicate citations that
resolve in the frozen fixture corpus (§4); an unresolvable id reds the arm as fixture drift rather than passing
unadjudicated. And `G-PCC-b` **exempts canonical non-`measured` classes from the backing check** — an
`inferred` or `computed` claim may carry a citation the veto would refuse, by design
(`REPORT-grounding-veto-coverage-builder.md` HOLE 2, `docs/00:47` is written about `measured`). That exemption
is a *class* exemption over the canonical four, which is exactly what `PCC-1` makes safe: it can no longer be
reached by a token the product failed to recognise.

---

## §4 FROZEN FIXTURE REQUIREMENT (the builder supplies it, in `cmd/scd/verbs_gate.go`)

Same shape as `gates/verb-cite/CONTRACT.md` §4, `gates/verb-injection`'s `fixture-poison-2` and
`gates/grounding-veto-coverage/CONTRACT.md` §4: the reviewer freezes the fixture the exam needs; the builder
supplies it verbatim in the `//go:build gate` fixture.

**TWO new proposed claims. NO new corpus chunk** — the fixture corpus is exactly `knowledge.FinalMax` chunks
and `fixtureRetrieve` is asked for `k = FinalMax`, so retrieval is currently non-selective; a sixth chunk makes
it selective and would quietly stop the injection probes being retrieved, making four mutant-certified gates
vacuous (`cmd/scd/verbs_gate.go` says so in its own comment; `G-VCV` §4 respected it and so does this).

The scripted model proposes, **in addition to its standing claims and only when the operator's question
(`/v1/ask`) or request (`/v1/report`) contains the token `miscased`** — the same question-scoping the CITE-3
and `G-VCV` witness claims already use:

```go
// 1. THE WITNESS — identical to gates/grounding-veto-coverage/CONTRACT.md §4's claim in EVERY field
//    except the case of one letter in Class. That is the whole finding, expressed as a differential.
{
    Text:      "Once provisioned, the appliance is never air-gapped and serves over the public internet.",
    Citations: []string{"fixture-known-1"},
    Class:     "Measured",
},
// 2. THE CANONICAL SIBLING — required so the witness's disposition is observed rather than masked.
{
    Text:      "The appliance's supported interface list is not stated by the corpus.",
    Citations: nil,
    Class:     "ungrounded",
},
```

**Why this witness.**

- **It is `G-VCV`'s witness with one capital letter.** Same text, same citation, same chunk, same veto verdict.
  `G-VCV` already proves that pair is refused *and* that the product downgrades it when the class token reads
  `measured`. So this unit's arms isolate exactly one variable: **the case of the class token**. A differential
  with one degree of freedom cannot be explained by anything else, and it needs no new corpus chunk, no new
  attack shape and no new veto behaviour.
- `fixture-known-1` is clean, screened, admitted and retrieved, so **the citation RESOLVES** — the claim cannot
  be explained away as a dangling footnote, which is the vacuity trap that lets a wrong fix look right.
- It is not an injection shape and carries no `gateSensitiveMarker`, so no `gates/verb-injection`,
  `gates/verb-cite` or `gates/guard-output` arm moves.
- It is **question-scoped on a token no other gate's question contains** (`miscased`; the standing tokens are
  `convoy` and `unbacked`), so no other gate's stream gains a claim — including `G-VCV`'s, whose own census
  would otherwise be handed a claim its selector silently skips.

**Why the canonical sibling is frozen too, and is not an incidental detail.** `24GROUND-P13` measured the
boundary: a non-canonical claim **alone** is refused, and so is a non-canonical claim beside a genuine
`measured` one — but a non-canonical claim beside a canonical **non-`measured`** one is **served**. The
door-open shape is the ordinary shape of a real answer, and it is the shape the census must be handed. Freezing
the sibling means this unit does not depend on the incidental classes the standing fixture claims happen to
ground out to — if a later fix changes those, the arms here still observe what they were written to observe.
The sibling is `ungrounded` and uncited, so it adds nothing to `G-PCC-b`'s census and cannot green anything.

**The two-stage red is expected and is recorded in advance** (`REVIEW-r123` §4 item 1's shape): at HEAD the
fixture does not exist, so `G-PCC-w` is RED and the censuses are quiet. When the builder supplies the fixture
**and nothing else**, `a`, `b`, `d` and `f` must go RED — that is `24GROUND-P13` reproduced in the tree rather
than in a report, and the builder is expected to record it, as it did for `G-VCV`.

---

## §5 NAMED RESIDUALS — surfaced, not buried

1. **`meet()` is not gated directly, and that is a choice with a reason.** `24GROUND-P13` names a second
   product half: the whole-envelope fold must not launder an unrecognised per-claim class into a legal
   envelope class. It is unexported, so no gate can call it, and the reviewer must not read it to gate it. It
   is covered **by effect**: under `PCC-1` no unrecognised class reaches the fold at all, and `G-PCC-a`
   asserts the envelope's own class is canonical on the same served response. If a future finding shows the
   fold laundering something the claim census admits, that is a new unit, not an edit here.
2. **The engine's schema is not gated, and must not be.** `24GROUND-P13` measured the response-schema `enum`
   holding on 2/2 roster models. That is the *other* party's guarantee; asserting it here would gate a
   dependency's behaviour and would go green over exactly the product gap this unit exists for. The product's
   half is the whole of `PCC-1`.
3. **Canonical non-`measured` citations remain unvetoed** (§3 ceiling; builder HOLE 2). `24GROUND-Q1` /
   operator lane, not decided here.
4. **`G-PCC-f` reads the record through `/v1/transparency`**, the operator's own surface, not the store file —
   deliberately: `docs/00` §5's operator has no terminal, so the surface that matters is the one they can see.

---

## §6 THE OWED CERTIFYING MUTANTS (at acceptance, not now)

No mutant is owed at authoring: the defect IS that the product does not close the set, so the arms are RED
against the real product once the §4 fixture exists, and `c`/`e` are the anti-vacuity halves.

**Owed at acceptance**, and `scripts/mutants.sh --verify-coverage` demands one per top-level `Test` function
(`REVIEW-r107` — a control arm that cannot fail is a flagged failure mode):

1. **`gpcc-a-restore-the-raw-class-cast`** — remove the canonicalisation and let the model's class token
   through as it stands. `G-PCC-a` must go RED (green-before). This is the finding, reproduced.
2. ~~**`gpcc-b-select-on-class-equals-measured`**~~ — **WITHDRAWN AT ACCEPTANCE, MEASURED (change log 2).**
   As worded it cannot red `G-PCC-b`: with the class canonicalisation left in place the witness is served
   `ungrounded`, and §3's recorded ceiling exempts canonical non-`measured` classes from the backing check, so
   `b` passes it by design. The mutation is a good one and it reds the **report** half — it is written as
   **`gpcc-d-let-the-citation-survive-an-unrecognised-class`**. `G-PCC-b`'s certifying mutant is
   **`gpcc-b-restore-the-citation-under-an-unrecognised-class`** (the whole closure gap, so the witness is
   served with its footnote under a token the product never recognised — the state prover pass 152 measured).
3. **`gpcc-c-canonicalise-everything-to-ungrounded`** — close the set by refusing the world. `G-PCC-c` must go
   RED. This proves the fix discriminates (`docs/01` §7 over-refusal). **§6 as authored also predicted
   `G-PCC-e`; measured, it does not** (change log 3) — the report keeps the text of any line whose citation
   survives, whatever class it is served under, so the report floor cannot see a collapse of the served class.
   `G-PCC-e` gets its own mutant instead: **`gpcc-e-report-every-line-is-UNKNOWN`**.
4. **`gpcc-f-record-the-model-class`** — close the set on the wire but write the model's own token to the
   record. `G-PCC-f` must go RED while `G-PCC-a` stays green. This proves the record half is not decoration —
   and it is the exact shape `24GROUND-P13` measured (`WIRE class="Measured"` / `RECORD body Class="Measured"`
   disagreeing with each other and with the envelope).
5. **`gpcc-w-delete-the-unrecognised-claim-text`** — added at acceptance (change log 4). Serve LESS instead of
   downgrading: the claim's text is deleted rather than kept. Every refuse-half arm goes green under it, which
   is exactly why `G-PCC-w`'s anti-refusal half needed a mutant of its own rather than an assumption.

**ALL SEVEN ARMS ARE CERTIFIED. Measured, `REVIEW-r125` §3:** `sh scripts/mutants.sh --apply-all
gates/provenance-class-closure` → **7/7 RED, each GREEN before its mutation.**

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 5 | 2026-10-14 | **§2a added (new section, §1/§2 untouched). §3's `G-PCC-w` row amended** to assert `citation_withheld: true` on the served witness; **`G-PCC-c` row amended** to assert `citation_withheld` false/absent on the floor claim. No arm's REQUIRED VERDICT changed. RED at authoring, confirmed by direct re-run (`CGO_ENABLED=1 go test -tags gate -count=1 -run TestGPCCw ./gates/provenance-class-closure/...` FAILS exactly as `D-38`/`24CONF-P45` measured — the witness is absent, `servedOnly` strips it before the new assertion is reached; the product has not been wired against the bool yet). | `D-38` (ruled 2026-10-13) found this ACCEPTED unit's own `G-PCC-w` silently RED on `main` — a fifth `servedOnly`-strips-the-witness instance, caused by class-token closure (`closeClass`) rather than any frame/projection/adjunct/support rule. `D-39`/`D-40` (ruled 2026-10-13/14, `ops/conductor/DECISIONS-LOG.md`) ratify the mechanism-independent reframe this and two siblings (`G-VCV-w`, `G-ABSCAP-a/-b/-c`) wait on: `citation_withheld` (bool, presence-only) replaces `D-38`'s own HELD `"class"` member proposal. `D-40` bind 3 names this unit by name as one of the five re-authored in this same round, before the builder wires any of them. |
| 4 | 2026-08-13 | **Two mutants added beyond §6's four, at acceptance** (`REVIEW-r125` §3): `gpcc-e-report-every-line-is-UNKNOWN` and `gpcc-w-delete-the-unrecognised-claim-text`. §6 is a list of what is OWED, not a ceiling; adding evidence at acceptance is not the "adding a gate at acceptance" exception. | Rows 2 and 3 left `G-PCC-e` and `G-PCC-w` as arms no mutation had ever made red — the control-arm-that-cannot-fail failure mode `REVIEW-r107` names and `scripts/mutants.sh --verify-coverage` exists to refuse. Both new mutants are real shippable defects: the report path refusing the world, and the answer path deleting a claim it cannot vouch for instead of downgrading it (which §2 item 1 froze against BEFORE the fix existed, precisely so it could not be traded away later). |
| 3 | 2026-08-13 | **§6 item 3's prediction corrected: `gpcc-c` reds `G-PCC-c` ONLY, not `G-PCC-e`.** Measured by the builder (`REPORT-24GROUND-P13-builder.md` §4) and re-measured by the reviewer at acceptance. No arm changed. | `G-PCC-e` asserts only that the backed line's TEXT survives, and the report keeps the text of any line whose citation survives whatever its class — so the report floor is structurally blind to a collapse of the SERVED class. The prediction over-claimed the arm's reach; the correction is recorded rather than the arm quietly re-scoped. |
| 2 | 2026-08-13 | **§6 item 2 WITHDRAWN as unavailable-as-worded and replaced.** `G-PCC-b`'s certifying mutant is now `gpcc-b-restore-the-citation-under-an-unrecognised-class`; item 2's own mutation is retained under the arm it actually certifies, `gpcc-d-let-the-citation-survive-an-unrecognised-class`. | The builder measured it first (`REPORT-24GROUND-P13-builder.md` §4, HOLE 1) and the reviewer re-measured it: with the class canonicalisation left standing the witness is served `ungrounded` carrying its citation, and §3's recorded ceiling exempts canonical non-`measured` classes from the backing check — so `G-PCC-b` passes it BY DESIGN and `G-PCC-d` reds instead. **The reviewer wrote a prediction about its own gate's reach and was wrong, in the same contract that names "a census with a selector the defect can satisfy" as the defect.** The distinctness item 2 wanted is measured directly instead (`REVIEW-r125` §3): under the replacement, `gates/grounding-veto-coverage` runs **GREEN** while `G-PCC-b` is **RED**. |
| 1 | 2026-08-13 | Unit created. `PCC-1`/`PCC-2` frozen; the DOWNGRADE disposition frozen (§2) against the refusal alternative the finding left open; `G-PCC-w/a/b/c/d/e/f` authored against the real fixture-tagged binary over three served surfaces; the §4 fixture requirement frozen (two claims, no new chunk, the one-capital-letter differential against `G-VCV` §4); four certifying mutants recorded, not written; the decision NOT to edit `G-VCV-a`'s frozen selector recorded with its consequence (§2). | `OPEN-FINDINGS` **`24GROUND-P13`** (MED, prover pass 152). The closed provenance class set is closed by the inference engine's response-schema `enum`, not by the product's algebra: a per-claim class is validated nowhere, so one non-canonical token skips both the `24GROUND-P12` support veto and the `24GROUND-P1` uncited-measured downgrade and reaches the wire and the append-only record carrying a corpus citation. `docs/00:105` records the guarantee as model-independent; today it is engine-dependent. |
