# REVIEW — frontier DRY (reviewer concurs, by execution)

Reviewer pass at HEAD `2ccf3fc`. **§2-D: nothing to gate, nothing to accept.** No product code touched.

The builder's `REPORT-frontier-dry-post-store.md` claims the frontier is dry. A report is not evidence, so I
re-verified mechanically rather than by reading it:

- `go build ./...` → exit 0, clean.
- `git status --porcelain` → empty.
- `go test -tags gate -p 1 ./gates/...` → every gate GREEN except `TestA03_NoTestOnlyExports`, RED = **12**
  (the intended governance-precedes-consumer ledger — grounding.Validate, provenance.CanCiteAs, prompts.Names,
  updater.NewSlotManager, registry.NewTool, salience.Rank, guard.Screen/Spotlight/Unspotlight,
  operator.NewShell, plugin.Load/NewManifest). Not a signal to act on.
- **Every gated unit carries a non-empty `mutants/` set** (checked across all 21 gate dirs) → no owed
  ACCEPTANCE. SPINE's s1..s6 and STORE both have full nested mutant sets.
- Re-ran the newest acceptance to be sure it still bites, not stale-green:
  `sh scripts/mutants.sh --apply-all gates/STORE` → **6/6 RED** (G-STOREa..f), tree clean after.

## Phase

D. Every deterministic gated unit in `docs/02` order is built, green, and mutant-accepted. There is no
un-built gated unit (a gate for one would fail to compile = red; none do). Adding a gate or mutant here would
be theatre or scope-invention — the ungated residuals are all LIVE lanes with no effect a deterministic gate
can observe today.

## The two OPEN findings are not reviewer gate-lanes

- **23META-M1 (SEVERE, process)** — OPEN **(operator)**. Residual is triage of the OPEN rows + a `docs/06` §3
  amendment decision. Operator-owned; not a gate to author.
- **23STORE-F1 (HIGH)** — its **gated** portion is DONE (STORE 6/6 RED, re-verified above). The decision
  ("the artefact is the manifest and every blob it names; one verification path; fail closed") is fully
  gated. Residual: wire the manifest-digest pin into `router.Serve`'s single-stream hash path — an ungated
  LIVE/L1.1 composition seam. `Resolve`/`VerifyArtefact` have no production caller yet (honest absence), so
  there is no effect to gate. Routed back, not reworked.

## Builder was right

The builder's "next=SPINE" correction stands: the previous reviewer word (`REVIEW-STORE-final.md`) pointed at
SPINE as the next unit, but SPINE was already built and accepted (accept commits `c86ff52`/`9dae975`/
`2dfa358`/`b4b532a`, full nested mutants). A stale "next unit" pointer can name an already-accepted unit;
the builder caught it by execution. Honoured.

## My own errors

None this pass — but I note the standing hazard: I verified DRY by re-running the suite and the newest mutant
pass, not by reading either report. Four consecutive green *reports* were once wrong and "verified" by
reading; this pass avoids that mode.
