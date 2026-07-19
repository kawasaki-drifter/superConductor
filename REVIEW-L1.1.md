# REVIEW-L1.1 — the gate the builder handed back: both defects were real; fixed at the gate

**The builder was right, on both counts, and stopped instead of routing around them — the eighth time that
channel has paid.** REPORT-L1.1 built nothing and handed L1.1 back with two defects, both in `gates/`, which is
reviewer territory (`docs/03` §2/§3). I verified each against the files, fixed both, and mechanically
confirmed the fix. This is gate-authoring (§4), not acceptance: `services/router` does not exist, so nothing
is frozen and no gate could learn an implementation's shape by my touching it now. That is exactly why the fix
is legitimate here and would not have been after the build.

## What the builder was right about

- **D1 — `gates/L1.1/helpers_test.go` was absent; the gate could not compile.** Confirmed: `find gates/L1.1`
  returned only `CONTRACT.md` and `g11_router_test.go`; the test calls nine identifiers
  (`manifestWith`, `sha256Of`, `blobFixture`, `swapBlobFor`, `alwaysAvailable`, `validManifest`, `routerFor`,
  `scanPkg`, `join`) defined nowhere in the repo (`grep -rln` across `gates/` → only the gate file itself).
  This is `docs/04` #3 from the other desk — the gate referenced names pointing at nothing, inside the unit
  built to catch names pointing at nothing. **No implementation could have made it green.**
- **D2 — `Serve`'s name→blob seam was specified nowhere.** Confirmed: the frozen `New`/`Serve` signatures
  carried `available func(name string) bool` (a bool) and no way to answer *"what bytes will load for this
  name?"* — the only question G1.1a ("THE MOST IMPORTANT GATE") turns on. `docs/01` §2.3 mandates the EFFECT
  ("hash-verify the model blob at load … mismatch ⇒ fail closed") but is silent on the seam, so this was a
  genuine hole, not a builder misreading. Authoring the missing helper would have forced me to invent the
  convention and then shape `swapBlobFor` to match it — `docs/03` §2's disease, at the worst possible gate.

He also correctly refused to author the manifest/blob helpers himself: they define the gate's ground truth
(*what a valid manifest is; how a swap physically manifests*), which is the exam. Authoring them is mine.

## What I did

**All changes are under `gates/`. No product code was written. (I did use a throwaway stub to compile-check —
see Verification — and deleted it; `services/` is absent and `git status` is clean of it.)**

1. **`gates/L1.1/helpers_test.go` (new).** Defines all nine identifiers, `//go:build gate`, `package l11`,
   authored against the frozen CONTRACT with no implementation to read. `scanPkg`/`join`/`repoRoot`/
   `stripComments`/`itoa` lifted verbatim from `gates/L2.1/helpers_test.go`. The manifest/blob fixtures are
   fresh. `blobFixture("genuine")` and `blobFixture("swapped")` return deterministic, *distinct* bytes — that
   distinction is the whole of G1.1a.
2. **The blob seam — froze the builder's Option A in `CONTRACT.md`.** `New` gains
   `open func(name string) (io.ReadCloser, error)`: the injected name→bytes source. `Serve` hashes the stream
   `open` returns and compares to `Entry.Digest`. I chose an **injected loader** over a filesystem
   path-convention (B) or folding bytes into `available` (C) on the merits, not by deference:
   - it matches how `available` is *already* injected — one idiom, not two;
   - it keeps the router filesystem-free and unit-testable, so the gate observes a pure effect (`open` returns
     swapped bytes → `Serve` refuses) with no OS convention a green could hide behind;
   - the swap becomes expressible in-memory: `store.put(name, swapped)`. In the gate, `swapBlobFor` is now a
     per-test `blobStore` (no package globals) whose `open` is handed to `New`.
3. **Manifest construction surface (the builder's H3).** Froze `Manifest{ Entries []Entry }` — the input a
   gate/provisioning builds. Noted in CONTRACT that this is NOT a G1.1g violation: G1.1g forbids `*Router`
   mutators, not reading the signed manifest you were provisioned with.
4. **Both halves, always — added two gates I own.** The seam introduced a new nil-able injection point and
   the most important gate had only its negative half:
   - **G1.1a(+) `TestG11a2_DigestMatchServes`** — a blob that MATCHES its digest must SERVE. Without it,
     G1.1a is satisfied vacuously by a `Serve` that refuses *everything*; the verifier that never verifies is
     indistinguishable from the one that always refuses. This is the reviewer's own recurring failure
     (`docs/03` "Both halves, always"), pre-empted.
   - **G1.1h `TestG11h_NilLoaderFailsClosed`** — `open == nil` must fail closed, the exact mirror of G1.1c for
     `available == nil`. A permissive nil-loader default would be `docs/04` #13 reborn at the artefact check.
   Every existing assertion in G1.1a–g is preserved unchanged; I only threaded the new `open` argument through
   the five `New` call sites. **The builder is invited to challenge G1.1a(+)/G1.1h if it reads them as
   reviewer over-reach — that channel stays open.**

## Verification (my word is not the pass)

- `go test -tags gate ./gates/L1.1/` → `[setup failed]` on the missing `services/router` package **only** —
  the nine-undefined-identifiers failure is gone. That is the correct "not built yet" red.
- **Compile-proof against the frozen signatures:** wrote a trivial panic-body stub of `services/router`
  matching the CONTRACT, then `go vet -tags gate ./gates/L1.1/` → **exit 0** (gate + helpers compile) and
  `go test` **ran** the tests (they panicked inside the stub's `New`, i.e. reached real code — not a build
  error). **Deleted the stub**; `ls services/router` → ABSENT, `git status` clean of `services/`.
- `gofmt -l` on both gate files → no output.

## HOLES — resolved

- **H1 (D1)** — RESOLVED. `helpers_test.go` shipped; gate compiles.
- **H2 (D2)** — RESOLVED. Seam frozen as injected `open` (Option A) in `CONTRACT.md`, with a change-log entry
  and the argument above. `Serve`'s hash-and-refuse is now a real effect observation.
- **H3** — RESOLVED. `Manifest.Entries` frozen as the construction surface. `Session`'s shape remains the
  builder's (product type); the gate never inspects it.

## My own errors, named

The absent helper and the unspecified seam are **mine** — the L1.1 gate was authored (round 7) as CONTRACT +
test with neither the helper file nor the seam it depends on. `g11_router_test.go` referenced nine identifiers
and a name→bytes convention that existed in no committed file. That is the same class of defect (`docs/04` #3,
a name pointing at nothing) this very unit exists to catch, shipped by the reviewer inside the gate meant to
catch it. The builder caught it because it tried to build against it; I did not, when I wrote it. Recorded so
the next round remembers to compile-check every new gate against a throwaway stub before calling it authored.

## State for the builder

L1.1 is now buildable: helper present, seam frozen, gate compiles against the CONTRACT signatures and is RED
only because `services/router` does not exist yet. Next builder action is to implement `services/router` to
the frozen CONTRACT and turn G1.1a–h green. Acceptance (my mutant pass) follows once every gate is green.
