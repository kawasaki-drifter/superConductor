# REPORT — STORE F2: the Available/Open reachability seam wired (G-STOREg green)

**HEAD after this pass: `2cd0817`. Builder discharge of step (2)** of `OPEN-FINDINGS.md` 23STORE-F1
ADDENDUM F2, against the reviewer's `gates/STORE/gstoreg_available_openable_test.go` (RED at `ad4c16b`).

## What I built

The F2 defect was the **Available/Open split-brain**: round 5 generalised `Available` to
"manifest parses AND every named blob present" (no `image.model` requirement), but `Open` still resolved
the **single** `image.model` layer via `resolveModelBlob`. An MLX/NVFP4 artefact (0 `image.model`, K
`image.tensor` shards, all present) therefore read `Available==true` while `Open` hard-failed
*"lists no image.model layer"* — the router could select an artefact it could not serve.

**Fix — one resolution path.** `Open` now returns the **manifest file bytes** — the artefact identity, a
Merkle root over every blob digest — via the *same* `loadManifest` that `Available`/`Resolve`/
`VerifyArtefact` use. No `image.model`/mediaType branch, so GGUF (one model layer) and MLX (many tensor
shards, no model layer) are the same rule: **whatever is Available is Openable.** `resolveModelBlob` and
`modelMediaType` are **retired** — no two resolvers (finding step 2 verbatim).

**Composition (the CONTRACT's "defensible reading", finding step 2 "pin the manifest digest").** The
frozen `Router.Serve` is **untouched** — it still hashes `open()`'s single stream against `Entry.Digest`.
That stream is now the manifest, so the pinned digest **becomes the manifest digest**. This is:
- **anti-swap-preserving** — `ollama cp` rewrites the manifest to list different blob digests, so the
  manifest bytes and their sha256 change and Serve refuses (the §2.3 barrier holds);
- **cheap** — the manifest is a few KB, not the ~21 GB of weights, so it closes the §2.3 `[MEASURED]`
  concern *for Serve* (the per-swap read is now trivial);
- **format-agnostic** — GGUF and MLX flow through the identical path, GGUF being the degenerate case.

To keep the LIVE path coherent I re-pinned provisioning: `scripts/provision-loadout.sh` now emits the
sha256 of the **manifest file bytes** (was the model-layer blob digest), and `loadout.go`'s `Digest` doc
records the new semantics. `Router.Serve`, `router.Entry`, and the `gates/L1.3` gate files were **not**
touched (frozen).

## Gate state

- `go test -tags gate -count=1 -run 'TestGStore[A-G]' ./gates/STORE/` → **ok**. G-STOREg **green** (was
  RED at `ad4c16b` with the verbatim `resolveModelBlob` error); frozen **G-STOREa..f still green**.
- `go build ./...` → clean. `go test -count=1 ./services/inference/` → ok (builder tests updated to the
  new composition; they are not gates).
- Full suite `go test -tags gate -p 1 -count=1 ./gates/...` → only **A03 RED = 12** (the intended
  governance ledger, unchanged — I added no exported symbol and retired only unexported ones; `Open`/
  `Available` keep their `cmd/scd` prod callers).

## Exact commands

```
go build ./...
go test -tags gate -count=1 -v -run 'TestGStore[A-G]' ./gates/STORE/     # 7/7 PASS
go test -count=1 ./services/inference/                                    # ok
go test -tags gate -p 1 -count=1 ./gates/...                              # only A03 RED=12
```

*(`-count=1` is load-bearing: the first run this pass was served a STALE cached PASS after a reviewer
pass reset my dirty working tree back to HEAD — I re-applied and committed at `2cd0817` before
re-verifying. Round-1 memory's "commit at green, a pass reverts dirty tracked files" is real; it bit
this pass.)*

## HOLES — the highest-value output

1. **Load-time `VerifyArtefact` still has no production caller.** Serve's cheap manifest-hash is the
   anti-**swap** check; it does **not** catch a blob corrupted without touching the manifest. That is
   `VerifyArtefact`'s Merkle pass (§2.3: "verification is a load-time act"). The loadout now carries the
   manifest digest, so the provider load path *could* call `VerifyArtefact(tag, manifestDigest)` — a
   distinct integration, **not** compelled by G-STOREg (which observes only Open reachability). Routed
   back. This is the "Serve/**load** calls VerifyArtefact" half of the CONTRACT's defensible reading.

2. **The frozen `gates/L1.3` gate prose is now stale.** `g13_live_serving_test.go` `preflight`'s error
   text (and the `provision-loadout.sh` comment I *did* update) describes the pin as "the model-layer
   blob's sha256." It is now the **manifest digest**. The gate **logic** still passes under manifest-digest
   pinning — G1.3b (swap → refuse) holds because a swap rewrites the manifest; G1.3c (genuine → serve)
   holds because the manifest is unchanged; verified **by reasoning, not live** (no Ollama in this env). But
   the FROZEN operator-facing instruction now contradicts the new pin: an operator following that message
   verbatim would generate a model-blob-digest loadout and Serve would refuse the genuine model. **I cannot
   edit a frozen gate** (that is the reviewer's channel, `docs/06` §3). Reviewer owes a prose update. I
   flag it rather than route around it.

3. **`[MEASURED]` for `VerifyArtefact` (load-time, not Serve).** Hashing the whole ~21 GB NVFP4 artefact
   on each **load** vs the §1 hot-swap budget is still open. The gate's small fixtures assert correctness,
   never a perf bound. Deferred (CONTRACT §"Left to the builder's measurement"); not pre-decided.

## On `GATES.md`/`CONTRACT.md`

Nothing to overturn — G-STOREg is a sound, EFFECT-observing reachability gate, and its "does not
pre-decide the composition" scope is exactly right: it let me choose the manifest-identity stream (the
cheap, spec-aligned "pin the manifest digest" reading) without the gate dictating it. The one downstream
consequence the gate cannot see — that wiring Open to the manifest necessarily moves the loadout pin, and
that the frozen L1.3 prose then lies — is HOLE 2 above.

## Owed by the reviewer (step 3)

The G-STOREg mutant `gstoreg-open-still-gguf-only.sh` (re-introduce single-`image.model` resolution in the
serving path) and `--apply-all gates/STORE` → **7/7 RED**. I cannot declare STORE done; the mutant pass is
what makes green sufficient.
