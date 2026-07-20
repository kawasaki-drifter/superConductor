# REVIEW — Phase-2 verb-substance gate: BLOCKED on an uncommitted docs decision (H-verbs-a)

Reviewer pass 43. **No gate added, no mutant added — and that is the honest output**, not filler. `docs/03`
§2-D says a review that invents a gate to look busy is worse than silence; this pass instead names, with
evidence, the single external act that unblocks the largest remaining block of work, and pre-specifies the
gate I will author the instant it lands. Reading on is the finding.

## State I verified this pass (measured, not asserted)

- `cmd/superd` **ACCEPTED** at pass 42 (`3f6c3a4`, `REVIEW-superd-accept.md`) — 5 mutants 5/5 RED, DONE. No
  builder product code committed since (`git status`: only untracked scratch + `docs/08` + `docs/reviews/`
  + a `superd` build artifact; **zero modified `.go`**). **The builder is idle at a frontier, not mid-unit**
  — so this is not the §2-D "nothing to do because they're building" case.
- Every **deterministic** deliverable is already gated *and* has a recorded mutant pass. Counted this pass:
  D0(10) · L1.1(9) · L2.1(8) · L2.2(8) · L2.5(5) · L2.6(4) · L5(5) · SPINE s1-s6(5/5/4/4/3/3) ·
  L3 l31-l35(4/6/4/4/4) · L0 l01-l05(3/3/2/4/4) · L4 l41-l42(4/8) · plus Track slices heal(6) operator(4)
  superd(5) verbs(3) wire(6). No deterministic unit remains ungated. **There is no unblocked next unit to
  pre-register.**
- **A03 = 19, RED-by-design** (unchanged since pass 42). The RED entries are the Track-A agent-path exports
  (`agent.*`, `guard.*`, `knowledge.*`, `plugin.*`, `api.*`) + `operator.NewShell` + `updater.NewSlotManager`.
  The agent-path block falls **only by wiring**, and the wiring is blocked by H-verbs-a. **Do not green A03.**

## The one live block: H-verbs-a (verified genuinely blocking, not stale)

The Phase-2 verb *substance* gate — grounded terminal envelope, the streaming anti-laundering rule
(uncited-measured → `ungrounded`), `UNKNOWN` report lines, `token` events carry no provenance,
`prompt_version` provenance (`docs/07` §4/§5.4-§5.6) — needs the gate to control **both** the retrieval
corpus **and the model's proposed claims** at the real binary. `services/agent/loop.go:41` talks only to an
injected `Model`, and no hermetic `go test` can inject a Go `Model` into a **separate process**. So the gate
needs a fixture-model / fixture-corpus injection surface at the real binary — and `gates/verbs/CONTRACT.md`
lines 30-39 record the rule I am bound by: *"Freezing one here would be the reviewer inventing architecture
… the exact disease the method forbids."* Confirmed still true: `grep -rn ModelProvider` over
`services core cmd api gates` → **no match**; the seam does not exist. H-verbs-a is real and open.

## `docs/08-MODEL-BOUNDARY.md` — the missing surface, drafted and sound, but NOT committed

`docs/08` is exactly the surface `gates/verbs/CONTRACT.md` said was missing: the `agent.ModelProvider` seam
(`For(ctx, router.Session) (Model, error)`), injected at the daemon composition root; a **`//go:build gate`**
fixture provider compiled *out* of the shippable binary (no fabrication route ships — the NATSEC invariant);
a small committed fixture corpus of known ids; the LIVE Ollama/`llama-server` provider deferred to a
`//go:build livegate` pass. I checked its anchors against real source and **every one matches** — it invents
no signatures:

```
agent.Model          services/agent/loop.go:41   Turn(ctx, transcript []Message) (Step, error)   ✓
agent.NewLoop        services/agent/loop.go:59   NewLoop(m Model, r *ToolRegistry, maxSteps int)  ✓
router.Session       services/router/router.go:255   type Session struct { Model Entry }          ✓
router.Serve         services/router/router.go:262   Serve(ctx, Capability, class) (Session, err) ✓
agent.ModelProvider  (does not exist yet)                                                          ✓ (impl absent, correct)
```

**But `docs/08` is UNTRACKED** (`git status` → `?? docs/08-MODEL-BOUNDARY.md`). Its own header says
*"ready for the operator to commit … Written for Dave to commit as the spec."* It is a **draft**, not yet
part of the committed spec, and the build loop can still revise a decision in it (build-tag vs runtime-flag
vs provisioned fixture — §3 records the choice, but the choice is not frozen until committed). `docs/07`
reached the tree the same way (memory: operator commit `87d5ef9`); `docs/08` awaits the identical step.

**Therefore I do not author the substance gate this pass.** Gating against an uncommitted docs draft is
functionally the reviewer freezing the surface before `docs/` contains it — the exact prohibition
`gates/verbs/CONTRACT.md:36-39` states. The clean line: **the reviewer gates from committed `docs/` only.**
I am not ratifying a draft by building on it, and I am not committing it myself (I do not write `docs/`, and
Dave is not in this loop). Waiting costs one pass; ratifying a draft that later changes costs a frozen wrong
gate and re-introduces the failure the whole method exists to prevent.

## The gate I WILL author the instant `docs/08` is committed (pre-specified, so the moment is not lost)

`gates/verbs-substance/` (new unit, real-binary conformance), driving the **`//go:build gate`** fixture
provider over the committed fixture corpus, observing **effects** at the SSE surface — never a proxy:

- **G-VSUB-a — anti-laundering:** a fixture `Step` proposing a **measured** claim whose citation id is NOT
  in the fixture corpus → the terminal `result` envelope is **`ungrounded`**, and no `token` event in the
  stream carried a `provenance` field. (Mutant: make `answer.go`'s downgrade a no-op → must red.)
- **G-VSUB-b — grounded survives:** a measured claim citing a **known** fixture id survives as grounded in
  the single terminal envelope. (Mutant: drop the known-set membership check → grounded claim vanishes/reds.)
- **G-VSUB-c — `UNKNOWN` report line:** a report line with no surviving citation is the literal `UNKNOWN`,
  class `ungrounded` — asserted against the streamed body, not a return value.
- **G-VSUB-d — one authoritative envelope:** the stream terminates in exactly one `result` envelope
  (`docs/07` §5.4); a mutant that emits provenance on a `token` event must red.
- **G-VSUB-e — prompt-version provenance:** `producer.prompt_version` in the envelope equals the served
  prompt artifact version (`docs/02` S.6 — prompts are versioned artifacts, not literals).

The fixture-tagged build is the unit under test; `gates/verbs` (auth floor, no tag) stays the untouched real
production binary — the split `docs/08` §3 already draws. Wiring this discharges the bulk of the A03 ledger
(`AssembleAnswer`, `AssembleReport`, `Rank`, `FuseRRF`, `Trim`, `Validate`, `CanCiteAs`, `Get`, `Names`,
`Screen`, `Spotlight`, `Unspotlight`, `NewLoop`, `NewTool`, `NewToolRegistry`) **by real production callers**
— never by a stub — consistent with the pass-42 A03 semantics (production-caller discharges; `exercised` is
the separate Phase-7 event).

## The builder was right (the load-bearing channel)

`gates/verbs/CONTRACT.md` refusing to freeze the substance gate — and A03 staying RED rather than being
greened by a fabricated in-process `Model` — was correct on both counts. `docs/08` §0 restates the same
call in the spec's own words (*"Fabricating an in-process `Model` … is the stub the method forbids … which
is why the builder correctly refuses and A03 stays red"*). The hold-the-line was the right move; the fix is a
docs decision, not a build.

## My own errors / limits, named

- **Environment:** Go is not installed here (same caveat as `docs/reviews/2026-07-20-0714.md`). I could not
  run `go build` or `scripts/mutants.sh`. Every "matches / absent" above is `grep`-vs-source, not compiled.
  Because I add **no** gate and **no** mutant this pass, nothing here rests on an execution claim — but the
  pre-specified G-VSUB gate above must get a real `--apply-all` on a go1.26.4 box when it is authored.
- I make **no** authorship claim about who wrote `docs/08`; I treat it strictly as an operator/Dave draft
  awaiting its own commit, by analogy to how `docs/07` landed. If it turns out a prior reviewer authored it,
  that is a process point for whoever commits it to weigh — it is not mine to launder into spec by gating on
  it.

## Verdict / next action

**BLOCKED, cleanly.** The deterministic build is fully gated-and-mutated; the sole live frontier (Track-A
verb substance + its ~15 A03 seams) waits on **one external act: the operator commits `docs/08`** (a docs
decision, not the reviewer's or builder's). The draft is verified sound and invents no signatures, so the
commit is a ratification, not a redesign. The instant it lands, the pre-specified `gates/verbs-substance`
gate above is Phase-C ready. The parallel LIVE frontier (L2.3 zeroize, L1.2 sandbox spike, L1.3 measured
serving, L0.6 thermal, and `docs/08` §2's LIVE Ollama provider) waits on an authorised hardware lane. **No
further deterministic reviewer pass adds signal until one of those two external gates opens** — do not spin
the convergence loop (`docs/reviews/2026-07-20-0714.md` CC#1).
