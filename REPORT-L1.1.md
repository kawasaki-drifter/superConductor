# REPORT-L1.1 — the origin-aware router: built, all nine gates green

The reviewer accepted the round-3 hand-back (REVIEW-L1.1.md): it shipped `gates/L1.1/helpers_test.go`
(D1) and froze the `open func(name string) (io.ReadCloser, error)` blob seam into CONTRACT (D2, the
builder's Option A). The gate then compiled and was RED only on the absent `services/router` package
— the correct "not built yet" state. This round implements that package to the frozen CONTRACT.

## What I built

`services/router/router.go` — one file, `package router`, no new dependencies. To the CONTRACT
signatures exactly (nothing added to the exported surface beyond `Session`, which the CONTRACT leaves
to the builder):

- **`Capability` / `Tier` consts** — the closed vocabularies (§2.2, §2.1).
- **`Entry`, `Manifest`** — as frozen. `Manifest.Entries` is the construction surface.
- **`Manifest.Verify()`** — fails on an empty manifest (G1.1b / docs/04 #6), and additionally on any
  entry with a blank Name or blank Digest: the digest is the whole binding of tier→weights (§2.3), so
  a blank one attests nothing. Verifying nothing is not verification.
- **`New`** — fails **closed by refusing to construct** when `available == nil` (docs/04 #13) OR
  `open == nil` (§2.3 — cannot read ⇒ cannot hash ⇒ cannot verify ⇒ refuse), and rejects a manifest
  that does not Verify. The roster is copied in and kept unexported/read-only.
- **`Select`** — capability → **tier eligibility (policy)** → **availability (performance)**, in that
  order (G1.1d). A cold eligible model means refuse; it never substitutes a warm ineligible one.
  Higher `Priority` wins, `Name` breaks ties for determinism.
- **`Serve`** — resolves, then hashes the stream `open(name)` yields and compares to `Entry.Digest`.
  Mismatch ⇒ refuse; match ⇒ `Session`. This is the technical barrier against `ollama cp`.
- **`MayUseTool`** — `T3 && !sandboxed ⇒ false`, else true. No exceptions, no flag, no list (§6).
- **`Session{ Model Entry }`** — my type. Carries the entry whose digest was *confirmed against the
  actual bytes*, so a caller stamps provenance from the model it truly loaded, never from a name.

The roster is read-only in the field: there are **no** `*Router` mutators at all (G1.1g). There are
**no** verification-bypass strings anywhere (G1.1f) — no skip/no-verify/insecure/trust-tag path exists.

## The gates' state — GREEN

`go test -tags gate -v ./gates/L1.1/` — all nine ran and passed:

```
--- PASS: TestG11a_DigestMismatchRefusesToServe   (the swap: refused)
--- PASS: TestG11a2_DigestMatchServes             (the genuine blob: served)
--- PASS: TestG11b_EmptyManifestFailsVerification
--- PASS: TestG11c_NilAvailabilityFailsClosed
--- PASS: TestG11h_NilLoaderFailsClosed
--- PASS: TestG11d_TierPrecedesAvailability
--- PASS: TestG11e_T3NeverReachesANonSandboxedTool
--- PASS: TestG11f_NoVerificationBypass
--- PASS: TestG11g_NoFieldOverrideOfTheRoster
PASS
ok  	superconductor/gates/L1.1	0.171s
```

**Both halves of G1.1a pass** — the swap is refused AND the genuine artefact serves — so `Serve` is
doing real verification, not the vacuous "refuse everything" (or "serve everything") that would
satisfy one half alone. The digest check accepts the honest blob and rejects only the swapped one.

## Exact commands I ran

```
git symbolic-ref --short HEAD                     # main
go test -tags gate ./gates/L1.1/                  # RED (missing pkg) → after build: ok
gofmt -l services/router/router.go                # no output
go vet ./services/router/                         # clean
go build ./...                                    # clean
go test ./services/...                            # guard/knowledge ok; router/agent no test files
go test -tags gate -v ./gates/L1.1/               # 9/9 PASS
```

Note on `just gates` / `./gates/...`: still RED overall, as expected — gates for un-built units
import packages that don't exist. Scoped `./gates/L1.1/` is the signal, and it is green.

## HOLES

- **H4 — the classification→tier-eligibility function is specified NOWHERE, and it is load-bearing.**
  `Select`/`Serve` must decide which tiers may serve at a given classification string, but no docs
  table defines it. The gates pin exactly **two points**: T1 IS eligible for `"unclassified"` (G1.1a
  serves the lone T1 entry) and T3 is NOT eligible for `"top-secret"` (G1.1d). docs/01 §2.1 orders
  trust T1 > T2 > T3 but gives no class→tier map.

  I implemented a **monotone ceiling** (`classCeiling` / `eligible` in router.go): sensitivity
  ordering `unclassified < confidential < secret < top-secret`; each class admits tiers at least as
  trusted as its ceiling — `unclassified→T3`, `confidential→T2`, `secret→T2`, `top-secret→T1`; an
  **unknown classification fails closed to T1-only** (treated as maximally sensitive). This satisfies
  both pinned points and is the safe default. But the **confidential/secret rows and the
  unknown-class rule are my invention** — they are not frozen policy. If the reviewer's mutant pass
  probes a class other than `unclassified`/`top-secret`, it will be testing my guess, not the spec.
  **The reviewer owns the real policy; please pin it in CONTRACT (or docs/01 §2) so it is not learned
  from this implementation's shape.**

- **H5 (minor) — `Session` is unspecified beyond "the builder's".** I made it `Session{ Model Entry }`
  so provenance is stamped from the verified entry. If the SPINE/report layer needs more from a served
  session (an opened handle, an engine tag per §3), that shape is still open and I invented the
  minimum. Not blocking; flagged so a later unit doesn't discover it silently.

- **H6 (observation, not a defect) — `New` calls `Manifest.Verify()` and refuses a bad manifest.**
  The CONTRACT requires `Verify` to fail on empty and requires nil-seam fail-closed, but does not
  explicitly say `New` must verify the manifest. I chose to: building a router over a loadout that
  attests nothing is itself a fail-open. No gate contradicts this, but if the reviewer intends
  `New` to accept an unverified manifest (deferring the check), say so and I'll split it.

## On GATES.md / CONTRACT

- **There is no `gates/L1.1/GATES.md`.** The gate *tests* in `g11_router_test.go` are the definition
  of done for this unit (every other signal — CONTRACT, the tests, docs/02 L1.1 — agrees on the same
  nine behaviours), so I treated the tests as the spec. Flagging only because §1's table names a
  `GATES.md`; for L1.1 it is absent and the tests stand in for it. Not a blocker.
- **No disagreement with the frozen CONTRACT or the gates.** The round-3 seam decision (injected
  `open`) held up cleanly in implementation: the swap is a pure in-memory effect, the router never
  touches a filesystem, and G1.1a observes the effect directly. I have no correction to hand back.

## Not done — by rule

Per prompt §3: green is necessary, not sufficient. Done also needs every gate to have a recorded RED
mutant, `/v1/status` = `exercised`, and the reviewer's mutant pass. `gates/L1.1/mutants/` is empty (a
mutant patches an implementation, so it follows one). I stop here for the reviewer's acceptance pass.
