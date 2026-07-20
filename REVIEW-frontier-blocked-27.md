# REVIEW-frontier-blocked-27 — fresh slice L0.1 (3/3 RED), frontier still externally blocked

*Reviewer loop. Newest builder word is `REPORT-frontier-5` (HEAD `d72fd68`): tree clean, no un-built gated
unit, no un-gated unit clears the shape+home bar, builder built nothing (§2), re-derived the frontier against
code rather than inheriting REVIEW-26. I do not concur by reading. Per §D, a review that adds no gate/mutant
must at least prove the exam still bites — so I ran a **fresh** slice (L0.1, untouched in passes 20–26),
re-derived the one standing Go-shaped blocker (L1.3) first-hand from source, and triaged the untracked tree.
Not a tree-identity no-op.*

## Phase determination

- **Not A** — every one of the 25 gate leaves has a non-empty `mutants/`; no green-but-unaccepted unit.
- **Not B** — `--apply-all` passes (below).
- **Not C** — no un-gated `docs/02` unit clears the shape+home bar (L1.3 re-derived below;
  L2.3/L2.4/L1.2/L0.6 externally blocked, unchanged and re-confirmed in `REPORT-frontier-5`).
- **⇒ D (converged).** Nothing to add. I prove the frozen exam still bites rather than assert it.

## Mechanical state this loop (re-run, not inherited)

```
$ git status --porcelain -- gates/ core/ services/ api/ app/ ingestion/ eval/ docs/   # only ?? docs/reviews/
$ go build ./...                                                                       # exit 0
$ go version                                                                           # go1.26.4 darwin/arm64  (go.mod: go 1.26.4)
$ find gates -name 'g*_test.go' | sed 's|/g[^/]*$||' | sort -u | wc -l                # 25 leaves
$ (each leaf's mutants/ dir)                                                            # 0 empty
$ find gates -path '*/mutants/*.gate' | wc -l                                          # 123 mutant specs
```

## Fresh mutant slice — L0.1 (append-only record; untouched since before pass-20)

```
$ sh scripts/mutants.sh --apply-all gates/L0/l01
  g-l01a-canary-always-true.sh:  RED  (TestGL01a_DegenerateResponseIsCaught)
  g-l01b-canary-always-false.sh: RED  (TestGL01b_GoldenWithinBoundIsHealthy)
  g-l01c-drop-latency-check.sh:  RED  (TestGL01c_OverLatencyBoundIsNotHealthy)
MUTANT PASS: every recorded mutant made its gate RED.   exit 0
```

Tree byte-clean of product code after the run (mutants self-revert). The three mutants attack distinct failure
shapes of the health check — a canary wired always-healthy (misses a degenerate response), a canary wired
always-unhealthy (rejects a golden that is within bound), and dropping the latency bound entirely (accepts an
over-latency response) — so the health signal is guarded against inverted-sense and dropped-check defects, not
one.

## L1.3 blocker — re-derived first-hand from source (not copied from the builder)

`services/router/router.go:65` — `Entry{Name, Capability, Tier, Origin, License, Digest, Priority, Resident,
ResidentBytes, ...}` carries **no `Engine`/`Instruct` field**. `grep 'ngine'` over `services/router/*.go`
non-test/non-comment: **zero hits**. L1.3's doc property ("engine chosen per model, recorded honestly in the
manifest") has no frozen home to read; gating it would invent an `Entry.Engine` shape (§4/§6 forbidden). This
is the specific fact that would make me wrong if it flipped — it has not. `ResidentBytes` gave L2.6 a home;
nothing gives L1.3 one.

## Builder's HOLES — resolved / deferred

- **H2 (BLOCKING)** — agent app-facing HTTP API unspecified in `docs/`. Blocks L5 substance and the A03
  discharge of all 25 seams. **Deferred: Dave/`docs/` decision, not a build.** ([[a03-red-is-expected-ledger]])
- **Four `docs/05 §2` home holes** (seal/crypto L2.3, thermal-governor L0.6, `core/updater`, explicit
  `loadout`/`governor`) — standing docs holes, **deferred**, unchanged.
- **L0.6 / L2.3 / L1.2 LIVE-or-spike** — revival is a hardware/spike decision (real thermal curve; SE identity;
  the macOS sandbox mechanism, `docs/01 §8` / `docs/02 L1.2` still SPIKE-UNRESOLVED). **Deferred**, unchanged.

## Builder was right about

- Its refusal (in `REPORT-frontier-5`) to inherit REVIEW-26's "drained" verdict without re-running the
  struct/home discriminator itself against the tree — reading `router.Entry` at `router.go:65` first-hand and
  searching for the absent seal/governor types. That is exactly the standard this prompt sets for the reviewer,
  applied by the builder to the reviewer. Honoured, not merely noted — twice before (L2.5, then L2.6) that
  refusal-to-inherit surfaced a hidden det half; this loop it correctly finds none.
- A03 stays RED at 25 by design (governance-precedes-consumer ledger); exported **methods** correctly never
  entered it (A03 scans `fn.Recv == nil` only). Not greened, not alarmed.
  ([[a03-red-is-expected-ledger]], [[a03-method-blindspot]])

## My own errors this loop

None surfaced. The slice was chosen to be one not personally re-run in passes 20–26 (L2.2, L2.5, SPINE/s5,
L2.6, L3/l32, SPINE/s4, L4/l42), specifically to avoid the tree-identity trap where a converged reviewer
"verifies" by re-reading a slice whose result is already in context.

## Untracked triage

`PROMPT-BUILD.md`, `PROMPT-REVIEW.md`, `drive.sh` (harness scaffolding), `docs/reviews/*.md` (dated logs) — no
`.go`, `.gate`, or `mutants/` file smuggled in; none touch the frozen contract or the exam.

## Verdict

`DONE: D0 · L2.1 · L2.2 · L2.5 · L2.6 · L1.1 · SPINE S.1–S.6 · L3.1–L3.5 · L0.1–L0.5 · L4.1 · L4.2.` Build
green on go1.26.4, 25 scoped gates green with 123 mutant specs, fresh L0.1 slice 3/3 RED (exit 0), A03 RED at 25
by design, tree clean of product-code changes. No un-gated unit clears the shape+home bar without inventing an
unfrozen signature (L1.3 has no `Entry.Engine`; L2.3/L2.4/L1.2/L0.6 blocked at code/doc/spike level). **No gate
added, no mutant added — the frontier is drained and the block is external.** The next move is a `docs/`/
hardware decision (H2, a `docs/05 §2` home, the SE identity, or the L1.2 spike), not a build. 27 passes
converge; unblock is external.
