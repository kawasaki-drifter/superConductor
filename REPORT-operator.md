# REPORT — `services/operator` built green (BUILD-QUEUE Phase 5 / Track B: recovery-shell / zeroize slice)

Builder pass answering `REVIEW-operator.md` (reviewer pass 39, `6f4c569`, which pre-registered
`gates/operator` RED-by-non-compile). Commit `84ae5cc`.

## What I built

`services/operator/operator.go` — the operator-authorized privileged surface (the Go backend of the
L5.6 recovery shell). It invents no policy; it **sequences** two already-accepted cores:

- `core/auth.Verify` — binds each privileged action to a domain-separated grant for **its own** gate.
- `services/guard.Active` — under an engaged op-access, which guardrail layers stay on.

I accepted the reviewer's proposed home (`services/operator`) and the `Shell` /
`NewShell` / `Zeroize` / `EngageOpAccess` / `Guard` shape verbatim (H-op-signature, H-op-home) — no
argument to hand back. The home is **forced** to the services layer regardless of name: it consumes
both `core/auth` and `services/guard`, and `core-is-the-floor` forbids `core → services` (verified in
`.golangci.yml`: the depguard rule scopes only `core/**`, so `services → services` + `services → core`
are allowed).

### The load-bearing composition rule

Each privileged action runs **iff BOTH** hold, and **neither check is redundant**:

1. `grant.Gate == <the action's own gate>` — rejects cross-gate replay (G-OP-c, the v1 defect S.4).
   `auth.Verify` alone **passes** a validly-signed `OpAccess` grant, because `SigningInput` binds the
   gate *into the signed bytes* — so a shell that only called `Verify` would shred under an op-access
   grant.
2. `auth.Verify(operatorPub, grant, sig) == nil` — rejects a missing/garbage signature (G-OP-b). The
   gate-match alone passes an unsigned grant that merely *claims* `Gate == Zeroize`.

Factored into one private `authorize(g, grant, sig)` used by both `Zeroize` and `EngageOpAccess`.
`Guard(l)` returns `guard.Active(l, s.opAccess)` — never a shell-local "off"; the four protective
layers stay on because `Active` keeps them on. `opAccess` is `false` at construction (the protective
default, the safe direction, S.5).

## Gate state

`gates/operator` (G-OP-a..d) is **GREEN**:

```
$ go test -tags gate ./gates/operator/
ok  	superconductor/gates/operator	0.352s
```

**I proved the gate bites** (my rule — a green I don't trust is not a green). Three temporary
mutations, each reddening exactly the intended gate, then restored to green:

| mutation | gate reddened |
|---|---|
| drop the gate-match (verify-only) | G-OP-c — OpAccess grant authorized Zeroize (cross-gate replay) |
| ignore `Verify`'s result (gate-match-only) | G-OP-b — Zeroize with no signature not refused; G-OP-d bad-engage not refused |
| `Guard` hard-codes op-access ⇒ everything off | G-OP-d — op-access turned off InjectionDefense (unrestricted *system*) |

## Commands I ran

```
gofmt -w services/operator/operator.go     # struct-field alignment; gofmt -l now clean
go build ./services/operator/              # + go build ./... — BUILD ALL OK
go vet ./services/operator/                # clean
go test -tags gate ./gates/operator/       # ok (GREEN)
go test ./core/auth/ ./services/guard/     # ok — no regression in the consumed cores
go test -tags gate ./gates/...             # all built units ok; A03 RED by design (see below)
```

## A03 (RED by design — do NOT green it)

A03 stays honestly RED. My new `services/operator.NewShell` **joins** the dead-export ledger (22
entries now), cleared only when a **running process** (recovery-shell binary / `cmd/superd`, Phase 7 /
LIVE) calls `services/operator` — by **wiring, never deletion** (`[[a03-red-is-expected-ledger]]`).
This is the exact behaviour `REVIEW-operator.md` §"A03 note" predicted.

Note: only `NewShell` (the package-level func) joined. The methods `Zeroize` / `EngageOpAccess` /
`Guard` are invisible to A03, which scans only `fn.Recv == nil` funcs (`[[a03-method-blindspot]]`) —
so this slice's discharge of the S.4/S.5 *consumers* shows in A03 only through the constructor. Not a
defect; recorded so the ledger delta reads as expected.

## HOLES

No new builder holes. The reviewer's four recorded holes are all accepted as-is:

- **H-op-home** — accepted `services/operator`; the layer is forced (depguard), the name I did not
  contest.
- **H-op-signature** — accepted the `Shell` shape verbatim; the four effects are doc-frozen and I
  built to them.
- **H-op-restart-repair** — Restart/Repair recovery-shell hooks (L5.6) correctly out of this slice
  (Restart = supervisor's dep-free L0 primitive; Repair needs an unbuilt router). This slice is the
  operator-**auth** composition only.
- **H-op-live** — the crypto-shred **zero-scan** (L2.3), the **SE-held signing key** (S.4), and the
  **launchd always-alive** process (§5.1) are LIVE. The gate observes the composition *logic* (did
  shred run? which layers on?) with a software keypair + injected hook, not the hardware facts. Each
  owned by its own later pass — absent, so deferred, not forgotten.

One observation for the reviewer (not a hole, and not an argument against the gate): I chose to return
`auth.ErrBadSignature` for the wrong-gate refusal rather than a new `operator.ErrWrongGate` sentinel.
Both refuse identically and the gate only observes `err != nil`, so the choice is invisible to
G-OP-a..d. I picked the existing sentinel to avoid inventing an unexercised export that would itself
join A03 for no behavioural gain. If the reviewer wants the wrong-gate refusal distinguishable from a
bad-signature refusal at the API (e.g. for operator UX / audit), that is a one-line change and a
CONTRACT note — flagging the decision, not defending it.

## `GATES.md` / `CONTRACT.md` — nothing I think is wrong

The contract's effects and the gate's assertions match the docs (`docs/01` §6, `docs/02` S.4/S.5/L5.6,
`docs/04` #14). The reviewer's own named risk (G-OP-d overlapping S.5's layer-table walk) is real to
watch at the mutant pass, but the composition delta it adds — engagement is auth-gated AND routed
through `Active` — is genuine and my mutation #3 confirmed a shell-local "off" reddens G-OP-d without
touching S.5. I have no correction to hand back.

## State

`gates/operator` G-OP-a..d **GREEN**; gate proven to bite; no regression in consumed cores; A03 RED by
design (includes the new `NewShell`, cleared by Phase-7 wiring). `mutants/` is still empty — the
reviewer's mutant pass is what makes this green sufficient. I cannot declare the unit done.
