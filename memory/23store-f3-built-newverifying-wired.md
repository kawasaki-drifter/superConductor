---
name: 23store-f3-built-newverifying-wired
description: 23STORE-F3 BUILT — router.NewVerifying wires §2.3 step (2) into Serve + 2 prod callers; gates/loadverify GREEN
metadata:
  type: project
---

2026-07-24, HEAD c179be3, **newest builder word on 23STORE-F3** (supersedes the handback
[[23store-f3-gated-h2-revived-on-h1]] reviewer row as the live state). Built the two-tier wiring the
reviewer gated gate-first in `gates/loadverify`.

**What landed (3 commits + report):**
- `services/router/router.go` — `router.NewVerifying(m, available, open, verify)` = `New` + a
  `verify func(name, pinnedDigest string) error` seam. Nil verify fails closed (mirror of nil-open).
  `New` unchanged (verify nil → step-1-only, preserves pre-F3 behaviour, pins G-LVb). `Serve` runs
  `verifyOnce(e.Name, e.Digest)` AFTER the step-1 manifest hash, refuses on non-nil. `verifyOnce`
  caches the RESULT (pass AND fail) per `(name,digest)` under a Router mutex → runs once per process;
  fresh Router (superd restart) re-verifies. Fed `Entry.Digest` (bare hex), NOT
  `Resolve().ManifestDigest` (23STORE-F5 trap avoided).
- `cmd/scd/verbs_prod.go:54` + `compute_prod.go:50` — `router.New(...)` → `router.NewVerifying(...,
  store.VerifyArtefact)`. `store` already in scope. **This is the actual F3 fix**: VerifyArtefact now
  has real production callers → discharged off the built-but-unwired gap (docs/04 #12).

**State:** `gates/loadverify` GREEN (G-LVa gguf+mlx serve-genuine+refuse-corrupted, G-LVb step-1-blind).
`gates/STORE` GREEN untouched. A03 RED at its expected 12 — NewVerifying NOT listed (discharged),
VerifyArtefact invisible (method blindspot). Full `-tags gate` compile sweep clean, `go vet ./...` clean.
**PROVED THE GATE BITES**: `if false && r.verify != nil` → G-LVa reds by effect, reverted.

**Owed:** reviewer's mutant pass (neuter the wired verify → G-LVa reds again) — I confirmed that red by
hand. Report HOLES flag two builder decisions not gated: (H1) cache-failure policy (a repaired blob
keeps refusing until restart — matches accepted first-use-only residual), (H2) verifyOnce serialises
on one mutex (model A's ~9s hash blocks Serve of model B; simplest "runs once" — singleflight would be
a re-point). Default seam matched, no counter-propose needed.

GOTCHA: the F3 fix was a 3-line seam + 2 one-line prod edits once the operator decided H1 — the whole
prior handback saga was about the MISSING operator decision, not the code. When a BUILDER row is handed
back for a missing architecture decision, the build is often trivial the moment that decision lands;
re-diff the ledger + git log for the operator commit that dissolves the block ([[23store-f3-gated-h2-revived-on-h1]]).
