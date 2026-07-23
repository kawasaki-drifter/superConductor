# REVIEW — STORE reopened: the Available/Open reachability seam (23STORE-F1 F2)

**HEAD `ad4c16b`. Phase: acted on an OPEN audit row (`OPEN-FINDINGS.md` 23STORE-F1, ADDENDUM F2).**
The audit at `ad4c16b` re-measured the STORE unit after round 5 and found the DONE verdict certified the new
**functions**, not the **reachability** of the serving path. This pass executes step (1) of the finding's
ordered remediation: *reviewer gates the seam, deterministic, RED at HEAD.* I wrote no product code.

## What I did

- **Confirmed the split-brain by reading the built code** (the gates are frozen and green, so this is safe):
  - `services/inference/ollama_store.go:250` `Available` uses `loadManifest` → true iff the manifest parses
    and **every named blob is present** (the generalised §2.3 rule; no `image.model` requirement).
  - `services/inference/ollama_store.go:267` `Open` uses `resolveModelBlob` (`:223`) → requires a **single
    `image.model` layer** (`:233`), erroring *"lists no image.model layer"* otherwise.
  - An MLX/NVFP4 artefact (0 `image.model`, K `image.tensor`, all present) therefore reads `Available==true`
    while `Open` hard-fails. `VerifyArtefact` has no production caller. Only the permissive half shipped.
- **Authored `gates/STORE/gstoreg_available_openable_test.go`** (`G-STOREg`, `//go:build gate`,
  deterministic on-disk fixture via the existing `mlxModel`/`ggufModel` helpers). It asserts the **reachability
  seam**: `Available(tag)==true ⇒ Open(tag)` returns a non-nil, non-empty reader.
  - **Observes the EFFECT, not a proxy** — it actually *calls Open and reads the bytes*. The other STORE
    gates never call `Open`; that structural blind spot is exactly how a certified-DONE unit shipped a
    serve-time split-brain.
  - **Anti-vacuous / both-half:** it pins `Available(mlx)==true` as a precondition (so the implication cannot
    hold vacuously by Available flipping false — that regression is G-STOREa's), and it drives the **GGUF
    degenerate case** to green (Available + Open both succeed today), proving the seam demonstrably *can*
    succeed and the MLX failure is a real gap, not "Open is broken for everything."
  - **Kills the cheap green:** reads the opened stream and requires `len > 0`, so a builder cannot satisfy the
    nil-error check with an empty `NopCloser`.
- **Recorded the reopen** in `gates/STORE/CONTRACT.md` `## Change log` (`docs/06` §3 — the only legitimate
  path to touching a frozen gate; this ADDS a gate, does not weaken one).

## The `--apply-all` result — NOT run this pass, and why

The unit is **not** at acceptance. G-STOREg is RED at HEAD **because the bug is live**, not because the code
is unbuilt. A mutant pass certifies a green gate; there is nothing to mutate yet. Verbatim RED proof:

```
--- FAIL: TestGStoreG_AvailableImpliesOpenable (0.01s)
    gstoreg_available_openable_test.go:57: Available(qwen3-coder-nvfp4:32b)==true but Open failed:
    inference: Ollama manifest for "qwen3-coder-nvfp4:32b" lists no application/vnd.ollama.image.model
    layer — cannot resolve weights — 23STORE-F1 F2 split-brain: ...the router selects an artefact it
    cannot serve
FAIL	superconductor/gates/STORE	0.367s
```

Frozen suite intact — `go test -tags gate -run 'TestGStore[A-F]' ./gates/STORE/` → **ok**; `go build ./...` → clean.

**The owed G-STOREg mutant is deferred to re-acceptance (step 3):** once the builder wires `Open` to the
multi-blob artefact (step 2) and G-STOREg goes green, I write `gstoreg-open-still-gguf-only.sh` (re-introduce
the single-`image.model` resolution in the serving path) and certify `--apply-all gates/STORE` → **7/7 RED**.

## What the builder owes (step 2, verbatim from the finding)

Wire `Open`/`Serve` to the multi-blob artefact, pin the manifest digest, and **retire**
`resolveModelBlob`/`modelMediaType` rather than leaving two resolvers. This gate does **not** pre-decide the
composition — how the blob set becomes the single stream `Router.Serve` hashes remains the builder/operator
decision the CONTRACT already routes back under "Composition with L1.1." G-STOREg only fixes the floor:
whatever is Available must be Openable.

## Scope I deliberately did NOT gate — no silent cap

G-STOREg asserts the reachability floor (Open succeeds, non-empty). It does **not** assert that `Open` serves
the *complete, verified* artefact — e.g. a builder who made `Open` return just the first tensor shard's bytes
would pass this gate. That is intentional and honest: full multi-blob **content** correctness is
`VerifyArtefact`'s job (gated by G-STOREb/c's Merkle completeness), and the `Open`⟷`Serve` composition is
builder-owned per the CONTRACT. The seam gate's job is reachability, and it is scoped to exactly that.

## The builder has been right; the record

Nothing to overturn this pass — the builder's STORE work (single-path fix, A03 restraint, refusing to fake
MLX, flagging the G-STOREf empty-artefact hole) was sound and is recorded across `REVIEW-STORE-*.md`. The gap
here is **the reviewer's**: the original `gates/STORE` never exercised `Open`, so it certified the resolver
functions while the serving path silently kept the GGUF-only shape. **That blind spot is mine** — G-STOREa..f
observed `Resolve`/`VerifyArtefact`/`Available` and called the unit DONE without ever driving the seam L1.1
actually consumes. The audit caught it; the loop did not. Named, as the protocol requires.

## Status

`OPEN-FINDINGS.md` 23STORE-F1 left **OPEN** — Dave sets Status; the audit finds, the operator decides. Step (1)
is discharged (gate authored, RED at HEAD, recorded). Frontier is **not** dry: STORE is reopened with a live
red seam gate and a named builder owe.
