# REVIEW-L3 — gating the Agent skeleton (L3.1 + L3.2)

**Phase C (gate the next unit).** SPINE is fully accepted — S.1·S.2·S.3·S.4·S.5·S.6, every mutant red
(`git log`). The newest unit (S.6) is done, so per `gates/README.md` §4 the order `SPINE → L3 → L0 → L5 → L4`
puts **L3 (the Agent)** next. I did **not** read any L3 implementation — `services/agent/` does not exist.

## What I did

- Wrote **`gates/L3/CONTRACT.md`** — owns the frozen signatures for the whole L3 tier. It states the frozen
  *properties* of all five units (so the intent is on record and cannot drift) but freezes executable
  signatures and authors gates for **L3.1 (thin loop) + L3.2 (tool registry) only** this round.
- Authored **`gates/L3/l32/`** — the tool-registry gate (`g_l32_registry_test.go`, `helpers_test.go`,
  `fixtures/name_only_tool.go.fixture`). Six gates:
  - **G-L3.2a** — a name-only tool does not *compile* (fixture + subprocess build; must fail with "not
    enough arguments", never a typo — the vacuity guard). The door you cannot bypass. Mirrors D0's G0.5a.
  - **G-L3.2b** — nil handler refused at construction (the constructor is the only door).
  - **G-L3.2c** — the zero-value `Tool` cannot register (or G-L3.2a is decorative).
  - **G-L3.2d** — `Names()` derives from the map **and** every advertised name is invokable and dispatches to
    its own handler. Both halves of the SeedTools defect (`docs/04` #3): no phantom added, no real tool dropped.
  - **G-L3.2e** — an unregistered name errors on both `Lookup` and `Invoke`, never a silent success; the
    registered name is present (the both-halves partner).
  - **G-L3.2f** — a duplicate name is refused (no silent rebind).
- Authored **`gates/L3/l31/`** — the thin-loop gate (`g_l31_loop_test.go`), **Logic-only** (`docs/04` #2).
  Four gates:
  - **G-L3.1a** — a tool call is dispatched *through the registry* and its result fed *back* into the
    transcript. The tool transforms its input (`HANDLED:`+args), so the transformed bytes appearing on the
    next model turn prove the handler ran and its output re-entered the transcript — a loop that skipped the
    registry would show the raw args, never the transform.
  - **G-L3.1b** — the loop is bounded: a model that never finalizes returns an error within `maxSteps`, never
    spins (v1's double-Wait as a `while(true)`). 5s timeout is a hang-guard; the assertion is the step count.
  - **G-L3.1c** — model, registry and a positive `maxSteps` are required constructor args (`docs/04` #1 — no
    defaulted no-op the way v1's `provision:` hook defaulted); a valid construction succeeds (both halves).
  - **G-L3.1d** — the returned answer is the model's exact final text; the loop never fabricates or rewrites
    it. The both-halves partner to G-L3.1b, and the anchor an acceptance mutant will attack.

## The gate run (verbatim, `go test -tags gate ./gates/...`)

```
ok    gates/D0            ·  ok  gates/L2.1  ·  ok  gates/L2.2
ok    gates/SPINE/s1..s6  (all six)
FAIL  gates/L1.1   [setup failed]  package services/router not built  — pre-existing, unbuilt unit
FAIL  gates/L3/l31 [setup failed]  package services/agent not built   — NEW, intended RED-until-built
FAIL  gates/L3/l32 [setup failed]  package services/agent not built   — NEW, intended RED-until-built
FAIL  gates/antipattern  TestA03_NoTestOnlyExports  — pre-existing (see below)
```

The L3 gates fail to compile because `services/agent` does not exist. **That is correct** (`gates/README.md`
§4, `docs/03` §3): the gate is committed before the implementation and is red until the builder builds it. No
mutant pass this round — mutants patch an implementation and therefore cannot precede one (`docs/03` §3); they
land at L3 acceptance.

## Resolving the builder's `## HOLES` (`REPORT-SPINE-prompts.md`)

- **H1 — the empty prompt store leaves S.6's central claim unobserved, handed back rather than papered over.**
  **The builder was right, and I am honouring the channel.** It refused to register invented prompt text to
  make G-S6b bite, because that would be fabricating field-real input for a gate — the exact mirror-sin the
  protocol names. It handed G-S6b's `len(Names())>0` strengthening back to me instead of routing around it.
  **Resolution: deferred forward to L3.3 acceptance, tracked.** The strengthening becomes *satisfiable* only
  when L3's ANSWER production registers the first real answer-system prompt and logs its version in the answer
  envelope (`envelope.Producer.PromptVersion`). I froze that as an L3.3 property in the CONTRACT
  (property 4). **I did not touch the frozen G-S6b this round** — it is not yet satisfiable, and editing a
  frozen gate to a currently-unmeetable assertion is worse than the recorded gap (`docs/03` §5). The S.6
  acceptance is on record as expecting this; it will not be surprised.
- **H2 — `VersionOf` format (digest/length/encoding) is unpinned.** Acknowledged, no action. L3 copies the
  version string into `Producer.PromptVersion` verbatim; nothing at L3 needs a fixed width. If a downstream
  provenance/SE layer later needs a format, that is a constraint to record then, as the builder said.

## A03 is red, and it is L3's checklist — recorded because it is a real signal

`TestA03_NoTestOnlyExports` is **red at HEAD, before my change** (it scans product source; my change adds only
`gates/L3/`). It reports eleven exported symbols with **no production caller**:

```
grounding.Validate · grounding.Derive · grounding.CanCiteAs   (S.2/S.3)
prompts.Get · prompts.Names                                    (S.6)
auth.Verify                                                    (S.4)
guard.Screen · guard.Spotlight · guard.Unspotlight · guard.Active  (S.1/S.5)
knowledge.Open                                                 (L2.2)
```

This is not a defect to fix — it is the **expected pre-consumer state**. SPINE is *"a gate on every unit in
L1, L2 and L3"* (`docs/02` §D-SPINE): the spine mechanisms were built before their consumer, and **L3 is that
consumer.** This list is a mechanical, independent checklist of the surface the agent must *consume rather than
reimplement*: the loop must screen retrieved text through `guard.Screen`/`Spotlight` (S.1), validate claims via
`grounding.Validate` (S.2), respect `grounding.CanCiteAs`/`Derive` (S.3), gate op-access via `guard.Active`
(S.5), read prompts via `prompts.Get`/`Names` (S.6), and so on. **A03 going green is a second, independent
signal that L3 is genuinely wired** — it cannot be talked green by a loop that quietly re-implements grounding.
Flagged so the L3 build treats these as its wiring list, and the L3 acceptance treats A03-green as
corroboration (necessary, not sufficient — the l31/l32 gates and the mutant pass remain the exam).

## My own errors and choices, named

- **Scope: I gated the skeleton (L3.1 + L3.2), not the whole tier.** A deliberate choice, recorded in the
  CONTRACT: gating L3.3 (ANSWER)/L3.4 (REPORT)/L3.5 (proactivity) now would mean freezing two coupled
  speculative type-surfaces (the loop's transcript/message types *and* the answer-assembly types) against each
  other before either exists. Their properties are frozen in the CONTRACT; their executable gates land next
  round against the loop's *landed* types (permitted — L3.1 is then an earlier unit). If a future reviewer
  judges this too cautious, the properties are already on record to gate against.
- **The `Model` interface (`Turn`/`Step`) is mine, and arguable.** The frozen *properties* (required injected
  deps, bounded steps, dispatch-through-registry, answer-from-model) hold wherever tool-call *parsing* sits; I
  put it in the router-client adapter so the loop receives parsed `Step`s. If the builder wants parsing in the
  loop, that reshapes the seam — **bring the argument**; the gates move, the properties do not. This channel
  has been right about the reviewer's own gates before.
- **L3.5's home is invented** (`services/agent`); `docs/` names no home for the proactivity ranker. Arguable.
- **The `l31/` gates are Logic-only and I labelled them so.** The `Model` is a fake standing in for the real
  router+model producer (`docs/04` #2). They prove the loop's control logic and **may not be reported
  Operational**; the Operational gate (real router serving a real model) is LIVE and lands with L1.1/L1.3.

## Anything the builder was right about

- **The empty prompt store (H1).** Keeping it honestly empty and handing the gate back was the correct move,
  and the load-bearing channel the protocol depends on. Recorded above and honoured.
