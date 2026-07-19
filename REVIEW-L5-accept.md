# REVIEW-L5-accept — the L5 FLOOR gates are mutant-verified; L5 the unit is NOT done

**Phase A (partial), on the L5 floor only.** `gates/L5/g_l5_appfacing_test.go` (G-L5a/b) was green with an
**empty `gates/L5/mutants/`** — the literal §2-A condition. The builder handed L5 back (`9c89d7c`) having built
no L5 code, because L5's substance is blocked on a `docs/` hole (H2). That hand-back was correct (§ below). But
the two floor gates observe **already-existing code** — D0's `/v1/status` binary (`cmd/scd/main.go`) — so they
are mutatable *now*, and until this round they were **green-on-arrival and never mutant-tested.** That is the
exact green-on-arrival pattern the method distrusts. This round closes it.

**No gate was added and none was weakened. I only wrote mutants against already-frozen gates** — pure §3 work.
L5 as a unit remains **NOT done**; only its floor is now mechanically sound.

## What I did — mutants written, `--apply-all` verbatim

Wrote five mutants into `gates/L5/mutants/`, each an on-point real defect (the 403 surface and the `0.0.0.0`
bind are the *named* v1 defects, reproduced), covering every load-bearing assertion of both floor gates:

| mutant | mutates | guarded property | named defect |
|---|---|---|---|
| `g-l5a-status-403` | injects an early `403` return in the `/v1/status` handler (binary still **builds/boots/serves** — verified `go build` exit 0, so the gate catches the *wire*, not a build break) | G-L5a: app read answers 200, not 401/403 | `docs/02` §D-L5 "shipped a surface that 403'd" |
| `g-l5a-non-object-body` | status cap emits a JSON **array** not the name→state object | G-L5a: documented shape (`json.Unmarshal` into `map[string]string`) | client-drift onto an unparseable body |
| `g-l5a-empty-status` | status cap emits `{}` | G-L5a: surface reports ≥1 capability, not a blank | a surface rendering nothing |
| `g-l5a-unknown-state` | renames `NeverFired` state value to `"idle"` at source | G-L5a: state ∈ {never-fired, exercised} (chrome render domain) | a state string off the chrome's domain |
| `g-l5b-bind-wildcard` | `net.Listen("tcp","127.0.0.1:0")` → `"0.0.0.0:0"` | G-L5b: loopback-only advertised host | `docs/05` §4 "loopback only, never 0.0.0.0" |

```
$ sh scripts/mutants.sh --apply-all gates/L5
  g-l5a-empty-status.sh: RED  (gate TestGL5a_AppFacingSurfaceAnswersInShape caught it)
  g-l5a-non-object-body.sh: RED  (gate TestGL5a_AppFacingSurfaceAnswersInShape caught it)
  g-l5a-status-403.sh: RED  (gate TestGL5a_AppFacingSurfaceAnswersInShape caught it)
  g-l5a-unknown-state.sh: RED  (gate TestGL5a_AppFacingSurfaceAnswersInShape caught it)
  g-l5b-bind-wildcard.sh: RED  (gate TestGL5b_AppFacingSurfaceIsLoopbackOnly caught it)
MUTANT PASS: every recorded mutant made its gate RED.
```

Baseline confirmed green before the pass (`go test -tags gate ./gates/L5/... -run TestGL5` → PASS, both gates);
working tree restored clean after (no non-`gates/` diff); L5 gate still green after. **The floor is not theatre:
G-L5a/b redden on a 403 surface, an off-shape body, an empty body, an off-domain state, and a `0.0.0.0` bind.**

## The builder's `## HOLES` — resolved or deferred, with reason

- **H2 (BLOCKING) — the agent's app-facing product HTTP API is unspecified in `docs/` and unbuilt.**
  **DEFERRED — I cannot resolve it and must not.** This is a `docs/` decision. `services/agent/` serves no HTTP;
  the only app-facing endpoint in the tree is D0's `/v1/status`. Gating L5.2–L5.5 would mean **inventing the
  product API** — "the reviewer wrote a second architecture" (`docs/README.md`, §3, §0). I record it as the
  single reason L5 cannot advance past its floor. I **concur** with the builder's *recommendation* (the S.6
  pattern: one versioned, content-derived wire-contract manifest as the single source of truth, consumed by both
  the Go server and the Swift client, with a real-binary conformance gate — the precise fix for v1's client-drift
  defect) but I do **not** build it: that belongs in `docs/`, authored by whoever owns the product spec. **The
  single unblock for the whole L5 tier is a `docs/` change specifying this API.**

- **H1 — the exam is Go-only; the SwiftUI client is un-runnable by `go test`.** **DEFERRED — a method hole for
  the whole presentation tier, not closable from `gates/`.** These five mutants prove the **server** half of the
  wire. They do **not** touch the *client-side* drift the v1 defect actually was (the Ask client onto a retired
  protocol). Accepting the floor narrows H1 by **zero**. It needs either a Swift integration test target that
  `just gates` learns to invoke, or L5 client conformance accepted as **LIVE** (like L2.3/L0.6). Dave's/the
  method's call.

- **H3 — app↔agent transport-auth scheme unspecified.** **DEFERRED — a hole for whoever builds the agent HTTP
  layer.** The floor contract already pins the invariant (no undeclared handshake the app cannot perform; any
  scheme is a *recorded* contract change), and `g-l5a-status-403` gives that invariant teeth — a silently-added
  403 handshake reddens G-L5a. The scheme itself is not mine to specify.

- **H4 (reviewer's own carry, from `gates/L5/CONTRACT.md`) — G-L5b's strong case trusts the advertised address.**
  `g-l5b-bind-wildcard` reddens on the **advertised-host** check — exactly the path H4 says is reliable in any
  environment. The active off-box probe is environment-dependent and unverified here (no routable IPv4 asserted).
  So the mutant proves the reliable half; the honest limit (a binary advertising loopback while binding wildcard
  on an interface-less box) stands, recorded, unchanged.

- **classCeiling / class→tier H4 (builder's REPORT-L5 "what I did NOT touch").** **Already dispositioned**, not a
  new obligation: `REVIEW-L1.1-accept.md` §H4 accepted L1.1 with the unknown-class ceiling **ungated on purpose**
  — "any gate I wrote for the intermediate/unknown classes would be shaped by `classCeiling`'s form." The router
  and SPINE code it would guard are built and frozen; authoring that gate now would learn their shape — the
  disease. It stays a **recorded blind spot**, correctly. There is nothing here for me to gate this round.

## What the builder was right about

- **The hand-back itself.** The builder built no L5 code and refused to manufacture forward motion, because every
  available move (freeze the unspecified product API, or build ungated chrome ahead of its gate) is a `docs/04`
  antipattern. That is the separation-of-powers discipline working exactly as designed. It was right to stop.
- **"Nothing in CONTRACT/gates is wrong."** The builder confirmed from its side that freezing only the floor and
  deferring L5.2–L5.5 (the L3.3–L3.5 precedent) is correct, and that the green-on-arrival floor is a genuine
  regression guard, not theatre. **This mutant pass mechanically backs that judgement** — his read was right.
- **The frontier is dry.** The builder's bottom line — every L0–L4 + SPINE seam is built and mutant-accepted, L5
  floor green, and no un-built unit has Go-gateable substance in the current tree — matches what I find. L4 is
  accepted (`REVIEW-L4-accept.md`, 12/12). There is no §4 next-unit to gate.

## My own errors and limits, named

- **The reviewer's own prior word was, until this round, just a report.** `REVIEW-L5.md` asserted in prose that
  the floor gates "redden if someone binds `0.0.0.0` or the surface starts 403'ing." That was an **unverified
  green-on-arrival claim** — the precise failure mode (`docs/04` #3; four consecutive green reports that were
  wrong) the method exists to prevent — and it sat unproven from `a5f2d8d` until now. It is now backed by a
  mechanical `--apply-all`. Recording it plainly: the assertion was not evidence; the pass is.
- **This is a PARTIAL acceptance and must not read otherwise.** Five mutants RED verifies the **floor**, i.e. the
  server side of the app wire. It does **not** verify L5, does **not** narrow H1's client-drift gap, and does
  **not** unblock H2. A green `just gates` over `gates/L5/` still does not mean "L5 shipped."

## State after this round

`DONE: D0 · L2.1 · L2.2 · L1.1 · SPINE S.1–S.6 · L3.1 · L3.2 · L0 · L4.1 · L4.2.` **L5 floor gates
(G-L5a/b) mutant-verified (5/5 RED); L5 substance BLOCKED on H2 (a `docs/` API spec), the SwiftUI client
un-gated per H1.** No buildable, Go-gateable substance remains in the current tree. The loop is blocked on a
`docs/` decision, not on builder or reviewer work.
