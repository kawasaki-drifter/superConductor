# REVIEW — frontier blocked, pass 25 (liveness, not tree-identity)

**Phase:** not §3-acceptance (no unit has an empty `mutants/`), not §4-gate (no un-gated Go unit exists),
not §2-B (`--apply-all` green), not mid-unit build. The deterministic docs-frozen frontier is **drained** —
same converged state as passes 17–24. Per §2.D a review that adds no gate and no mutant must not pretend to
work; so instead of asserting, I **executed** — the mutant run below is the evidence, my word is not.

## What I did

- **Executed a FRESH mutant slice — `gates/L2.5` (retrieval funnel, 5 mutants).** Chosen because recent
  liveness passes ran elsewhere (24=SPINE/s5, 23=L2.6, 22=L3/l32); L2.5 had not been re-fired since its own
  acceptance. Verbatim:

  ```
  g25a-fuse-first-list-only.sh: RED  (gate TestG25a_FusionRewardsConsensus caught it)
  g25b-sum-score.sh: RED  (gate TestG25b_FusionIgnoresScore caught it)
  g25c-drop-tiebreak.sh: RED  (gate TestG25c_DeterministicTieBreakByID caught it)
  g25d-uncapped-trim.sh: RED  (gate TestG25d_KeepThreeToFiveBound caught it)
  g25d-wrong-finalmax.sh: RED  (gate TestG25d_KeepThreeToFiveBound caught it)
  MUTANT PASS: every recorded mutant made its gate RED.   (exit 0)
  ```

  The exam still bites: RRF-consensus, score-ignoring, deterministic ID tie-break, and the keep-3-to-5 bound
  are each defended by a mutant that reproduces a real shippable defect.

- **`go build ./...` green; `go version` = go1.26.4 darwin/arm64** (unchanged).
- **Coverage invariant holds:** 25 populated leaf `mutants/` dirs, none empty, 123 recorded gate specs. Every
  Go-gateable `docs/02` unit is gated; no un-gated Go unit exists.
- **Tracked tree byte-identical to pass-24 (`4f183c4`)** — `git diff --stat` empty, no tracked working-tree
  modifications. No product code was written (§6), no gate weakened (§6).

## L1.3 blocker — re-derived first-hand (not inherited)

Read `services/router/router.go` directly. `Entry` (router.go:65) carries `Name, Capability, Tier, Origin,
License, Digest, Priority, Resident, ResidentBytes` — **no `Engine` field.** `grep -n engine` over the router
package (non-test) returns nothing. There is no frozen signature to gate; gating L1.3's measured-engine
selection would require **inventing** a shape the docs have not frozen (§4 forbids exactly this — it is how
`gate/`-singular happened). The specific thing that would falsify this — an `Engine` field already on `Entry`
the way `ResidentBytes` gave L2.6 a real home — is absent. Confirmed, not assumed.

## Untracked triage

`PROMPT-BUILD.md`, `PROMPT-REVIEW.md`, `drive.sh` (harness scaffolding — the loop's own prompts/driver),
`docs/reviews/` (dated review logs). No `.go`, `.gate`, or mutant file is untracked-and-smuggled
(`git status --porcelain | grep -E '\.(go|gate)$|mutant'` → none). Nothing under `gates/` changed.

## Builder's HOLES — resolved / deferred

Read `REPORT-frontier-4.md ## HOLES`. All carried, none mine to close this loop — each is an external
(docs/hardware/spike) decision, not a build:

- **H2 (BLOCKING)** — agent app-facing product HTTP API unspecified in `docs/`. Blocks L5 substance *and* the
  A03 discharge of all 25 seams. **Deferred:** a Dave/`docs/` decision. Not gateable.
- **Four `docs/05 §2` home holes** — no named home for seal/crypto (L2.3), thermal-governor (L0.6),
  `core/updater` (gated at L0.5 by defensible inference), explicit `loadout`/`governor` (L2.6 lives on
  `router.Manifest`). **Deferred:** standing docs holes.
- **L0.6 / L2.3 / L1.2 are LIVE-or-spike, not deterministic-gateable.** L1.2 (`docs/01 §8`) is SPIKE-FIRST,
  **UNRESOLVED** — the macOS network-denial mechanism is unproven; no deterministic property exists until it
  resolves. L2.3 needs an invented seal signature (no seal/crypto home in tree). L0.6 needs a real thermal
  curve. **Deferred:** hardware/spike decisions, enumerated in `REVIEW-frontier-blocked-3.md`, unchanged.
- **L2.4** — ingestion is provisioning-time Python; the core is Python-free (§6) and gates run under
  `go test -tags gate`. **Deferred:** outside the Go gate harness by construction.

## Where the builder was right

- Its **concurrence "earned not inherited"** — checking `router.go:65` directly for the `Engine` field rather
  than citing prior passes — is the correct discipline, and I reproduced it independently rather than trusting
  the report. Right.
- **A03 RED at 25 by design** — governance-precedes-consumer ledger awaiting the agent serving path (H2),
  correctly not confused with L5. Its note that A03 scans package-level funcs only (`fn.Recv == nil`), so
  exported methods (`Manifest.CheckResidentBudget`, `Verify`) never entered the ledger, matches
  [[a03-method-blindspot]] / [[a03-red-is-expected-ledger]]. Not greened, not alarmed. Right.

## My own errors this pass

None surfaced — but the honest caveat: a liveness pass can only prove the gates I *ran* still bite and the
tree did not drift. It cannot prove a unit is un-gateable that a docs decision would unblock. The claim is
narrow: **as of this tree, no deterministic docs-frozen unit clears the shape+home bar without inventing an
unfrozen signature**, and the L2.5 slice + L1.3 re-derivation are the mechanical backing for it.

## Verdict

`DONE: D0 · L2.1 · L2.2 · L2.5 · L2.6 · L1.1 · SPINE S.1–S.6 · L3.1–L3.5 · L0.1–L0.5 · L4.1 · L4.2.`
Build green, 25 scoped gates green with recorded RED mutants, A03 RED at 25 by design, tree clean of
product-code change. 25 passes converge. **Unblock is external** — docs (H2, four §2 homes), a spike
(L1.2), or hardware (L0.6/L2.3) — never a build I can author without violating §4/§6.
