# REVIEW r295 — gate `H-L57-1`'s `/v1/posture` (`gates/posture`), arc slot 2

## 0. Orientation

`git log --oneline -6` at start: newest `271d01c6e` (REVIEWER: accept `gates/roster`, mutant pass
3/3 RED, `24ROSTER-P1`). Checked phase per `PROMPT-REVIEW.md` §2 / the arc-slot-2 addendum:

- **Acceptance debt (phase A/B):** none. `gates/roster` was just accepted (previous round). No other
  gate directory has a green implementation with an empty `mutants/`.
- **RED-and-waiting units:** `gates/grounding-absence-scope` (`G-ABSSCO-a/-b/-c`) and
  `gates/grounding-absence-cap` (`G-ABSCAP-a/-b/-c`) are both RED, but NOT builder-actionable — both are
  blocked on the operator applying `ops/conductor/prepared-diffs/D-40-docs07-downgrade-reason-presence-reframe.md`
  to `docs/07-APP-API.md` §4 (confirmed: `docs/07-APP-API.md` still carries the original 3-member
  `downgrade_reason` string set at HEAD — the D-40 ruling itself says "staged, not applied"). Per r294's
  own counting (carried forward: 0 builder-actionable RED units exist), the arc-slot-2 rule ("keep the
  builder fed... author the next one") applies: author the next unblocked gate.
- **Next unblocked unit, per `ops/conductor/ADDENDUM.md`'s pinned order:** `24WALR-P3`, `R3-5` server
  half, and `24ROSTER-P1` are all accepted (`gates/worthalook-resolve`, `gates/ask-liveness`,
  `gates/roster` all green with populated `mutants/`, confirmed by running each directly). Next in the
  pin: **`/v1/posture`** (`H-L57-1`'s P2/P9 fields). `24PERF-P1` follows it and is untouched this round.

## 1. What I gated — `gates/posture`, CONTRACT + 4 gates, confirmed RED by construction

No implementation exists: `grep -rn "v1/posture\|handlePosture\|Posture" cmd/scd/*.go
services/**/*.go` returns nothing. Per `PROMPT-REVIEW.md` §4, did NOT read or anticipate an
implementation — only the surrounding, already-built code the route would have to attest from
(`services/seal/custody.go`'s `ChooseSECustody`, `cmd/scd/main.go`'s boot branches at lines 780-818, the
`server` struct at lines 55-95, `handleProvisionDark`, and the existing `s.product`/token-auth middleware
at lines 1166-1190) — the same discipline `gates/roster` used to fix a vocabulary from what the server
already computes, not from what a finding row wished for.

**`custody`'s closed vocabulary (docs/07 leaves this to the reviewer's CONTRACT, verbatim) is fixed as
`"se"` \| `"pbkdf2"` \| `"unsealed"` \| `"unknown"`** — the first three are the exact three states
`main.go`'s own boot branches and `ChooseSECustody`'s own return-string vocabulary already produce; the
fourth is the honest fallback. Named in the code's own words (`"PBKDF2"`, `"unsealed store"`) rather than
invented synonyms (`"software"` was my first instinct; rejected it in favor of the exact term the
existing `ChooseSECustody` comments use, to avoid a CONTRACT that names something the code doesn't).

Four gates, each with a recorded reason, confirmed RED by running the suite (not asserted):

```
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGPOST ./gates/posture/...
  TestGPOSTAuth          FAIL  (404, want 401 — route not wired)
  TestGPOSTCold          FAIL  (404, want 200)
  TestGPOSTSealed        FAIL  (404, want 200)
  TestGPOSTDarkReadback  FAIL  (404, want 200)
```

- **`G-POST-auth`** — the three-arm auth pattern `gates/wire`'s `G-WIRE-a` already established
  (no-token-401 / wrong-token-401 / real-token-200), scoped to this one route. `/v1/posture` carries NO
  `/v1/status`-style unauthenticated carve-out — docs/07 says so explicitly ("custody posture and a
  mission id do not belong on an unauthenticated route").
- **`G-POST-cold`** (control) — booted with no `-mission-key-file`: `custody=="unsealed"`,
  `network=="unknown"`, `mission_id==""`. Without this, a fix that hardcodes any other triple would pass
  `G-POST-sealed` vacuously, same shape as `gates/roster`'s `-a`/`-b` pairing.
- **`G-POST-sealed`** — booted with `-mission-key-file` set, `-se-custody=false` (forced PBKDF2 — see
  Holes below for why not SE), and a distinguishing `-mission-id`: `custody=="pbkdf2"`, and `mission_id`
  equal to the EXACT value passed, never the flag's `"default"` sentinel.
- **`G-POST-dark-readback`** — `network=="unknown"` before any dark call; one `POST
  /v1/provision/dark`; then a SEPARATE, later `GET /v1/posture` reports `"dark"`; a THIRD read, later
  still, reports `"dark"` again. This is P9's "post-dark readback" property and is the one assertion that
  needed the most care to make non-vacuous — a fix that echoes `"dark"` only to the triggering request, or
  that makes the read itself stateful per-call, would still look green on a single post-call read.

## 2. Holes (recorded, same discipline `gates/roster`'s CONTRACT used)

- **`custody=="se"` is not gated end-to-end.** Forcing real Secure-Enclave custody needs a signed,
  entitled bundle and live Keychain access unavailable to a sandboxed gate run. Checked the existing
  precedent before deciding this was acceptable rather than a gap I was papering over:
  `gates/se-custody-default/g_sedef_signed_defaults_to_se_test.go` also stops at unit-testing the pure
  `seal.ChooseSECustody` decision function directly (`se, _ := seal.ChooseSECustody(false, false, true,
  nil)`), never a live-SE boot. Same limit, same reasoning, not a new exception I invented for this unit.
- **`network=="online"` is asserted, by design, to never be producible by any gate here.** Read
  `handleProvisionDark`'s own doc comment directly: *"The box does NOT touch, sever, block, or probe the
  network."* There is no code path in this repo that could honestly measure "online" — it stays in the
  closed vocabulary because docs/07 names it, but no CONTRACT assertion here requires it, and none should
  until a future, separately-decided network-attesting mechanism exists to gate.
- **Not gated: `/v1/posture` immediately after a `/v1/provision/refresh` or a zeroize.** Those are state
  transitions this route re-presents (D-15), not a property named in docs/07's own row; left to whichever
  future finding, if any, specifies it.

## 3. What I verified before writing anything (per `PROMPT-REVIEW.md` §0's "expect to be wrong")

- Confirmed the route genuinely does not exist (grep, not assumption) before calling this RED-by-construction
  rather than RED-by-defect.
- Confirmed `effectiveSECustody` and the sealed/unsealed branch choice are NOT retained on the `server`
  struct today (read all of `main.go:55-95` field by field) — this is real new plumbing for the builder,
  not a one-line wire-up, which is why the Holes section above is explicit about the SE-custody limit
  rather than silently expecting the builder to find a way around a hardware constraint this environment
  cannot satisfy.
- Confirmed `-mission-id` is unused on the cold/unsealed branch (`knowledge.Open` takes no mission id
  argument) before deciding `mission_id==""` was the honest value there rather than the flag's `"default"`
  — a judgment call CONTRACT.md records explicitly so a future reader doesn't mistake it for an oversight.
- Ran `go build ./...`, `scripts/citations.sh --check` (violations=0), `scripts/lineage.sh --check`
  (violations=0), and `TestG09` (green) after adding the new files — all clean.

## 4. Next

Per the arc-slot-2 rule: after this gate, RED-and-waiting units are `gates/grounding-absence-scope`,
`gates/grounding-absence-cap` (both D-40-application-blocked, not builder-actionable) and now
`gates/posture` (builder-actionable — this is the one the next builder round should pick up). That is one
genuinely actionable RED unit, still fewer than two, so a following reviewer round should continue the
pin (`24PERF-P1`) rather than stopping — recording this rather than doing it now, since this round's own
unit is enough for one pass and acceptance work (confirming `--apply-all` for whatever the builder greens
here) outranks breadth per `docs/03`.
