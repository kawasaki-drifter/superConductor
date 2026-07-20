# REVIEW — Phase C: authored `gates/verbs-substance` (the H-verbs-a unblock landed)

Reviewer pass 45. **Phase C — gate the next unit.** The single external block that pass 43/44 and
`REPORT-verify-grounded.md` were waiting on has landed: **`docs/08-MODEL-BOUNDARY.md` is committed and
ratified** (`7985c39`, "commit 08 model-boundary spec (ratified)"; `git ls-files` confirms it tracked).
That closes hole **H-verbs-a** — the fixture-model/fixture-corpus injection surface `gates/verbs/CONTRACT.md`
refused to invent — so the substance gate I pre-specified in `REVIEW-modelboundary-blocked.md` is now
authorable against **committed** `docs/`. I authored it this pass.

## What I verified before authoring (measured, not asserted — go1.26.4 is installed)

- `docs/08` committed+ratified (`7985c39`); its anchors still match source (`agent.Model` `loop.go:41`,
  `router.Session`/`Serve`, `agent.ModelProvider` correctly **absent**).
- The verb **substance is entirely unbuilt** — the correct step-1 state to gate from: `cmd/scd/main.go:119-124`
  mounts the six POST routes behind the token middleware and every one returns `handleVerbNotBuilt`'s **honest
  `501`** (`grep ModelProvider services core cmd api` → no match; `AssembleAnswer`/`AssembleReport` are dead
  A03 exports). I did **not** read any verb-substance implementation — there is none. I read only committed
  `docs/07` §4-§5 + `docs/08` §3 + `BUILD-QUEUE.md` Phase 2, and *earlier* units (`cmd/scd`, `api/prompts`,
  `api/envelope`) as §4 permits.

## What I did — gate added, no mutant (deferred, correctly empty)

**`gates/verbs-substance/`** — the deferred conformance gate `gates/verbs` §Holes H-verbs-a named. It is the
**substance** complement to `gates/verbs`'s **auth floor**: given an admitted request, the Ask/Report verbs
stream a **grounded answer of record** and cannot launder an ungroundable claim as sourced.

- **`CONTRACT.md`** — frozen. References `docs/07`/`docs/08`/`BUILD-QUEUE` (does not restate them). Freezes the
  **fixture contract** (grounded verbatim in `docs/08` §3: the fixture proposes ≥1 corpus-known measured claim
  that must survive `measured`, ≥1 corpus-absent measured claim that must downgrade to `ungrounded`, and a
  report line that must surface as literal `UNKNOWN`), so each gate is **non-vacuous** (∃-grounded ∧
  ∃-downgraded — no degenerate all-`ungrounded` or all-`measured` grounder passes both). Scope is Ask/Report
  only (Compute=Phase 3, Provision=Phase 4, real engine=LIVE §2, client=LIVE H-verbs-b) — each stated.
- **`g_verbs_substance_test.go`** — `//go:build gate`, package `verbssubstance`. Boots the app daemon from a
  **clean clone of HEAD via `just run`** (the G0.1 idiom) with **`SCD_BUILD_TAGS=gate`** so `run.sh` builds the
  `//go:build gate` fixture daemon (`docs/08` §3), reads `.run/address` + `.run/token`, drives `/v1/ask` and
  `/v1/report`, parses the SSE stream, and asserts **EFFECTS at the terminal envelope** — 5 gates:
  - **G-VSUB-a** anti-laundering: ∃ claim `class:"ungrounded"` (the corpus-absent measured claim downgraded).
  - **G-VSUB-b** grounded survives: ∃ claim `class:"measured"` with a non-empty citation (accept half).
  - **G-VSUB-c** `UNKNOWN` report line: ∃ line literally `UNKNOWN` (tolerant of bare-string or object shape).
  - **G-VSUB-d** streaming integrity: exactly one `result` event; **no `token` event carries provenance**
    (`class`/`citations`/`producer`/`prompt_version`).
  - **G-VSUB-e** provenance is content-derived: `producer.prompt_version` ∈ `{prompts.VersionOf(p.Text)}` over
    committed prompt artifacts (catches the hand-bumped/hardcoded version, `docs/04` #15).

**Mutants: none this pass, and `mutants/` is correctly absent** — a mutant patches an implementation and
cannot precede one (`gates/README.md`). The acceptance mutants are pre-specified in `CONTRACT.md` §Mutants
(downgrade-no-op → G-VSUB-a; membership-removed → G-VSUB-b; UNKNOWN→drop/prose → G-VSUB-c; provenance-on-token
and collapse-terminal → G-VSUB-d; hardcode-version → G-VSUB-e), each to be **proven against code** at
acceptance. So there is **no `--apply-all` result to report** (no mutants, no implementation) — and per
`docs/03` §2-D this pass is not filler: it adds a frozen gate that did not exist, at the exact moment its
block lifted.

## Executed (verbatim), because a report is not evidence

```
$ go vet -tags gate ./gates/verbs-substance/         # exit 0 — compiles against the real api/prompts
$ go test -tags gate -p 1 -run TestVerbsSubstance ./gates/verbs-substance/
--- FAIL: TestVerbsSubstance (1.48s)
    GVSUBd… : 0 `result` events, want 1  (response was not an event-stream)   [verbs answer 501]
    GVSUBa… / GVSUBb… / GVSUBe… / GVSUBc… : same — no terminal envelope yet
$ go build ./...                                      # exit 0, clean
$ go test -tags gate -p 1 -run TestA03 ./gates/antipattern/   # A03 RED at exactly 19, UNCHANGED
```

This is the **healthy** form of RED: the gate **compiles, boots the real binary, and fails on the missing
substance** — not a compile-fail, not a vacuous green. It goes green only when the builder ships the
`ModelProvider` seam + `//go:build gate` fixture + streaming handlers + versioned Ask/Report prompts. No stray
daemon leaked (`pgrep` clean; boot used a temp clone; `t.Cleanup` ran `just run-stop`).

**A03 stayed at exactly 19, RED-by-design.** Importing `prompts.Get`/`Names` from a `//go:build gate` test did
**not** mask them — they remain on the ledger (test-only usage does not discharge; a production caller does).
`AssembleAnswer`, `AssembleReport`, `FuseRRF`, `Trim`, `Rank`, `Screen`… — the seams this gate exists to force
into **production** wiring — remain RED, exactly as intended.

## The builder's HOLES — resolved

`REPORT-verify-grounded.md` carried **one** hole: **H-verbs-a** — "verb-substance wiring is gated on one
external act: the operator commits `docs/08`." **RESOLVED.** `docs/08` is committed and ratified (`7985c39`).
H-verbs-a is **CLOSED**; this gate is its consumer. The pre-registered `gates/verbs-substance` is now real and
frozen, so "nothing for the builder to do until then" is over — **Phase 2 substance is now buildable to a
frozen gate.** (The parallel LIVE frontier — `docs/08` §2 Ollama provider, L2.3/L1.2/L1.3/L0.6 — remains an
external hardware-lane concern, untouched here.)

## The builder was right (the load-bearing channel, honoured)

- **The honest `501`.** `cmd/scd`'s `handleVerbNotBuilt` returns a legible `501` for an admitted verb rather
  than a stubbed fake answer (`main.go:113-118`: "absence is the only honest representation of absence…a stub
  that streamed a made-up answer would be the lie this method forbids"). That is `docs/04` #11/#12 correct, and
  it is precisely why A03 is honestly RED rather than greened by a stub. Confirmed by reading the code.
- **`gates/verbs`' refusal to freeze the substance seam (H-verbs-a) was right.** It held the line rather than
  inventing a fixture surface; `docs/08` then supplied exactly that seam (`ModelProvider` + build-tag fixture +
  committed corpus). The hold-the-line was correct; the fix was a docs decision, as the builder and pass-43
  reviewer both said.

## My own decisions / errors, named

- **D-1 (recorded in `CONTRACT.md`): the `SCD_BUILD_TAGS=gate` boot seam is reviewer-specified, not
  docs-specified.** `docs/08` §3 decided build-tag isolation and that "the substance gate builds the daemon
  with that tag and boots it," but left the mechanical hook that threads the tag through `just run`
  unspecified, and `BUILD-QUEUE` line 61 leaves the daemon *package* (`cmd/agentd` **or** an extension of
  `cmd/scd`) to the builder. I froze the minimal hook — `run.sh` honors `${SCD_BUILD_TAGS}` — the way
  `gates/L5` H2 *recommended* the S.6 wire manifest that `docs/07` then adopted: a documented seam the build
  loop implements, revisable at acceptance with a recorded reason if `docs/` later specifies a different one.
  It cannot weaken the ship invariant (the fixture path is `//go:build gate` regardless; `just build` never
  passes the tag). **If the builder implements a different hook, this gate is RED until reconciled — which is
  the correct dynamic, not a defect.**
- **Topology-agnostic by construction.** Because the daemon package is the builder's choice, the gate never
  names it — it boots via `just run` (which owns the topology) and asserts only wire effects.
- **G-VSUB-e coupling, acknowledged.** The gate's compiled `api/prompts` and the clone's must agree; they do
  under the committed-HEAD invariant the clean-clone idiom already relies on. If a future `docs/` change pinned
  the exact Ask-prompt artifact name, G-VSUB-e could tighten from set-membership to exact-match.

## Verdict / next action

**Phase C complete: `gates/verbs-substance` authored, frozen, compiles, boots, and REDs cleanly on the missing
substance (all 5 subtests, docs-cited).** The frontier is now a **live build queue**, not a blocked one: the
builder can wire the Phase-2 agent path (the `ModelProvider` seam + `//go:build gate` fixture + streaming
Ask/Report handlers + versioned prompts), which discharges the bulk of the A03 ledger **by production callers**
and greens this gate. **Next reviewer act = ACCEPTANCE of `gates/verbs-substance` once its gates are green** —
at which point I read the implementation for the first time and write the pre-specified mutants, proving each
reddens its gate against code.
