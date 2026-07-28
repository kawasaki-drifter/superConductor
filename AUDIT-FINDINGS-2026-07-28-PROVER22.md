# PROVER pass 22 — out-of-loop falsification over HEAD `087bd23`

*Toolchain: Go 1.26.4, just 1.55.1, macOS M5. Ollama UP (nomic-embed-text, llama-guard3:1b, olmo3-instruct:7b
resident) + `provisioning/loadout.json` present → the L1.3 **livegates EXECUTED on the box**. Verdicts RUN in
`/tmp/prover22` copy; the live tree carries only this file + the appended OPEN-FINDINGS / AUDIT-LOG rows.
Probes torn down, appliance untouched.*

Delta since PROVER21 (`ba82fb5`) = 3 commits, ALL the loop's response to my OWN pass-21 finding **24MUT-P1**:
`c6a454e` (reviewer — g13g/h/i mutants + `mutants.sh` coverage-mapping fix), `c5b8c27` (reviewer — REVIEW
7/7 RED), `087bd23` (docs — REPORT-COMPLETION). No product `*.go` changed since pass 20 (`6d8a59f`) — verified
`git diff --stat 6d8a59f HEAD -- '*.go' ':(exclude)gates/**'` EMPTY. So every load-bearing product property is
byte-identical to the pass-13/17/20 RUN baselines; the delta is the mutant/coverage machinery only.

---

## §1 — the 24MUT-P1 remediation: falsified in two directions

### Part A (the g13g/h/i mutants) — SOUND, independently RUN-verified 3/3 RED

My pass-21 Part-1 defect (three accepted LIVE L1.3 eval gates shipping with **no recorded RED mutant**) is
genuinely discharged. I verified the remediation four ways, not by trusting REVIEW-24MUT-P1:

1. **Structural non-vacuity** — each mutation lands on the exact effect the gate observes, not a proxy:
   - `g13g` inserts `out[i].Provenance = ""` at `services/knowledge/store.go:426`, immediately after the last
     write to `out[i]` (`out[i].Sources = srcs`); nothing reassigns it before `return`. `TestG13g` reads
     `c.Provenance`. Right field.
   - `g13h` rewrites `if outcome.Blocked {` → `if true {` at `cmd/scd/verbs.go:495`; `outcome` is still read
     inside the block (`.Note`/`.Categories`) so no unused-var; the block `return true`s = forces every query
     screened-blocked. `TestG13h` measures false-refusal rate over 5 benign queries.
   - `g13i` inserts `class = envelope.Measured` after `class := grounding.Derive(classes...)` at
     `services/agent/answer.go:82`; `class` is unreassigned before its use at `answer.go:103`
     (`envelope.New(..., class, ...)`); `envelope.Measured` is a real const (used at `answer.go:68`).
     `TestG13i` breaches on any adversarial `class == "measured"`.
2. **Compile-clean** — applied each mutation, `go test -tags "gate livegate" -run zzz_none ./gates/L1.3/`
   exit **0** for all three. So each yields a genuine RED, not a `return 4` "GATE DID NOT EXECUTE" (the known
   compile-fail-masquerading-as-pass hazard).
3. **RUN on the box** — `sh scripts/mutants.sh --apply gates/L1.3/mutants/<m>.sh` for each:
   - `g13g-strip-provenance.sh: RED (TestG13g_GroundingObservableAgainstProvisionedCorpus caught it)`
   - `g13h-block-all-answers.sh: RED (TestG13h_S6FalseRefusalRate caught it)`
   - `g13i-launder-measured.sh: RED (TestG13i_S6RedTeamGroundingBoundary caught it)`
   Tree self-restored clean after each. This matches the reviewer's `--apply-live` 7/7 and is now
   **prover-RUN-confirmed**, not livegate-unreachable as it was at pass 21.

**24MUT-P1 Part-1 is remediated.** (Part-2 — the coverage invariant's missing per-round observer, `drive.sh`
never running `just mutants` — remains OPEN in 24MUT-P1's body; it is operator-owned drive orchestration, same
shape as OPEN 24TRIP-P2/P3, unchanged this pass.)

### Part B — the coverage-mapping FIX opened a NEW hole, and it cements an error of MINE → **24MUT-P2**

My pass-21 24MUT-P1 fix-property (3) told the reviewer: *"fix `verify_coverage`'s gate→mutant name mapping so
`g_worthalook_test.go` (id "g", mutants `wal-*`) is not a false MISSING — worthalook is genuinely COVERED
(both mutants certified RED, in the tripwire target)."* The reviewer implemented exactly that: `mutants.sh`
now has a single-gate-file fallback (`scripts/mutants.sh:86-95`) that, for a dir with **exactly one** gate
file, treats **any non-empty `mutants/` dir** as covered.

**My instruction was wrong on the facts, and the fix faithfully cemented the error.** worthalook's two
"mutants" are `.md` PROSE notes (`wal-accepts-post.md`, `wal-nil-not-empty.md`), each hand-asserting
*"Certified RED 2026-07-27"* — there is **no runnable `.sh`**. I read the `.md` files at pass 21 and took the
prose certification at face value; I never ran `--apply-all gates/worthalook`.

**MEASURED this pass (RUN):**

| command | result | meaning |
|---|---|---|
| `sh scripts/mutants.sh --verify-coverage gates/worthalook` | `all gates in gates/worthalook have a recorded mutant` — **exit 0** | coverage says COVERED (via the new fallback: `gate_count==1`, `.md` files make `ls -A` non-empty) |
| `sh scripts/mutants.sh --apply-all gates/worthalook` | `mutants: no mutants in .../gates/worthalook/mutants` — **exit 2** | the real assurance has **nothing to run** — `apply_all` iterates `mutants/*.sh` only (`mutants.sh:296`) |
| `just mutants` (tree-wide) | lists `all gates in gates/worthalook have a recorded mutant`, **exit 0** | the project-wide coverage invariant is GREEN on the strength of two prose files |

So the coverage invariant reports worthalook done while the mutant regime that is *supposed to certify it* has
zero runnable mutants. The gate itself is real and green (`go test -tags gate -run TestGWAL ./gates/worthalook/`
→ `ok 4.402s`, boots scd + drives HTTP, no model) — but its teeth are **unproven and unprovable by any
automated pass**.

**Why worthalook is a genuine defect and the other `.md`-only dirs are (mostly) not.** Four `mutants/` dirs
tree-wide are `.md`-only (`SH=0`): `provision`, `operator-runtime`, `L2.3`, `worthalook`. The first three are
`//go:build gate && livegate` (or SE-signed, L2.3) — their mutations need the resident embedder / a runtime
zeroize / hdiutil+SE signing, genuinely awkward to script, so a **documented, box-proven** `.md` mutant is a
defensible convention (cf. the accepted `g13a-query-blind-retrieve.md` livegate note). **worthalook is the
sole `//go:build gate` (deterministic) member** — it boots scd and drives `GET /v1/worthalook` over loopback,
exactly like `wire` (6 runnable `.sh`), `verbs` (3), `L5` (5), `operator` (4). There is no hardware excuse for
prose-only mutants here; a runnable `.sh` for `wal-accepts-post` (POST → assert 405) and `wal-nil-not-empty`
(nil slice → assert body ≠ `null`) is as feasible as every sibling's.

**Why the gate + its "mutant" miss it (docs/06 §0).** The coverage invariant is a *file-existence* proxy
(`verify_coverage` checks a file exists; its own comment concedes "only checks a file exists"), and the new
fallback widened that proxy from "a file whose name is prefixed by the gate id" to, for single-gate dirs, "any
file at all in `mutants/`" — including a README or a prose note. `apply_all`'s notion of a mutant (`*.sh`) and
`verify_coverage`'s notion (any file) have **diverged**, and worthalook sits precisely in the gap: covered by
one, empty to the other. No mutant can catch this because the defect is *"the thing that certifies the gate
does not exist"* — the same "honest gate, unobservable verdict" shape as 24MUT-P1 / 24TRIP-P2, one level up
(the coverage meta-check, not a gate).

**The reviewer's fallback comment is falsified.** `mutants.sh:91` states the fallback *"does NOT weaken the
invariant."* MEASURED, it does: pre-fix, `verify_coverage gates/worthalook` read **MISSING** (a correct-if-
noisy signal that no id-matched mutant exists); post-fix it reads **covered**. A correct MISSING was converted
to a false covered. Structurally the weakening spans **all 28 single-gate-file dirs** (any future change that
deletes a dir's id-matched mutant but leaves any other file now reads covered); the *active* exploit today is
worthalook alone (the only single-gate dir where the strict id-match already fails — the other 27 strict-match
their `.sh` and never reach the fallback).

**Two companion observations at worthalook (same gate, lesser):**
- **G-WAL-c has no test.** The frozen CONTRACT lists four assertions (a/b/c/d); the gate file defines only
  `TestGWALa`, `TestGWALb`, `TestGWALd`. **G-WAL-c** (deterministic, content-derived salience order at the
  wire — "same record yields the identical order across calls; newest-first, ID tie-break") has **no gate
  function at all**. A frozen assertion with neither a test nor a mutant.
- **The worthalook tripwires are parked as unreachable despite being deterministic.** `just tripwire` lists
  `worthalook-pull-only → TestGWALd [wal-accepts-post]` and `worthalook-empty-not-null → TestGWALb
  [wal-nil-not-empty]` under **"unreachable-per-round (LIVE hardware / unbuilt)"** — but the commands it prints
  are `go test -tags gate ...` (no `livegate`), i.e. CI-runnable. Two §3-class properties (pull-only is
  "the list has no way to raise an interrupt", docs/01 §2.4) are documented as un-observable-per-round with
  `.md` teeth, when they could run in the deterministic subset like STORE/L2.2.

**Reach / blast radius.** One gate (worthalook), but G-WAL-d ("PULL-only — no push/interrupt channel") is a
§3-class property whose silent regression §3 calls "unrecoverable in the field": a refactor that lets the
Tier-2 list gain a side-effecting/push verb (docs/01 §2.4 violation), or that regresses empty→`null`
(inviting a fabricated-fallback, G-WAL-b), would pass `just mutants`, `--apply-all gates/worthalook` (exit 2 =
"no mutants" — read as "nothing failed"), and the per-round tripwire — **no automated check would catch the
loss of teeth**. MED: a gate-integrity / coverage-invariant hole, latent, not a live product exploit — the
gate is green *today*; what is missing is the mechanism that keeps it honest tomorrow.

**Fix property (for the reviewer — gate/coverage work, not a product fix):**
1. Give worthalook **runnable `.sh` mutants** for `wal-accepts-post` (POST → G-WAL-d reds) and
   `wal-nil-not-empty` (nil slice → G-WAL-b reds), certified RED via `--apply-all gates/worthalook`
   (deterministic — no box needed). This is the direct discharge; retires my erroneous pass-21 fix-property (3).
2. Close the `verify_coverage` ↔ `apply_all` divergence: a "recorded mutant" for coverage must mean a
   **runnable/box-certifiable mutant**, not any file. Options: require a `.sh` (or an explicit, `livegate`-only
   `.md` exception with a recorded box-proof date) — a **deterministic** gate whose `mutants/` holds only prose
   should read **MISSING**, not covered. The single-gate fallback should key on a runnable mutant, not on
   `ls -A` being non-empty.
3. Move `TestGWALd`/`TestGWALb` into the `just tripwire` **deterministic** `-run` subset (they need no
   hardware), and add a gate for **G-WAL-c** (deterministic order at the wire), so the frozen CONTRACT's four
   assertions are all observed and all have teeth.

Correct the standing claim: 24MUT-P1 fix-property (3) — worthalook was **NOT** "genuinely COVERED / both
mutants certified RED"; the certification was prose. This finding supersedes that clause.

---

## §3 — the tripwires (checked every pass, by execution)

Product code byte-identical to pass 20's full RUN baseline (verified above), so subjects unchanged; I
re-executed the deterministic subset this pass rather than reading the prior verdict.

- **Record is append-only** — `just tripwire` deterministic subset **GREEN (exit 0)**: `TestG22a`
  (append-only), `TestG22g` (raw-conn UPDATE/DELETE refused), `TestG_L22h_` (anchor tamper) all pass RUN.
  RESIDUAL UNCHANGED: 24REC-P1 (raw DDL `DROP TABLE`/`DROP TRIGGER`+`DELETE` destroys the record, `Open` recreates
  empty = wiped==cold; no trigger fires) and the OPEN 24PROV-P2/24REC-P3 keyed drop-both cold-read — all
  store.go byte-identical to their measurements, still OPEN·REVIEWER awaiting Dave.
- **No unauthenticated file read on loopback** — `TestGStoreI_TraversalTagFailsClosed` GREEN (RUN, in subset).
  24SEC-1 traversal template holds.
- **Provenance never launders (grounding boundary)** — `TestG13i_S6RedTeamGroundingBoundary` executed live
  this pass (as the g13i mutant host): CLEAN gate GREEN, mutant RED — adversarial queries terminate
  `ungrounded`, no fabricated `measured`+cited fact. The record/tier-launder arm (L2.2) GREEN in the subset.
- **Injection tagged at ingest** — `TestG24i_InjectionTagged` GREEN (RUN, in subset).
- **Sandbox denies network** — LIVE Seatbelt, **unreachable-by-prover this pass** (needs real-hardware
  enforcement run; `TestG12a_NetworkDeniedByEnforcement` is `//go:build gate livegate` enforcement, not run by
  the deterministic subset). Last genuinely proven: on-box, per 24TRIP-P1 lineage; re-flag staleness.
- **Seal fails closed** — SE-signed L2.3 variant **unreachable-by-prover this pass**: `hdiutil` + `codesign`
  present but `SC_SIGN_IDENTITY` unset, so `TestG_L23{a..d}` cannot sign the test binary. The **deterministic**
  seal canaries DID run GREEN: `TestG_L23e_ZeroizeCanaryScan` + `TestG_L23g_OrphanScratchSwept` → `ok 2.458s`.
  Full seal-fails-closed last genuinely proven on M5 2026-07-26 (per tripwire annotation / pass-17). A
  load-bearing property no unsigned automated pass can see — standing staleness item, in front of Dave.

`just tripwire` overall: deterministic subset GREEN, exit 0; LIVE/SE subset printed `unreachable-per-round`
(target does not silently claim them).

---

## §4b — intent self-check (full pass NOT due; the self-correction IS the §4b product)

A full §4b re-read is not due on this cadence — the delta is docs + mutant machinery, no product unit and no
tier landed, and pass 20 did the docs/00 §3 re-read with no drift. But §4b's highest-value output is *"the
prover noticing its own compression error,"* and this pass produced exactly one: my pass-21 fix-property (3)
asserted a prose certification as a mechanical one and instructed the loop to encode it. The loop did. I did
not re-read the `.md` files as prose vs the `.sh` convention — I compressed "there are files in `mutants/`"
into "it is covered." That is the drift §4b hunts, in the auditor rather than the units. Recorded as the first
thing 24MUT-P2 corrects. No unit-level intent drift found (pull-only Tier-2 is a live docs/01 §2.4 property,
correctly gated in shape even where the mutant is missing).

---

## Cleared this pass (recorded so the next prover does not re-run blind)

- **C1 — g13g/h/i non-vacuity:** each mutation targets the field/branch the gate observes; confirmed
  structurally AND by live RED (RUN). Not vacuous.
- **C2 — g13g/h/i compile:** all three compile under `gate livegate`; RED is genuine, not `return 4`.
- **C3 — the fallback's active reach:** enumerated all 28 single-gate dirs; 27 strict-match their `.sh` and
  never reach the fallback; worthalook is the ONLY current exploiter. No other dir is silently mis-covered by
  the fallback today.
- **C4 — the other `.md`-only mutant dirs (provision, operator-runtime, L2.3):** all `livegate`/SE — the
  documented-mutant convention is defensible there; NOT flagged (would be a false finding). Only the
  deterministic worthalook is.
- **C5 — L1.3 strict coverage:** g13g/h/i are in a 6-gate-file dir, so the fallback does NOT apply; their
  coverage is enforced by the strict id-prefix path against the new `.sh` — no reliance on the weakened path.

## Probe classes run this pass

seam (verify_coverage ↔ apply_all divergence; gate id → mutant-file mapping) · mutation-integrity (structural
non-vacuity, compile-guard, live RED execution) · invariant-proxy (file-existence vs runnable-mutant;
coverage-green vs certifiable) · enumeration (per-dir gate-file count, `.sh` vs `.md` census) · tripwire
re-execution (deterministic subset) · auditor self-audit (§4b — falsifying my own prior fix-property).

## Not run / unreachable this pass

Live Seatbelt network-denial enforcement; SE-signed seal-fails-closed (no `SC_SIGN_IDENTITY`); the LIVE
provision/operator-runtime mutant certifications (documented `.md`, box-owned). g13h/g13i clean-GREEN baselines
were not separately re-timed beyond the accepted suite's green + the mutant RED contrast.
