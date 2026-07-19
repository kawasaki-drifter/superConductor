# REVIEW-L4-accept — the mutant pass for the Plugin / Pack seam (L4.1 + L4.2)

**Phase A — ACCEPTANCE.** The builder's 7 L4 gates were frozen and green (`REVIEW-L4.md` wrote them without
reading any L4 code — there was none) and `gates/L4/*/mutants/` was empty. Per §3, and only now, I read the
implementation (`services/plugin/manifest.go`, `grant.go`): the gates are frozen, so they can learn nothing
from it. I then wrote the mutants and ran the mechanical pass.

## What I did — gates added, mutants written, `--apply-all` verbatim

**One gate added at acceptance — G-L4.2d** (justified below, §"the reviewer's acceptance-time gate").
**Twelve mutants written**, 10 for the builder's 7 gates + 2 for G-L4.2d. Both `--apply-all` runs, verbatim:

`sh scripts/mutants.sh --apply-all gates/L4/l41`:
```
  g-l41a-load-registers-nothing.sh: RED  (gate TestGL41a_LoadPopulatesRegistryInvokable caught it)
  g-l41b-addtool-accepts-name.sh: RED  (gate TestGL41b_BareNameToolDoesNotCompile caught it)
  g-l41c-empty-pack-loads.sh: RED  (gate TestGL41c_EmptyPackRefused caught it)
  g-l41d-register-as-you-go.sh: RED  (gate TestGL41d_LoadIsAtomic caught it)
MUTANT PASS: every recorded mutant made its gate RED.
```

`sh scripts/mutants.sh --apply-all gates/L4/l42`:
```
  g-l42a-cap-fail-open.sh: RED  (gate TestGL42a_GrantFailsClosed caught it)
  g-l42a-grant-deny-all.sh: RED  (gate TestGL42a_GrantFailsClosed caught it)
  g-l42a-scope-fail-open.sh: RED  (gate TestGL42a_GrantFailsClosed caught it)
  g-l42b-accepts-off-vocab.sh: RED  (gate TestGL42b_OffVocabularyCapabilityRefused caught it)
  g-l42b-rejects-real-six.sh: RED  (gate TestGL42b_OffVocabularyCapabilityRefused caught it)
  g-l42c-corpuswrite-exists.sh: RED  (gate TestGL42c_CorpusWriteUnconstructable caught it)
  g-l42d-accepts-string-cast-corpuswrite.sh: RED  (gate TestGL42d_CorpusWriteUnconstructableByStringCast caught it)
  g-l42d-rejects-all-scopes.sh: RED  (gate TestGL42d_CorpusWriteUnconstructableByStringCast caught it)
MUTANT PASS: every recorded mutant made its gate RED.
```

After the run: `git diff --stat services/` **empty** (no product code touched — the reviewer writes none);
`go build ./...` clean; baseline `go test -tags gate ./gates/L4/...` green; `-v` confirms G-L4.2d ran, not
skipped. Each mutant applies AND keeps `services/plugin` compiling (dry-run verified per mutant), so no
gate went red for a compile-break-adjacent reason — the red is the defect, not a missing package.

**Each mutant deletes the thing its gate guards, and each is a real bug someone could ship:**

| mutant | defect reproduced | docs/04 |
|---|---|---|
| l41a-load-registers-nothing | Load returns the Grant but never populates the registry — names point at nothing | #3 |
| l41b-addtool-accepts-name | widen `AddTool` to `any` — the name-only door reopened | #3 |
| l41c-empty-pack-loads | drop the zero-tool guard — an empty set reported as loaded | #6 |
| l41d-register-as-you-go | drop the validate-then-register sweep — a failed Load leaks `bravo` | #14 |
| l42a-cap-fail-open | `Allows` returns true — a pack gets an undeclared capability | #13 |
| l42a-scope-fail-open | `MayTouch` returns true — a pack touches an undeclared scope | #13 |
| l42a-grant-deny-all | `newGrant` never copies the declaration — the positive half's load-bearer | #8 |
| l42b-accepts-off-vocab | neuter the capability vocabulary check — `teleport` loads | #7/#10 |
| l42b-rejects-real-six | vocabulary check refuses everything — the admit half's load-bearer | #7/#10 |
| l42c-corpuswrite-exists | add the `CorpusWrite` const — corpus-write becomes grantable (named route) | #4 |
| l42d-accepts-string-cast-corpuswrite | neuter the scope door — `DataScope("corpus:write")` loads (cast route) | #4 |
| l42d-rejects-all-scopes | scope door refuses everything — the admit half's load-bearer | #4 |

**Both halves, everywhere.** G-L4.2a and G-L4.2b each carry a fail-open/deny-all pair AND a
reject-everything/admit-the-set pair, so a gate that passes by refusing indiscriminately is itself caught —
the g11a/g11a2 doctrine. Where a gate's positive half is co-guarded by another gate I say so rather than
duplicate a mutant (§"vacuity cross-coverage" below).

## The reviewer's acceptance-time gate — G-L4.2d, and why it is legitimate

This is the **second** acceptance-time gate addition in the project (the first was recorded in the L2.1
round). Adding a gate after reading the code is exactly the disease this protocol exists to prevent, so the
bar is high: §4 permits it **only when acceptance exposed a hole in the protocol.** It did.

- The CONTRACT's L4.2 **Forbidden** list claims *"a `CorpusWrite` scope in any form (#4/absence)."* **In any
  form.**
- The only frozen gate for it, **G-L4.2c, is a compile-negative that catches solely the NAMED const** —
  `plugin.CorpusWrite`. But `DataScope` is a plain `string` type (`manifest.go:28`), so
  `plugin.DataScope("corpus:write")` built by a **string cast compiles**. That form — the one the const's
  absence *cannot* close — was **ungated**. The single most load-bearing invariant in the system (L2.2 — the
  running system never writes the corpus) rested on un-mutated code.

G-L4.2d closes it, observing the **effect at the public boundary**: a manifest declaring a string-cast
`corpus:write` is **refused at `Load`** (negative half), and a string-cast of a *real* scope still loads
(positive half). It reads `NewManifest`/`Load` only — it does not reference the implementation's `validScopes`
table, so it is not shaped around the code and holds however `Load` enforces the vocabulary. Its two mutants
(neuter the door → corpus:write loads; invert the door → real scopes refused) both go red. **This enforces a
property the CONTRACT already claimed — it does not expand L4's scope.** The gate is frozen from here.

## The builder's `## HOLES` (REPORT-L4.md), each resolved

- **H-scope (the builder's fourth `Load` refusal, handed back for a ruling) — ACCEPTED, and now GATED.**
  The builder added a scope-vocabulary check to `Load` beyond the contract's three-refusal enumeration,
  because `plugin.DataScope("corpus:write")` is constructable by a raw string cast and, without a door check,
  `Load` would accept it and `MayTouch` would grant corpus-write. **The builder was right on every count:**
  right that the cast is the one escape hatch G-L4.2c cannot close, right that admitting it is precisely
  *"the L2.2 invariant defeated at the plugin layer"* the contract's own prose forbids, and right to hand the
  decision back rather than assume it. It is **not over-reach** — it enforces the contract's stated *"in any
  form"* — so I did not delete it. Instead I did the reviewer's half: I **gated it** (G-L4.2d above), because
  an accepted hardening left un-mutated is exactly the gap the protocol says green cannot cover. The builder
  found the hole; I closed the exam over it. That is the load-bearing channel working from both sides.

- **H1 (home — kept `services/plugin`, did not split `Manifest` into `api/manifest`) — ACCEPTED.** The
  builder's argument is sound: `Load` *mutates* L3.2's registry, so it is a service action, not a pure data
  contract, and no consumer today lives below the loader needing the type in `api/`. The gates import
  `superconductor/services/plugin` and pass; if L5's wiring later needs the bare `Manifest` type without the
  loader, the seam moves and the gates move with it — the properties don't. No drift today. **Builder right.**

- **H2 (the `Grant`'s runtime consumer is unspecified, LIVE-deferred) — ACCEPTED, deferred to L5.** I gated
  the closed *decision* (`Allows`/`MayTouch` fail closed — G-L4.2a, three mutants). *Blocking a pack tool's
  out-of-scope router call at execution* needs L1 wired into the tool-execution path, which `docs/` does not
  specify and L3.2's frozen `Invoke(ctx, name, args)` cannot express. This is the identical Logic-only / LIVE
  split L3 was accepted under (`REVIEW-L3-accept.md` H4). **A03 is its backstop** (the builder's point): if
  nothing in production ever consults a `Grant`, A03 flags `Allows`/`MayTouch` dead, so the deferral cannot
  rot into a proxy. Carried as an L5 acceptance obligation.

- **H-register-race (Load's atomicity is single-threaded; a concurrent racer between pre-check and Register
  could leak) — ACCEPTED, deferred; not a defect.** Closing it fully needs a batch/transactional API on
  L3.2's **frozen** `ToolRegistry`, which has none — out of scope for L4. G-L4.1d gates the atomicity property
  that IS expressible (validate-then-register over the single-threaded manifest); the builder surfaces the
  residual `Register` error rather than swallowing it. Honest to flag; nothing to gate here.

- **A03 / `exercised` standing tension — ACCEPTED, deferred to L5, builder right not to fabricate.** A03 now
  flags `services/plugin.Load`/`NewManifest` test-only because L4's production caller is **L5** (the app
  surface that loads a pack), which is unbuilt — the identical pre-consumer posture SPINE and L3 were accepted
  under. The builder **discharged one** (`agent.Register` dropped off A03 — `Load` now calls it) and
  **refused to fabricate an L5 serving path** to green the rest. That refusal is correct and is the move the
  protocol depends on; forcing A03 green by weakening it is forbidden. Carried as an L5 obligation.

## Vacuity cross-coverage (a design note, not a gap)

Two of my mutants would pass a *sibling* gate vacuously; the suite closes it, which is why I did not duplicate:

- **l41a-load-registers-nothing** (registry stays empty) would also satisfy **G-L4.1d** vacuously — a Load
  that registers nothing never leaks a partial population. But it reds **G-L4.1a** (Names empty). So 1a pins
  "registers nothing"; 1d pins "registers non-atomically (leaks a partial)." Together they pin `Load`.
- **l42a-grant-deny-all** / **l42b-rejects-real-six** / **l42d-rejects-all-scopes** each red their own gate's
  *positive* half; a reject-everything `Load` is additionally caught by **G-L4.1a** (its well-formed manifest
  would be refused). The positive halves are load-bearing and mutated; the redundancy is the safety margin.

## My own errors and near-misses, named

- **The mutant-placement trap — caught before it shipped, not after.** L4 is multi-subpackage (`l41`, `l42`).
  My instinct was `gates/L4/mutants/` (one dir for the unit). That would have been **silently VACUOUS**: the
  runner derives the gate package as the mutant dir's parent, so `gates/L4/mutants/x.sh` → `gates/L4`, and
  `go test gates/L4/` (no `...`) runs the empty parent package, matches zero tests, and exits 0 — **every
  mutant reads GREEN regardless of whether its gate would catch it.** This is the exact failure the runner's
  own comment and this prompt's history name (*"a fixed target ... matches zero tests ... every mutant reads
  GREEN"*). I caught it by checking the L3 precedent (`gates/L3/l31/mutants`, `l32/mutants` — per-subpackage)
  **before** writing, and ran `--apply-all` per subpackage. Recording it because the near-miss is the same
  shape as the mutant that *"mutated nothing and reported success"* — worth more on the record than my dignity.
- No product code was changed; no gate was weakened; the source is clean after the run.

## Anything the builder was right about

- **H-scope — the builder found a real hole in my own exam before I did.** The string-cast corpus-write route
  is a gap G-L4.2c (the reviewer's frozen gate) could not see, and the builder both closed it in code and
  handed the decision back rather than assuming it. That is the channel §5 calls load-bearing, working from
  the builder's side, and it caught the reviewer. Honoured plainly.
- **H1, H2, H-register-race, the A03/`exercised` deferrals, and the refusal to fabricate an L5 serving path**
  — all the "keep the stub honest, hand the gap back" move the protocol runs on. On my gates the builder
  reported nothing wrong in CONTRACT.md; H-scope was the substantive catch, and it was mine to close.

## State after this pass

- **DONE:** D0 · L2.1 · L2.2 · L3.1 · L3.2 · L0 · **L4.1 · L4.2** (12/12 mutants red). SPINE S.1–S.6 done.
  L1.1 gated. L5 gated (`gates/L5`, wire-contract floor), unbuilt.
- **Carried into L5 acceptance:** H2 (the `Grant`'s runtime consumer — the enforcement point that blocks an
  out-of-scope router call), A03-green and `/v1/status = exercised` for `services/plugin` (both discharge only
  when L5 wires a pack into a serving path), and G-L4.2d's frozen presence.
- **L4 was the last tier.** With L4 accepted, the reviewer's remaining obligations are Operational/LIVE and
  the L5 wiring that consumes the seams L0–L4 built — none of which fabricates a stub to go green early.
