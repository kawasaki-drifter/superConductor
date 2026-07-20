# REVIEW — `wire` (BUILD-QUEUE Phase 1: the app↔agent transport floor) — ACCEPTANCE

Phase A (§2 of the reviewer prompt): `gates/wire/` was green and `gates/wire/mutants/` was empty
⇒ ACCEPTANCE. The gates were frozen by reviewer pass (against `docs/07`, no implementation) and the
builder built Phase 1 to green (`REPORT-wire.md`, commits `c7698f2`/`2b952de`). This pass reads the
now-existing implementation — legitimately, because the gates are frozen and cannot learn from it —
and writes the mutant pass that makes green *sufficient*.

## What I did

- **Gates added: none.** The four gates (G-WIRE-a…d) are frozen and correct; I did not touch
  `CONTRACT.md` or `g_wire_transport_test.go`. `go test -tags gate ./gates/wire/` → **GREEN** (5.8s),
  re-confirmed.
- **Mutants written: six**, in `gates/wire/mutants/`, one per CONTRACT.md §Mutants entry, each
  against the real `cmd/scd/main.go` and each proven to redden its named gate.
- **`sh scripts/mutants.sh --apply-all gates/wire`** — verbatim final result:

  ```
    g-wire-a-fail-open.sh: RED  (gate TestGWireA_AuthFailsClosed caught it)
    g-wire-a-reject-403.sh: RED  (gate TestGWireA_AuthFailsClosed caught it)
    g-wire-a-status-behind-auth.sh: RED  (gate TestGWireA_AuthFailsClosed caught it)
    g-wire-b-stale-version.sh: RED  (gate TestGWireB_OneWireVersion caught it)
    g-wire-c-wildcard-bind.sh: RED  (gate TestGWireC_LoopbackOnly caught it)
    g-wire-d-roster-not-array.sh: RED  (gate TestGWireD_ReadShapesDecode caught it)
  MUTANT PASS: every recorded mutant made its gate RED.
  ```

  Every gate has ≥1 red mutant. Working tree restored clean afterward (`git diff cmd/scd/main.go
  api/wire/wire.go` empty). **No product code was written or touched.**

### Mutant → gate → the real defect each reproduces

| Mutant | Reddens | Defect |
|---|---|---|
| `g-wire-a-fail-open` | G-WIRE-a | token check short-circuited (`if false && …`) → unauthed read 200. The L1.1 `available == nil` fail-open in a new place. |
| `g-wire-a-reject-403` | G-WIRE-a | reject with 403 not 401 → the v1 "shipped a surface that 403'd" class. |
| `g-wire-a-status-behind-auth` | G-WIRE-a | `/v1/status` moved `withWireVersion`→`product` → liveness carve-out gets a 401. |
| `g-wire-b-stale-version` | G-WIRE-b | `X-Wire-Version` becomes a hardcoded constant → header disagrees with the served manifest. |
| `g-wire-c-wildcard-bind` | G-WIRE-c | bind `0.0.0.0:0` → `docs/05 §4` "never 0.0.0.0" verbatim. |
| `g-wire-d-roster-not-array` | G-WIRE-d | `/v1/roster` drifts array→object `{"rows":[…]}` → chrome can't decode. |

All are injected so the binary **still builds, boots and serves** — a build break reddens every gate
and proves nothing about the specific one (the discipline `gates/L5/mutants/g-l5a-status-403.sh`
records). Each `.sh` verifies its mutation applied **against the code**, not against a comment.

## Two recorded mutant-selection choices (gates untouched; the reviewer owns mutants at acceptance)

1. **`status-behind-auth` targets `TestGWireA`, not G-L5a.** CONTRACT.md §Mutants named G-L5a for
   this defect. But G-L5a lives in `gates/L5` (a different package), and `apply_one` derives the gate
   package from the mutant's own path (`gates/wire`) — a `-run TestGL5a` there matches zero tests and
   `go test` exits 0, reading GREEN/vacuous. That is the very "fixed target runs the wrong package"
   trap the runner's own comment warns about. G-WIRE-a is this unit's gate and asserts the identical
   carve-out (test lines 85–96: `/v1/status` must not be 401/403), so it is the mechanically-sound
   in-unit target. Recorded, not silently swapped.

2. **`g-wire-d-roster-not-array` substitutes for the named "dropped roster field" mutant.** See
   H-wire-1 below — this is the load-bearing finding of this acceptance.

## The builder's HOLES — each resolved or deferred with a reason

- **H-wire-1 (empty roster ⇒ the `dropped roster field` mutant can't bite).** **The builder is
  right, and it is *broader* than it flagged.** In Phase-1 cold state *all three* G-WIRE-d surfaces —
  `/v1/roster` (empty loadout), `/v1/library` (unprovisioned corpus), `/v1/transparency` (empty log)
  — return empty arrays. G-WIRE-d asserts required **keys** only on non-empty rows (test lines
  222–227: an empty array is logged, not asserted), so **no field-drop mutant on any of the three can
  redden G-WIRE-d today** — the required-key branch is unreachable until provisioning seeds data.
  - **Resolution, taking the builder's option (a) — deferred-with-Phase-4, not (b) seed-a-fixture.**
    Option (b) would mean the reviewer injecting fabricated loadout data to make a frozen gate's dead
    branch fire — the reviewer writing fixtures into the exam, and a `docs/`/gate decision besides
    (`H-verbs-a`'s class). Not mine to take.
  - What I gated instead: `g-wire-d-roster-not-array` proves G-WIRE-d's **observable** floor now —
    that the surface genuinely decodes to an array-of-objects (a real, shippable shape-drift the
    chrome couldn't parse). **What remains unproven by mutant: G-WIRE-d's required-key assertion
    itself.** That is explicitly deferred to Phase-4 acceptance, when a seeded roster/library makes
    the key branch reachable and the `dropped roster field` mutant can finally be shown to redden.
    Flagged loudly so a green `gates/wire` is not read as "the read *shapes* are proven" — only the
    transport floor (auth, one-version, loopback, decode-to-array) is fully mutant-backed.

- **H-wire-2 (`.run/token` minted by the daemon, not literally by `run.sh`).** Deferred, builder's
  reading accepted, no gate change. `docs/07 §2` states the *property* — "`just run` mints … writes
  `.run/token`", owner-only, present before a reader can act. The daemon that `just run` spawns
  writing it `0600` **before** `.run/address` satisfies that property and keeps a single writer; §2
  does not mandate the mint live in the shell script. G-WIRE-a/b read `.run/token` and pass, which is
  the property observed. No one-line move required.

- **H-wire-3 (read surfaces are plain handlers, not registry capabilities).** Accepted, no action.
  `docs/07`/`BUILD-QUEUE` do not require the reads to be exercised-tracked; only `/v1/status` is a
  capability and it participates in never-fired→exercised (D0/L5). Making the reads capabilities is
  an acceptance *option*, not a floor the gates assert. Not routed around — routed nowhere, correctly.

- **H-wire-4 (the SwiftUI client is LIVE).** Carried, matches CONTRACT.md §Holes H1: these gates are
  the *server* side of the wire; the client half is accepted **LIVE**, not closable from `gates/`.

## What the builder was right about

- **H-wire-1 is real** — I confirmed it against the code path and found it generalizes to all three
  G-WIRE-d surfaces, not just the roster. The builder correctly declined to route around it and laid
  out the exact two options; I took (a) for the reason it implied (option (b) is an operator decision).
- **`REPORT-wire.md` §"Nothing in GATES/CONTRACT I think is wrong" holds.** The CONTRACT observes the
  right things: required keys as an open set (not closed), empty arrays logged not failed, the off-box
  probe's honest limit. Building `A03 25→24` by *wiring* `store.Open` from a running reader (not by
  deleting a dead export) is the intended discharge (`[[a03-red-is-expected-ledger]]`), and the report
  says so accurately — A03 stays RED by design, not something this unit greens.

## My own errors, named

- **My first two mutant scripts failed to apply** (`g-wire-a-fail-open`, `g-wire-d-roster-not-array`):
  I wrote `perl -e 's{…}{…}'` with literal `{`/`}` braces inside the pattern/replacement, and perl's
  brace-delimited `s{}{}` mis-parses on unbalanced braces ("Unknown regexp modifier", "Substitution
  pattern not terminated"). **The `--apply-all` run caught both** via its "FAILED TO APPLY — a bug in
  the mutant, not the code" path — precisely the mechanism that exists because the reviewer's own
  mutants have been broken before (`docs/04` #3, #5). Fixed by switching those two to `#` delimiters;
  re-ran; all six RED. My word was not the pass — the runner was. Recorded so the record outlives the
  dignity.

## Verdict

**`gates/wire` (BUILD-QUEUE Phase 1) is ACCEPTED — DONE.** Four gates, six recorded mutants, a
mechanical `--apply-all` pass with every mutant red, no product code touched, tree restored clean.
The transport floor holds against the real binary: auth fails closed, one content-derived wire
version, loopback-only bind, reads decode to arrays. **Not sufficient beyond that**, and two limits
are on the record: G-WIRE-d's required-**key** shape is mutant-unproven until Phase 4 seeds data
(H-wire-1, deferred), and the SwiftUI client is LIVE (H-wire-4). A03 stays RED by design.

Next unblocked units (builder's call): **Phase 2** `gates/verbs` (auth floor buildable; full
grounded-SSE conformance blocked on `docs/07` H-verbs-a, an operator decision) and **Phase 5 / Track
B** (the `core/`-only self-heal loop).
