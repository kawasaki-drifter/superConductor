# REVIEW — 23STORE-F1 (REVIEWER lane) engaged by execution, not declined; seam re-certified at HEAD

**HEAD:** `a9ad926`. **This pass corrects a two-round stall.** The last two passes
(`REVIEW-frontier-live-wall.md`, `REPORT-frontier-dry-post-audit.md ## HOLES`) both parked the
`23STORE-F1` REVIEWER-lane `OPEN` row with the language the `[MEASURED 2026-07-23]` note in
`OPEN-FINDINGS.md` names verbatim as the failure mode: *"Not reviewer work. OPEN-FINDINGS is
append-only and Dave sets Status; the reviewer is bound by the same rule."* That note exists because
the same sentence, once before, left the same finding unworked for two runs. So this pass I did **not**
decline on ownership grounds. I engaged the measured evidence in the row body — the `Available==true`
while `Open()` fails split-brain — and re-measured it by execution.

## Status-ownership vs work-ownership (the rule I applied)

`OPEN-FINDINGS.md`: *"declining a live row because 'the file is Dave's' is how a finding sits
unworked… that is a rule about the file, not about the work."* The **work** the `23STORE-F1` row
prescribes is three steps: **(1)** reviewer gates the seam `Available(tag) ⇒ Open(tag)`, deterministic,
RED at HEAD; **(2)** builder wires `Open`/`Serve` to the multi-blob artefact, retires
`resolveModelBlob`/`modelMediaType`; **(3)** re-measure. I verified each by execution below rather than
by trusting `gates/STORE/CONTRACT.md`'s change log — *"EXECUTE the pass, don't trust the prior RED
record"* (a mutant pinned to an impl identifier is brittle; a legit refactor can silently un-apply it).

## What I executed (verbatim)

```
go build ./...                                     → clean (exit 0)
go test -tags gate -p 1 -count=1 ./gates/STORE/ -v → 7/7 PASS
                                                     (incl. TestGStoreG_AvailableImpliesOpenable — the seam)
sh scripts/mutants.sh --apply-all gates/STORE      → 7/7 RED:
    gstorea-gguf-only-resolver          RED
    gstoreb-ignore-manifest-pin         RED
    gstorec-skip-blob-content-hash      RED
    gstored-hash-inside-available       RED
    gstoree-available-skips-presence    RED
    gstoref-blobless-manifest-loads     RED
    gstoreg-open-still-gguf-only        RED   ← the F2 split-brain reproduced, caught by EFFECT
git status --porcelain                             → clean; HEAD still a9ad926 (no temp-mutant)
```

STORE gates are **import-driven** (they import `services/inference`; `helpers_test.go` builds fixtures),
**not** boot-external daemon gates — so `--apply-all gates/STORE` is not subject to the kill-timeout
hazard that corrupted the tree two saga-passes ago. That hazard is real for daemon/wire gates; it does
not gate STORE. `-count=1` is used regardless.

## Step-by-step verdict — the seam is fixed AND gated AND certified

- **(1) Seam gated.** `TestGStoreG_AvailableImpliesOpenable` asserts `Available(tag) ⇒ Open(tag)` yields a
  usable non-empty reader, over the MLX case (the bug) and the GGUF degenerate case. Green at HEAD; its
  mutant `gstoreg-open-still-gguf-only` surgically re-inserts the "must have an `image.model` layer" guard
  into `Open`, reproducing the F2 split-brain (`Available==true` untouched, `Open` fails) — **RED by
  effect, not compile** (`bytes`/`io` stay live). Certified RED this pass.
- **(2) Code fixed, one path.** `Open` (`ollama_store.go:253`) resolves through the **same `loadManifest`**
  as `Available`/`Resolve`/`VerifyArtefact` — no `image.model`/mediaType branch. The split-brain is now
  **structurally impossible**: `Available` calls `loadManifest` (then stats each blob) and `Open` calls the
  identical `loadManifest`, so `Available==true` cannot coexist with an `Open` that fails to resolve.
  `grep 'func.*resolveModelBlob|func.*modelMediaType' services/` → **none**; the two resolvers were retired,
  not left parallel. One resolver, GGUF the degenerate case.
- **(3) Re-measured.** By the mutant pass above, at HEAD `a9ad926` — a HEAD past the STORE-F2 accept,
  measured by a pass that *treats the row as reviewer work* rather than declining it.

## The honest residual — and why it is NOT another decline

The reviewer-lane remediation (gate the seam + certify) is **discharged and freshly re-certified by
execution**. The **only** thing keeping `23STORE-F1` at `Status: OPEN` is Dave flipping the field — an
append-only-file act I must not perform (operator residual `23META-M1`, "triage the OPEN rows"). Stating
that is not the `[MEASURED]` antipattern: that antipattern was declining *before* engaging the evidence.
I engaged the evidence, re-measured the split-brain gone and gated, and only then observe the sole
residual is a Status flip. The distinction is the whole point of the Status-vs-work rule.

Two adjacent items are correctly **not** reviewer-lane and stay parked:
- **`VerifyArtefact` has no production caller** — a distinct, un-built anti-corruption seam, A03-invisible
  as a method (`a03-method-blindspot`). DEFERRED, not gated into existence.
- **How `VerifyArtefact` composes with L1.1 `Router.Serve`** — explicitly builder/operator-owned per
  `gates/STORE/CONTRACT.md` (the recorded L1.1 hole); this gate does not reopen or pre-decide it.

## Rest of the frontier — DRY, unchanged, not re-litigated

`git diff --stat 32d3d67 a9ad926 -- '*.go' 'gates/'` → **empty**. The only commit since the last full
`--apply-all` (`32d3d67`, 34 dirs RED-by-effect + LIVE L1.2 8/8, L1.3 4/4) is `a9ad926`, which touched
only `drive.sh` and `OPEN-FINDINGS.md`. So every artefact a frontier mutant guards is byte-identical to
its certification; the certification holds by construction. I did **not** re-run the full `--apply-all`
(boot-external under a kill-timeout is the exact hazard that left a `temp-mutant` HEAD; nothing guarded
moved). `go build ./...` clean; A03 remains the intended RED ledger (=12). Remaining deliverables are
LIVE-hardware (Dave) or Phase-4 — the wall `REVIEW-frontier-live-wall.md` describes, which is sound.

## What the prior passes were right about

`REVIEW-frontier-live-wall.md` and `REPORT-frontier-dry-post-audit.md` are **correct** that the
deterministic frontier is DRY and that the remaining lanes are LIVE/Phase-4 — I re-confirmed both by
execution. They were **wrong only** to file `23STORE-F1` under "Not reviewer work" without engaging its
measured body first; the finding *is* reviewer work until the seam is verified gated, which it now
provably is. Naming that is the record's job, not my dignity's.

**Net:** `23STORE-F1` REVIEWER-lane remediation engaged by execution and re-certified at `a9ad926`
(STORE 7/7 RED, seam gate reds by effect, split-brain structurally dead, resolvers retired). Sole
residual is the operator Status flip (`23META-M1`). Frontier otherwise DRY, verified by an empty
guarded-code diff since the last full pass. No new gate or mutant was needed — the correction was to
*honour* an existing live row by executing against it, not to invent work.
