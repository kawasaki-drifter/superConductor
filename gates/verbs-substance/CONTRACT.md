# `gates/verbs-substance` — the verbs produce GROUNDED answers over the wire (BUILD-QUEUE Phase 2): the frozen contract

*Written by the reviewer **against committed `docs/07-APP-API.md` §4–§5, `docs/08-MODEL-BOUNDARY.md` §3,
and `BUILD-QUEUE.md` Phase 2 — WITHOUT reading any verb-substance implementation. There is none: the six
POST verb/provision routes in `cmd/scd/main.go` are mounted behind auth and every one returns an honest
`501` (`handleVerbNotBuilt`); `agent.ModelProvider` does not exist (`grep -rn ModelProvider services core
cmd api` → no match); `services/agent.AssembleAnswer`/`AssembleReport` are dead exports on the A03 ledger.
That is the correct step-1 state (`gates/README.md`): the gate is frozen from here; the builder builds to
it. It is RED until the agent request loop, the `ModelProvider` seam, the `//go:build gate` fixture
provider + corpus, and the streaming `/v1/ask` + `/v1/report` handlers exist — as intended.*

This is the **deferred conformance gate** that `gates/verbs/CONTRACT.md` §Holes **H-verbs-a** named and
refused to invent, now unblocked by the ratified `docs/08` (commit `7985c39`). `gates/verbs` owns the
**auth floor** of the write surface (every POST fails auth closed, `401` not `200`/`403`); **this owns the
substance**: given an admitted request, the verb streams a **grounded** answer of record and cannot launder
an ungroundable claim as sourced. A green `gates/verbs` is *not* "the verbs work"; a green
`gates/verbs-substance` is. Read `docs/07` §4–§5 and `docs/08` §3 first; this does not restate them.

---

## Scope — Ask and Report only (Phase 2). What this does NOT own

- **Compute (`/v1/compute`) is Phase 3**, with its own reviewer-authored gate (sandbox isolation: no
  network, no fs escape, result-not-code, resource bounds — `BUILD-QUEUE.md` Phase 3, `docs/07` §3/§5.6).
  Not gated here.
- **Provision (`/v1/provision/*`) is Phase 4** (provenance-at-ingest, refresh atomicity, go-dark), its own
  gate. Not here.
- **The real inference engine (Ollama/`llama-server`) is a LIVE obligation** (`docs/08` §2,
  `//go:build livegate`). This gate drives the **deterministic fixture provider** (`docs/08` §3), never real
  weights — model *quality* is out of scope; grounding/streaming/provenance *wiring* is the whole scope.
- **The SwiftUI client half is LIVE** (`docs/07` §6–§7, carried hole H-verbs-b from `gates/wire`). This is
  the server side of the wire only.

---

## How the gate observes — the fixture-tagged real binary (`docs/08` §3)

`docs/07` §5.4 mandates a **real-binary** verb gate driven by a fixture corpus that forces a specific
grounding outcome; `docs/08` §3 supplies the seam `gates/verbs/CONTRACT.md` said was missing:

- The app daemon is built **`//go:build gate`**, which swaps in a **fixture `agent.ModelProvider`** at the
  composition root (`docs/08` §1 — `cmd/agentd` *or* an extension of `cmd/scd`, builder's choice per
  `BUILD-QUEUE.md`; the gate is topology-agnostic and never names the package). The fixture provider's
  `Model.Turn` returns a **deterministic scripted `Step` sequence** (`docs/08` §3). Production builds
  physically cannot contain this path — the NATSEC invariant (`docs/08` §3, `docs/04` #11/#12) — because it
  is compiled out without the tag; `just build`/the ship-hygiene gate (`docs/05` §5) never pass it.
- **The boot seam (reviewer-frozen, builder-satisfied).** The gate boots the daemon exactly as
  `gates/verbs`/`gates/wire` do — **clean clone of HEAD → `just run` → read `.run/address` + `.run/token`**
  (`docs/07` §2; the G0.1 clean-clone idiom, `gates/D0`) — with one difference: it exports
  **`SCD_BUILD_TAGS=gate`** into the `just run` environment. The builder wires `scripts/run.sh` to thread
  `${SCD_BUILD_TAGS}` into the app-daemon `go build -tags …`. This is the minimal documented hook that lets
  the *same wiring* boot the fixture build under gate and the real build in production (`docs/08` §3: "the
  wiring under test is identical across both builds; only the model's proposed claims are scripted"). It is
  a **boot seam, not product architecture** — the fixture path is still `//go:build gate`, so honoring the
  env var on `just run` cannot leak a fabrication route into a shipped artifact. Recorded as decision D-1
  below; if `docs/` later specifies a different hook, this line reconciles at acceptance with a recorded
  reason.

Only the **model's proposed claims** are scripted. Retrieval, RRF/Trim, `router.Serve`, grounding
(`AssembleAnswer`/`AssembleReport`), the SSE encoder, and provenance stamping are the **real production
wiring** under test — a defect in any of them is what these gates catch.

## The fixture contract (frozen requirement on the `//go:build gate` fixture — grounded in `docs/08` §3)

`docs/08` §3 enumerates exactly the outcomes the fixture must make observable. This gate freezes them as a
requirement the builder's fixture **must** exhibit, so each assertion below is **non-vacuous**. For the
canonical Ask the gate issues, the fixture model proposes a deterministic answer containing **both**:

- **≥1 measured claim citing a corpus-KNOWN id** — must survive grounding as `measured` with a non-empty
  citation (the "survives as grounded" case, `docs/08` §3); and
- **≥1 measured claim citing a corpus-ABSENT id** — must be **downgraded to `ungrounded`** by the real
  grounding pass (`services/agent` answer grounding; `gates/verbs/CONTRACT.md` records the
  uncited-measured→`ungrounded` downgrade), never shown as sourced.

For the canonical Report, the fixture proposes a deterministic report with **≥1 line whose citation does not
survive** — which must surface as the **literal `UNKNOWN`** (`docs/07` §3), never its drafted prose, never
dropped. The fixture corpus of known ids is a **small committed fixture under this gate** (`docs/08` §3);
its exact schema is the builder's, read by the fixture-tagged daemon — the gate asserts the *effect*, not
the corpus format.

**Why both-in-one-answer.** A broken grounder that classifies **everything** `ungrounded` fails G-VSUB-b
(nothing survives); one that classifies **everything** `measured` fails G-VSUB-a (nothing downgrades).
Neither degenerate implementation can pass both halves — that is what makes ∃-grounded ∧ ∃-downgraded a
real anti-laundering check rather than theatre (`docs/03` §4).

---

## The gates (all observe EFFECTS at the SSE surface — never a proxy)

*Grounded in `docs/07` §3 (the SSE `token`…`result` pattern), §4 (the provenance envelope + the streaming
anti-laundering rule), §5.4–§5.5 (what the conformance gate must observe), and `docs/08` §3.*

| Gate | Drives | Observes (the effect) | Named defect it reproduces |
|---|---|---|---|
| **G-VSUB-a** | `POST /v1/ask` | **(corrected 2026-10-13, see change log)** no claim in the served array carries `class:"measured"` with **zero citations**, AND `refused_claims` is **≥1** — the corpus-absent measured claim was downgraded and counted, not laundered, and B7's `servedOnly` correctly strips it from the served array entirely (it has no real backing chunk to show) | grounding downgrade is a no-op ⇒ an uncited/unknown-cited measured claim ships as `measured`/sourced with zero citations (the laundering the four classes exist to prevent, `docs/00` §3), uncounted in `refused_claims` |
| **G-VSUB-b** | `POST /v1/ask` | the terminal envelope contains **≥1 claim `class:"measured"` with a non-empty citation** — a known-cited claim survived grounding | grounding drops/blanks every claim (nothing survives), or never emits `measured` — the answer that grounds to nothing while pretending to have grounded |
| **G-VSUB-c** | `POST /v1/report` | the terminal report envelope contains a line that is the **literal `UNKNOWN`** | an ungroundable line is **dropped** or emitted as its **drafted prose uncited** (the confabulated-report failure, `docs/00` §2) instead of `UNKNOWN` |
| **G-VSUB-d** | `POST /v1/ask` | the stream terminates in **exactly one** `result` event, and **no `token` event carries provenance** (`class`/`citations`/`producer`/`prompt_version`) | provenance streamed on a provisional `token` event ⇒ fluent pre-grounding prose renders as sourced before the terminal envelope downgrades it (`docs/07` §4, the streaming laundering break); or a stream with zero/many authoritative envelopes |
| **G-VSUB-e** | `POST /v1/ask` | `producer.prompt_version` is non-empty and **equals `prompts.VersionOf` of the SERVED `ask` artifact** (`api/prompts`; `/v1/ask` serves the `ask` prompt, `docs/07` §3) — never another committed prompt's version | a **hand-bumped/hardcoded** `prompt_version` (`docs/04` #15), OR **cross-prompt drift**: provenance carrying a *different committed prompt's* version than the one served (OPEN-FINDINGS 21-F3) — the union check that accepted *any* committed version was blind to it |

**Both halves, per the whole unit.** The reject-side effects (a claim downgraded to `ungrounded`, a line
that is `UNKNOWN`, a `token` with no provenance) only mean something because the accept-side effects (a
`measured` claim that *survived* with a citation, a `prompt_version` that *matches* a real artifact) prove
the pipeline can also ground and stamp correctly. A grounder that emits `ungrounded` for everything, or
strips every field, would satisfy the reject halves alone — G-VSUB-b and G-VSUB-e are what forbid that.

---

## What a defect here would look like that these gates CANNOT see

- The real engine confabulating (fluent but wrong) — that is model **quality**, a LIVE concern (`docs/08`
  §2); this gate scripts the model, so it cannot see it. Correct: quality is not wiring.
- A retrieval/RRF/Trim ranking regression that still returns *some* groundable id — the fixture forces a
  known and an absent id, not a ranking-quality judgement; ranking substance is L3's own gates.
- The client rendering a `token` as sourced despite the terminal envelope — the **client** half, LIVE
  (H-verbs-b). This gate asserts the *server* does not put provenance on tokens; it cannot police the app.
- Compute/provision substance — separate phases, separate gates (scope above).

---

## Mutants — deferred to acceptance, correctly empty now

`mutants/` is empty and that is correct (`gates/README.md`): a mutant patches an implementation, so it
cannot precede one. At acceptance (§3 of `PROMPT-REVIEW`), after the handlers exist and every G-VSUB gate
is green, the reviewer writes — against the now-frozen gate and the now-existing code — at minimum, and
proves each reddens the named gate against **code**, not comments:

- **downgrade no-op** — make the uncited/unknown-cited-measured → `ungrounded` downgrade a pass-through ⇒
  **G-VSUB-a** must red (the corpus-absent claim ships as `measured`).
- **membership check removed** — drop the corpus-known-set check so a valid claim is blanked/dropped ⇒
  **G-VSUB-b** must red (no `measured`-with-citation survives).
- **UNKNOWN → drop** (and separately **UNKNOWN → drafted-prose-uncited**) ⇒ **G-VSUB-c** must red.
- **provenance on token** — stamp `class`/`producer` onto a `token` event ⇒ **G-VSUB-d** must red; and
  **collapse/duplicate the terminal `result`** ⇒ G-VSUB-d must red.
- **hardcode `prompt_version`** — return a fixed string (or hand-bumped integer) instead of
  `prompts.VersionOf(served)` ⇒ **G-VSUB-e** must red.
- **cross-prompt drift** (added at the 21-F3 reopen) — stamp *another committed prompt's* version (point the
  `AssembleAnswer` stamp arg at `reportPrompt` while `/v1/ask` still serves `ask`) ⇒ **G-VSUB-e** must red.
  This is the mutant the pre-21-F3 union check stayed green under.

Until then, `mutants/` stays empty; a populated-but-unproven mutant dir would itself be the lie the method
exists to prevent (`docs/04` #3 — a name pointing at nothing, inside the mechanism built to catch it).

---

## Decisions / Holes (carried into `REVIEW-verbs-substance.md`)

- **D-1 — the `SCD_BUILD_TAGS=gate` boot seam is reviewer-specified, not docs-specified.** `docs/08` §3
  decided build-tag isolation and that "the substance gate builds the daemon with that tag and boots it,"
  but left the mechanical hook that threads the tag through `just run` unspecified (and `BUILD-QUEUE.md`
  deliberately leaves the daemon *package* to the builder). I freeze the minimal hook — `run.sh` honors
  `${SCD_BUILD_TAGS}` — the way `gates/L5` H2 recommended the S.6 wire manifest that `docs/07` then adopted:
  a documented seam the build loop implements, revisable at acceptance with a recorded reason if `docs/`
  specifies a different one. It cannot weaken the ship invariant (the fixture is `//go:build gate`
  regardless).
- **H-verbs-a — CLOSED by `docs/08`** (was BLOCKING in `gates/verbs`). The fixture-injection surface exists
  in the committed spec; this gate is its consumer. Recorded closed.
- **H-verbs-b (carried) — the client half is LIVE.** Not closable from `gates/`.

## Change log

*Created 2026-07-23 (empty where nothing has changed). `docs/06-AUDIT.md` §3 makes this table the **only**
legitimate path to reopening a frozen gate: a reopen is valid only when "recorded with its reason" here. The
section did not exist on 19 of 21 contracts, so the rule was unexecutable and three audits' findings had
nowhere to land (`AUDIT-FINDINGS-2026-07-23-META.md` M1). An empty table is the honest state; absence of the
table was not.*

| Date | Change | Reason |
|---|---|---|
| 2026-10-13 | **Corrected G-VSUB-a** from "the served `claims[]` array contains ≥1 entry with `class:"ungrounded"`" to "no served claim carries `class:"measured"` with zero citations, AND `refused_claims` ≥1." | **`24CONF-P42`, `D-36` (`ops/conductor/DECISIONS-LOG.md`).** This gate was accepted (2026-07-23 reopen) BEFORE B7 (`ops/DEPLOY-WINDOW-RECORD-2026-09-10.md`) landed `servedOnly` (`cmd/scd/verbs.go`), which strips EVERY `class!="measured"` claim from the served array unconditionally — so a downgraded-to-`ungrounded` claim never reaches `claims[]` at all, regardless of why it was downgraded. The original assertion silently required the one outcome `servedOnly` now always prevents, and went RED for 32+ hours before `24CONF-P40` caught it (conformance audit). `D-36` traced the root cause and rejected folding this into `D-30` bind 3: that bind's new `downgrade_reason` disposition is narrowly scoped (by `D-30` bind 3's own text) to a claim that carried an attempted citation **resolving into the known-set** and was then vetoed by a frame/projection/adjunct content rule — a real chunk the operator could go check. A corpus-absent-id citation never resolves into `known` at all (`services/agent/answer.go`'s "Property 1", a different function from the three named guards): there is no real chunk behind it, so showing it is not informative in the way a frame-vetoed real citation is, and bind 3's build will not make this claim reappear on the wire. The corrected assertion observes the SAME anti-laundering effect (a claim that was never really backed must not ship as `measured`) through signals B7 actually preserves: `refused_claims` (computed on the full claim set BEFORE `servedOnly` strips it, so it still counts this claim) and the direct "labelled sourced, backed by nothing" tell (`class:"measured"` with zero citations — `keptCitations` empties a claim's citations before class is computed, so an un-downgraded corpus-absent claim is observable exactly this way once `servedOnly` lets it back onto the wire). Re-verified against the existing `gvsub-a-downgrade-noop` mutant (no mutant file change needed — same `services/agent/answer.go` mutation still reddens the corrected assertion, since the mutated claim then carries `class:"measured"` with its citations already emptied by `keptCitations`). This is a gate correction with a recorded reason (`docs/03-METHOD.md` §4), not a weakening: the underlying invariant it enforces — a claim with no real backing never ships labelled `measured` — is unchanged; only the wire shape it reads to observe that invariant is updated to match the now-accepted B7 behavior. |
| 2026-07-23 | **Tightened G-VSUB-e** from "`prompt_version` ∈ `prompts.VersionOf` of ANY committed artifact" to "equals the SERVED `ask` prompt's version." Added mutant `gvsub-e-crossprompt-stamp` (stamp arg → `reportPrompt`). | **OPEN-FINDINGS 21-F3.** The union check accepted any committed prompt's version, so an answer that served `/v1/ask` but stamped the `report`/`compute` version passed green — cross-prompt provenance drift was invisible. Proven mechanically: the new mutant stamps `VersionOf(report.Text)` (a committed version) while serving `ask`; under the old union check it **STAYED GREEN**, under the pin it goes **RED** (`--apply-all` 8/8 RED). The pin is derived from the contract, not the impl: `/v1/ask` serves the committed `ask` artifact (`docs/07` §3; `api/prompts` note). **Reviewer error caught mid-pass, recorded here for the record:** the first draft of this mutant (a) rewired the struct field `askPrompt: ask`→`report`, orphaning the `ask` var → a *compile break* the runner scored as RED-for-the-wrong-reason; then (b) rewired the `e.run` promptText arg (line 171) — but the version is stamped from the *separate* `AssembleAnswer` arg (line 183), so that mutation was a **no-op on the effect** and both gates read green for the WRONG reason (version never changed, not "wrong version accepted"). Only the third form — the `AssembleAnswer` stamp arg — actually drifts the observed version. Two adjacent-but-wrong mutants nearly shipped as the demonstration; execution with `-v` (reading the stamped `pv` on the wire), not the runner's one-line verdict, is what caught both. |
