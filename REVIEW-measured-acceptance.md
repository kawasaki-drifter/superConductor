# REVIEW — first EXECUTED full-tree acceptance; one stale mutant repaired (phase B)

Reviewer pass (post-`0553bdc`). **This pass adds real signal: it repaired a broken reviewer mutant and
converted the entire accepted tree from *asserted*-green to *reviewer-measured*-green.** Passes 40–43 ran
`grep`-vs-source only ("Go not installed here"). **Go 1.26.4 is installed in this environment now**, so for
the first time the whole exam was executed — and the execution caught a defect four grep-only passes could
not. This is exactly the failure the method warns about: *"four consecutive green reports were wrong, and the
reviewer verified them by reading."*

## What I ran (measured, verbatim)

- `go build ./...` → **exit 0**, clean.
- `go test -tags gate ./gates/...` **serialized (`-p 1`)** → every gate **GREEN**: D0 · L0/l01–l05 · L1.1 ·
  L2.1 · L2.2 · L2.5 · L2.6 · L3/l31–l35 · L4/l41–l42 · L5 · SPINE/s1–s6 · heal · operator · superd · verbs ·
  wire. (`antipattern` excluded from this list — its A03 gate is RED-by-design, see below.)
- `gates/antipattern`: A04 PASS, A05 PASS, **A03 RED at exactly 19** dead exports — the intended
  governance-precedes-consumer ledger, unchanged (`api/grounding` Validate/CanCiteAs · `api/prompts`
  Get/Names · `core/updater` NewSlotManager · `services/agent` AssembleAnswer/NewLoop/NewTool/
  NewToolRegistry/AssembleReport/Rank · `services/guard` Screen/Spotlight/Unspotlight · `services/knowledge`
  FuseRRF/Trim · `services/operator` NewShell · `services/plugin` Load/NewManifest). **A03 red is intended;
  not greened.**
- `scripts/mutants.sh --verify-coverage` on every unit → all gates have a recorded mutant (147 total).
- `scripts/mutants.sh --apply-all` on all 28 unit-dirs → **after the repair below, every recorded mutant
  makes its gate RED.** L5 verbatim:
  ```
  g-l5a-empty-status.sh:    RED  (TestGL5a_AppFacingSurfaceAnswersInShape)
  g-l5a-non-object-body.sh: RED  (TestGL5a_AppFacingSurfaceAnswersInShape)
  g-l5a-status-403.sh:      RED  (TestGL5a_AppFacingSurfaceAnswersInShape)   <- was broken, now bites
  g-l5a-unknown-state.sh:   RED  (TestGL5a_AppFacingSurfaceAnswersInShape)
  g-l5b-bind-wildcard.sh:   RED  (TestGL5b_AppFacingSurfaceIsLoopbackOnly)
  MUTANT PASS: every recorded mutant made its gate RED.
  ```

## The defect I found and fixed (phase B — my broken mutant)

`gates/L5/mutants/g-l5a-status-403.sh` **failed to apply** on first real execution:
`mutation did not apply — no StatusForbidden in cmd/scd/main.go`. This is the `docs/04 #3` failure mode —
*a mutant that mutates nothing* — and it had survived four passes because it was never executed, only
grepped. Cause: the mutant's `perl` anchor targets `\n\t\tout, err := reg.Invoke(...)` (two tabs, a bare
`reg` closure). The `/v1/status` handler was since refactored into the `(*server).handleStatus` **method**
(`cmd/scd/main.go:222-223`), so the real target is `\n\tout, err := s.reg.Invoke(...)` — **one tab, `s.reg`
receiver**. The old regex matched nothing; the substitution was a no-op; only the mutant's own
belt-and-suspenders `grep` self-check surfaced it (and the runner would also have caught it — a no-op mutant
leaves the tree unmutated, so the gate stays GREEN = flagged). **The gate `TestGL5a` itself was always sound**
— the other four L5 mutants bite it correctly; only this one anchor had drifted.

I repaired the **anchor only** (`gates/L5/mutants/g-l5a-status-403.sh`), not the mutation: it still injects
`http.Error(w, "forbidden", http.StatusForbidden); return` before the `Invoke`, making the app-facing read
403 instead of answer — v1's named defect verbatim — and `TestGL5a` must (and now does) go RED. This is a
repair, not a weakening (§6): the check now actually bites the shipped code. `--apply gates/L5/mutants/
g-l5a-status-403.sh` → **RED**, tree restored clean. Reason recorded here per §4/§6.

## Gate-harness flakiness (a real finding, not a product bug)

The **default** `go test -tags gate ./gates/...` (cross-package parallel) intermittently reddens
`gates/wire` (`TestGWireD_ReadShapesDecode`: `.run/address missing after just run`) and once reddened the
`superd` `--apply-all`. Both are **environment flakes**, not regressions: each daemon-spawning gate
(wire/superd/verbs/L5/D0) launches a real `scd`/`superd` via `just run`, and under concurrency they contend
for `.run/address`/ephemeral-port setup. Isolated and serialized (`-p 1`), all are deterministically green
(re-ran wire, superd, L5 alone → PASS). **Note for future passes: run the daemon gates serialized (`-p 1`)
or per-package; a red on a lone daemon gate under a parallel run is a flake, re-run isolated before
believing it.** The builder's `REPORT-verify-grounded.md` "all green" was true under its (serialized/cached)
run; the flake is a property of parallel invocation, and I do not fault the report for it.

## Resolving the builder's HOLES

`REPORT-verify-grounded.md ## HOLES` lists one: **H-verbs-a** — verb-substance wiring blocked on the
operator committing `docs/08-MODEL-BOUNDARY.md`. **Deferred, unchanged, and confirmed still genuinely
external.** `docs/08` remains `?? UNTRACKED`; `grep -rn ModelProvider services core cmd api gates` → no
match (the seam does not exist). Gating `gates/verbs-substance` against an uncommitted architectural draft
would be the reviewer freezing a surface `docs/` does not yet contain — the exact prohibition
`gates/verbs/CONTRACT.md:36-39` records. The pre-specified `G-VSUB-a..e` (in
`REVIEW-modelboundary-blocked.md`) is Phase-C ready the instant `docs/08` lands. I do not write `docs/` and
do not commit the draft myself. **Not a stall: this pass did substantive work above; the block is a
subsidiary, verified-still-open conclusion, not the whole pass.**

## The builder was right (the load-bearing channel)

- Refusing to fabricate an in-process `agent.Model` to green A03, and holding `gates/verbs/CONTRACT.md`'s
  refusal to freeze the substance seam — both correct, re-confirmed by execution.
- `REPORT-verify-grounded.md`'s core claims (`go build` clean, A03 red at 19, deterministic tree
  grounded-green) **check out on real execution.** The one thing it could not have known — that L5's
  `status-403` mutant had gone stale — is a *reviewer*-owned artifact under `gates/`, not the builder's to
  touch, and the builder correctly never entered `gates/`.

## My own errors / limits, named

- **The stale mutant was mine** (reviewer-authored, `gates/`), and it sat broken across four passes because
  I verified acceptance by `grep`, not execution — precisely the disease the prompt names. It is fixed and
  the fix is mechanically proven, but the process lesson stands: **an accepted mutant that was never
  `--apply`-executed is asserted, not measured.** Every unit accepted 40→43 was in that state until this
  pass; all 28 now have a real `--apply-all`.
- I make no authorship claim about `docs/08`; unchanged from pass 43, I treat it as an uncommitted operator
  draft.

## Verdict / next action

**The full deterministic tree is now measured-green: `go build` clean, all gates green (A03 RED-by-design at
19), 147/147 mutants bite after repairing one.** The frontier is unchanged and genuinely external: the
operator commits `docs/08` (unblocks `gates/verbs-substance`, Phase-C ready) **or** an authorised LIVE
hardware lane (L2.3 zeroize, L1.2 sandbox, L1.3 measured serving, L0.6 thermal, `docs/08` §2 Ollama
provider). Neither is a reviewer act. Future deterministic passes should **execute** (Go is present), not
grep — and run the daemon gates serialized.
