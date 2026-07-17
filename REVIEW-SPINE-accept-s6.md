# REVIEW — SPINE S.6 acceptance · versioned prompts (`api/prompts`) · 2026-07-17

Phase A (§3): S.6's gates were green and `gates/SPINE/s6/mutants/` was empty ⇒ ACCEPTANCE. I read the
implementation for the first time here — the gates were frozen and green, so it could teach them nothing.

## What I did — gates added, mutants written, the pass verbatim

No gate added, no gate changed (see H1 below for why I did **not** strengthen G-S6b now). Three mutants
written to `gates/SPINE/s6/mutants/`, one per gate, each reproducing a named `docs/04` defect:

| mutant | defect reproduced | gate that must red |
|---|---|---|
| `g-s6a-content-blind-version` | #15 — `VersionOf` hashes a fixed literal, so an edited prompt keeps its version | `TestGS6a_VersionTracksContent` |
| `g-s6b-drifted-registration` | #15 — a prompt built via `Prompt{...}` directly with a hardcoded version, bypassing `newPrompt` | `TestGS6b_RegisteredVersionsMatchContent` |
| `g-s6c-silent-empty-prompt` | #3 — `Get` returns the zero `Prompt` + nil error for an unknown name | `TestGS6c_UnknownPromptRefused` |

Each mutation was hand-verified first — applies against CODE, **still compiles** (so the gate reddens on the
effect, not a build break), reddens only its own gate, leaves the other two green. Then the mechanical pass:

```
$ sh scripts/mutants.sh --verify-coverage gates/SPINE/s6
all gates in gates/SPINE/s6 have a recorded mutant

$ sh scripts/mutants.sh --apply-all gates/SPINE/s6
  g-s6a-content-blind-version.sh: RED  (gate TestGS6a_VersionTracksContent caught it)
  g-s6b-drifted-registration.sh: RED  (gate TestGS6b_RegisteredVersionsMatchContent caught it)
  g-s6c-silent-empty-prompt.sh: RED  (gate TestGS6c_UnknownPromptRefused caught it)
MUTANT PASS: every recorded mutant made its gate RED.
```

Tree restored clean afterward (`git status` shows no tracked-file changes). All six SPINE units still green
(`s1..s6`). **S.6 is DONE by the only criterion that makes a thing done here: 3/3 gates red under a recorded
mutant.**

## The builder's `## HOLES`, each resolved or deferred

**H1 — empty prompt store ⇒ G-S6b skips ⇒ "central claim unobserved", handed back as the reviewer's gate.**
The builder was **right on every count**, and right to hand it back rather than route around it or fabricate
content. Resolution:

- **G-S6b is weak, not wrong — and it now has a reddenable mutant.** `g-s6b-drifted-registration` injects a
  directly-constructed prompt whose `Version` disagrees with its `Text` (the exact `Prompt{...}`-bypasses-
  `newPrompt` bug a future dev could ship) and G-S6b goes **SKIP → RED**. That is the mechanical proof the
  gate is *sound*: it bites the instant a drifted prompt exists. So the mutant-pass criterion is genuinely
  met, not papered over.
- **But live coverage today is zero, and I am saying so plainly.** With the store empty, G-S6b `t.Skip`s in
  production, so it guards nothing *now* (there is nothing to guard — the invariant is vacuously true over an
  empty set). The mutant certifies the gate, not present coverage. Both facts are true; I record both.
- **I did NOT strengthen the gate (`require len(Names()) > 0`) now.** Doing so is only *satisfiable* by
  registering a prompt, and no `docs/` names any prompt content (`docs/00 §42` is IMMUTABLE: grounding is
  structural, not a prompt instruction; L3 is unbuilt). Enforcing it now would force the builder to fabricate
  field-real input — the mirror sin the protocol names. The builder's own recommendation is correct and I
  adopt it: **fold `len(Names()) > 0` into G-S6b (or add a sibling gate) at the L3 / answer-production
  acceptance, where the first real prompt lands with a real consumer.** Recorded here as a deferred obligation
  the L3 acceptance must discharge — not a change to a frozen gate now.

**H2 — `VersionOf` collision/length/encoding unpinned by any gate.** Deferred, no change. The CONTRACT freezes
"deterministic, collision-resistant, content-derived" and G-S6a enforces exactly that, format-agnostically.
No downstream constraint on the version *format* exists yet (L2.1's `envelope.Producer.PromptVersion` is a
`string` and pins no width). Inventing a format gate now would be the reviewer freezing spec `docs/` does not
state — precisely the failure mode this project exists to prevent. If the SE/provenance layer later needs a
fixed width, that constraint is recorded and gated *there*. The builder's sha256/hex/scheme-tagged choice is
reasonable and unconstrained; nothing forces it, and nothing needs to yet.

## What the builder was right about

- **The H1 handback itself** — flagging the empty-store vacuity, refusing to fabricate a prompt to make the
  gate bite, and refusing to edit a `gates/` file to route around it. That is the discipline working exactly
  as designed; the channel is honoured.
- **The A03 prediction.** The builder foresaw that `api/prompts.Get` and `Names` would be surfaced as dead
  exports until L3 wires them, and that `VersionOf` would *not* be (it has an in-package caller, `newPrompt`).
  Verified verbatim: A03 flags 11 dead exports = the 9 previously-accepted + `Get` + `Names`; `VersionOf` is
  absent. This is the honest governance-precedes-consumer ledger, identical in posture to the accepted s1–s5
  state — **not a regression introduced by S.6.** Accepted as-is.

## My own errors, named

- **I initially misread H1 as "G-S6b has no reddenable mutant, therefore S.6 cannot be accepted."** That was
  wrong. The vacuity is about *live production coverage over an empty store*, not about the gate's
  reddenability: a mutant that injects a drifted registry entry reproduces the real `docs/04 #15` bug and
  reddens G-S6b cleanly. The mechanical answer existed; I nearly deferred the whole certification for want of
  seeing it. Recording so the next pass does not repeat the flinch — a "vacuous today" gate can still be
  proven *sound* by a mutant that supplies the condition the defect needs.

## Ledger

- **Done:** D0 · L2.1 · L2.2 · L1.1 · SPINE S.1 · S.2 · S.3 · S.4 · S.5 · **S.6**.
- **Deferred into L3 acceptance:** strengthen G-S6b with `len(Names()) > 0` when the first real prompt +
  consumer lands (H1); the "prompt version logged in every answer" effect (`Producer.PromptVersion` non-empty)
  gated at the L3 production site, per CONTRACT §S.6 Holes.
- **Next to GATE (§4):** SPINE is complete ⇒ **L3**. Do not read its implementation — it does not exist.
