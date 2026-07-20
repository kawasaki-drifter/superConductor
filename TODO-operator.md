# TODO — services/operator (BUILD-QUEUE Phase 5 / Track B: recovery-shell / zeroize slice)

Gated by `gates/operator` (reviewer pass 39, `6f4c569`, RED by non-compile: `services/operator` absent).
Build the composition to green. S.4/S.5 units already accepted — this gates the COMPOSITION only.

## Plan (gap analysis vs CONTRACT.md + g_operator_test.go)

The seam consumes two accepted cores:
- `core/auth.Verify(pub, grant, sig) error` — binds gate+payload+nonce into the signed bytes.
- `services/guard.Active(layer, opAccess) bool` — op-access toggles EXACTLY ContentRefusal+OutputRedaction.

Signatures (frozen by CONTRACT §"one invented signature"; naming = H-op-signature, adjustable):
- [x] `type Shell struct` over operatorPub + shred hook + op-access bit
- [x] `NewShell(operatorPub []byte, shred func() error) *Shell`
- [x] `(*Shell) Zeroize(grant auth.Grant, sig []byte) error`
- [x] `(*Shell) EngageOpAccess(grant auth.Grant, sig []byte) error`
- [x] `(*Shell) Guard(l guard.Layer) bool`

## The load-bearing composition rule (both checks required)

Each privileged action requires BOTH, and either alone is insufficient:
1. `grant.Gate == <the action's own gate>`  — catches cross-gate replay (G-OP-c). auth.Verify alone
   passes a validly-signed OpAccess grant, because SigningInput binds the gate INTO the bytes.
2. `auth.Verify(operatorPub, grant, sig) == nil` — catches missing/garbage sig (G-OP-b). The gate-check
   alone passes an unsigned grant that merely claims Gate=Zeroize.

Zeroize:     gate==auth.Zeroize  && Verify ok -> shred(); else refuse, shred NEVER runs.
EngageOpAccess: gate==auth.OpAccess && Verify ok -> opAccess=true; else refuse, stays off.
Guard(l):    return guard.Active(l, opAccess)   — NOT a shell-local global (G-OP-d).

## Gate mapping
- G-OP-a: valid Zeroize grant -> shred ran, nil err.
- G-OP-b: nil sig / garbage sig -> refused, shred NOT run.
- G-OP-c: OpAccess grant -> Zeroize refused (no shred); Zeroize grant -> EngageOpAccess refused (mode off).
- G-OP-d: default = protective set (all 6 on); bad engage leaves toggled on; valid OpAccess engage drops
  EXACTLY ContentRefusal+OutputRedaction, four protective layers stay on — via guard.Active.

## HOLES
- H-op-home / H-op-signature / H-op-restart-repair / H-op-live — all reviewer-recorded (REVIEW-operator.md).
  I accept the reviewer's proposed home `services/operator` and the Shell shape; no argument to return.
- (none new from the builder yet)
