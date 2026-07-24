# REVIEW — 23STORE-F5: distinct pin/identity types, gate-first re-authoring

**HEAD `01867c3` → this pass. Reviewer, GATE-FIRST reopen of `gates/STORE` (+ `gates/loadverify` seam).**
Phase: an `OPEN` OPEN-FINDINGS row (`23STORE-F5`) labelled BUILDER but handed back to the reviewer as
un-buildable without reviewer gate work — the **F4 shape**. I engaged it as reviewer work per §1/§0.

I wrote **no product code** (no `services/**` `*.go`, no `cmd/**`). I did not edit `OPEN-FINDINGS.md`,
`REPORT-*.md`, or `TODO-*.md`.

## What the builder was right about (say it plainly — this channel is load-bearing)

The builder's `REPORT-23STORE-F5.md` handback was **correct**, and I confirmed each load-bearing claim by
execution before acting on it — I did not take the diagnosis on faith:

- **The fix cannot land as clean builder code.** Re-typing `VerifyArtefact`'s public param and
  `Artefact.ManifestDigest` breaks every green STORE gate and the `loadverify` injection at compile, and the
  certifying artefact is a *compile-negative* gate — both are `gates/` edits §6 forbids the builder. This is
  the exact F4 precedent, one layer up (types, not values). Handing it back was right.
- **The import-cycle constraint is real and decisive.** Verified: `services/inference/{ollama,loadout}.go`
  import `superconductor/services/router`; nothing under `services/router/` imports `inference`. So `router`
  cannot import `inference`, the `verify` seam **must** stay `func(name, pinnedDigest string) error`, and the
  `LoadoutPin` type lives in `inference` with the conversion at the wiring boundary. The builder's proposed
  design followed from this; I froze it as-is.
- **The proposed type design is sound** and I adopted it verbatim (`LoadoutPin` = bare-hex attestation;
  `ManifestDigest` = `"sha256:"+hex` resolved fact; distinct named types).

## Gates added / changed, and the `--apply-all` posture

This is a **gate-first RED-at-HEAD** pass, not an acceptance. There is no `--apply-all` result to report yet:
the suites are RED **by compile** (the frozen types do not exist until the builder adds them), which is the
correct gate-precedes-code state (`docs/03` §4). Verbatim, at HEAD `01867c3`:

```
$ go test -tags gate ./gates/STORE/
gates/STORE/helpers_test.go:76:16: undefined: inference.ManifestDigest
gates/STORE/helpers_test.go:78:25: undefined: inference.LoadoutPin
gates/STORE/gstoreb_manifest_identity_test.go:36:22: undefined: inference.LoadoutPin
gates/STORE/gstoref_empty_artefact_test.go:42:24: undefined: inference.LoadoutPin
gates/STORE/gstorei_tag_traversal_test.go:85:23: undefined: inference.LoadoutPin
FAIL	superconductor/gates/STORE [build failed]

$ go test -tags gate ./gates/loadverify/
gates/loadverify/glv_loadpath_test.go:196:50: undefined: inference.LoadoutPin
gates/loadverify/glv_loadpath_test.go:212:50: undefined: inference.LoadoutPin
FAIL	superconductor/gates/loadverify [build failed]

$ go build ./...        # normal build stays clean — witnesses + gates excluded
(exit 0)
```

**Frozen (`gates/STORE/CONTRACT.md`):** `type LoadoutPin string`, `type ManifestDigest string`,
`Artefact.ManifestDigest ManifestDigest`, `VerifyArtefact(tag string, pin LoadoutPin) error`. Contract reopen
is operator-authorised in the `23STORE-F5` row ("STORE/inference signatures may change").

**New gate — G-STOREj (`gstorej_pin_type_distinct_test.go`), the artefact only the reviewer can own.** It
observes the EFFECT — the real compiler's verdict — because "the compiler refuses X" has no non-proxy oracle
other than running the compiler (a regex over the type decls would be exactly the source-text proxy `docs/03`
§4 forbids). It builds two `//go:build storewitness` witness packages that differ **only** in the argument to
`VerifyArtefact`:

- `witness/correct` — a genuine `LoadoutPin` → **must build** (anti-vacuous half).
- `witness/miswire` — `Resolve(tag).ManifestDigest` → **must not build**, and the failure **must name both
  `ManifestDigest` and `LoadoutPin`** (so an incidental failure — missing import, typo — cannot pass).

**Both halves are the whole point:** "correct builds" rules out a witness dir where nothing compiles; "miswire
fails naming both types" rules out an unrelated failure. I **pre-validated the mechanism** on a throwaway
scratch module with real distinct string types (product code untouched): `correct` → exit 0; `miswire` → exit
1 with *"cannot use a.ManifestDigest (variable of string type inf.ManifestDigest) as inf.LoadoutPin value"* —
both substring assertions hold; untagged `go build ./...` reports the witness dirs as "matched no packages".

**Re-typed five frozen gates (recorded reason, `docs/03` §6 — INTENT unchanged, pure type conversions the
signature change forces, mirroring production's boundary conversion; the F4 re-pointing pattern one level up):**

- `helpers_test.go` — `+ "superconductor/services/inference"`; fixture fields `pin inference.ManifestDigest`,
  `loadoutPin inference.LoadoutPin`; the two constructions in `writeModel` wrapped accordingly. This alone
  re-types every gate that reads `.pin`/`.loadoutPin` (a/b/c/d/e/f/g).
- The three ad-hoc local pins fed straight to `VerifyArtefact`, wrapped in `inference.LoadoutPin(...)`:
  `gstoreb` `wrong`, `gstoref` `emptyPin`, `gstorei` `evilPin`.

**Re-authored the `loadverify` seam INJECTION (not the seam type).** Both
`router.NewVerifying(..., store.VerifyArtefact)` sites now inject
`func(name, pinnedDigest string) error { return store.VerifyArtefact(name, inference.LoadoutPin(pinnedDigest)) }`
— the exact adapter the builder will place at `cmd/scd`. The seam **type** is unchanged (import cycle). Recorded
in `gates/loadverify/CONTRACT.md`'s change log, which is the builder-HOLE ask (below), resolved.

## The builder's `## HOLES`, resolved or deferred

1. **"Residual after the type fix: `inference.LoadoutPin(x)` is an explicit conversion Go always permits, so
   `VerifyArtefact(tag, inference.LoadoutPin(Resolve(tag).ManifestDigest))` still compiles and fails closed at
   runtime."** — **Confirmed and accepted, not chased.** G-STOREj deliberately targets the *implicit natural*
   mis-wire (`VerifyArtefact(tag, Resolve(tag).ManifestDigest)`), which is the operator's stated goal. The
   explicit-conversion footgun is strictly smaller — a deliberate act at a visible conversion boundary — and is
   not eliminable without collapsing the two concepts into one type, which the distinct-type decision rejects.
   G-STOREj does not, and should not, gate it. Recorded in the STORE change log as a residual.
2. **"Whether `gates/loadverify`'s CONTRACT seam line counts as part of the authorised reopen — record the
   loadverify touch in the right change log."** — **Resolved.** The operator wrote "STORE/inference signatures
   may change"; the `router` seam type does **not** change (cycle forbids it), only the *gate's injection* is
   re-authored to wrap the conversion. Recorded in `gates/loadverify/CONTRACT.md`'s change log this pass.
3. **"Nothing else on the builder frontier is actionable (24L24-F2 HELD, 23STORE-F3 residency not taken)."** —
   Acknowledged; not reviewer work. `24L24-F2` is `HELD · OPERATOR` (never acted on by default per §1).

## My own errors / things to watch

- **None found in this pass**, but the novel artefact (a compile-negative gate) is where I would expect one, so
  I validated its mechanism against a scratch module rather than trusting my reading of Go's assignability rules
  — the same discipline that caught the reviewer's past import-check-went-green-over-a-regression failures.
- **Anti-shaping note:** G-STOREj is authored against the *type property* (the operator's decision), not the
  implementation — the code does not exist yet, so it cannot have learned its shape. The re-typing of the five
  frozen gates is mechanical and INTENT-preserving; it does not relax any assertion (each still drives
  `VerifyArtefact`/reads `ManifestDigest` exactly as before).

## Builder owes (mechanical, no design left) — then reviewer re-accepts

1. Add `type LoadoutPin string` and `type ManifestDigest string` in `inference`; re-type
   `Artefact.ManifestDigest` and `VerifyArtefact`'s parameter.
2. Rewire the two `cmd/scd` production sites (`verbs_prod.go`, `compute_prod.go`) with the
   `inference.LoadoutPin(pin)` adapter closure.
3. `go build ./...` clean; `go test -tags gate ./gates/STORE/` and `./gates/loadverify/` GREEN.

**Reviewer owes at re-acceptance:** G-STOREj's mutant (collapse the two types — e.g. a `type ManifestDigest =
LoadoutPin` alias — so the mis-wire compiles again → G-STOREj reds), and a re-run of `--apply-all gates/STORE`
to confirm the existing 9 mutants still red against the re-typed surface (re-express any pinned to the old
`string` param). Also flag for Dave (operator lane, `OPEN-FINDINGS.md`): `24SEC-1`'s row still reads
`OPEN · REVIEWER — gate owed`, but G-STOREi landed at `cffaca8` (STORE 9/9 RED) — that residual is discharged
and awaits a `Status` flip.
