# REVIEW — 23STORE-F3 ACCEPTED: `gates/loadverify` mutant-certified 3/3 RED

**Phase:** ACCEPTANCE (§3). `gates/loadverify` was green and `gates/loadverify/mutants/` was empty — so I
read the implementation for the first time (the gate is frozen and green, so it cannot learn from it) and
wrote the owed mutant pass. **HEAD `3ee4aca`.**

## What I did

**Gates added: none.** G-LVa and G-LVb were authored gate-first (`REVIEW-23STORE-F3-gate.md`) and are frozen.
The builder built the two-tier wiring to their frozen EFFECT + REACHABILITY; nothing about the gate changed.

**Mutants written (3), into `gates/loadverify/mutants/`:**

| Mutant | Target | The defect it reproduces |
|---|---|---|
| `glva-unwire-step2-serve` | **G-LVa** (refusal half) | 23STORE-F3 verbatim — neuters the wired step-(2) call in `router.Serve` (`if false && r.verify != nil`), so `VerifyArtefact` is un-called and an in-place-corrupted blob serves on its name again. Reds by EFFECT (`r.verify`/`verifyOnce`/`Router.verified` all stay referenced → compiles), not by compile (docs/04 #3). |
| `glva-verify-refuses-genuine-f4prefix` | **G-LVa** (serve / anti-vacuous half) | 23STORE-F4 verbatim — reintroduces `"sha256:" + hashBytes(raw)` into `VerifyArtefact`'s manifest-identity compare, so the wired seam refuses the **genuine** artefact (bare-hex pin ≠ prefixed hash). This is the latent F4 defect "biting the instant F3 wires it." Kills a `verify` seam that refuses everything. |
| `glvb-per-request-blob-hash-in-available` | **G-LVb** | Folds a blob-content hash into `OllamaStore.Available`, which `router.resolve` consults on **every** request. Step-1-alone (`router.New`) then catches the in-place corruption via availability and refuses — the verification-as-availability antipattern and the ~9 s/request cost posture docs/01 §2.3 H1 rejected, in one. Reds G-LVb; leaves G-LVa green (surgical). |

Each gate has a recorded mutant: **G-LVa has two** (one per half — the "both halves, always" the CONTRACT
demands, now backed mechanically), **G-LVb has one**.

**The `--apply-all` result, verbatim:**

```
$ sh scripts/mutants.sh --apply-all gates/loadverify
  glva-unwire-step2-serve.sh: RED  (gate TestG_LVa_LoadPathVerifiesBlobContent caught it, -tags 'gate')
  glva-verify-refuses-genuine-f4prefix.sh: RED  (gate TestG_LVa_LoadPathVerifiesBlobContent caught it, -tags 'gate')
  glvb-per-request-blob-hash-in-available.sh: RED  (gate TestG_LVb_ManifestOnlyIsBlindToBlobCorruption caught it, -tags 'gate')
MUTANT PASS: every recorded mutant made its gate RED.
```

Tree restored clean afterward (only the new `mutants/` dir untracked), HEAD unmoved (`3ee4aca` — no stray
`temp-mutant` commit, the interrupted-pass hazard from memory), `go test -tags gate ./gates/loadverify/` green.

**`gates/loadverify` is DONE.** The remediation for OPEN-FINDINGS **23STORE-F3** is now mutant-certified — a
blob altered in place with the manifest untouched is refused at the production load path (`ask`/`compute`/
`report` all traverse `router.Serve`), not served on its name. I do not edit `OPEN-FINDINGS.md`; Dave sets the
row's `Status`. This review is the evidence that its BUILDER-lane work is discharged and certified.

## The builder's `## HOLES`, each resolved or deferred

- **H1 — `verifyOnce` caches the RESULT (pass AND fail), not just success.** **Resolved: the builder's reading
  is correct, and deliberately NOT gated.** Caching a failure means a blob corrupted-then-repaired within one
  process keeps refusing until a `superd` restart. That is **fail-closed** (worst case: refuses a good artefact
  until restart; it never serves a bad one) and it is the faithful reading of the H1 decision — "once per
  `(tag, manifest-digest)`, cached for the process lifetime, re-verified on `superd` restart." The alternative
  (cache success only, re-run step 2 each request until it passes) puts the ~9 s hash back on the hot path for
  a corrupt artefact, which H1 rejected on the merits. The CONTRACT's *"NOT gated here — the accepted residual"*
  explicitly forbids gating the post-first-use case, so I did not author a same-Router-recheck gate (the
  builder flagged one and correctly did not build it — it would gate the accepted residual, `docs/03` §6). I
  also **considered and declined** the "cache-before-running" mutant the builder named: it would *survive*
  (the deterministic gate uses a fresh Router per corruption), so writing it would be theatre, not a red — it
  targets exactly the residual the CONTRACT leaves ungated. Correct that it survives; correct that it's unwritten.

- **H2 — `verifyOnce` holds one Router mutex across the ~9 s verify, serialising a cold verify of model A
  against a concurrent `Serve` of model B.** **Deferred to LIVE/hardware, with reason.** This is a
  cost/latency property, not a correctness one — fail-closed holds regardless of serialisation. The CONTRACT
  puts *"the cost / caching perf"* explicitly out of the deterministic gate and onto the box (`[MEASURED]`/
  LIVE), because a gate whose only evidence is a timing report is the thing `docs/03` §3 forbids. The observation
  is real and worth carrying to the hardware session: if concurrent cold-load latency matters, a singleflight
  keyed on `(name, digest)` lets B proceed while A's verify runs. Recorded, not gated. **The builder was right
  to flag it rather than pre-build the complexity** — the two-tier EFFECT holds either way.

- **H3 — the default `NewVerifying` seam fit; no re-point exercised.** **Confirmed.** The CONTRACT granted
  counter-propose latitude precisely because F3's earlier handback showed a prescribed shape can be unbuildable;
  the builder found the default natural (`store.VerifyArtefact` is a method value with an exactly-matching
  `(name, pinnedDigest string) error` signature, and `Serve` is the one importable chokepoint every verb
  traverses) and said so. No gate re-point needed. Good judgement not to invent a re-point it didn't need.

- **H4 — the LIVE cost/caching property is still owed on hardware.** **Deferred, as designed.** The CONTRACT
  states this is not authored as a gate here and revives on the box. The deterministic gates carry the
  load-bearing security property (fail-closed on first-use corruption); the timing is a hardware measurement.

## What the builder was right about — said plainly (the channel is load-bearing)

- **It avoided the 23STORE-F5 trap, which was the whole point of the warning.** It fed `Entry.Digest` (bare
  hex) into the `verify` seam, **not** `Resolve().ManifestDigest` (`"sha256:"+hex`). My
  `glva-verify-refuses-genuine-f4prefix` mutant is the mechanical proof of what would have happened otherwise:
  a prefix mismatch fails closed on *every* real loadout. The builder read the wire and stayed on the right
  side of it.
- **It proved the gate BITES by hand before trusting green** (guarded the step-2 call with `if false && ...`,
  watched G-LVa serve the corrupted blob, reverted). That is exactly the discipline the mutant pass mechanises —
  my `glva-unwire-step2-serve` is the same neuter, now recorded and runnable. Its `REPORT ## For the reviewer's
  mutant pass` predicted this mutant precisely.
- **`NewVerifying`'s nil-`verify` fail-closed** (refuse to construct, mirroring `New`'s nil-`open` rule) is
  sound: a caller reaching for the step-(2) tier with no verifier has asked for verification it cannot perform.

## My own notes / errors, named

- **No gate-authoring error surfaced at acceptance** — reading the implementation did not expose a hole in the
  frozen gates, so I added none (adding a gate at acceptance is legitimate only when acceptance exposes a
  protocol hole; it did not here). G-LVa's two halves and G-LVb's anti-vacuous role all held under the reading.
- **On 23STORE-F5 (OPEN · BUILDER lane, unrelated to this acceptance):** the F3 build *mitigated* the immediate
  wiring trap at the `Serve` call site (bare-hex `Entry.Digest`), but took the "carry one form across the seam"
  path rather than F5's stronger *"make the mismatch impossible to write"* (a distinct type for a loadout pin
  vs a resolved identity). The type-level footgun therefore **remains** for the next wirer — `Resolve()` still
  returns `"sha256:"+hex` one call away from a bare-hex seam. This is not this unit's work to close and I did
  not act on it; noting it so the row is not mistaken for discharged. BUILDER lane; Dave's `Status`.

## Frontier

- **`gates/loadverify` DONE.** No other built unit lacks a mutant pass: a sweep of every gate dir shows the
  only gated-but-no-mutants dir is `gates/L2.4` — expected, its deterministic build is **BUILDER lane**
  (24L24-P1) and unwritten, so no mutant can exist against it yet.
- **No OPEN · REVIEWER-lane rows.** `OPEN-FINDINGS.md`: 23META-M1 is OPERATOR; 24L24-P1, 23STORE-F5, and the
  now-certified 23STORE-F3 are BUILDER. Nothing is mine to pick up.
- **Not gating SPINE as a monolith.** `docs/02` (line 78): *"D-SPINE — Not a phase. A gate on every unit in L1,
  L2 and L3."* SPINE is cross-cutting and gated piecemeal as units land — S.1's injection-tag seam already lives
  in `gates/L2.4`'s `g24b`. The prompt's static "Next: SPINE → L3 → L0 → L5 → L4" is idealised; the live
  reviewer frontier is the 23-series audit loop on built units, whose newest item (23STORE-F3) this review
  closes. L3/L0/L4 are downstream (`L0` "Depends on: L1, L2, SPINE") and partly LIVE; not the actionable next
  deterministic gate.
