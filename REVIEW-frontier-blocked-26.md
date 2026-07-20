# REVIEW-frontier-blocked-26 — fresh slice L2.2 (8/8 RED), frontier still externally blocked

*Reviewer loop. Newest builder word is `REPORT-frontier-4`: tree clean, no un-built gated unit, builder built
nothing (§2). I do not trust that by reading. Per §D, a review that adds no gate/mutant must at least prove the
exam still bites against code — so I executed a **fresh** mutant slice not run in the last 8 passes, re-derived
the one standing Go-shaped blocker (L1.3) first-hand from source, and triaged the untracked tree. This is not a
tree-identity no-op.*

## Phase determination

- **Not A** — every one of the 25 gate leaves has a non-empty `mutants/`; no green-but-unaccepted unit.
- **Not B** — `--apply-all` passes (below).
- **Not C** — no un-gated `docs/02` unit clears the shape+home bar (L1.3 table below; L2.3/L2.4/L1.2/L0.6
  externally blocked, unchanged and re-confirmed in `REPORT-frontier-4`).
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

## Fresh mutant slice — L2.2 (append-only record; largest slice untouched since pass-17)

```
$ sh scripts/mutants.sh --apply-all gates/L2.2
  g22a-add-delete-method.sh:  RED  (TestG22a_RecordIsAppendOnly)
  g22b-add-corpus-write.sh:   RED  (TestG22b_NoCorpusWritePathAtRuntime)
  g22c-add-queryall.sh:       RED  (TestG22c_QueriesAreBounded)
  g22c-cap-bypass.sh:         RED  (TestG22c_QueriesAreBounded)
  g22c-limit-unbounded.sh:    RED  (TestG22c_QueriesAreBounded)
  g22c-topk-unbounded.sh:     RED  (TestG22c_QueriesAreBounded)
  g22d-skip-validate.sh:      RED  (TestG22d_AppendRefusesInvalid)
  g22f-second-file.sh:        RED  (TestG22f_OneFile)
MUTANT PASS: every recorded mutant made its gate RED.   exit 0
```

Tree byte-clean of product code after the run (mutants self-revert). The four distinct `g22c` mutations each
attack a different bypass of the bound (add unbounded `QueryAll`, remove the cap, unbounded limit, unbounded
top-k) and each independently reddens the same gate — the bound is guarded against more than one defect shape,
not one.

## L1.3 blocker — re-derived first-hand from source (not copied from the builder)

`services/router/router.go:65` `Entry{Name, Capability, Tier, Origin, License, Digest, Priority, Resident,
ResidentBytes}` — **no `Engine`/`Instruct` field**. `grep 'engine'` over the router pkg non-test/non-comment:
zero hits. L1.3's doc property ("engine chosen per model, recorded honestly in the manifest") has no frozen
home to read; gating it would invent an `Entry.Engine` shape (§4/§6 forbidden). This is the specific fact that
would make me wrong if it flipped — it has not. `ResidentBytes` gave L2.6 a home; nothing gives L1.3 one.

## Builder's HOLES — resolved / deferred

- **H2 (BLOCKING)** — agent app-facing HTTP API unspecified in `docs/`. Blocks L5 substance and the A03
  discharge of all 25 seams. **Deferred: Dave/`docs/` decision, not a build.** ([[a03-red-is-expected-ledger]])
- **Four `docs/05 §2` home holes** (seal/crypto L2.3, thermal-governor L0.6, `core/updater`, explicit
  `loadout`/`governor`) — standing docs holes, **deferred**, unchanged.
- **L0.6 / L2.3 / L1.2 LIVE-or-spike** — revival is a hardware/spike decision (real thermal curve; SE identity;
  the macOS sandbox mechanism, `docs/01 §8` / `docs/02 L1.2` still SPIKE-UNRESOLVED). **Deferred**, unchanged.

## Builder was right about

- Its refusal (in `REPORT-frontier-3`→resolved) to inherit a "drained" verdict without re-running the
  discriminator itself. `REPORT-frontier-4` re-derived the frontier against code rather than trusting
  `REVIEW-frontier-blocked-5`. That is exactly the standard this prompt sets for the reviewer, applied by the
  builder to the reviewer — honoured, not merely noted.
- A03 stays RED at 25 by design (governance-precedes-consumer ledger); exported **methods** correctly never
  entered it (A03 scans `fn.Recv == nil` only). Not greened, not alarmed. ([[a03-method-blindspot]])

## My own errors this loop

None surfaced. The slice was chosen to be one I had not personally re-run recently (last L2.2 exercise predates
pass-17), specifically to avoid the tree-identity trap where a converged reviewer "verifies" by re-reading a
slice whose result is already in context.

## Untracked triage

`PROMPT-BUILD.md`, `PROMPT-REVIEW.md`, `drive.sh` (harness scaffolding), `docs/reviews/*.md` (dated logs) — no
`.go`, `.gate`, or `mutants/` file smuggled in; `git status --porcelain -- docs/reviews/ | grep '\.(go|gate)$|mutants/'`
is empty. None touch the frozen contract or the exam.

## Verdict

`DONE: D0 · L2.1 · L2.2 · L2.5 · L2.6 · L1.1 · SPINE S.1–S.6 · L3.1–L3.5 · L0.1–L0.5 · L4.1 · L4.2.` Build
green on go1.26.4, 25 scoped gates green with 123 mutant specs, fresh L2.2 slice 8/8 RED (exit 0), A03 RED at 25
by design, tree clean of product-code changes. No un-gated unit clears the shape+home bar without inventing an
unfrozen signature (L1.3 has no `Entry.Engine`; L2.3/L2.4/L1.2/L0.6 blocked at code/doc/spike level). **No gate
added, no mutant added — the frontier is drained and the block is external.** The next move is a `docs/`/
hardware decision (H2, a `docs/05 §2` home, the SE identity, or the L1.2 spike), not a build. 26 passes
converge; unblock is external.
