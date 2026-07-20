# TODO — verbs-substance (BUILD-QUEUE Phase 2)

Gate: `gates/verbs-substance/` (reviewer, `REVIEW-verbs-substance.md`). Boots the app daemon from a
clean clone via `just run` with **`SCD_BUILD_TAGS=gate`**, drives `/v1/ask` + `/v1/report`, asserts
EFFECTS at the terminal SSE envelope. RED until the streaming grounded pipeline exists.

## The five sub-gates (what green requires)
- **G-VSUB-d** — `/v1/ask` stream: exactly one `result` event; no `token` event carries provenance.
- **G-VSUB-a** — `/v1/ask` result: ≥1 claim `class:"ungrounded"` (corpus-absent measured claim downgraded).
- **G-VSUB-b** — `/v1/ask` result: ≥1 claim `class:"measured"` with a non-empty citation (survived).
- **G-VSUB-e** — `producer.prompt_version` ∈ `{prompts.VersionOf(Get(n).Text)}` — a committed artifact.
- **G-VSUB-c** — `/v1/report` result: a line literally `UNKNOWN`.

## Architecture (DI at the composition root; fixture is `//go:build gate` only)
The verb pipeline is SHARED production code (calls real FuseRRF/Trim, router.Serve, agent.Loop,
AssembleAnswer/AssembleReport, prompts.VersionOf, the SSE encoder). Only three INPUTS are swapped
under `//go:build gate`: the model provider (scripted), the corpus (fixture ids), the loadout
(fixture router). Under `//go:build !gate` (production `just build`) the engine is nil — the LIVE
Ollama provider (docs/08 §2) is deferred — so the verbs stay honest-501. The fabrication path (the
scripted model) is compiled OUT of production. This is the NATSEC invariant (docs/08 §3).

## Build list (priority order)
1. [ ] `services/agent/provider.go` — `ModelProvider` interface (docs/08 §1, frozen shape). agent→router.
2. [ ] `api/prompts/prompts.go` — register `ask` + `report` prompt artifacts (versions derive). G-VSUB-e.
3. [ ] `scripts/run.sh` — thread `${SCD_BUILD_TAGS}` into `go build -tags` (D-1, the boot seam).
4. [ ] `cmd/scd/verbs.go` (SHARED) — `verbEngine` + `streamAnswer`/`streamReport` (real pipeline + SSE).
5. [ ] `cmd/scd/verbs_prod.go` (`//go:build !gate`) — `wireVerbs()` no-op (engine nil → honest 501).
6. [ ] `cmd/scd/verbs_gate.go` (`//go:build gate`) — `wireVerbs()` = fixture engine (scripted model,
       fixture corpus with `fixture-known-1`, fixture router; model cites known + absent id).
7. [ ] `cmd/scd/main.go` — call `s.wireVerbs()`; route `/v1/ask`→handleAsk, `/v1/report`→handleReport;
       compute + provision stay on `handleVerbNotBuilt` (Phase 3/4).

## Verify
- `go build ./...` clean (production, no fixture).
- `go vet -tags gate ./gates/verbs-substance/` clean.
- `go test -tags gate -p 1 -run TestVerbsSubstance ./gates/verbs-substance/` GREEN (all 5).
- `go test -tags gate -p 1 -run TestA03 ./gates/antipattern/` — expect DROP (AssembleAnswer/Report,
  FuseRRF/Trim, NewLoop/NewToolRegistry, prompts.Get discharged by production call sites).
- Commit at every green; commit this TODO.

## HOLES
- H-vs-1 — "small committed fixture corpus **under the gate**" (docs/08 §3): the daemon is a clean
  clone that reads its OWN source, not files handed in by the gate test, so the fixture corpus must
  live in the gate-tagged DAEMON source (`cmd/scd/verbs_gate.go`), committed + reviewable + in the
  diff. Interpreted "under the gate" as "in the gate-tagged build," not "under gates/verbs-substance/".
- H-vs-2 — the model-output → proposed-claims parse format is the builder's (answer.go says so). Chose
  `{"claims":[{text,citations,class}]}`, reused for both verbs (report maps claims→lines). Recorded.
- H-vs-3 — registering `ask`/`report` prompt TEXT: prompts.go's old note refused to invent a prompt as
  "a product decision this pass must not make." docs/07 §3/§4 + docs/08 now MAKE the verbs real and
  require a served versioned prompt, so writing the text is builder implementation of a docs-sanctioned
  surface. Grounding stays STRUCTURAL (AssembleAnswer), not a prompt instruction (docs/00 §42).
- H-verbs-b (carried) — the SwiftUI client half is LIVE; server side only here.
