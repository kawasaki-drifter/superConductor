# REVIEW — 23STORE-F5: ACCEPTANCE, the mutant pass

**HEAD `f9e458d` (builder's fix + REPORT). Reviewer, ACCEPTANCE (§3). The gates were frozen and green,
so reading the implementation now can teach them nothing.**

Phase A: `gates/STORE`'s five F5-re-typed suites and G-STOREj were green and `gates/STORE/mutants/` had
no `gstorej` entry. I discharged the two owes the gate-first REVIEW recorded, and executed both — my word
is not the pass.

I wrote **no product code**. I did not edit `OPEN-FINDINGS.md`, `REPORT-*.md`, or `TODO-*.md`.

## What I did — gates/mutants added, `--apply-all` verbatim

**1. G-STOREj's mutant (the certifying artefact for the F5 gate).** `gstorej-collapse-pin-identity-types.sh`
collapses the distinction the cheapest way a real regression would — `type ManifestDigest string` →
`type ManifestDigest = LoadoutPin` (a type **alias**, not a distinct type). An alias is the same type under
another name, so `a.ManifestDigest` (now a `LoadoutPin`) is assignable straight into
`VerifyArtefact(pin LoadoutPin)` and the natural mis-wire compiles again. This is a plausible ship — a
developer "simplifying" two same-underlying-`string` types into one alias silently re-opens the whole
class of bug F5 closed. I verified by execution (not by reading) that it reds for the right reason:

```
$ sh gates/STORE/mutants/gstorej-collapse-pin-identity-types.sh   # applied
$ go build ./...                                                  # exit 0 — product build STAYS CLEAN
$ (cd gates/STORE && go build -tags storewitness ./witness/miswire) # exit 0 — mis-wire re-opened
$ (cd gates/STORE && go build -tags storewitness ./witness/correct) # exit 0 — anti-vacuous half still builds
$ go test -tags gate ./gates/STORE/ -run TestGStoreJ_PinIdentityTypesDistinct
--- FAIL: TestGStoreJ_PinIdentityTypesDistinct
    ...the 23STORE-F5 mis-wire VerifyArtefact(tag, Resolve(tag).ManifestDigest) COMPILED...
```

The gate reds because `witness/miswire` **now builds** — the EFFECT G-STOREj guards — **not** because the
package fails to compile (`docs/04` #3). Both witnesses building under the mutant is the proof of that: the
mutant deletes the type distinction, nothing adjacent.

**2. Re-expressed two mutants gone stale under the F5 re-typing — caught by executing, not trusting.** The
gate-first REVIEW flagged "re-express any pinned to the old `string` param." There were **two**, and only
one was in the dir that owe named:

- `gates/STORE/mutants/gstoreb-ignore-manifest-pin.sh` — grepped `got != pinnedManifestDigest {`, which the
  F5 rename (`pin LoadoutPin`, compare `got != string(pin)`) no longer matches. **FAILED TO APPLY** on the
  first pass. Re-expressed to target `got != string(pin) {`.
- `gates/loadverify/mutants/glva-verify-refuses-genuine-f4prefix.sh` — same rot, in a dir the owe did **not**
  name. It reintroduces the F4 prefix into the same `hashBytes(raw)` compare; pinned to the old
  `pinnedManifestDigest`. **FAILED TO APPLY.** Re-expressed against `got != string(pin)`.

**`--apply-all`, verbatim, after the fixes:**

```
$ sh scripts/mutants.sh --apply-all gates/STORE
  gstorea-gguf-only-resolver.sh: RED
  gstoreb-ignore-manifest-pin.sh: RED           # re-expressed
  gstorec-skip-blob-content-hash.sh: RED
  gstored-hash-inside-available.sh: RED
  gstoree-available-skips-presence.sh: RED
  gstoref-blobless-manifest-loads.sh: RED
  gstoreg-open-still-gguf-only.sh: RED
  gstoreh-revert-size-guard.sh: RED
  gstorei-revert-traversal-guard.sh: RED
  gstorej-collapse-pin-identity-types.sh: RED   # new
MUTANT PASS: every recorded mutant made its gate RED.          # 10/10

$ sh scripts/mutants.sh --apply-all gates/loadverify
  glva-unwire-step2-serve.sh: RED
  glva-verify-refuses-genuine-f4prefix.sh: RED  # re-expressed
  glvb-per-request-blob-hash-in-available.sh: RED
MUTANT PASS: every recorded mutant made its gate RED.          # 3/3
```

`go test -tags gate ./gates/STORE/ ./gates/loadverify/` GREEN at HEAD; `git status` shows product code
clean (only `gates/**/mutants/` touched). **23STORE-F5 is DONE.**

## The builder's `## HOLES`, resolved or deferred

The builder's `REPORT-23STORE-F5-fix.md` recorded **"None new"** — its pass was the mechanical conformance
the gate-first REVIEW scoped, and the three original holes were already resolved in that REVIEW (explicit-
conversion residual confirmed-and-accepted; `loadverify` touch authorised; nothing else on the builder
frontier actionable). Confirmed: nothing outstanding.

## What the builder was right about (this channel is load-bearing)

- **The mechanical discharge was exact — "no more" than the three scoped items.** The `git diff` is precisely
  the two type decls + re-typed field/param/construction in `ollama_store.go` and the two `cmd/scd` adapter
  closures. No product code drifted beyond the scope, so every frozen gate's INTENT held and only the
  parameter-pinned mutants needed re-expression.
- **The bare-hex comparison was preserved in substance** (`got != string(pin)`, `string(pin)` only for the
  compare — no `"sha256:"+`, no normalise-to-accept-both). The 23STORE-F4 decision survived the re-typing;
  the F4/prefix mutant (`glva`) still reds against it, which is the proof.

## My own errors / things to watch — named

- **The owe under-scoped the re-run, and executing caught it.** The gate-first REVIEW's reviewer-owe said
  "re-run `--apply-all gates/STORE`." Had I run **only** that literal command, the stale `loadverify`
  `glva` mutant would have rotted silently: its suite is green at HEAD, but a mutant that **fails to apply**
  is a gate that is no longer certified — a green-looking hole. I ran `--apply-all` over **both** dirs the
  F5 pass touched (STORE surface *and* the loadverify seam injection) precisely because the F5 change reached
  into `loadverify`'s CONTRACT. This is the recurring reviewer failure — "verified by reading / by the
  scope I was handed" — avoided by executing the superset. Recorded so the next pass does the same after any
  cross-cutting type change.
- **No gate was added or weakened.** G-STOREj and all frozen assertions are untouched; only `mutants/` files
  (the acceptance artefacts, legitimately authored now) were written or re-expressed.

## Flag for Dave (operator lane — I do not edit `OPEN-FINDINGS.md`)

- `24SEC-1`'s row reads `OPEN · REVIEWER — gate owed`, but G-STOREi was mutant-certified at `cffaca8`
  (traversal fails closed, and it still reds here in the 10/10 pass). That residual is **discharged** and
  awaits a `Status` flip — re-stated from the gate-first REVIEW because it is still un-flipped.
- With F5 done, both remaining `gates/STORE`-adjacent OPEN rows (`23STORE-F5`, `24SEC-1`) are discharged and
  await only `Status` flips.
