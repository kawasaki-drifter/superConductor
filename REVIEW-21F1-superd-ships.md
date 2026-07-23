# REVIEW — 21-F1 (HIGH, OPEN): "A03 discharges self-heal seams against a binary that does not ship"

HEAD `e648835`. Phase: frontier dry (no builder REPORT since the 21-F3 reviewer pass; last product `*.go`
past `4938a2c` is the already-accepted compute / L1.2-sandbox / verbs-prompt work). No unit is mid-build, so
there is no acceptance and no next-unit gate to write. The one substantive un-actioned `OPEN` row directed at
a gate I own is 21-F1. This review resolves it by routing, adds no gate, and **records why adding one would be
wrong** — so a later pass does not "fix" it with a cheapest-green A03 rework.

## What I executed (my word is not the pass)

- `go build ./...` — clean.
- `go test -tags gate ./gates/...` — 34 packages green; **A03 RED = 12** (the intended ledger), only red.
- `scripts/mutants.sh --verify-coverage` — every gate dir has a recorded mutant.
- `scripts/mutants.sh --apply-all gates/verbs-substance` — **8/8 RED**, incl. my newest `gvsub-e-crossprompt-stamp`
  (21-F3). Re-run from scratch, not remembered.

## 21-F1 — the mechanical observation is right; the conclusion contradicts docs

Confirmed mechanically:

- `scripts/run.sh:15,17` builds **only** `./cmd/scd` (`.run/scd`). It never builds `./cmd/superd`.
- The self-heal seams' sole non-test / non-gate callers are all inside `cmd/superd/main.go`:
  `repair.NewFlightRecorder` (`:104`), `heal.NewLoop` (`:105`), `supervisor.Canary` (`:170`).
- So A03 discharges those three seams (they are **not** among the RED 12) via `cmd/superd`.

**But the conclusion — "a binary that does not ship" — is contradicted by the frozen docs:**

- `docs/01-ARCHITECTURE.md` §5.1 / §166: the recovery supervisor is *"a minimal, near-unbreakable
  statically-linked watchdog under launchd `KeepAlive`."*
- `docs/02-DELIVERABLES.md` L0.1: *"Recovery supervisor — statically linked, launchd `KeepAlive`."*
- `docs/05-REPO.md` §4: *"Four long-lived processes under the supervisor,"* `supervisor` = L0, *"launchd
  `KeepAlive`; health-checks the rest."*
- `cmd/superd/main.go` header names exactly this: *"the launchd-kept watchdog … docs/01 §5.1; docs/05 §4."*

`cmd/superd` **is** a docs-mandated shipping binary. It ships **via launchd**, not via `run.sh`. `run.sh` is
the developer launcher for `cmd/scd`; docs/05 §4's own heading — *"what `just run` actually starts"* — flags
that the production launchd topology is not what the dev script models. The auditor read "run.sh doesn't build
it" as "doesn't ship"; those are different claims, and the docs settle it in favour of *ships*.

## Why A03 must NOT be changed here

A03 asserts a **static** property: an exported symbol has a real (non-test, non-gate) production caller.
`cmd/superd/main.go` is exactly that. Making A03 additionally distrust `superd` — "and this `main` must be
reachable in the deployed artifact" — asks a static ledger to assert a **LIVE deployment-reachability fact** it
cannot observe. That is the reviewer's own documented failure mode (docs/03: *"an import check over a
stringly-typed dependency went green over a regression"* — a static proxy standing in for a runtime effect).
There is also no live instance to gate: the one candidate main turns out to legitimately ship, so a gate for a
hypothetical un-shipped main would be theatre. **A03 discharging the self-heal seams against `superd` is
sound.** No gate change.

**The auditor was right about the fact and wrong about the conclusion.** That channel is load-bearing; the
mechanical observation (`run.sh` builds only `cmd/scd`) is correct and worth keeping in view.

## The real residual (routed back — not gateable here)

There is **no committed launchd `.plist`** anywhere in the repo (only docs/audit/gate text mention KeepAlive),
and `run.sh` models a single `cmd/scd`, not the four-process topology of docs/05 §4. So *today* nothing
actually launches `superd`. That is the honest gap — and it is a **LIVE launcher / L0.1** lane (launchd
`KeepAlive` + the semantic canary of docs/02 L0.1), which is un-gateable deterministically in this harness,
same class as L0.6 thermal and L2.3 SE. It belongs to the builder/operator: either the production launchd
plist + the four-process supervisor topology, or an explicit docs decision that the dev single-binary launcher
is the shipped shape. Not a gate hole; not a `gates/` change.

## Status untouched

I do not edit `OPEN-FINDINGS.md` `Status` (Dave's). 21-F1 stays `OPEN` until the operator rules; this review is
the routing. My recommendation for that ruling: **resolve as "premise contradicted by docs/01 §5.1 — `superd`
is the launchd-shipping supervisor; A03 unchanged"**, with the launchd-plist / four-process residual carried to
the LIVE-lane backlog. The other un-actioned `OPEN` rows: 21-F3 actioned at HEAD; 23-F1 / 23-F4 actioned at
`84adb96`; 23-F2 legitimately deferred to Phase-4 (empty corpus ⇒ honest `ungrounded`, grounding effect not
yet exercisable); 21-F4 is the intended A03-RED ledger state (`NewShell` discharges when a production
recovery-path caller appears), not gate work.
