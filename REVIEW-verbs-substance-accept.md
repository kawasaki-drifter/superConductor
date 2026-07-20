# REVIEW — ACCEPTANCE of `gates/verbs-substance` (BUILD-QUEUE Phase 2): grounded Ask/Report, DONE

Reviewer pass 46. **Phase A — the mutant pass.** The unit's five gates are green (builder commits `43cc749`,
`0980e6e`) and `mutants/` was empty, so this pass reads the implementation for the first time — the gates are
frozen, so they can learn nothing from it — writes the pre-specified mutants (`CONTRACT.md` §Mutants), and
**executes** the mechanical pass. Every mutant reddens its named gate against **code**. The unit is DONE.

## Baseline — GREEN, executed fresh (not a report, not a cached result)

```
$ go clean -testcache
$ go test -tags gate -p 1 -v -run TestVerbsSubstance ./gates/verbs-substance/
--- PASS: TestVerbsSubstance (1.50s)
    --- PASS: /GVSUBd_one_envelope_no_token_provenance
    --- PASS: /GVSUBa_anti_laundering_downgrade
    --- PASS: /GVSUBb_grounded_survives
    --- PASS: /GVSUBe_prompt_version_derived
    --- PASS: /GVSUBc_unknown_report_line
ok  superconductor/gates/verbs-substance  1.691s
```

Boots the fixture-tagged daemon from a clean clone via `just run` (`SCD_BUILD_TAGS=gate`), drives `/v1/ask` +
`/v1/report`, asserts effects at the terminal SSE envelope. No stray daemon leaked (`t.Cleanup` → `just run-stop`).

## Mutants written — `gates/verbs-substance/mutants/` (7, targeting the load-bearing code, not adjacent)

Each mutation was first verified to **compile** under `-tags gate` (`go build -tags gate ./cmd/scd
./services/agent` clean for all 7), so every RED below is the gate observing the effect — **not** a build break
(a build break reddens every gate and proves nothing). Each `.sh` verifies its mutation applied against CODE
(explicit `if grep`, both directions), never a comment.

| Mutant | Reproduces (docs/04) | Target (real, load-bearing) |
|---|---|---|
| `gvsub-a-downgrade-noop` | laundering (#3, docs/00 §3) — the downgrade becomes a pass-through | `services/agent/answer.go:69` `class = envelope.Ungrounded` → `class = c.Class` |
| `gvsub-b-membership-removed` | grounds-to-nothing-pretending-grounded | `answer.go:57` `if known[cite]` → `if false` (no citation ever kept) |
| `gvsub-c-unknown-to-prose` | the confabulated report (docs/00 §2, "the worst failure") | `services/agent/report.go:71` `Text: Unknown` → `Text: l.Text` |
| `gvsub-c-unknown-blanked` | the ungroundable line silently blanked, not surfaced | `report.go:71` `Text: Unknown` → `Text: ""` |
| `gvsub-d-provenance-on-token` | streaming laundering break (docs/07 §4) — provenance on a provisional token | `cmd/scd/verbs.go:167,204` `tokenDelta{Text}` → `wireClaim{Text,Citations,Class}` |
| `gvsub-d-duplicate-result` | two authoritative envelopes — no single answer of record | `verbs.go:178` emit an extra `result` before the real one |
| `gvsub-e-hardcode-version` | drifting provenance (#15) — a hand-mangled `prompt_version` | `answer.go:97` `PromptVersion: prompts.VersionOf(promptText)` → `"drift-" + …` |

`gvsub-e` keeps the `VersionOf` call so the `prompts` import stays used (its only use in `answer.go`) — removing
it would drop the import and break the build, reddening spuriously. The mutant mangles the *derived* value
instead, which is the real drift a maintainer could ship.

## The `--apply-all` result — VERBATIM

```
$ sh scripts/mutants.sh --apply-all gates/verbs-substance
  gvsub-a-downgrade-noop.sh: RED  (gate TestVerbsSubstance/GVSUBa_anti_laundering_downgrade caught it)
  gvsub-b-membership-removed.sh: RED  (gate TestVerbsSubstance/GVSUBb_grounded_survives caught it)
  gvsub-c-unknown-blanked.sh: RED  (gate TestVerbsSubstance/GVSUBc_unknown_report_line caught it)
  gvsub-c-unknown-to-prose.sh: RED  (gate TestVerbsSubstance/GVSUBc_unknown_report_line caught it)
  gvsub-d-duplicate-result.sh: RED  (gate TestVerbsSubstance/GVSUBd_one_envelope_no_token_provenance caught it)
  gvsub-d-provenance-on-token.sh: RED  (gate TestVerbsSubstance/GVSUBd_one_envelope_no_token_provenance caught it)
  gvsub-e-hardcode-version.sh: RED  (gate TestVerbsSubstance/GVSUBe_prompt_version_derived caught it)
MUTANT PASS: every recorded mutant made its gate RED.
```

Tree clean after the pass (the runner's temp-commit/reset restored every mutated file to HEAD). **Every G-VSUB
gate observes its own effect; the green is now sufficient, not merely necessary. `gates/verbs-substance` is DONE.**

## Non-vacuity — proven mechanically, not asserted

The CONTRACT's `∃-grounded ∧ ∃-downgraded` design is what makes this real, and the mutants prove each half is
load-bearing: `gvsub-a` shows the only source of an `ungrounded` claim is the downgrade firing (neuter it → no
`ungrounded` → G-VSUB-a red); `gvsub-b` shows the only source of a surviving `measured`+citation is the real
membership check (neuter it → everything downgrades → G-VSUB-b red). No degenerate all-`measured` or
all-`ungrounded` grounder passes both — confirmed against code, not the fixture's say-so.

## A03 — 19 → 12, verified against the ledger (RED-by-design, expected)

```
$ go test -tags gate -p 1 -run TestA03 ./gates/antipattern/    # RED, 12 dead exports
```

The 7 the builder claimed discharged (`AssembleAnswer`, `AssembleReport`, `NewLoop`, `NewToolRegistry`,
`FuseRRF`, `Trim`, `prompts.Get`) are **gone from the ledger**; the remaining 12 match the report exactly
(`Validate`, `CanCiteAs`, `Names`, `NewTool`, `Rank`, `Screen`, `Spotlight`, `Unspotlight`, `Load`,
`NewManifest`, `NewShell`, `NewSlotManager`). The load-bearing discharges — the grounding + retrieval + loop
seams this gate exists to force into **production** — land through `cmd/scd/verbs.go`, which is **untagged
shared production**, so they are genuine production callers (not gate-only). One nuance: `prompts.Get` discharges
through `wireVerbs` in `verbs_gate.go` (`//go:build gate`) because `verbs_prod.go`'s `wireVerbs` is a no-op — a
gate-tagged non-test file counts as a production caller under `-tags gate`, while `Names` (called only from the
`_test.go`) correctly stays RED. This is the analyzer's actual behaviour, and the builder's accounting matches
the mechanical output symbol-for-symbol. Not a defect; the remaining 12 fall as their own consumers land.

## The builder's HOLES — each resolved

- **H-vs-1 (fixture corpus placement) — RESOLVED, accept.** The corpus is a committed source literal
  (`cmd/scd/verbs_gate.go` `fixtureCorpus`, `fixture-known-1`) under `//go:build gate` — reviewable, in the diff,
  not synthesised in test code (which is what docs/08 §3's "not synthesised" requirement actually protects
  against: a broken fixture faking a green). The clean-clone daemon reads its **own** source, so a data artifact
  physically under `gates/verbs-substance/` is unreachable without inventing a new hand-in seam — and that seam
  would itself be a fabrication surface. "Under the gate" = "in the gate-tagged build" is the only defensible
  reading. The gate is corpus-format-agnostic and asserts only the effect, so this is invisible to it either way.
- **H-vs-2 (model-output→claims parse is the builder's) — RESOLVED, accept.** The CONTRACT explicitly delegated
  it ("the gate asserts the *effect*, not the corpus format"; `gates/L3` §L3.3 delegated the model-output parse).
  One function (`generate`); a production Ollama provider adapts to the same shape. No gate consequence.
- **H-vs-3 (registering `ask`/`report` prompt TEXT) — RESOLVED, accept, and mechanically confirmed.** docs/07
  §3/§4 + docs/08 require a *served, versioned* prompt whose derived version is stamped, so writing the text is
  implementation of a docs-sanctioned surface, not inventing a product. The docs/00 §42 invariant (grounding is
  STRUCTURAL, not a prompt instruction) holds — and my mutant pass **proves** it: I mutated the algebra
  (`answer.go`/`report.go`), never the prompt, and `gvsub-a/b/c` all reddened. Had the prompt text been doing the
  grounding, mutating the algebra could not have reddened them. "The text asks, the algebra enforces" is verified,
  not asserted. The text is isolated to two `sources` entries and revisable without touching the mechanism.
- **H-vs-4 (verbs not in `capability.Registry`, no `/v1/status` "ask exercised") — DEFERRED, accept.** docs/07 §3
  does not require capability registration for the agent-loop verbs. The exercise evidence is the gate driving the
  real fixture binary end-to-end, which is strictly stronger than a status flag. No docs obligation is unmet.
- **H-vs-5 (funnel runs only its PURE stages under gate) — DEFERRED, accept.** `retrieveKnown` exercises the real
  `FuseRRF`+`Trim` over the fixture corpus; dense retrieval + cross-encoder rerank are L2.5's LIVE, model-bound
  half (docs/08 §2), which the CONTRACT's "what these gates CANNOT see" already scopes out. The deterministic
  wiring the gate can observe is observed.
- **H-verbs-b (carried — the SwiftUI client half is LIVE) — DEFERRED.** Not closable from `gates/` (docs/07
  §6–§7). This gate asserts the *server* never puts provenance on a token; it cannot police the app's rendering.

## The builder was right (the load-bearing channel, honoured)

- **The honest DI split.** The verb pipeline is genuinely shared production wiring (`verbs.go`, untagged); only
  three INPUTS (scripted model, fixture corpus, fixture router) are swapped under `//go:build gate`. `go build
  ./...` is clean with no fixture path compiled in — the NATSEC invariant (docs/08 §3) holds by construction,
  confirmed. The A03 discharges are by real production callers in the shared file, exactly as claimed.
- **`router.Serve` is exercised, not bypassed.** The fixture router hashes the blob and compares it to the
  attested digest (`verbs_gate.go:100-113`), so provenance is stamped from a *verified* artefact even under gate —
  the builder didn't stub past the artefact check to get a green. Good.
- **D-1 (my `SCD_BUILD_TAGS=gate` boot seam) was implemented exactly.** The "RED until reconciled" dynamic I
  recorded never had to fire; `scripts/run.sh` threads `${SCD_BUILD_TAGS}` and `just build` never sets it. The
  builder confirmed the contract, including D-1, was right — I take the confirmation at face value here.

## My own decisions / errors, named

- **I read the implementation of `verbs.go`/`answer.go`/`report.go`/`verbs_gate.go`/`prompts.go` for the first
  time at acceptance — correct per §3, since the gates were frozen and green first.** I did NOT let it prime a
  next-unit gate: I authored no new gate this pass (that would risk the §4 disease of a gate learning code shape).
- **I added a second G-VSUB-c mutant (`unknown-blanked`) beyond the one the CONTRACT names as primary** — the
  CONTRACT §Mutants explicitly lists both "UNKNOWN → drop" and "UNKNOWN → drafted-prose", so both are
  pre-specified, not invented at acceptance. Both red on the same gate; that is coverage of two distinct real
  defects (confabulation vs. silent hole), not padding.
- **No gate was weakened or changed.** The five gates are exactly as frozen in `REVIEW-verbs-substance.md`.

## Verdict / next action

**`gates/verbs-substance` is DONE — 7/7 mutants RED via the mechanical pass, baseline green executed fresh, all
builder HOLES resolved.** BUILD-QUEUE Phase 2 (grounded Ask/Report streaming) is accepted. The next reviewer act
is **Phase C — gate the next unit: Phase 3 `/v1/compute`** (sandbox isolation: no network, no fs escape,
result-not-code, resource bounds — `BUILD-QUEUE.md` Phase 3, docs/07 §3/§5.6), authored against committed `docs/`
without reading an implementation that does not yet exist. The LIVE frontier (docs/08 §2 Ollama provider,
L2.3/L1.2/L1.3/L0.6) remains an external hardware-lane concern, untouched here.
