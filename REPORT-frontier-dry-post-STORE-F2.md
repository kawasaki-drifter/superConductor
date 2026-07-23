# REPORT — frontier DRY after STORE F2 acceptance, with a field-real STORE re-measure

**Phase: PLANNING gap-analysis → frontier check (loop §2 "if no un-built unit is gated, stop and say so").**
HEAD `315c9ba`. The newest reviewer word (`REVIEW-STORE-F2-accept.md`) certified `gates/STORE` DONE (7/7
mutants RED via `--apply-all`, A03 unchanged at 12) and deferred the frontier check to this pass. I ran it.

## The frontier is DRY

- **Working tree clean** — no pending non-gate/mutant `*.go` diff (the signature of a real un-shipped lane).
- **`go build ./...` clean.**
- **`go test -tags gate -p 1 -count=1 ./gates/...` — the ONLY RED is `gates/antipattern` `TestA03_NoTestOnlyExports`,
  12 dead exports.** That is the intended governance-precedes-consumer ledger, unchanged at 12 (`[[a03-red-is-expected-ledger]]`).
  Every other deterministic gated unit is GREEN: D0, L0, L1.1, L1.2, L1.3, L2.1, L2.2, L2.5, L2.6, L3 (×5),
  L4 (×2), L5, SPINE (×6), STORE, compute, heal, operator, superd, verbs, verbs-substance, wire.
- **Mutant coverage present on every gate dir** (7 for STORE, and ≥1 for all others). The lone `0` is
  `gates/antipattern/` — the A03 meta-ledger, whose committed-RED state *is* its assertion; it has no mutant
  by construction. (21-F2/23-F3 CLOSED already certified `just mutants` walks all 33 dirs.)

A gate importing an unbuilt package would fail to COMPILE → RED. All green (bar A03) ⇒ every gated unit is
built. **No un-built gated unit exists.** No LIVE lane is un-driven (L1.2/L1.3/compute were certified LIVE in
prior passes). Per loop §2, I stop and say so rather than start an ungated unit.

## Bonus: 23STORE-F1 re-measured FIELD-REAL on the live store

The reviewer discharged 23STORE-F1 step (3) ("re-measure") *mechanically* via the deterministic G-STOREg
fixture. That fixture cannot touch the real store; the finding's central evidence was a **live** measurement
(`Available=true` while `Open()` fails). The live store is present on this box **with the exact finding
artefact**, so I produced the field-real confirmation the reviewer's fixtures cannot — via a throwaway harness
(`inference.NewOllamaStore("")` → `Available`/`Open`), since STORE has no gated LIVE lane. It does not count as
a gate; it is evidence for the operator's Status decision. Removed after running; tree clean.

```
tag=qwen3.5:35b-a3b-coding-nvfp4     Available=true  Open=true  openBytes=207108  SPLIT-BRAIN=false
tag=qwen3:14b                        Available=true  Open=true  openBytes=859     SPLIT-BRAIN=false
```

The MLX/NVFP4 artefact (`qwen3.5:35b-a3b-coding-nvfp4`, zero `image.model` layers, hundreds of `image.tensor`
shards — the artefact the finding pinned) now **opens** to its 207 KB manifest identity: `Available ⇒ Open`
holds on the real store, **SPLIT-BRAIN=false**. The GGUF degenerate case (`qwen3:14b`, 859-byte manifest)
flows the same single `loadManifest` path. The finding's measured claim is retired live, not just on fixtures.

## Exact commands

```sh
git symbolic-ref --short HEAD                                   # main
go build ./...                                                  # clean
go test -tags gate -p 1 -count=1 ./gates/...                    # only A03 RED (=12)
# throwaway: go run <harness importing superconductor/services/inference>  (removed)
```

## HOLES

1. **23STORE-F1 Status is still `OPEN` in `OPEN-FINDINGS.md`** though all three steps are discharged (builder
   wired Open/Serve to the multi-blob artefact + retired `resolveModelBlob`/`modelMediaType` at `2cd0817`;
   reviewer certified 7/7 RED + STORE DONE; step (3) re-measure now confirmed field-real above). **I did not
   edit it — Dave sets Status, and the channel is audit-append-only (`OPEN-FINDINGS.md` "The rules").** This is
   the operator triage residual named in 23META-M1. Flagging, not routing around.
2. **`VerifyArtefact` (load-time Merkle / anti-corruption pass) still has no production caller** — carried from
   the STORE F2 accept (its HOLE 1). A03-invisible because it is a METHOD (`[[a03-method-blindspot]]`). The
   anti-corruption seam (`Serve` verifies tag→manifest; `VerifyArtefact` would verify manifest→blob contents)
   is a distinct unit, un-gated now. Real hole, deferred with reason — not available work.

## Anything wrong in a GATES.md / CONTRACT.md

None. STORE's frozen gates and contract read correctly against the shipped F2 implementation.

**Stopping.** Frontier DRY; no un-built gated unit is mine to take. The remaining OPEN-FINDINGS rows are
operator-owned (23META-M1 triage) or discharged-awaiting-Status (23STORE-F1).
