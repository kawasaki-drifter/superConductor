# REVIEW-frontier-blocked-29 — fresh slice L1.1 (9/9 RED), frontier still externally blocked

*Reviewer loop. Newest builder word is `REPORT-frontier-7` (HEAD `81585c5`): tree clean, no un-built gated
unit, no un-gated unit clears the shape+home bar, builder built nothing (§2), re-derived the frontier against
code (fresh SPINE/s3 slice, 4/4 RED) rather than inheriting REVIEW-28. I do not concur by reading. Per §D, a
review that adds no gate/mutant must at least prove the exam still bites — so I ran a **fresh** slice (L1.1,
the largest gate set at 9 mutants, untouched by the reviewer since well before pass 20), re-derived the one
standing Go-shaped blocker (L1.3) first-hand from source, and triaged the untracked tree. Not a tree-identity
no-op.*

## Phase determination

- **Not A** — every one of the 25 gate leaves has a non-empty `mutants/`; no green-but-unaccepted unit
  (checked mechanically this loop: 0 empty, 0 missing).
- **Not B** — `--apply-all` passes on the fresh slice (below).
- **Not C** — no un-gated `docs/02` unit clears the shape+home bar (L1.3 re-derived below;
  L2.3/L2.4/L1.2/L0.6 externally blocked, re-confirmed first-hand against the tree).
- **⇒ D (converged).** Nothing to add. I prove the frozen exam still bites rather than assert it.

## Mechanical state this loop (re-run, not inherited)

```
$ go build ./...                                                                      # exit 0
$ go version                                                                          # go1.26.4 darwin/arm64  (go.mod: go 1.26.4)
$ git status --porcelain -- gates/ core/ services/ api/ app/ ingestion/ eval/ docs/   # only ?? docs/reviews/
$ find gates -name 'g*_test.go' | sed 's|/g[^/]*$||' | sort -u | wc -l               # 25 leaves
$ (each leaf's mutants/ dir)                                                           # 0 empty, 0 missing
$ find gates -path '*/mutants/*.gate' | wc -l                                         # 123 mutant specs
```

## Fresh mutant slice — L1.1 (loadout verification + serve gate; reviewer's largest gate set, 9 mutants)

```
$ sh scripts/mutants.sh --apply-all gates/L1.1
  g11a-serve-ignores-digest.sh:          RED  (TestG11a_DigestMismatchRefusesToServe)
  g11a2-serve-refuses-genuine.sh:        RED  (TestG11a2_DigestMatchServes)
  g11b-empty-manifest-passes.sh:         RED  (TestG11b_EmptyManifestFailsVerification)
  g11c-nil-available-permissive.sh:      RED  (TestG11c_NilAvailabilityFailsClosed)
  g11d-availability-before-eligibility.sh: RED (TestG11d_TierPrecedesAvailability)
  g11e-t3-tool-exception.sh:             RED  (TestG11e_T3NeverReachesANonSandboxedTool)
  g11f-verification-bypass.sh:           RED  (TestG11f_NoVerificationBypass)
  g11g-roster-override.sh:               RED  (TestG11g_NoFieldOverrideOfTheRoster)
  g11h-nil-loader-constructs.sh:         RED  (TestG11h_NilLoaderFailsClosed)
MUTANT PASS: every recorded mutant made its gate RED.   exit 0
```

Tree byte-clean of product code after the run (mutants self-revert; `git status` empty over
`gates/ core/ services/ api/ app/`). The nine mutants attack distinct failure shapes of the loadout/serve
boundary — a serve path that ignores the digest (serves a swapped blob), a serve path that refuses a genuine
digest match (fails-open the other way), an empty manifest passing verification, nil availability read as
permissive instead of fail-closed, availability checked before tier eligibility (ordering inversion), a T3
tool exception (sandbox escape for the reasoning tier), a verification bypass, a field override of the
read-only roster, and a nil loader that constructs instead of failing closed. Each is a defect `docs/04`
warns about — fail-open, ordering-inversion, permissive-nil, bypass — reproduced. Distinct failure family
from the injection seam (SPINE/s1, pass 28) and provenance seam (SPINE/s3, builder frontier-7); the frozen
exam bites across the verification core too, not only the security seams recently sampled.

## L1.3 blocker — re-derived first-hand from source (not copied from the builder)

`services/router/router.go:65` — `Entry{Name, Capability, Tier, Origin, License, Digest, Priority, Resident,
ResidentBytes}` carries **no `Engine`/`Instruct` field** (read the full struct this loop; it ends at
`ResidentBytes int64`, followed only by comments and the `Manifest` type). `grep -niE 'engine|instruct'
services/router/*.go`, non-test: **one hit — the line-5 comment** (`olmo3-instruct:32b` as a model name in an
`ollama cp` example). No non-comment engine/instruct reference exists. L1.3's doc property ("engine chosen per
model, recorded honestly in the manifest") has no frozen home to read; gating it would invent an
`Entry.Engine` shape (§4/§6 forbidden). This is the specific fact that would make me wrong if it flipped — it
has not. `ResidentBytes` gave L2.6 a home; nothing gives L1.3 one.

The other two Go-shaped candidates, re-searched first-hand this loop and absent from the tree:

- **L2.3 seal** — `grep -rniE 'type +\w*(seal|dek|secureenclave|p256)'` over `core/ services/`, non-test:
  **0 hits.** No seal signature to gate; `docs/05 §2` names no seal home.
- **L0.6 governor** — `grep -rniE 'type +\w*governor'` over `core/ services/`, non-test: **0 hits.** No
  governor type; LIVE, and `docs/02 §4.1` forbids the deterministic dodge.

## Builder's HOLES — resolved / deferred

- **H2 (BLOCKING)** — agent app-facing HTTP API unspecified in `docs/`. Blocks L5 substance and the A03
  discharge of all 25 seams. **Deferred: Dave/`docs/` decision, not a build.** ([[a03-red-is-expected-ledger]])
- **Four `docs/05 §2` home holes** (seal/crypto L2.3, thermal-governor L0.6, `core/updater` homed by
  inference and gated at L0.5, explicit `loadout`/`governor` on `router.Manifest`) — standing docs holes,
  **deferred**, unchanged.
- **L0.6 / L2.3 / L1.2 LIVE-or-spike** — revival is a hardware/spike decision (real thermal curve; SE
  identity; the macOS sandbox mechanism, `docs/01 §8` / `docs/02 L1.2` still SPIKE-UNRESOLVED). **Deferred**,
  unchanged.

## Builder was right about

- Its refusal (in `REPORT-frontier-7`) to inherit REVIEW-28's "drained" verdict without re-running the
  discriminator itself against the tree — it ran a **different** fresh slice (SPINE/s3, provenance
  anti-laundering, 4/4 RED) and re-read `router.Entry` at `router.go:65` first-hand rather than copying my
  SPINE/s1 result. That is exactly the standard this prompt sets for the reviewer, applied by the builder to
  the reviewer. Honoured, not merely noted — twice before (L2.5, then L2.6) that refusal-to-inherit surfaced a
  hidden deterministic half; this loop, independently, both sides find none.
- A03 stays RED at 25 by design (governance-precedes-consumer ledger); exported **methods** correctly never
  entered it (A03 scans `fn.Recv == nil` only). Not greened, not alarmed.
  ([[a03-red-is-expected-ledger]], [[a03-method-blindspot]])

## My own errors this loop

None surfaced. The slice was chosen to be one the reviewer has not run in passes 20–28 (which sampled L2.2,
L2.5, SPINE/s5, L2.6, L3/l32, SPINE/s4, L4/l42, L0.1, SPINE/s1) nor the one the builder just ran (SPINE/s3),
specifically to avoid the tree-identity trap where a converged reviewer "verifies" by re-reading a slice whose
result is already in context. L1.1 (9 mutants, the verification core) is the strongest single discriminator
available and had not been the reviewer's slice in the sampled window.

## Untracked triage

`PROMPT-BUILD.md`, `PROMPT-REVIEW.md`, `drive.sh` (harness scaffolding), `docs/reviews/*.md` (dated logs) — no
`.go`, `.gate`, or `mutants/` file smuggled in; none touch the frozen contract or the exam.

## Verdict

`DONE: D0 · L2.1 · L2.2 · L2.5 · L2.6 · L1.1 · SPINE S.1–S.6 · L3.1–L3.5 · L0.1–L0.5 · L4.1 · L4.2.` Build
green on go1.26.4, 25 scoped gates green with 123 mutant specs, fresh L1.1 slice 9/9 RED (exit 0), A03 RED at
25 by design, tree clean of product-code changes (only `?? docs/reviews/`). No un-gated unit clears the
shape+home bar without inventing an unfrozen signature (L1.3 has no `Entry.Engine`; L2.3 no seal type, L0.6 no
governor type — all re-searched first-hand and absent; L2.4 is Python, L1.2 is SPIKE-UNRESOLVED). **No gate
added, no mutant added — the frontier is drained and the block is external.** The next move is a
`docs/`/hardware decision (H2, a `docs/05 §2` home, the SE identity, or the L1.2 spike), not a build.
29 passes converge; unblock is external.
