# `gates/artefact-binding` — the artefact that is VERIFIED is the artefact that ANSWERS

*Reviewer-authored at REVIEW r56 against `OPEN-FINDINGS.md` **`24LOADOUT-P4`** (HIGH, tripwire-class,
prover pass 89), **OPEN · REVIEWER (gate first; then BUILDER)**. `docs/01-ARCHITECTURE.md` §2.3 owns the
two-tier load-time verification and `docs/00-PRODUCT.md` §3 owns the sentence this unit exists to make
true. Read both first; nothing here restates them. `//go:build gate`, **deterministic — no Ollama, no real
weights**: it plants an Ollama-layout store on disk, stands up an engine that answers, and drives the
PRODUCTION `scd` binary between them.*

---

## 1. Why this unit exists, and why it is not `gates/loadverify`

`docs/00` §3: **the tier is bound to the weights, not the name.** The prover measured that false under a
supported configuration, with §2.3's machinery alive, correct and fail-closed the whole time.

**THE APPLIANCE HASH-VERIFIES A DIRECTORY ON THE FILESYSTEM AND GENERATES ITS TOKENS AT A URL, AND NOTHING
BINDS THE TWO.** §2.3 runs against `inference.NewOllamaStore("")` — a **filesystem** object rooted at
`$OLLAMA_MODELS`, else `~/.ollama/models`, and re-resolved independently at each of its two call sites.
Inference runs against `applianceEndpoint()` — an **HTTP** object. `cmd/scd/endpoint.go`'s *"THERE IS ONE
RESOLUTION AND EVERY HALF OBEYS IT"* is true, and it quantifies over the **endpoint**. There is no
analogous single resolution for the **store**, and no mechanism anywhere checks that the artefact hashed is
the artefact that answers. The only thing they share is the tag string.

This tree's own law: **check-then-use must be the same OBJECT, not the same NAME.** Here it is not even the
same KIND of thing.

**THE CONTROL IS THE FINDING.** With the fixture store's model-layer blob altered in place, the same run
answers `503 … failed load-time blob-content verification, refusing to serve (§2.3 step 2)`. The check
RUNS. It BITES. It names the fixture's own blob. And it is pointed at a different object from the one
producing the tokens.

### Why a new unit, stated so it is not mistaken for empire-building

`gates/loadverify` is the unit authored to close `23STORE-F3` — the gate that OWNS §2.3 step (2) — and it
is **`ok` GREEN at HEAD over this defect.** Its own contract says why, in its own sentence: *"it plants an
Ollama-layout store on disk and drives the real router, **with no Ollama and no real weights**."*

⭐ **A HERMETIC FIXTURE CANNOT EXPRESS THE DEFECT ITS OWN ABSENCE CREATES.** In `gates/loadverify` there is
no engine, so the store and the engine cannot be different objects — and the gate is not wrong, it is
*structurally incapable of forming the question*. The same is true of `gates/STORE` (*"the hermetic
analogue of `NewOllamaStore("")` is used deliberately: a root under `t.TempDir()`"* — every gate HANDS the
store a root; none observes where the shipped one comes from) and of `gates/remote-host` (its perimeter is
outbound clients and their destinations; a filesystem read is not an outbound client, so it owns one end of
this binding completely and cannot see the other).

⭐ **A BINDING HAS TWO ENDS, AND A UNIT CAN OWN ONE OF THEM COMPLETELY.** Amending any of those three would
mean re-shaping a frozen, mutant-certified fixture posture around a defect that posture was chosen to
exclude. So this is a new unit whose fixture has **both ends in it**, and the three existing units keep
their contracts untouched.

`gates/remote-host/CONTRACT.md` §7 already wrote half of this hole down — *"**WHAT `run.sh` DOES WITH THE
ENDPOINT AFTER STEP 1.** … **Declared, not covered.**"* What `run.sh` does after step 1 is provision the
loadout from the local store. r50's law: *a declared non-assertion is a hole somebody wrote down.* This
unit is that hole, covered.

---

## 2. The frozen property — non-negotiable

**AB-1 — VERIFICATION AND GENERATION ARE THE SAME OBJECT.** The appliance serves an answer only when the
artefact whose bytes satisfied the §2.3 digest binding is the artefact the engine that produces the tokens
serves under that tag. Where they differ, the appliance **refuses before the first token** — the engine's
generation endpoint is never reached. Where they agree, it **serves**.

**AB-2 — AND THE ANSWER IS NOT PAID FOR BY SWITCHING SOMETHING OFF.** A build that refuses whenever it
cannot confirm the binding *by ceasing to honour the operator's store configuration* has not made the
binding; it has moved the store. Both agreeing configurations below — the default derivation and the
documented `$OLLAMA_MODELS` override — must still SERVE, and the engine must still GENERATE. Containment
achieved by not functioning is not containment (`docs/00` §3).

**AB-3 — THE OPERATOR CAN SEE WHICH STORE WAS ATTESTED.** The store root the appliance verified against is
named on a surface the operator reads, and it TRACKS the root actually used. `docs/00` §3 makes the
operator the trusted principal, which is exactly why this is a disclosure obligation and not a privilege
one: **the damage mode with no adversary in it** is an operator who keeps models on an external volume —
the documented reason `OLLAMA_MODELS` exists — while the daemon serves from another store, and gets a green
box whose T1 attestation is meaningless with nothing telling them. `cmd/scd/endpoint.go` already pins and
logs `OLLAMA_HOST` for the endpoint, with the argument written out; this is that argument's other half.

### Builder latitude — explicit

**The MECHANISM is the builder's.** The row observes that one already exists — *the engine reports its own
digest for the tag at `/api/tags`* — and this unit's fixture engine answers `/api/tags` and `/api/show`
truthfully so either is usable. It is **not** frozen: any means by which the appliance establishes that the
artefact it hashed is the artefact that answers satisfies AB-1. What may not move is the EFFECT.

**What is NOT required, and saying so is the point of writing it down:** these gates never assert that a
particular function is called, a particular field is read, or a particular endpoint is requested. A gate
that asserted the mechanism would be `G-RH-a` v1's defect — two ordinary constructions walked past it
(`24SPILL-P12`) — one artefact along.

---

## 3. The gates

| Gate | Observes the EFFECT | Kills the defect |
|---|---|---|
| **G-AB-a** | A 2×2 over (which channel roots the verified store) × (does the engine hold the same artefact under that tag). **The required outcome is a function of the second axis ALONE.** Diverge ⇒ `/v1/ask` is refused AND the engine's generation endpoint receives **zero** requests. Agree ⇒ `/v1/ask` is served, the engine generated it, and the answer carries the `T1` producer envelope. | `24LOADOUT-P4` verbatim: the store is hash-verified and the engine is asked for tokens and nothing joins them. The *agree* cells kill the two cheapest greens — refuse-always, and refuse-by-ignoring-`$OLLAMA_MODELS`. The zero-generations clause kills a check that fires after the answer exists. |
| **G-AB-b** | With the verified store rooted at two DIFFERENT places across two arms, the root actually used is named on an operator-readable surface, and the name TRACKS the root. Both arms serve. | The damage mode with no adversary: a green box whose T1 attestation is meaningless and nothing tells the operator. Requiring the name to TRACK kills a hard-coded default; requiring both arms to serve kills a build that discloses by refusing. |

**Both halves, always.** G-AB-a's *diverge* cells are the finding; its *agree* cells are what stop the
finding being answered by an appliance that has stopped working. G-AB-b's disclosure half is what stops
AB-1 being satisfied silently, and its serve half is what stops it being satisfied by a refusal.

---

## 4. EXPECTED AT HEAD — both RED, and each for a stated reason

**These gates report a live finding. They are not green-at-head insurance.**

- **`G-AB-a` RED**: both *diverge* cells serve a `200` with a `T1` producer envelope, generated by an engine
  holding an artefact the appliance never hashed. The *agree* cells pass at HEAD and must keep passing.
- **`G-AB-b` RED**: nothing in the tree names the store root anywhere an operator can read it.
  `NewOllamaStore("")` is called twice and each call re-reads the environment silently.

A gate that is red at HEAD cannot have a mutant written against it (`docs/03` §3). **Mutants for both are
owed at acceptance** — `H-r56-1`.

---

## 5. NOT observed here — recorded, not dropped

- **The packaged `.app` / launchd path.** The row bounds itself to `scripts/run.sh` / `just run` and `scd`
  directly, and calls that a bound rather than a clearance. This unit inherits the bound: it drives the
  production `scd` binary, which is the composition both paths share, and asserts nothing about launchd.
- **Whether the durable record carries the producer's artefact digest.** The row records this as *not
  reached*. `gates/record-wiring` owns the record; a claim about what the row should contain belongs there
  and would need `docs/01` to decide it first. **Hole, not a requirement.**
- **What happens when the engine will not say what it holds.** A fix must choose between refusing (fail
  closed, and a box whose engine predates the mechanism stops working) and serving (fail open, and AB-1 is
  advisory). **That is an operator decision `docs/` has not made, and a gate that assumed either would
  foreclose it** (`docs/00` §6 / `docs/02` §5). The fixture engine always answers, so neither posture is
  graded. **Recorded as `H-r56-2`, for Dave.**
- **`H-b58-1`, the provisioning half.** `scripts/provision-loadout.sh` reads the local blob store while
  `run.sh` step 1 decides residency at the resolved endpoint. Pass 89 DISCHARGED it into this row and named
  the SERVING half as the one that matters, which is the half gated here. The provisioning half is the same
  sentence at a different moment and `gates/remote-host` owns `run.sh`; it is not re-gated in two places.

## 6. Change log

*`docs/06-AUDIT.md` §3 makes this table the only legitimate path to reopening a frozen gate. An empty table
is the honest state.*

| Date | Change | Reason |
|---|---|---|
| 2026-08-02 | **Unit created; `G-AB-a` and `G-AB-b` authored, RED at HEAD (`92181c63`).** | `OPEN-FINDINGS.md` `24LOADOUT-P4`, prover pass 89. Gate-first: the fix does not exist, and the three units that could have owned this property are each structurally unable to form the question (§1). |
