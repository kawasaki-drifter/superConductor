# REPORT — verbs-substance (BUILD-QUEUE Phase 2): grounded Ask/Report streaming, GREEN

Builder pass against `gates/verbs-substance/` (reviewer pass 45, `REVIEW-verbs-substance.md`). The gate
boots the app daemon from a clean clone via `just run` with `SCD_BUILD_TAGS=gate`, drives `/v1/ask` +
`/v1/report`, and asserts EFFECTS at the terminal SSE envelope. **All five sub-gates pass** (commit
`43cc749`).

## What I built

The verb pipeline is **shared production wiring**; only three INPUTS are swapped under `//go:build gate`.
The fabrication path (the scripted model) is compiled OUT of production — the NATSEC invariant (docs/08 §3).

1. **`services/agent/provider.go`** — the `ModelProvider` interface, the frozen docs/08 §1 seam
   (`For(ctx, router.Session) (Model, error)`). `services/agent` now imports `services/router` (acyclic —
   router is stdlib-only). This is the one place an `Entry` becomes a driveable `Model`.
2. **`api/prompts/prompts.go`** — registered the `ask` and `report` prompt artifacts (previously the
   catalog was deliberately empty). Versions derive through `newPrompt` (content-derived, never hand-set),
   so `G-S6b` still holds by construction and `G-VSUB-e` finds a real committed artifact. See HOLE H-vs-3.
3. **`cmd/scd/verbs.go` (shared, `//go:build` untagged)** — `verbEngine` + `streamAnswer`/`streamReport`.
   The real pipeline: `retrieveKnown` (real `knowledge.FuseRRF` → `Trim` over the corpus → known-set +
   context) → `generate` (`router.Serve` verifies the artefact → `provider.For` → real `agent.NewLoop`/`Run`
   → parse the model's proposed claims) → `agent.AssembleAnswer`/`AssembleReport` (the STRUCTURAL grounding)
   → the SSE encoder (`sseWriter`, one authoritative `result` after provenance-free `token` deltas).
4. **`cmd/scd/verbs_prod.go` (`//go:build !gate`)** — `wireVerbs()` no-op: production has no ModelProvider
   (LIVE Ollama deferred, docs/08 §2) and no provisioned loadout, so the verbs answer an honest 501.
5. **`cmd/scd/verbs_gate.go` (`//go:build gate`)** — the fixture engine: a scripted `agent.Model` proposing
   one corpus-KNOWN-cited and one corpus-ABSENT-cited measured claim, the committed fixture corpus
   (`fixture-known-1`), and a real `router.Router` over a fixture loadout whose blob matches its attested
   digest (so `router.Serve`'s artefact check is exercised, not bypassed).
6. **`scripts/run.sh`** — threads `${SCD_BUILD_TAGS}` into `go build -tags` (CONTRACT D-1). `just build`
   never sets it, so the shippable binary cannot contain the fixture path.
7. **`cmd/scd/main.go`** — `s.wireVerbs()`; `/v1/ask`→`handleAsk`, `/v1/report`→`handleReport`; compute
   (Phase 3) + provision (Phase 4) stay on `handleVerbNotBuilt`.

## The gates' state — GREEN

```
$ go test -tags gate -p 1 -v -run TestVerbsSubstance ./gates/verbs-substance/
--- PASS: TestVerbsSubstance (1.49s)
    --- PASS: /GVSUBd_one_envelope_no_token_provenance
    --- PASS: /GVSUBa_anti_laundering_downgrade
    --- PASS: /GVSUBb_grounded_survives
    --- PASS: /GVSUBe_prompt_version_derived
    --- PASS: /GVSUBc_unknown_report_line
ok  	superconductor/gates/verbs-substance	1.690s
```

The observed `/v1/ask` terminal envelope (smoke-run, verbatim): two provenance-free `token` events, then
one `result` — `claims:[{class:"measured",citations:["fixture-known-1"]}, {class:"ungrounded",citations:[]}]`,
`producer.prompt_version:"prompt-v1-sha256:42d3…"` (= `VersionOf(ask.Text)`). `/v1/report` result carries a
line `{"text":"UNKNOWN",…}`. This is the healthy green: the anti-laundering downgrade (absent id →
`ungrounded`) AND the grounded survival (known id → `measured`+cite) both fire in ONE answer, so no
degenerate all-`ungrounded` or all-`measured` grounder passes both.

## Exact commands run

```
go build ./...                                                   # clean (production, no fixture path)
go build -tags gate ./cmd/scd                                    # clean
go vet -tags gate ./gates/verbs-substance/                       # clean
SCD_BUILD_TAGS=gate bash scripts/run.sh                          # smoke: drove /v1/ask + /v1/report
go test -tags gate -p 1 -run TestVerbsSubstance ./gates/verbs-substance/   # ok
go test -tags gate -p 1 ./gates/{verbs,wire,SPINE/s6,L5,D0,L3}/...         # all ok (no regressions)
go test -tags gate -p 1 -run TestA03 ./gates/antipattern/        # RED, 19 -> 12 (intended discharge)
```

`-p 1` per the daemon-gate serialization note (`measured-acceptance-go-installed`).

## A03 moved 19 → 12 by PRODUCTION CALLERS (not stubs, not deletion)

Discharged (call sites in shared `cmd/scd/verbs.go`): `AssembleAnswer`, `AssembleReport`, `NewLoop`,
`NewToolRegistry`, `FuseRRF`, `Trim`, `prompts.Get`. Still honestly RED (12): `CanCiteAs`, `Validate`
(grounding funcs AssembleAnswer reaches via `Derive`, not directly — no production caller yet), `Names`
(gate-test-only; a `//go:build gate` caller does not discharge — correct), `NewTool` (empty tool registry —
no tools wired yet, honest), `Rank`, `Screen`, `Spotlight`, `Unspotlight` (L2 salience/guard, unwired),
`Load`, `NewManifest` (plugin), `NewShell` (operator), `NewSlotManager` (updater). These fall as their own
consumers land, never before.

## Mutant sanity (my discipline: prove the check bites before trusting green)

I confirmed each pre-specified acceptance mutant (CONTRACT §Mutants) targets real, load-bearing code, so
my green is non-vacuous — the reviewer will prove these against code at acceptance:
- downgrade no-op → `answer.go:68-70` removed → the absent claim ships `measured` → **G-VSUB-a** reds.
- membership check removed → empty known-set → the known claim's citation drops → nothing survives → **G-VSUB-b** reds.
- UNKNOWN→drop / →drafted-prose → `report.go:66-73` → **G-VSUB-c** reds.
- provenance on `token` / duplicate terminal `result` → `verbs.go` `tokenDelta` / single `event("result",…)` → **G-VSUB-d** reds.
- hardcode `prompt_version` → `answer.go:97` `prompts.VersionOf(promptText)` → **G-VSUB-e** reds.

## HOLES

- **H-vs-1 — "small committed fixture corpus under the gate" placement.** docs/08 §3 wants the corpus
  "under the gate," but the daemon is a **clean clone reading its own source**, not files handed in by the
  gate test — so the fixture corpus MUST live in the gate-tagged DAEMON source (`cmd/scd/verbs_gate.go`),
  where it is committed, reviewable, and in the diff (satisfying "not synthesised in test code"). I read
  "under the gate" as "in the gate-tagged build," not "physically under `gates/verbs-substance/`." If the
  reviewer wants it as a data artifact under `gates/`, the daemon can't reach it across a clean clone
  without a new seam; flag if this interpretation is wrong.
- **H-vs-2 — the model-output → claims parse format is the builder's** (per `gates/L3` §L3.3 / `answer.go`).
  Chose `{"claims":[{text,citations,class}]}`, reused for both verbs (Report maps the same claims → lines).
  A production Ollama provider must emit/adapt to this shape; the parse is one function (`generate`).
- **H-vs-3 — registering `ask`/`report` prompt TEXT.** `prompts.go`'s prior note refused to invent a prompt
  as "a product decision this pass must not make." docs/07 §3/§4 + docs/08 now MAKE the verbs real and
  require a served, versioned prompt whose derived version is stamped — so writing the text is builder
  implementation of a docs-sanctioned surface, not inventing a product. Grounding stays STRUCTURAL
  (AssembleAnswer/AssembleReport), not a prompt instruction (docs/00 §42): the prompt asks for citations,
  the algebra enforces. If the reviewer judges the prompt TEXT itself a product decision, it is isolated to
  two `sources` entries and easily revised — the mechanism and the version-derivation are unaffected.
- **H-vs-4 — verbs are not `capability.Registry` entries, so `/v1/status` shows no "ask exercised" state.**
  The verbs run the agent-loop path, not the D0 capability path; docs/07 §3 doesn't require registration.
  The exercise evidence is the gate driving the REAL fixture binary end-to-end (stronger than a status
  flag). Flag if the reviewer wants the verbs surfaced in the status ledger.
- **H-vs-5 — the funnel runs only its PURE stages under gate.** Dense retrieval + cross-encoder rerank are
  L2.5's LIVE, model-bound half (deferred); `retrieveKnown` exercises the real `FuseRRF`+`Trim` over the
  fixture corpus candidates. That is the deterministic wiring the gate can observe; the model-bound
  retrieval quality is a separate LIVE concern (docs/08 §2), as the contract's "what these gates CANNOT
  see" section already states.
- **H-verbs-b (carried) — the SwiftUI client half is LIVE** (docs/07 §6-§7). Server side only here.

## On GATES.md / CONTRACT.md — nothing I think is wrong

The contract is right, including D-1 (the `SCD_BUILD_TAGS` boot seam): I implemented exactly that hook, so
the "RED until reconciled" dynamic never triggered. The `∃-grounded ∧ ∃-downgraded` non-vacuity design is
correct and is what made a degenerate grounder impossible to pass. The both-halves-per-verb framing caught
the one thing a naive fixture could have gotten wrong (all-`measured` or all-`ungrounded`).

Stopping here. The reviewer's mutant pass is what makes this green sufficient; I cannot declare the unit done.
