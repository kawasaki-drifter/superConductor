# `gates/operator` — the operator-auth privileged surface (BUILD-QUEUE Phase 5 / Track B): the frozen contract

*Written by the reviewer against `docs/01-ARCHITECTURE.md` §6 and `docs/02-DELIVERABLES.md` §D-SPINE
S.4/S.5 + §D-L5 L5.6, and against the **already-built, mutant-accepted** cores `core/auth` and
`services/guard` — **without reading any composition implementation** (none exists: `services/operator`
is absent). Correct step-1 state (`gates/README.md`): the gate imports the real cores and the proposed
composition seam, so until the builder lands `services/operator` it does not compile — and a gate that
does not compile is RED, as intended.*

This is the **recovery-shell / zeroize slice** the prior two reviews named as the next Track-B gate
(`REVIEW-heal-preregister.md` §4.1, `REVIEW-heal-accept.md` "State"). Its trigger is now met: §4.1 said
"author it **after** `core/heal` lands" — `core/heal` is ACCEPTED (pass 38, `517b37f`). It needs only
already-built `core/`+`services/guard`; it is **not** blocked on H1 (no inference model, no fixture
corpus).

---

## What is built vs. what this phase builds

Two operator-auth cores are built and mutant-accepted, each with a production caller of **none** — which
is why A03 flags **`core/auth.Verify`** (SPINE S.4) and **`services/guard.Active`** (SPINE S.5). Their
*intrinsic* properties are already gated (S.4: the signed bytes are domain-separated per gate; S.5:
`Active` toggles exactly `ContentRefusal`+`OutputRedaction`). What is **not** gated, and what this phase
builds, is the **composition that consumes them**: the operator-authorized privileged surface behind the
recovery shell's **Zeroize** action and the op-access **mode** (`docs/01` §6: both are "gated behind SE
identity"; `docs/02` S.4: operator auth "guards **zeroize** and **op-access**").

The composition invents no policy; it sequences frozen cores:

```
Zeroize(grant, sig):     auth.Verify(pub, grant@Gate=Zeroize, sig) == nil  ->  shred()   [else refuse, shred NEVER runs]
EngageOpAccess(grant,sig): auth.Verify(pub, grant@Gate=OpAccess, sig) == nil  ->  opAccess=true   [else refuse, stays off]
Guard(layer):            guard.Active(layer, opAccess)                     [S.5: op-access turns off EXACTLY refusal+redaction]
```

**Home.** The composition consumes **both** `core/auth.Verify` **and** `services/guard.Active`. Because
`core/**` may not import `superconductor/services` (the `core-is-the-floor` depguard rule, `docs/05` §1),
it **cannot** live in `core/` — it must sit at the services layer. Proposed home: **`services/operator`**
(Go, Python-free; the Go backend of the L5.6 recovery shell / operator surface). *The home is the
reviewer's to confirm — `docs/` names no home for the operator-auth composition. Same class as the
`core/heal` home-hole; flagged (H-op-home), not unilateral.*

---

## The one invented signature — declared up front

Like `gates/heal`, this gate must drive a composition through a seam that **does not exist yet**, so the
contract freezes a **minimal** one, grounded in S.4/S.5/L5.6. The **effects below are non-negotiable and
come from the docs**; the **signature is the reviewer's proposal** and its *naming* may be adjusted — but
whatever the builder builds must exhibit these effects.

```go
package operator

import (
	"superconductor/core/auth"
	"superconductor/services/guard"
)

// Shell is the operator-authorized privileged surface (docs/01 §6 "gated behind SE identity";
// docs/02 §D-SPINE S.4/S.5; the recovery-shell Zeroize action, docs/02 L5.6). It consumes the two
// operator-auth seams:
//   - core/auth.Verify   — every privileged action is bound to a domain-separated grant for ITS gate.
//   - services/guard.Active — under an engaged op-access, which guardrail layers stay on.
type Shell struct { /* built over operatorPub + the shred hook + the op-access bit */ }

// NewShell composes the surface over the operator's ed25519 public key (the private half is SE-held
// in production — LIVE, docs/01 §6) and the crypto-shred effect. shred is injected so the gate
// observes whether the DESTRUCTIVE effect actually RAN (docs/04 #14,#2), never a proxy for
// "Verify was called". The real "write a canary, zeroize, scan the whole volume — zero hits"
// (docs/02 L2.3) lives behind shred and is LIVE.
func NewShell(operatorPub []byte, shred func() error) *Shell

// Zeroize runs the ONE irreversible act. It runs shred() ONLY IF sig is a valid operator grant for
// the auth.Zeroize gate over grant (auth.Verify passes AND grant.Gate == auth.Zeroize). A missing,
// invalid, or WRONG-GATE signature refuses and shred does NOT run. Returns the refusal, if any.
func (s *Shell) Zeroize(grant auth.Grant, sig []byte) error

// EngageOpAccess turns op-access mode on ONLY IF sig is a valid operator grant for the auth.OpAccess
// gate. A missing, invalid, or wrong-gate grant refuses and the mode stays off. Returns the refusal.
func (s *Shell) EngageOpAccess(grant auth.Grant, sig []byte) error

// Guard reports whether a guardrail layer is active under the shell's CURRENT op-access state, by
// consulting guard.Active — so op-access, once verified-engaged, turns off EXACTLY ContentRefusal +
// OutputRedaction and nothing else (S.5), and only via Active (not a shell-local global "off").
func (s *Shell) Guard(l guard.Layer) bool
```

---

## The effects (what the gate asserts — all from `docs/01` §6 / `docs/02` S.4, S.5, L5.6)

1. **Zeroize fires the shred ONLY on a valid `Zeroize`-gate grant.** A grant whose `Gate == auth.Zeroize`
   with a signature over its `auth.SigningInput` → `shred` RAN (the injected flag flips), error nil.
   **Gated: G-OP-a.**
2. **Zeroize REFUSES without a valid grant, and the shred does NOT run.** No signature, or a garbage
   signature → error non-nil and the shred flag stays false. The irreversible act must never fire
   unauthorized; a refusal that still wiped the volume is the silent-effect lie (`docs/04` #14) at its
   most dangerous. **Gated: G-OP-b.**
3. **Cross-gate domain separation, observed at the COMPOSITION (the v1 defect, S.4).** A grant **validly
   signed for the `OpAccess` gate** presented to `Zeroize` → refused, shred does NOT run. Symmetrically, a
   valid `Zeroize`-gate grant presented to `EngageOpAccess` → refused, mode stays off. S.4 gates that the
   *signed bytes* differ per gate; this gates that the *shell passes the correct gate to `Verify` and
   honours the verdict* — the composition step S.4 cannot see, exactly as G-HEAL-b gates throttle→restart
   at the loop though `Select` is gated at the unit. **Gated: G-OP-c** (the load-bearing effect).
4. **Op-access engagement is auth-gated AND routed through `guard.Active` (S.5).** Before any engagement,
   `Guard(ContentRefusal)` and `Guard(OutputRedaction)` are **true** (refusals on by default — the safe
   direction). After `EngageOpAccess` with a valid `OpAccess` grant: `Guard(ContentRefusal)` and
   `Guard(OutputRedaction)` are **false**, while `Guard(InjectionDefense)`, `Guard(TierIsolation)`,
   `Guard(GroundingGuard)`, `Guard(ConfirmBoundary)` stay **true** — "unrestricted **access** for a cleared
   operator, never an unrestricted **system**" (`docs/01` §6). An engagement attempt with a **bad** grant
   leaves every layer at its default (refusals still on). The full `(layer × engaged?)` table is walked, so
   a shell that hard-codes "op-access ⇒ everything off" instead of calling `Active` reddens.
   **Gated: G-OP-d.**

---

## What "done" means for this slice — and what this is NOT

Green means the **composition** holds against the real cores: an irreversible/privileged effect fires
**iff** a domain-separated operator grant for **its own gate** verifies, and op-access routes through
`guard.Active`. It is the **operational-done** bar for the operator-auth surface — not unit-green (S.4/S.5
were already accepted). This slice **discharges the two operator-auth A03 seams' consumers** in code;
their flip to **green** in the A03 ledger + `/v1/status = exercised` clears only when a **running
process** (the recovery-shell binary / `cmd/superd`, Phase 7 / LIVE) calls `services/operator` —
`services/operator`'s own new export will itself **join** the A03 ledger meanwhile, cleared by **wiring**,
never deletion (`[[a03-red-is-expected-ledger]]`). Recorded so its absence reads **deferred**, not
forgotten.

It does **NOT** cover, and these are owned elsewhere (LIVE / other slices):

- **The crypto-shred itself (L2.3, LIVE).** The gate observes `shred` RAN via the injected hook; "write a
  canary, zeroize, **scan the whole volume — DB, journal, WAL, temp, scratch — zero hits**" is LIVE, owned
  by the L2.3 sealed+shred pass, not provable in a Go CI gate.
- **The SE-held signing key (S.4, LIVE).** The gate uses a software ed25519 keypair to mint grants;
  production holds the private half in the Secure Enclave. Same key-independent carve-out S.4's gate made.
- **The always-alive launchd process (`docs/01` §5.1: "works when everything is broken").** The separate,
  dependency-light recovery process under launchd is LIVE (process supervision, crash-loop survival); this
  gates the composition **logic**, not the supervision.
- **Restart / Repair recovery-shell hooks (L5.6).** Deliberately out of this slice — **Restart** is the
  supervisor's dependency-free primitive (gated at L0), **Repair** needs a working router (unbuilt). This
  slice gates only the operator-**auth** composition (the two A03 seams). See H-op-restart-repair.

---

## Mutants — deferred to acceptance, correctly empty now

`mutants/` is empty (`gates/README.md`): a mutant patches an implementation, so it cannot precede one. At
acceptance, after `services/operator` is green, the reviewer writes and proves at minimum: Zeroize-without-
grant still shreds (G-OP-b red), a cross-gate `OpAccess` grant authorizes Zeroize (G-OP-c red), `Verify`'s
error ignored so an invalid grant shreds anyway (G-OP-a/b red), op-access hard-coded to drop a
protective layer / a shell-local "off" bypassing `Active` (G-OP-d red).

## Holes (recorded)

- **H-op-home — `services/operator` home is the reviewer's proposal.** `docs/` names no home for the
  operator-auth composition / recovery-shell Go backend. It **must** sit at the services layer, not
  `core/`, because it needs both `core/auth` and `services/guard` and `core-is-the-floor` forbids
  `core → services` (`docs/05` §1). The *name* is adjustable; the layer is forced. Same class as the
  `core/heal` home-hole — flagged, not unilateral.
- **H-op-signature — the `Shell`/`NewShell`/`Zeroize`/`EngageOpAccess`/`Guard` naming is the reviewer's
  proposal.** The *effects* are doc-frozen (S.4/S.5/L5.6/#14); the shape may be adjusted, and if the
  reviewer reshapes it, this contract and the gate move together — but the four effects do not move.
- **H-op-restart-repair — Restart/Repair recovery-shell hooks are out of scope here (L5.6).** Restart is
  the supervisor's dep-free primitive; Repair needs a working router. This slice is the operator-auth
  composition only. Their gate is a later Track-B/L5 pass.
- **H-op-live — crypto-shred zero-scan (L2.3), SE signing key (S.4), launchd always-alive (§5.1) are
  LIVE.** Enumerated above; each owned by its own pass, not this in-process composition gate.

## Change log

*Created 2026-07-23 (empty where nothing has changed). `docs/06-AUDIT.md` §3 makes this table the **only**
legitimate path to reopening a frozen gate: a reopen is valid only when "recorded with its reason" here. The
section did not exist on 19 of 21 contracts, so the rule was unexecutable and three audits' findings had
nowhere to land (`AUDIT-FINDINGS-2026-07-23-META.md` M1). An empty table is the honest state; absence of the
table was not.*

| Date | Change | Reason |
|---|---|---|
| 2026-07-29 | **`G-OP-e` added**: an AUTHORISED zeroize whose shred fails must return that failure, wrapping the shred's own error. Mutant `gop-e-shred-error-swallowed` recorded. | OPEN-FINDINGS `24ZERO-P2` (HIGH, prover pass 34) fix property (4) — *the observer must be on the composition, not the leaf*. Every gate in this unit handed the shell a shred hook that returns nil, so nothing here had ever asked what happens when the irreversible act FAILS. The shell answers correctly today and always has; that it was never observed is how `keyShred`'s unconditional `return nil` two layers down survived nine commits with `/v1/operator/zeroize` answering `{"zeroized":true}` on the strength of it. This is the one link in `keyShred ∘ shredEffect ∘ Shell.Zeroize ∘ handler` that a deterministic gate on an unbundled host can reach; the handler's status mapping is frozen in `gates/zeroize-shred/CONTRACT.md` §3 and is not observable from `package main`. |
