# REVIEW-r308 — gate `24GUARD-P2` (f)/(g): the guard's loadout pin at `GET /v1/inventory`

**Phase:** C (gate the next unit of work) / continuation of an already-partially-accepted finding.
`OPEN-FINDINGS.md` row `24GUARD-P2` — (a)/(b)/(c)/(d) already accepted (`gates/guard-adapter`, mutant
pass 4/4 RED, LIVE fixtures passing against the real resident `granite3-guardian:8b`). This round gates
(f) (loadout pin observed at `GET /v1/inventory`) and the mechanism-independent half of (g) (plain
degrade when no pin covers the guard). (e) (categories) is left exactly as the finding names it — an open
design disjunction, not gated.

## What I did

1. Read `OPEN-FINDINGS.md`'s full `24GUARD-P2` row, `gates/guard-adapter/CONTRACT.md` (the already-accepted
   `-a`/`-c`/`-b` properties), `cmd/scd/inventory.go` in full, `cmd/scd/verbs_prod.go`'s guard wiring, and
   `services/guard/content_granite.go`/`content.go` to establish the observable effect at
   `GET /v1/inventory` that (f) asks for.
2. Froze a new CONTRACT amendment in `gates/guard-adapter/CONTRACT.md` ("Amendment 2026-10-14 —
   `G-GO-pin-f`") naming the property, what it does not decide (the builder's implementation choice of how
   `verbs_prod.go` resolves `s.guardModel` from the loadout), and the residual ((e), not gated).
3. Wrote `gates/guard-adapter/g_guard_adapter_loadout_pin_test.go` — `TestGGOPinF_...` (RED) and
   `TestGGOPinG_...` (GREEN, regression floor) — and ran both, repeatedly, against the real `scd` binary.
4. **Caught and corrected my own vacuous gate before freezing anything** (detailed below) — the first draft
   of `TestGGOPinF` passed at HEAD with no fix, which is the thing this project's own method exists to
   prevent reaching a commit.
5. Ran the standing integrity checks: `go build ./...` clean, `citations.sh --check` violations=0,
   `lineage.sh --check` violations=0, `TestG09` passes, and `./gates/guard-adapter/...` scoped run showing
   the existing `-a`/`-c` gates still green and the new `-pin-f`/`-pin-g` gates in their correct states.
6. Committed `gates/guard-adapter/CONTRACT.md`, the new test file, and this REVIEW file only.

## The property frozen (G-GO-pin-f)

When `SC_LOADOUT` names a manifest containing a `guard`-capability entry, and no `SC_GUARD_MODEL`
override is set (the realistic zero-config deployment — author a loadout, boot), the appliance's
resident guard tag must become the loadout entry's own served tag, so `GET /v1/inventory` shows exactly
ONE guard row for that tag: `pinned_by: "loadout"`, the entry's own `origin`/`license`, and a
loadout-sourced `digest`/`digest_source` — never a second, unpinned row for the hardcoded default
(`llama-guard3:1b`) that nothing in the loadout named.

G-GO-pin-g (gated alongside, same fixture infrastructure) is the control: a loadout with NO guard entry
must never be reported `pinned_by: "loadout"`, and must never read `state: "verified"` (which would claim
an attestation against a pin that does not exist). This one is a **regression floor, not a red finding** —
it already passes at HEAD, because `inventory.go`'s existing fallback block already gets the cold case
right (`pinned_by: "none"`, `state: "held by engine"` — an honest, already-correct degrade). It is pinned
here so a future (f) fix cannot regress it while adding the pinned-case wiring.

(e) categories: left exactly as `OPEN-FINDINGS.md` names it, an open design disjunction with no ratified
mechanism (either an empty category slot, or further per-risk calls against a closed vocabulary — measured
1/10 catch rate for the single risk tried). Gating either shape now would freeze a choice `docs/00`'s own
staged successor row has not made. Not gated, per this project's explicit rule against inventing a gate for
an undesigned property.

## My own error, named, and how it was caught

My first draft of `TestGGOPinF` explicitly set `SC_GUARD_MODEL` to literally the same string as the
fixture loadout's own `guard` entry's `ollama_tag`, reasoning (from static reading alone) that
`verbs_prod.go` "never reads the loadout at all, so the fallback block fires and serves `PinnedBy: none`."
**That gate PASSED at HEAD on the first run, with no fix present.** The reason: `inventory.go`'s generic
loop over `served.Entries` already builds a fully-pinned row for ANY capability in the manifest, including
`guard` — that loop is not role-specific and predates this session (`da9895e7e`). It marks that tag
`listed[]`, which is why the fallback block never fired for THAT tag. My gate was accidentally testing a
case the appliance never breaks (an operator who hand-duplicates the loadout's tag into an env var), not
the gap the finding actually names.

I caught this by treating the unexpected green as a signal rather than a convenience (`PROMPT-REVIEW.md`
§0: "Expect to be wrong. Say so when you are."), instrumented the test with a debug dump of the full
`doc.Models` slice and the server's boot log, and traced it to two separate facts I had not checked
closely enough on the first pass:

1. `inventory.go`'s generic loop is unconditional over the manifest and was never the gap — the gap is
   one level up, in `s.guardModel`'s resolution.
2. My debug run also surfaced a SECOND bug in my own harness: `gates/roster` and `gates/posture`'s
   `buildScd` helper (which I copied as precedent) builds with `-tags gate`, which compiles OUT
   `cmd/scd/verbs_prod.go` (guarded `//go:build !gate`) and substitutes `verbs_gate.go`'s fixture-injection
   composition — a composition that never reads `SC_LOADOUT` into `s.guardModel` at all. A gate built
   `-tags gate` cannot exercise OR falsify this property either way; it was silently testing nothing. I
   rebuilt `ggoPinBuildScd` with no `gate` tag so the real `verbs_prod.go` composition runs.

After both fixes, rerunning showed the real, live-measured defect: on this dev box, which has a genuine
resident `llama-guard3:1b` under real Ollama, `/v1/inventory` serves TWO guard rows — the loadout's entry
(pinned, unused) and `llama-guard3:1b` (the tag actually in use, `pinned_by: "none"`, confirmed digest
`494147e0…`). That is the measured drift, not a hypothetical one.

I also wrote `TestGGOPinG`'s first draft wrong in the same sitting: it asserted `state` must not be
`"held by engine"`, which is backwards — `invHeld` IS the correct, already-honest state for an unpinned
resident model (per `inventory.go`'s own doc comment), and only `"verified"` would be the false claim.
Caught the same way, by reading the actual failure message rather than assuming my own assertion was
right, and fixed before freezing.

## RED verification (verbatim, trimmed to the two new tests)

```
=== RUN   TestGGOPinF_LoadoutGuardEntryIsServedPinnedAtInventory
    g_guard_adapter_loadout_pin_test.go:236: G-GO-pin-f: observed the drift directly — the hardcoded
    default tag "llama-guard3:1b" is served pinned_by "none" alongside (or instead of) the loadout's own
    guard entry: {Role:guard Name:llama-guard3:1b Origin: License: Digest:494147e06bf99e10d... DigestSource:engine PinnedBy:none State:held by engine}
    g_guard_adapter_loadout_pin_test.go:277: G-GO-pin-f FAILED (24GUARD-P2 (f)): a SECOND guard row exists
    for tag "llama-guard3:1b" with pinned_by "none" — the resident guard and the loadout's pinned entry
    have drifted apart; only one guard should be resident, and it must be the pinned one. All
    guard-related models: [{Role:reason Name:sentinel-reason-model:pin-gate-fixture ...}
    {Role:guard Name:granite3-guardian:8b-pin-gate-fixture ... PinnedBy:loadout State:not confirmed}
    {Role:guard Name:llama-guard3:1b ... DigestSource:engine PinnedBy:none State:held by engine}
    {Role:entail Name:lexical veto ... PinnedBy:built in State:active}]
--- FAIL: TestGGOPinF_LoadoutGuardEntryIsServedPinnedAtInventory (1.78s)
=== RUN   TestGGOPinG_NoGuardEntryIsServedPlainlyNotPinned
--- PASS: TestGGOPinG_NoGuardEntryIsServedPlainlyNotPinned (1.71s)
```

Full scoped run (`gates/guard-adapter`, nothing else touched) — existing `-a`/`-c` gates unaffected:

```
--- PASS: TestGGOAdapterA_GraniteVerdictIsAClosedTokenPair (and all 9 subtests)
--- PASS: TestGGOAdapterC_UnregisteredTagFailsClosedNotSilently (and all 3 subtests)
--- FAIL: TestGGOPinF_LoadoutGuardEntryIsServedPinnedAtInventory   (expected RED)
--- PASS: TestGGOPinG_NoGuardEntryIsServedPlainlyNotPinned          (expected GREEN, floor)
FAIL	superconductor/gates/guard-adapter   3.663s
```

The package-level `FAIL` is the correct gate-first state: one new property is red because no fix exists
yet, the other (already-satisfied) property and every previously-accepted gate are green.

## Standing integrity checks

```
CGO_ENABLED=1 go build ./...                                              → clean
sh scripts/citations.sh --check                                           → violations=0
sh scripts/lineage.sh --check                                             → violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/        → ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/guard-adapter/...      → FAIL (one expected RED; see above)
```

## HOLES / builder report

No open `REPORT-*.md` exists against this unit — the fix does not exist yet, so there is nothing to
reconcile. No builder HOLES to resolve this round.

## Where the builder/prover were right

Not applicable this round — no builder or prover pass preceded this one on `24GUARD-P2` (f)/(g)
specifically. The prior accepted work on (a)/(b)/(c)/(d) stands unchanged; this round neither touches nor
relies on reopening it.

## Scope discipline

Touched only `gates/guard-adapter/CONTRACT.md`, `gates/guard-adapter/g_guard_adapter_loadout_pin_test.go`,
and this `REVIEW-r308-...md`. Did not edit `cmd/scd/inventory.go`, `cmd/scd/verbs_prod.go`,
`services/guard/*`, `OPEN-FINDINGS.md`, `TODO-*.md`, or any `ops/conductor/DECISIONS-*.md` / DIGEST file.
The pre-existing staged/unstaged changes to `TODO-24SERVE-P2-builder.md` and
`ops/conductor/DIGEST-2026101{3,4}.md` present at session start belong to a different lane's work and were
left untouched.
