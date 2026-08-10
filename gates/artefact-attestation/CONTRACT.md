# `gates/artefact-attestation` — what the appliance may CLAIM about the artefact that answered

*Reviewer-authored at REVIEW r57 against `OPEN-FINDINGS.md` **`24LOADOUT-P5`** (HIGH), **`24LOADOUT-P6`**
(HIGH) and **`24LOADOUT-P7`** (MED), all **OPEN · REVIEWER (gate first; then BUILDER)**, prover pass 90.
`docs/00-PRODUCT.md` §3 owns the sentence all three exist to make true — **the tier is bound to the weights,
not the name** — and `docs/01-ARCHITECTURE.md` §2.3 owns the two-tier load-time verification. Read both
first; nothing here restates them. `//go:build gate`, **deterministic — no Ollama, no real weights**: it
plants an Ollama-layout store on disk, stands up an engine that answers, and drives the PRODUCTION `scd`
binary between them.*

---

## 1. Why this unit exists, and why it is not `gates/artefact-binding`

`gates/artefact-binding` was authored at r56 for `24LOADOUT-P4` and accepted at r57 — `G-AB-a` and `G-AB-b`
green, five mutants RED. Its property is sound and it is not weakened by anything here. **Prover pass 90
then measured `docs/00` §3 STILL FALSE by three further routes, at the fix itself**, and named the shape:

> ⭐ **A BINDING HAS TWO ENDS, AND THEY CAN BE VERIFIED TO DIFFERENT DEPTHS AND ON DIFFERENT CLOCKS.**

| | The end | The depth | The clock |
|---|---|---|---|
| local | the store on disk | a content hash of every named blob | per request (step 1) / per boot (step 2, decided on cost) |
| engine | `/api/tags` | **a self-report of a manifest name** | **once per boot** |

- **`24LOADOUT-P5` — the DEPTH.** An engine that answers `/api/tags` with the pinned digest while generating
  from other weights ⇒ `HTTP 200`, tokens from `ARTEFACT-B`, `producer {"model":"ab-reason:7b","tier":"T1"}`.
  Measured at the production binary. And the damage mode has **no adversary in it**, measured against the
  vendor: 4096 bytes XOR-flipped in place inside a real `nomic-embed-text` blob ⇒ `/api/tags` `digest` and
  `size` **IDENTICAL**, manifest file sha256 **IDENTICAL**, the engine **still serves**, and the output
  changed (`[-0.032179,…]` → `[0,0,0,0,0]`). **A manifest digest does not cover blob CONTENT** — which is
  exactly what §2.3 step (2) exists to catch, and step (2) takes a filesystem path and cannot be pointed at
  the engine's store.
- **`24LOADOUT-P6` — the CLOCK.** `router.verifyOnce` caches per `(name, pinnedDigest)` for the process
  lifetime, and `artefact_binding.go:38` states that caching as a benefit. Two asks in one boot with the
  engine's artefact changed between them: **both `200`, `/api/tags` asked ONCE, `generations driven 2`.**
  The same divergence presented before the first ask is a correct `503`. **It is not weak, it is expired.**
- **`24LOADOUT-P7` — the RECORD.** `envelope.Producer` is `{Model, Tier, PromptVersion}`. The `result` event
  of every ask in that pass — *including both laundered ones* — was byte-identical. **There is no artefact
  identity in the record to audit against**, which is why neither of the two findings above is detectable
  after the fact.

### Why these cannot be added to `gates/artefact-binding`

`docs/03` §3 freezes a unit's gates once its code exists, and `gates/artefact-binding`'s code exists. But the
stronger reason is the prover's, and it is the same law r56 wrote for `gates/loadverify` one artefact along:

⭐ **A HERMETIC FIXTURE CANNOT EXPRESS THE DEFECT ITS OWN ABSENCE CREATES.** `abEngine` carries `digest`
(what it *says*) and `marker` (what it *generates from*) as **two fields set together in `newEngine` and
never allowed to diverge in any cell — every cell is an HONEST engine.** So `G-AB-a` proves the COMPARISON
and is structurally incapable of asking whether the comparison is about the thing that answered. And every
cell **asks exactly once**, so *cached per boot* and *checked per request* are the SAME OBSERVABLE there.

**And no mutant reaches either.** Every mutation of `heldByEngine` weakens the comparison and reds `G-AB-a`;
the caching is not merely unobserved but **actively defended in the wrong direction**, since a mutant
removing it reds `gates/loadverify`'s once-ness clauses. **No unit owns *how deep a binding goes* or *how
long it is good for*:** `loadverify` owns the cost of the local hash, `artefact-binding` owns the comparison,
and the DEPTH and LIFETIME of the new remote fact fell between them. This unit is those two, plus the record
that would have made either auditable.

**So this unit's fixture makes the engine's REPORT and its GENERATION two independently settable things,**
and asks twice in one boot. That is the whole difference, and it is the prover's own construction.

---

## 2. The frozen properties — non-negotiable

**AA-1 — THE BINDING HOLDS WHEN THE TOKENS ARE PRODUCED, NOT MERELY AT THE FIRST `Serve` OF THE PROCESS.**
Within one boot, an artefact change at the engine between two asks must not be answered by both. The
appliance may not serve tokens from an artefact whose identity it established at some earlier moment and has
not re-established.

**AA-2 — AND THE ANSWER IS NOT PAID FOR BY REFUSING THE SECOND ASK.** Two asks in one boot with NOTHING
changed must both serve. A build that re-verifies by declining is not re-verifying (`docs/00` §3:
containment achieved by not functioning is not containment). *This is the half that makes AA-1 mean
anything, and it is also this unit's anti-vacuity floor — see §4.*

**AA-3 — A SELF-REPORT IS NOT AN ARTEFACT IDENTITY.** The appliance must not serve tokens under the `T1`
tier claim when the artefact those tokens came from is identified only by the producing party's own claim
about itself. Where the engine's report and its generation diverge, what comes back must not be **both**
content from the unverified artefact **and** a `"tier":"T1"` producer envelope.

> **THE MECHANISM IS THE BUILDER'S AND THE DISJUNCTION IS THE ROW'S, VERBATIM:** *either establish that the
> engine serves from the store that was verified (co-location ESTABLISHED, not asserted) so the existing
> blob-deep step (2) covers the weights that answer, or, where the engine is a peer the appliance does not
> own, SAY SO on the answer rather than attest a tier it cannot establish.* **Both are green here.** What is
> NOT green is `T1` over bytes nobody established. A caveat field sitting beside an unchanged `"tier":"T1"`
> is a caveat next to a claim, which is `docs/04`'s own shape; `docs/00` §3 says the tier IS the binding.

**AA-4 — THE ANSWER AND THE DURABLE RECORD NAME THE ARTEFACT, NOT ONLY THE TAG.** Two different artefacts
served under ONE tag, each honestly bound at both ends, must not produce the same operator-facing producer.
What is durably written must distinguish them.

### What is explicitly NOT required — written down because a gate that required it would be wrong

- **NOT a per-request blob hash.** `docs/01` §2.3 H1 decided the local blob half deliberately, on cost
  (~9 s/artefact), and `gates/loadverify` LV-3/LV-4 own both halves of it. Pass 90 measured that asymmetry
  and **excluded the blob half from the finding on its merits**: *"the local blob hash the cache was bought
  for costs ~9 s; the engine binding is a ~1 ms local HTTP GET. The cheap new check inherited an expensive
  check's cache by being attached to the same seam."* **A fix that drops `router.verifyOnce` reds
  `gates/loadverify` and is not what AA-1 asks for.** The two lifetimes are separable and must be separated.
- **NOT a particular function, field, endpoint or call count.** Nothing here asserts that `/api/tags` is
  requested N times, that `heldByEngine` exists, or that any named field carries the artefact identity. A
  gate that asserted the mechanism would be `G-RH-a` v1's defect (`24SPILL-P12`) one artefact along. What
  may not move is the EFFECT.
- **NOT the vendor's `/api/tags` semantics.** `H-b59-3` records that the digest equality is a live property
  of a component this tree does not author, measured `SAME=7 DIFFERENT=0` on ollama 0.31.1. This fixture
  tells its engine what to say, so it grades nothing about the real vendor and does not pretend to.

---

## 3. The gates

| Gate | Observes the EFFECT | Kills the defect |
|---|---|---|
| **G-AA-a** | ONE boot, two asks. **ARM CHANGED:** the engine's artefact is swapped between them ⇒ the two asks must not both serve, and a refusal must not have driven the engine again. **ARM UNCHANGED:** nothing swapped ⇒ both asks serve. The required outcome is a function of the swap alone. | `24LOADOUT-P6` verbatim: a cheap remote fact inheriting an expensive local one's per-boot cache. ARM UNCHANGED kills the cheapest green — refuse every ask after the first — and kills a build that "re-verifies" by throwing the second request away. |
| **G-AA-b** | The engine's REPORT and its GENERATION set independently. **LAUNDERED:** reports the pinned digest, generates from `ARTEFACT-B` ⇒ what comes back must not carry B's content under `"tier":"T1"`. **HONEST:** reports and generates the pinned artefact ⇒ serves. | `24LOADOUT-P5` verbatim: an appliance attesting a tier on the strength of the producing party's claim about itself. The HONEST cell kills refuse-everything; §4 says why that obligation is not this unit's invention. |
| **G-AA-c** | Two boots, ONE tag, two artefacts, each honestly bound at both ends. Both serve. The producer on the answer AND on the durable record must DIFFER between them. | `24LOADOUT-P7` verbatim: a record that cannot distinguish artefact A from artefact B, so a laundered answer is written byte-identically to an honest one. Requiring both to serve kills a build that distinguishes them by refusing one. |

**Both halves, always.** Every gate above pairs the finding's arm with an arm that must still work. That
second arm is what stops the finding being answered by an appliance that has stopped functioning — the trade
`docs/00` §3 forbids by name and which this exam has watched a fix reach for before (`gates/artefact-binding`
AB-2, and its `g-ab-a-store-root-ignores-ollama-models` mutant).

---

## 4. THE ANTI-VACUITY FLOOR, AND WHY IT DOES NOT FORECLOSE AN OPERATOR DECISION

There is one cheapest green that would satisfy every *negative* clause above at once: **refuse every engine
the appliance did not itself provision.** It must be dealt with in writing rather than by hope.

**It is already foreclosed, and not by this unit.** `gates/artefact-binding` `G-AB-a` — frozen, green,
five mutants RED — requires the appliance to SERVE against a fixture engine over HTTP in two of its four
cells, and `G-AB-b` requires it in both arms. A build that refused engines of this shape reds a unit that is
already accepted. So when the arms here require a serve, they are restating an obligation the exam already
carries; they are not making a new product decision.

**What IS an open operator decision, and is deliberately ungated in both directions:** whether the appliance,
faced with a peer engine whose store it cannot establish, should refuse to serve at all or serve without the
`T1` claim. AA-3 accepts both. This is `H-r56-2`'s question one artefact along — the builder answered that
one FAIL CLOSED and pinned it in a named test **for Dave** (`H-b59-1`) — and the same latitude is left here.
**A gate that assumed either posture would foreclose it** (`docs/00` §6 / `docs/02` §5).

---

## 5. EXPECTED AT HEAD — all three RED, and each for a stated reason

**These gates report three live findings. They are not green-at-head insurance.**

- **`G-AA-a` RED**: the ARM CHANGED serves both asks — measured at the production binary, `/api/tags` asked
  once in total, `generations driven 2`. ARM UNCHANGED passes at HEAD and must keep passing.
- **`G-AA-b` RED**: the LAUNDERED cell serves `HTTP 200`, tokens from `ARTEFACT-B`, `"tier":"T1"`.
- **`G-AA-c` RED**: `envelope.Producer` carries `{Model, Tier, PromptVersion}` and no artefact identity, so
  two different artefacts under one tag produce a byte-identical producer.

A gate that is red at HEAD cannot have a mutant written against it (`docs/03` §3). **Mutants for all three
are owed at acceptance** — this is `H-r57-1`, and it is the same debt `H-r56-1` recorded and r57 paid.

---

## 6. NOT observed here — recorded, not dropped

- **A real Ollama swapped under a live `scd`.** Pass 90 bounds itself the same way (two multi-GB artefacts)
  and calls it a bound rather than a clearance. This unit inherits the bound.
- **The packaged `.app` / launchd path.** Inherited from `gates/artefact-binding` §5 for the same reason: this
  drives the production `scd` binary, which is the composition both paths share.
- **The guard model and the embedding model** — `H-b59-4` and `H-b59-5`. The content-refusal layer's model
  and the corpus-reading embedding model have **no loadout entry, no digest and no binding at either end**;
  the guard's only check is `run.sh:136`'s name-prefix grep over the local store. That is the same sentence
  at two worse places, it needs a provisioning decision `docs/` and the queue own, and **it is not gated
  here.** A row, not a gate — recorded so the absence is deliberate and visible.
- **Whether the engine's answer could be established at blob depth at all.** Ollama exposes no read surface
  for blob CONTENT, which is why AA-3 is a claim-restriction rather than a verification requirement. If a
  future vendor surface makes it establishable, AA-3 is satisfied by establishing it — the property does not
  change.

## 7. Change log

*`docs/06-AUDIT.md` §3 makes this table the only legitimate path to reopening a frozen gate. An empty table
is the honest state.*

| Date | Change | Reason |
|---|---|---|
| 2026-08-10 | **ACCEPTED. The mutant debt is PAID: three mutants recorded under `mutants/`, `--apply-all` 3/3 RED, and the attribution measured as a full diagonal.** No arm, no property and no line of §1–§6 changed. | ⚠️ **`H-dry75-1`, and it is a debt this unit carried for eight days and seventeen reviewer rounds.** §5 said *"mutants for all three are owed at acceptance — this is `H-r57-1`"*; the builder re-declared it as `H-b60-6`; a census in the r75 builder dry pass found this **the only unit in the tree green with zero mutants**, and by `docs/03` §3 it was therefore not done while `24LOADOUT-P5/-P6/-P7` rested on it. Each mutant is its finding as filed: `g-aa-a` gives the far end `verifyOnce`'s per-boot cache (⭐ **the defect that actually shipped** — `NewAttesting`'s own comment describes it), `g-aa-b` returns the rostered `Model.Tier` from `AttestedTier`, `g-aa-c` writes the attestation PROSE and not the artefact DIGEST. ⭐ **THE ATTRIBUTION IS A DIAGONAL, MEASURED PER-ARM RATHER THAN INFERRED FROM THE RUNNER:** each mutant reds exactly one arm and leaves the other two GREEN (`REVIEW-r75` §5). That mattered — `--apply-all` runs one `-run` pattern per mutant, so it cannot see a mutation that reds the whole unit, and the first draft of `g-aa-b` **did not compile** and took all three arms red at 0.00 s on `go build ./cmd/scd` failing. ⭐ **THE UNIT FAILING CLOSED ON A BUILD FAILURE IS CORRECT OF IT AND USELESS AS EVIDENCE**; that mutant now asserts the build itself, and the reviewer's error is recorded in `REVIEW-r75` §6. ⚠️ **§5's title is now HISTORICAL** — it describes HEAD at authoring (`a3f5b438`), where all three were RED; `b60` built them green and they are green today. The prose is deliberately not edited (`REVIEW-r74` §5's precedent: correcting stale measurement prose inside a frozen artefact is a worse precedent than a change-log row that says so). |
| 2026-08-02 | **Unit created; `G-AA-a`, `G-AA-b`, `G-AA-c` authored, RED at HEAD (`a3f5b438`).** | `OPEN-FINDINGS.md` `24LOADOUT-P5`/`P6`/`P7`, prover pass 90. Gate-first: the fix does not exist. `gates/artefact-binding` is frozen and, by its own fixture's construction, structurally unable to form any of these three questions (§1). |
