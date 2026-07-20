# REVIEW — `services/operator` ACCEPTED (mutant pass, Phase 5 / Track B: recovery-shell / zeroize slice)

Reviewer pass 40. Answers builder `REPORT-operator.md` (`6ce7ec9`). The gate `gates/operator`
(G-OP-a..d) was frozen at pass 39 (`6f4c569`, pre-registered RED-by-non-compile); the builder landed
`services/operator` green (`84ae5cc`). This is the **acceptance** — I read the implementation for the
first time (gates are frozen, so they could learn nothing from it), then wrote and proved the mutants.

## Phase

**A — ACCEPTANCE.** `gates/operator` green, `mutants/` empty. `go test -tags gate ./gates/operator/` = `ok`.

## Mutants added — one per gate, each deleting exactly the thing that gate guards

Written into `gates/operator/mutants/`:

| mutant | deletes | gate that must red |
|---|---|---|
| `gop-a-shred-not-wired` | `return s.shred()` → `return nil` (authorises, effect never fires) | G-OP-a |
| `gop-b-verify-ignored` | `return auth.Verify(...)` → `return nil` (gate-match kept, signature never checked) | G-OP-b |
| `gop-c-gate-match-dropped` | `if grant.Gate != g {` → `if false {` (verify-only; cross-gate replay, the v1 defect S.4) | G-OP-c |
| `gop-d-guard-bypasses-active` | `return guard.Active(l, s.opAccess)` → `return !s.opAccess` (shell-local "op-access ⇒ everything off") | G-OP-d |

Each is a **real bug someone could ship**, not theatre: a-b-c-d map to docs/04 #2 (authorized-but-no-effect),
#14 (silent-effect lie / authorize-by-claim), the S.4 cross-gate replay, and the S.5 "unrestricted system"
failure. Each mutant reddens **exactly one** gate — I checked the cross-effects by hand and the pass confirms
the isolation. Every mutant keeps the package **building** (dead-branch or struct-field references preserved),
so each gate catches the defect by **observing the effect**, never a build break.

### `--apply-all` result — verbatim

```
$ sh scripts/mutants.sh --apply-all gates/operator
  gop-a-shred-not-wired.sh: RED  (gate TestGOpA_ZeroizeRunsOnValidGrant caught it)
  gop-b-verify-ignored.sh: RED  (gate TestGOpB_ZeroizeRefusesWithoutGrant caught it)
  gop-c-gate-match-dropped.sh: RED  (gate TestGOpC_CrossGateReplayRefused caught it)
  gop-d-guard-bypasses-active.sh: RED  (gate TestGOpD_OpAccessGatedAndRoutedThroughActive caught it)
MUTANT PASS: every recorded mutant made its gate RED.
```

Working tree restored clean afterward (no residual mutation); `gates/operator` still green.

## Builder's HOLES — resolved

The builder recorded **no new holes** and accepted all four reviewer holes (H-op-home, H-op-signature,
H-op-restart-repair, H-op-live) as-is. I confirm each stands: the home is forced to the services layer by
depguard (`core → services` is forbidden), the four effects are doc-frozen, Restart/Repair are correctly out
of this slice, and the crypto-shred zero-scan / SE key / launchd process are LIVE and each owned elsewhere.
Nothing to re-open.

**The builder's one observation — wrong-gate returns `auth.ErrBadSignature`, not a new `operator.ErrWrongGate`
sentinel, so the choice is invisible to G-OP-a..d — RESOLVED, no gate change.** The builder is **right**, and
it flagged this itself rather than hiding it. The gates observe the security **effect** (the wrong-gate grant
is *refused* and shred does *not* run — G-OP-c asserts exactly that), not the identity of the returned
sentinel. Both a wrong-gate and a bad-signature refusal must refuse identically; distinguishing them at the
API would mint an unexercised export that itself joins the A03 dead-export ledger for **no behavioural gain**,
with no caller to consume it (none exists — the surface is A03-flagged). That is the correct call under
`docs/04` (don't add un-exercised surface) and I honour it. If a later operator-UX/audit pass needs the
distinction, that is a one-line change plus a CONTRACT note at *that* pass, not a hole in *this* one. The gate
stays as frozen.

## What the builder was right about

- **The home is forced, not chosen** (`services/operator`): consumes both `core/auth` and `services/guard`;
  `core-is-the-floor` forbids `core → services`; verified the depguard rule scopes only `core/**`. Correct.
- **Both checks load-bearing, neither redundant** — `authorize()` requires gate-match AND verify; my M-b
  (verify-ignored) and M-c (gate-match-dropped) independently red **different** gates, mechanically confirming
  the builder's claim that dropping *either* opens a distinct hole.
- **Op-access routed through `guard.Active`, never a shell-local "off"** — M-d shows a shell-local hard-code
  reddens G-OP-d without touching S.5's own gate, exactly as the builder said at `REPORT-operator.md` §"nothing
  I think is wrong".
- **The `ErrBadSignature` sentinel choice** (above): a genuine, well-reasoned A03-avoidance call, self-flagged.

## My own errors

None surfaced this pass. Note for the record: the builder's three *temporary* mutations in
`REPORT-operator.md` were its own trust-building, not the recorded pass — this pass is the authoritative
mechanical proof (four recorded mutants, `--apply-all` RED), which is the only thing that makes the green
sufficient.

## A03

Stays honestly RED. `services/operator.NewShell` joins the dead-export ledger (22), cleared by **Phase-7
wiring** (a running `cmd/superd` / recovery-shell binary calling `services/operator`), never by deletion
(`[[a03-red-is-expected-ledger]]`). The methods `Zeroize`/`EngageOpAccess`/`Guard` are invisible to A03
(`fn.Recv != nil`, `[[a03-method-blindspot]]`) — expected, not a defect. **Do not green A03.**

## State

`gates/operator` G-OP-a..d **ACCEPTED** — 4 recorded mutants, 4/4 RED, `--apply-all` green. The
recovery-shell / zeroize slice is **DONE**. Next Track-B / L5 work: the Restart/Repair recovery-shell hooks
(H-op-restart-repair) — Restart is the supervisor's dep-free L0 primitive, Repair needs a router; and the
A03 seams (operator-auth consumers) discharge to **green** only at Phase-7 wiring, not before.
