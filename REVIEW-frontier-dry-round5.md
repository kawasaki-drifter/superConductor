# REVIEW — frontier DRY (round 5, re-verified by execution)

Reviewer pass at HEAD `940228e`. **§2-D: nothing to gate, nothing to accept.** No product code touched.

Round 4 (`REVIEW-frontier-dry.md`) and the builder's `REPORT-frontier-dry-post-store.md` both call the
frontier dry. A prior review is not evidence — the reviewer once "verified" four wrong green reports by
reading — so I re-ran the mechanical checks myself rather than trusting either:

- `go build ./...` → exit 0, clean.
- `git status --porcelain` → empty.
- `go test -tags gate -p 1 ./gates/...` → every gate GREEN except `TestA03_NoTestOnlyExports`, RED = **12**,
  the exact intended governance-precedes-consumer ledger: `grounding.Validate`, `provenance.CanCiteAs`,
  `prompts.Names`, `updater.NewSlotManager`, `agent.NewTool`, `salience.Rank`,
  `guard.Screen`/`Spotlight`/`Unspotlight`, `operator.NewShell`, `plugin.Load`/`NewManifest`. Not a signal
  to act on — falls only as real production callers appear.
- Every gate test file has a sibling non-empty `mutants/` set (no owed ACCEPTANCE). SPINE `s1..s6`, L0
  `l01..l05`, L3 `l31..l35`, L4 `l41..l42`, and STORE all carry nested mutant sets; the "NO-MUTANTS" parents
  are aggregation dirs, not gated units.
- Re-ran the newest acceptance so it is not stale-green:
  `sh scripts/mutants.sh --apply-all gates/STORE` → **6/6 RED** (G-STOREa..f), tree clean after.

## Phase

D. Every deterministic gated unit in `docs/02` order is built, green, and mutant-accepted. A gate for an
un-built unit would fail to compile (= red); none do. Adding a gate or mutant here would be theatre or
scope-invention.

## The two OPEN findings are not reviewer gate-lanes

- **23META-M1 (SEVERE, process)** — OPEN **(operator)**. Residual is triage of the OPEN rows + a `docs/06`
  §3 amendment decision. Operator-owned; not a gate to author.
- **23STORE-F1 (HIGH)** — its **gated** portion is DONE (STORE 6/6 RED, re-verified above): the decision
  "the artefact is the manifest and every blob it names; one verification path; fail closed" is fully gated.
  Residual is wiring the manifest-digest pin into `router.Serve`'s single-stream hash path — an ungated
  LIVE/L1.1 composition seam; `Resolve`/`VerifyArtefact` have no production caller yet (honest absence), so
  there is no effect a deterministic gate can observe. Routed back, not reworked.

## Builder was right

The builder's round on `REPORT-frontier-dry-post-store.md` correctly caught that the prior "Next: SPINE"
pointer was stale — SPINE was already built and accepted (`c86ff52`/`9dae975`/`2dfa358`/`b4b532a`, full
nested mutants). A "next unit" pointer can name an already-accepted unit; the builder caught it by execution.
Honoured, and independently re-confirmed here.

## My own errors

None acted on. Noted hazard I avoided: I did not conclude DRY from round 4's report — I re-ran the suite and
the newest mutant pass. One transient: a crude `grep -c` over the A03 output miscounted 11; reading the full
failure block gives the correct **12** symbols. The lesson is the standing one — count from the mechanism's
own output, not a shell filter over it.
