# AUDIT FINDINGS — 2026-07-24 (out-of-loop)

**Auditor:** out-of-loop, scheduled backstop (`docs/06-AUDIT.md`).
**Audited HEAD:** `75dd91b`. **Last audited sha:** `3274ab8` (2026-07-23 META pass).
**Toolchain:** no Go in this environment and network egress blocked (go.dev 403, no apt `golang-go`).
Verdicts are **READ, not RUN** — same constraint noted in prior runs. Gate logic and wiring were traced by
reading; no `go test`/`go vet` was executed.

## Progress gate — PASSED (there is new accepted work)

Commits since `3274ab8` include a newly-accepted, now-frozen unit: **STORE / `services/inference` artefact
resolver (23STORE-F1)** — `315c9ba` ("unit DONE"), re-certified `7bb36ae`; `gates/STORE/` (G-STOREa..g,
7/7 mutant-RED) is frozen. Audit scope is that unit ONLY. Enforcement scope (checklist 5) is satisfied for
STORE: `just mutants` walks every `g*_*.go` dir tree-wide since `ca2e0d5`, and `gates/STORE/mutants/` carries
all seven recorded mutants.

Two findings. Neither re-raises the already-tracked-OPEN `23STORE-F1` wiring hole verbatim; both are defects no
in-loop actor surfaced.

---

## Finding 1 — MEDIUM — G-STOREc's "every named blob" is really "every named LAYER blob": the config blob is never exercised

**Checklist item 3 (mutant sufficiency) — the adversarial mutation no in-loop actor performed.**

**Where.**
- `gates/STORE/gstorec_every_blob_test.go:28-29` corrupts `mlx.layerDigests[len/2]`; `:45` corrupts
  `gguf.layerDigests[0]`. `layerDigests` is populated in `gates/STORE/helpers_test.go:104-108` from the
  manifest's **`layers[]` only** — the config blob's digest is never added to it.
- `gates/STORE/helpers_test.go` — `corruptBlob` (`:151`) and `removeBlob` (`:159`) are only ever called with
  entries from `layerDigests`. No gate (a/c/d/e) ever corrupts or removes the **config** blob.
- Production disagrees: `services/inference/ollama_store.go:111-113` — `loadManifest` prepends
  `m.Config.Digest` to the blob set, so the config blob **is** part of the production Merkle set that
  `VerifyArtefact` (`:151-155`) content-checks and `Available` (`:230-234`) presence-checks.

**Effect vs proxy.** G-STOREc's header calls itself "the load-bearing gate" and claims "EVERY named blob is in
the check (Merkle completeness)." The effect it actually observes is "every named **layer** blob is in the
check." The config blob — a real content-addressed blob under the manifest Merkle root, per §2.3 and the
`Artefact.Blobs` godoc ("its config blob **and** EVERY layers[] entry", `ollama_store.go:75-77`) — is scenery
in every fixture: always written (`helpers_test.go:102`), never a subject.

**The adversarial mutation (would stay 7/7 GREEN).** In `loadManifest`, drop the config from the set:
`if false && m.Config.Digest != "" {` (`ollama_store.go:111`); or, in any later refactor, `continue` past the
config entry in `verifyBlob`'s caller. Result: `VerifyArtefact` no longer content-checks the config, `Available`
no longer presence-checks it, `Resolve` omits it from `Blobs` — and **every STORE gate stays green**: genuine
artefacts still verify (both-half holds), and every negative case (G-STOREc corrupt, G-STOREd corrupt,
G-STOREe missing) targets a *layer*, so none bite. A tampered config blob (engine/params/template) would then
serve unverified — `docs/04` #7 for the config blob, the exact defect-class G-STOREc exists to kill, with a
one-blob hole.

**Why the in-loop pass missed it.** The recorded mutant `gstorec-skip-blob-content-hash.sh` neuters
`verifyBlob`'s `got != digest` **globally**, so it reds via the *layer* corruption the gate already does — which
masks that the gate never independently exercises the config blob. Reviewer and fixture-author shared one
assumption: "blob" == "layer." A mutant its author chose cannot expose the author's own blind spot (`docs/06`
§0). Corrupting a *layer* proves the loop runs; it does not prove the config blob is *in* the loop.

**Recommended reopen.** Add a both-half assertion that corrupts the **config** blob (and one to G-STOREe that
removes it) and asserts `VerifyArtefact`/`Available` fail — or assert `Resolve(...).Blobs` contains the config
digest. Then completeness is observed over the full named set, not just `layers[]`. Reopen belongs in
`gates/STORE/CONTRACT.md` change log per `docs/06` §3.

---

## Finding 2 — MEDIUM — the accepted+frozen STORE unit ships production comments that assert a live anti-corruption guarantee which is dead-wired

**Checklist item 4 (dead wiring) + "assume the reports are marketing," applied to the code comments in a DONE unit.**

**The dead wiring (already tracked — stated for the record, NOT the finding).** `VerifyArtefact`
(`ollama_store.go:143`) and `Resolve` (`:127`) have **zero production callers**; their only callers are gate
tests (`gates/STORE/*`) and the builder's `services/inference/ollama_store_test.go`. Production wires
`router.New(manifest, store.Available, store.Open)` (`cmd/scd/compute_prod.go:50`, `cmd/scd/verbs_prod.go:54`)
— `VerifyArtefact` is passed nowhere. `Router.Serve` (`services/router/router.go:274-283`) hashes the stream
`open()` yields, and `open == store.Open`, which returns the **manifest bytes** (`ollama_store.go:253-259`), so
Serve is the anti-**swap** check over the manifest digest — it never hashes blob **content**. This is honestly
recorded as OPEN in `OPEN-FINDINGS.md` (23STORE-F1 body: "`VerifyArtefact` has no production caller") and in
`REPORT-STORE-F2.md` HOLE 1. **I am not re-raising it** — it is legitimately routed back.

**The finding: the shipping comments contradict those honest HOLES.** While the HOLES say the guarantee is
absent, the production source *asserts it is present* — and the unit was accepted DONE and its gates frozen with
these assertions in place:
- `ollama_store.go:4-5` (package doc): *"Nothing here re-verifies a blob: router.Serve already did (§2.3) and
  refused otherwise."* — **False.** Serve hashes the manifest bytes, not a blob; no blob-content re-verification
  happens anywhere in production.
- `ollama_store.go:249-252` (`Open` godoc): a blob "tampered without touching the manifest … *is caught by
  VerifyArtefact's load-time Merkle pass*." — **False as a live guarantee.** `VerifyArtefact` is never called,
  so `docs/04` #7 (tampered weights under a matching manifest) is caught by **nothing** in production today.
- Supporting/stale: `cmd/scd/compute_prod.go:44-45` and `cmd/scd/verbs_prod.go:47-48`: *"Open yields a tag's
  model-layer blob (the bytes Serve hashes)."* — stale post-F2 (`2cd0817`): `Open` now yields the **manifest**
  bytes, not a model-layer blob.

**Why this matters / why in-loop missed it.** The reviewer's HOLES ledger is honest; the reviewer's *code
comments* are marketing, and the acceptance pass certified the FUNCTIONS (G-STOREa..g), never read the shipping
narrative against reality. A reader — or the next builder picking up 23STORE-F1 step (2)/(3) — is told by the
production source that corruption is already caught, which will suppress exactly the wiring work the OPEN
finding asks for. This is the `docs/06` blind-spot one level up from a gate: the effect (blob-content
verification on the serve/load path) is claimed by the comments, proven-in-isolation by the gates, and wired
by nothing.

**Recommended action.** Not a gate reopen — a correction. Align `ollama_store.go:4-5`, `:249-252`, and the two
`*_prod.go` wiring comments to reality: Serve is the anti-swap check over the manifest digest; blob-content
verification (`VerifyArtefact`) is **not yet on any production path** — see `OPEN-FINDINGS.md` 23STORE-F1
(OPEN). When step (2)/(3) wires it, a gate asserting the serve/load path actually invokes a blob-content check
would close the reachability that G-STOREg (Open-only) does not cover.

---

## Checklist coverage this run

1. **Contract vs implementation** — code conforms to the frozen surface; no signature divergence. The
   divergence found is comment-vs-code (Finding 2), not contract-vs-code.
2. **Effect or proxy** — G-STOREa/b/d/e/f/g observe real on-disk effects and are sound. G-STOREc observes a
   proxy for its stated scope (Finding 1).
3. **Mutant sufficiency** — the config-blob mutation survives 7/7 (Finding 1).
4. **Dead wiring** — `VerifyArtefact`/`Resolve` test-only; already OPEN as 23STORE-F1, but its shipping comments
   lie about it (Finding 2).
5. **Enforcement scope** — `just mutants` is wired tree-wide; STORE's seven mutants are recorded. Clean. (Note,
   inherited from 21-F2/23-F3: `--verify-coverage` proves a mutant file exists, not that it reds.)
6. **Holes ledger** — `REPORT-STORE*.md` HOLES are honest and mostly routed back correctly. The one that is
   "resolved by assertion" rather than by a gate or a truthful comment is the anti-corruption guarantee
   (Finding 2): the HOLE says absent, the code says present.

**Decision to reopen is Dave's.** This pass writes findings only; it did not modify code, gates, or git.
