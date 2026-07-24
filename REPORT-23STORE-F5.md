# REPORT — 23STORE-F5: distinct pin/identity types — BLOCKED on reviewer gate-first re-authoring

**HEAD `cffaca8`.** Builder pass. `23STORE-F5` is `OPEN · BUILDER lane` (operator-approved 2026-07-24,
bundled with `23STORE-F3`; F3's two-tier wiring already landed and was accepted at `gates/loadverify`
`3ee4aca`, so the residual bundled work is F5's type fix). **Engaged by execution — traced the full call
graph and blast radius — and the fix cannot be landed as clean builder code: it is a change to the *frozen*
`gates/STORE` (and `gates/loadverify` seam) surface that breaks every currently-green, accepted gate at
compile, and the certifying artefact (a *compile-negative* gate) is one the operator explicitly assigned to
the reviewer.** This is the `23STORE-F4` shape — a BUILDER-labelled row blocked on reviewer gate-first
re-authoring — and I hand it back with a precise diagnosis and a concrete proposed type design, exactly as F4
was handed back (and was RIGHT).

**I did not edit any `*.go`, any `gates/` file, or `OPEN-FINDINGS.md`.**

## The finding, confirmed by execution

`services/inference/ollama_store.go`:

- `Resolve(tag) (Artefact, error)` returns `Artefact.ManifestDigest string = "sha256:" + hashBytes(raw)`
  (prefixed — `:135`).
- `VerifyArtefact(tag, pinnedManifestDigest string) error` compares **bare hex** `hashBytes(raw)` against its
  argument (`:154`, the frozen 23STORE-F4 seam decision: bare-hex-to-bare-hex, never normalise).

So the natural wiring `store.VerifyArtefact(tag, store.Resolve(tag).ManifestDigest)` feeds a `"sha256:"`-prefixed
string where bare hex is required → **fails closed on every real artefact** (two identical-looking hex strings,
one prefixed, reported unequal — the 23STORE-F4 symptom, reintroduced one call apart). Both are plain `string`
today, so the compiler cannot catch it. F5's operator decision: **distinct types**, so the compiler refuses the
mis-wire rather than a gate catching it at runtime.

## Why this cannot land as clean builder code — the blast radius

Making the mis-wire uncompilable requires `VerifyArtefact`'s argument and `Artefact.ManifestDigest` to be
**distinct named types**, not `string`. That is a **public signature change** on the frozen `gates/STORE`
surface (`CONTRACT.md:66`, `VerifyArtefact(tag, pinnedManifestDigest string) error`). Every consumer of those
signatures breaks at compile the instant the types change:

**`gates/STORE` (frozen, accepted, GREEN — `--apply-all` 9/9 RED at `cffaca8`):**
- `helpers_test.go` — fixture fields `pin string` / `loadoutPin string` are passed by value; a named param
  type won't accept a `string` struct field without the field itself being re-typed.
- `gstorea` — `art.ManifestDigest != mlx.pin` (typed vs `string`).
- `gstoreb, gstorec, gstored, gstoree, gstoref, gstorei` — all call `VerifyArtefact(x.tag, x.loadoutPin)`.

**`gates/loadverify` (frozen, accepted, GREEN):**
- `glv_loadpath_test.go:192,205` — `router.NewVerifying(loadout, store.Available, store.Open,
  store.VerifyArtefact)` injects the method value into the `verify func(name, pinnedDigest string) error`
  seam. Re-typing `VerifyArtefact`'s second parameter makes `store.VerifyArtefact` no longer assignable to the
  string-typed seam → compile break.

Re-typing those fixtures and re-authoring the seam-injection are **edits to `gates/`**, which §3 forbids the
builder from making ("gates/ decides done. You do not write it"). And the *load-bearing* F5 assurance — **"a
`Resolve` identity passed where a pin is wanted must not compile"** — is a **compile-negative gate**, a gate
that asserts a compilation *fails*. That is a novel gate artefact, and the operator's decision names its owner
explicitly: *"**Reviewer authors the gate against the new types**."*

I cannot introduce the types without either (a) breaking two accepted green gate suites at compile with no gate
certifying the replacement, or (b) writing/editing gate code I am forbidden to write. Both are wrong. The F4
precedent is exact: *"HIGH, labelled BUILDER but blocked on reviewer gate re-authoring — the builder handed it
back with a precise diagnosis … and was RIGHT."* There, the reviewer re-pointed the `helpers_test.go` fixtures
**first**, then the builder did the tiny impl change. F5 is the same shape, one layer up (types, not values).

## A decisive constraint the reviewer needs: `inference` imports `router`

`services/inference/ollama.go` imports `superconductor/services/router`. So **`router` cannot import
`inference`** (import cycle). Therefore the "clean" end-to-end design — typing the router `verify` seam and
`Entry.Digest` as `inference.LoadoutPin` — is **impossible**. The seam must stay `func(name, pinnedDigest
string) error`; the type distinction lives inside `inference`, and the `LoadoutPin` conversion happens at the
`cmd/scd` wiring boundary (the only place that imports both `inference` and `router`, and the place where
`Entry.Digest` is genuinely known to be a loadout pin).

## Proposed type design — for the reviewer to freeze and gate against (NOT authored here)

In package `inference`:

```go
// LoadoutPin is the operator's attestation of an artefact's identity: the bare lowercase-hex sha256 of
// the manifest file, exactly as provision-loadout.sh emits (hexdigest()) and router.Serve compares
// (Entry.Digest). It is the ONLY thing VerifyArtefact checks the on-disk artefact against.
type LoadoutPin string

// ManifestDigest is the identity Resolve COMPUTES from the on-disk manifest bytes: "sha256:"+hex, Ollama's
// native prefixed form. A resolved fact, NOT an attestation. Passing it where a LoadoutPin is wanted is
// 23STORE-F4/F5 — and, with these types, a compile error.
type ManifestDigest string
```

- `Artefact.ManifestDigest ManifestDigest`  *(was `string`)*
- `VerifyArtefact(tag string, pin LoadoutPin) error`  *(was `pinnedManifestDigest string`)*

Then `Resolve(tag).ManifestDigest` is a `ManifestDigest` and `VerifyArtefact` wants a `LoadoutPin` — the
implicit mis-wire is a compile error. The two string **formats stay distinct** (prefixed vs bare); do **not**
unify them and do **not** normalise-to-accept-both (the frozen 23STORE-F4 decision). Keeping the formats
different is honest: they are different facts from different producers, which is exactly why they deserve
different types.

**Seam / boundary (given the import direction above):** keep `router`'s `verify func(name, pinnedDigest
string) error` seam as-is. At the `cmd/scd` boundary (`verbs_prod.go:58`, `compute_prod.go:53`) and in the
re-authored `gates/loadverify` gate, wrap the injection:
`func(name, pin string) error { return store.VerifyArtefact(name, inference.LoadoutPin(pin)) }`. The
`LoadoutPin(pin)` conversion sits where `Entry.Digest` is known to be a loadout pin — the right boundary.

**Fixture re-pointing (`gates/STORE/helpers_test.go`, reviewer's edit):** `loadoutPin` → `inference.LoadoutPin`;
`pin` → `inference.ManifestDigest` (read by `gstorea` against `art.ManifestDigest`).

**The new gate the operator asked for (reviewer authors):** (1) a positive path — a pin produced by
`provision-loadout.sh` (bare hex) verifies; and (2) the compile-negative — `VerifyArtefact(tag,
Resolve(tag).ManifestDigest)` must **not** compile (e.g. a `// +build ignore` witness file the gate `go vet`/
`go build`s and asserts fails, or an equivalent the reviewer prefers). This is the artefact only the reviewer
can own.

## What I owe once the reviewer has re-authored gate-first (next builder pass)

Purely mechanical, no design left:
1. Add the two types in `inference`; re-type `Artefact.ManifestDigest` and `VerifyArtefact`'s parameter.
2. Rewire the two `cmd/scd` production sites with the `inference.LoadoutPin(pin)` adapter closure.
3. `go build ./...` clean; `go test -tags gate ./gates/STORE/` and `./gates/loadverify/` GREEN; STORE
   `--apply-all` still RED (reviewer re-expresses any mutant pinned to the old string param).

## HOLES

- **Residual after the type fix (record, do not chase):** `inference.LoadoutPin(x)` is an *explicit* conversion
  Go always permits, so `VerifyArtefact(tag, inference.LoadoutPin(Resolve(tag).ManifestDigest))` still
  compiles and still fails closed at runtime (prefixed string as a bare-hex pin). F5 targets the *implicit*
  natural mis-wire, and that becomes uncompilable — which is the operator's stated goal ("the compiler refuses
  `VerifyArtefact(tag, Resolve(tag).ManifestDigest)`"). The explicit-conversion footgun is strictly smaller and
  is the deliberate-act boundary; not eliminable without collapsing the two concepts into one type, which the
  distinct-type decision rejects.
- **Whether `gates/loadverify`'s CONTRACT seam line (`CONTRACT.md:83`, `:96` "Watch 23STORE-F5") counts as part
  of the authorised reopen.** The operator wrote "STORE/inference signatures may change." The `router` seam
  itself does not change type (import cycle forbids it), but the loadverify *gate* must be re-authored to wrap
  the conversion. Flagging so the reviewer records the loadverify touch in the right CONTRACT change log.
- **Nothing else on the builder frontier is actionable.** `24L24-F2` is `HELD · OPERATOR`; `23STORE-F3`'s
  residency is explicitly NOT taken (revival condition unfired); all other `OPEN` rows are `CLOSED`,
  `REVIEWER`, or `OPERATOR` lane. After F5 is unblocked and built, the builder frontier is DRY.

## Recommendation

Reviewer: reopen `gates/STORE` (and note the `gates/loadverify` seam-wrap) gate-first — freeze the typed
signatures above in `CONTRACT.md`, re-point `helpers_test.go` fixtures to the new types, re-author the
`loadverify` injection to wrap the `LoadoutPin` conversion, and author the positive + compile-negative gate.
Commit RED/uncompiled. Then the builder greens it in one mechanical pass.
