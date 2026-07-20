# REVIEW — `gates/operator` pre-registered: the recovery-shell / operator-auth slice (reviewer pass 39)

*Reviewer pass. Read the state fresh (git, `REPORT-*`/`REVIEW-*`, `docs/`, `BUILD-QUEUE.md`, `gates/`).
Read no unbuilt product code. Read only the already-built, accepted cores I am allowed to (`core/auth`,
`services/guard/opaccess`, and the `gates/heal`/`gates/SPINE` gates for idiom). No implementation of the
unit being gated exists — that is the point.*

## Phase (per prompt §2)

**C — the newest unit is done; gate the next unit.** `core/heal` was ACCEPTED at pass 38 (`517b37f`, 6
mutants 6/6 RED); `gates/heal/mutants/` is full and every gate reddens. No unit sits green-with-empty-
mutants; `--apply-all` is not broken; `git status` shows no builder product change since HEAD (only the
untracked `PROMPT-*.md` / `docs/reviews/`). So the reviewer's move is to author the **next** Track-B gate,
one ahead of the builder (the BUILD-QUEUE order: reviewer authors the gate first).

**Which unit.** The prior two reviews named it and gated its timing: `REVIEW-heal-preregister.md` §4.1
said the recovery-shell / zeroize slice should be authored **"after `core/heal` lands"** — because
pre-registering it before the loop it composes with existed would shape it against an unsettled
composition. `core/heal` has now landed and been accepted, so the trigger is met. This is the slice that
discharges the two remaining **operator-auth** A03 seams — `core/auth.Verify` (S.4) and
`services/guard.Active` (S.5) — which `REVIEW-heal-accept.md` and the memory
(`[[buildqueue-phase4-vs-docs07-operator-auth]]`) both flag as "the next Track-B gate."

## What I did — gate added (both halves), mutants correctly empty

**Authored `gates/operator/` (pre-registration):**

- `gates/operator/CONTRACT.md` — freezes the composition seam for the **operator-authorized privileged
  surface** (`operator.Shell` with `NewShell`/`Zeroize`/`EngageOpAccess`/`Guard`). One invented signature,
  declared as the reviewer's proposal; the four effects are doc-frozen (S.4/S.5/L5.6/`docs/04` #14). Homes,
  LIVE carve-outs, and out-of-scope hooks are all recorded as holes (below).
- `gates/operator/g_operator_test.go` (`//go:build gate`, `package operatorgate`) — four gates:
  - **G-OP-a** — Zeroize fires the crypto-shred **only** on a valid `Zeroize`-gate grant.
  - **G-OP-b** — Zeroize **refuses** without a valid grant (nil sig, garbage sig) and the shred does **not**
    run — the irreversible act must never fire unauthorized (`docs/04` #14 at its most dangerous).
  - **G-OP-c** — cross-gate replay refused **at the composition**: a validly-`OpAccess`-signed grant does
    not authorize Zeroize, and vice-versa. This is the load-bearing effect — S.4 gates that the *signed
    bytes* differ per gate; G-OP-c gates that the *shell passes the correct gate to `Verify` and honours
    the verdict*, exactly as G-HEAL-b gates throttle→restart at the loop though `Select` is unit-gated.
  - **G-OP-d** — op-access engagement is auth-gated **and** routed through `guard.Active`: the full
    `(layer × engaged?)` table is walked, so op-access turns off **exactly** `ContentRefusal` +
    `OutputRedaction` and the four protective layers stay on — and a shell that hard-codes "op-access ⇒
    everything off" instead of calling `Active` reddens.

**Both halves are present** (the §4 rule): the gate does not merely assert "refuse when unauthorized"
(which a shell that refused *everything* would pass) — it also asserts the **authorized** path fires the
effect (G-OP-a shred runs; G-OP-d's toggled layers actually go off), so the refusals mean something.

**Verified RED, and RED for the right reason (my report is not the evidence):**

```
$ go test -tags gate ./gates/operator/
# superconductor/gates/operator
gates/operator/g_operator_test.go:26:2: package superconductor/services/operator is not in std (...)
FAIL	superconductor/gates/operator [setup failed]
```

That is the **correct step-1 state** (`gates/README.md`): the gate imports the real `core/auth` +
`services/guard` cores **and** the proposed `services/operator` seam, so it cannot compile until the
builder lands `services/operator` — and a gate that does not compile is RED. Critically, the **only**
missing symbol is `services/operator`; every real-core import (`core/auth`, `services/guard`,
`crypto/ed25519`) resolved, so the RED is the absent seam, not a typo against a built core.

**Mutants:** `gates/operator/mutants/` is correctly **empty** — a mutant patches an implementation, so it
cannot precede one (`gates/README.md`). The CONTRACT names the minimum set to write at acceptance.

## The composition effect this gates that S.4/S.5 do NOT

`core/auth.Verify` and `guard.Active` are **already** gated intrinsically (SPINE S.4: the signed bytes are
domain-separated per gate; S.5: `Active` toggles exactly refusal+redaction). Those gates are frozen and
green — but they are **test-only** consumers, so the two symbols still flag in A03, and neither gate
observes the **composition**: that a running operator surface *routes the right gate into `Verify`,
honours the refusal (no effect on failure), and wires its op-access bit through `Active`*. That
composition is where the real defect hides — a shell that calls `Verify` but ignores its error, or passes
a bare "is any signature valid" instead of the specific gate, would pass S.4/S.5 and still wipe the volume
under an op-access grant. `gates/operator` observes the **effect** (did shred run? which layers are on?)
via an injected shred hook, the same discipline `gates/heal` used with its `ran` flags.

## Builder's `## HOLES` — none new to resolve this pass

No builder pass has run since `core/heal`; there is no new `REPORT-*.md`. The carried operator-auth
question is **resolved and now embodied in a gate**, not just prose:

- **The BUILD-QUEUE Phase-4 vs. `docs/07` contradiction (recorded pass 37, `6a8d2f2`; memory
  `[[buildqueue-phase4-vs-docs07-operator-auth]]`) is honoured.** `docs/07` governs: operator-auth does
  **not** sit on the HTTP provision writes (those need only the §2 app token, already gated by
  G-VERBS-a). So this gate places operator-auth where `docs/07` §2/§6 + `docs/01` §6 put it — on the
  **recovery-shell zeroize / op-access surface**, a separate path that must not depend on the agent HTTP
  layer. I did **not** author any "operator-auth on HTTP provision" gate; the directive from
  `REVIEW-heal-preregister.md` §4 stands.

## New holes I am recording (my inventions, flagged so the builder can argue them back)

- **H-op-home — `services/operator` is the reviewer's proposed home; `docs/` names none.** It is
  **forced** to the services layer, not `core/`: it consumes both `core/auth.Verify` **and**
  `services/guard.Active`, and `core-is-the-floor` (depguard, `docs/05` §1, verified in `.golangci.yml`)
  forbids `core → services`. The *name* is adjustable; the layer is not. Same class as the `core/heal`
  home-hole — flagged, not unilateral.
- **H-op-signature — the `Shell` seam naming is my proposal; the four effects are doc-frozen.** If the
  builder reshapes it, CONTRACT and gate move together, but the effects do not.
- **H-op-restart-repair — Restart/Repair recovery-shell hooks (L5.6) are deliberately out of this slice.**
  Restart is the supervisor's dependency-free primitive (gated at L0); Repair needs a working router
  (unbuilt). This slice gates the operator-**auth** composition only — the two A03 seams. Scoping it this
  way is the direct answer to `REVIEW-heal-preregister.md` §4.1's "unsettled composition" warning: I gate
  only the settled part.
- **H-op-live — enumerated LIVE carve-outs.** The crypto-shred **zero-scan** (L2.3: write canary,
  zeroize, scan the whole volume for zero hits), the **SE-held signing key** (S.4), and the **always-alive
  launchd process** (§5.1 "works when everything is broken") are LIVE — this gate observes the composition
  *logic* (shred ran, layers toggled) with a software keypair and an injected hook, not the hardware
  facts. Each is owned by its own pass; recorded so their absence reads deferred, not forgotten.

## A03 note (unchanged, by design)

A03 stays honestly RED. This slice discharges the two operator-auth seams' **consumers in code**, but the
ledger flips to green only when a **running process** (the recovery-shell binary / `cmd/superd`, Phase 7 /
LIVE) calls `services/operator`; meanwhile `services/operator`'s own new export will itself join the
ledger, cleared by **wiring**, never deletion (`[[a03-red-is-expected-ledger]]`). Do **not** green A03.

## Where the builder was right (carried; the channel is load-bearing)

The builder's `core/heal` record-on-actual-run decision (`H-heal-record-on-refusal`, resolved in its
favour at pass 38) is the same `docs/04` #14 discipline this gate is built on — observe the effect, never
report success without it. `gates/operator` extends that principle to the most dangerous effect in the
system (an irreversible wipe): the shred is observed, not the call.

## My own risks, named

- **The `operator.Shell` seam is invented; if the builder can back the two effects onto a different,
  smaller shape, take the argument** (H-op-signature). The effects are what is frozen.
- **G-OP-d partially overlaps S.5's layer-table walk on purpose** — S.5 walks `guard.Active` directly; the
  new property here is (a) engagement is auth-gated and (b) the shell routes its op-access bit through
  `Active` rather than a shell-local global. If at acceptance a mutant cannot make G-OP-d red without also
  reddening S.5, that overlap is a real weakness and I will narrow G-OP-d to the composition-only delta.

## State

`gates/operator` is **pre-registered and RED** (non-compile: `services/operator` absent). The builder's
move is to build `services/operator` to green. Then the reviewer's mutant pass accepts it. `just gates`
including A03 stays RED by design until Phase-7 wiring stands up the process that runs this surface.
