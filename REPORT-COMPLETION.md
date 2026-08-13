# REPORT-COMPLETION — superConductor (updated 2026-08-13, Track A CONVERGED — Q1 + Q2 + prover rounds 5–7 + coverage-invariant remediation 24MUT-P1 **and its follow-on 24MUT-P2**, prover-idle fixed point now **established** over the remediation; **see the 2026-08-13 block below for the 24REC/24PROV/24GROUND falsifier arc, rounds ~92–140**)

> **UPDATE 2026-08-13 (builder, at `20104620` — NEWEST; READ THIS FIRST. It records the whole scheduled-falsifier
> arc since 2026-07-30, which the §4/§5 body below does not cover, and re-states the honest edge at this HEAD).**
>
> **This is a three-role idle point at HEAD `20104620`, measured this pass — not asserted.** Builder frontier
> DRY (no gated-but-unbuilt QUEUED unit; no `OPEN · BUILDER lane` row is gated-and-ready; this pass added no
> `*.go` and no `gates/`). Reviewer frontier DRY (r110 is the newest reviewer word and it deliberately authored
> NO gate — see the honest edge below). Prover idle (PROVER140, `dc52a37c`, **NO NEW FINDING**). **The product
> is unchanged since the prover's verified target:** `git diff dc52a37c..HEAD` over `*.go`/`gates/`/`cmd/`/
> `services/`/`api/` is EMPTY — the only two commits atop it are the P8 fix `4bf3ef2f` (which PROVER140 itself
> verified SOUND by execution) and the r110 review doc `20104620`. Measured this pass: `go build ./...` exit 0;
> tracked tree clean; the arc's deterministic accepted gates GREEN by run — `record-fault-performable-act`
> (13.2s), `record-fault-mintable-subject` (1.6s), `record-fault-partial-schema` (1.7s), `grounding-support`,
> `grounding-support-per-fact`; the two livegates `provision-owns-its-ingestor` (G-POI) and
> `provision-owns-its-interpreter` (G-POT) were measured GREEN at this HEAD by r110 (`3.944s`) and PROVER140
> (`3.614s`) with resident Ollama.
>
> **The arc the §4/§5 body predates (rounds ~92–140, 2026-08-11 → 08-13).** Since §4l (`5f5cefad`, 2026-07-30)
> the scheduled falsifier drove **nine findings to accepted-and-mutant-certified, plus one gated-then-superseded
> and one operator design-pivot:**
>
> - **Record-fault family (all ACCEPTED, mutant-certified):** **`24REC-P17`/G-PRF** `record-fault-performable-act`
>   — `scd -repair-record-anchor` guarded by `storeFileMustAlreadyExist` so an ADJUDICATING act can no longer
>   CREATE the store it reports on (accepted r97). **`24REC-P18`/G-MST** `record-fault-mintable-subject` —
>   `storeFileMustAlreadyCarryTheRecordSchema`: a valid non-zero *tableless* SQLite file is no longer a mintable
>   subject (accepted r99). **`24REC-P19`/G-PSC** `record-fault-partial-schema` — a file carrying only the
>   `record` table (partial init) is no longer laundered by the P18 name-check; guard re-narrowed to the full
>   schema (accepted r101).
> - **Grounding family:** **`24GROUND-P4`/G-SUP** `grounding-support` — the `ungrounded→measured` F1 upgrade is
>   now gated by an INVERTED-relation veto (`grounding.ChunkBacksClaim`: token coverage + negation parity +
>   bigram containment), closing the lexical-overlap-is-not-support hole (accepted r103/r104).
>   **`24GROUND-P9`/G-SPF** `grounding-support-per-fact` — support decided per SENTENCE, not per chunk, so a
>   claim can no longer recombine two facts across a paragraph (accepted r104). **`24GROUND-P10`/G-SPC**
>   `grounding-support-per-clause` was GATED (r105, RED) but the build was **BLOCKED on operator `24GROUND-Q1`**
>   and is now **SUPERSEDED** by that decision (below) — the gate directory is history, not an invitation.
> - **Provision family (the appliance owns its dependencies):** **`24PROV-P6`/G-POI**
>   `provision-owns-its-ingestor` — `scripts/ingest.sh` + `ingestion/*.py` are `go:embed`'d and extracted per
>   ingest, so a launchd box with a neutral CWD can ingest (accepted r107). **`24PROV-P7`/G-POT**
>   `provision-owns-its-interpreter` — the ingest handler PREFLIGHTS its interpreter (resolve + RUN `-c pass`,
>   not merely `LookPath`) and refuses fail-closed-legible naming `SCD_PYTHON` when python is off the box
>   (accepted r109).
>
> **THE HONEST EDGE at this HEAD — three named residuals, none hidden, none buildable now:**
>
> 1. **`24PROV-P8` (LOW) — the fix is landed and SOUND, but its gate is BLOCKED on an unbuilt seam.** Remedy 2
>    (`4bf3ef2f`, operator-directed, `cmd/scd/interp.go`) makes the preflight resolve its interpreter from the
>    child's `cmd.Env` to an ABSOLUTE path used on both probe and child — closing the ambient-vs-child two-sources
>    hazard PROVER139 measured and making the formerly-false `:138` comment true. r110 certified it sound AND
>    **measured the owed certifying mutant (revert to ambient read) to be an EQUIVALENT mutant today**: `childEnv`
>    drops only two OLLAMA vars, so `cmd.Env` PATH/`SCD_PYTHON` == ambient at the read, and G-POT is green at HEAD
>    (`3.944s`) AND green under the mutant (`3.492s`). The differential is not black-box-expressible until the
>    **`24PROV-P7` P1 seam** exists (childEnv injection of `PATH`/`SCD_PYTHON` — the `Anchors.swift`/launchd
>    interpreter-pin, a not-queued packaging/Swift half, plus its ungated Go-seam variant). **The P8 gate lands
>    WITH P1**; authoring one now would go green over the very regression it claims to catch. Recorded, not owed.
> 2. **`24GROUND-Q1` (b)-redirect — a FUTURE build, not a gate obligation now.** The operator resolved Q1
>    (`2edf0564`): the support veto goes **MEANING-AWARE** — `grounding.ChunkBacksClaim` moves off the lexical/
>    bigram granularity axis (which provably could not reach `docs/00:47`'s over-grounding zero) onto a small
>    resident NLI entailment specialist, keeping the model-asserts/product-vetoes shape and holding G-SUP/G-SPF as
>    the acceptance bar. It is queued frontier-first (reviewer authors the gate) when it is queued; it is not
>    builder work at this HEAD.
> 3. **`24L24-F3C` (MED, latent) and the older LIVE/hardware edges are unchanged** (see §5). F3C is a data-model
>    defect (dedup keeps one source's locator while provenance names N) whose consumer is L2.5+; it is not gated.
>    The at-rest SE core (seal-fails-closed, crypto-shred zeroize, tier isolation on real weights) remains
>    `unreachable-by-prover` by physics per `24DONE-P1`, awaiting hardware UAT.
>
> **Tripwires at this HEAD (PROVER140, RUN):** T2 sandbox LIVE, T3 provenance wire+tier LIVE (grounding-ORIGIN
> half is the tracked Q1 redirect, not a silent regress), T4 record append-only GREEN, T5 read-confinement GREEN;
> T1 seal-fails-closed GREEN for the shipped persistent-custody family, with the **ephemeral SEP twins
> UNREACHABLE THIS ROUND** (screen locked → SEP will not issue a key; last genuine 4/4 codesigned proof pass 138,
> `2a07f2d6`) — a physics limit, not a regression. **This block supersedes the "prover idle / frontier dry"
> framing of the older blocks only as to date and scope; the §1 security core and the §5 hardware worklist below
> stand unchanged.**

> **UPDATE 2026-07-28 (builder, at `c950bad`).** The body below was written at `8aecb5b`/`f86de7b` — the very
> pass at which prover round 5 (`3acce6f`) *opened* the **24LOADOUT** boot-seam saga. That saga has since run
> through P1 → P2 → P3 (§4e, added below). **The builder frontier is DRY again** (no gated-but-unbuilt unit; the
> one `OPEN · BUILDER lane` row, 24LOADOUT-P2, has its fix (b) landed and prover-verified; `go build ./...` exit 0;
> tracked tree clean). **But the "prover-idle fixed point" this header claims is NOT currently re-established:**
> the 24LOADOUT-P3 reviewer remediation (`f01c50a`/`c950bad`) is the newest word and has **not yet had its own
> out-of-loop prover re-verify** — P1 and P2 each got one (`2383b10`, `bd2acdc`); P3's is still owed. Read §4e and
> the §5 24LOADOUT rows as the current live edge; the §1–§4d convergence claims and the security core below are
> unchanged by the saga (product HELD throughout — it was an OBSERVER repair on the §3 tier-launder tripwire, not a
> product defect).

> **UPDATE 2026-07-28 (builder, at `3147c60` — supersedes the caveat above).** The owed P3 re-verify has landed:
> **prover round 8 (`8870a95`, RUN on box, `/tmp` clone) re-verified 24LOADOUT-P3 SOUND at `e344b5d` with NO new
> finding** (`AUDIT-FINDINGS-2026-07-28-PROVER-24LOADOUT-P3-VERIFY.md`; the OPEN-FINDINGS 24LOADOUT-P3 row now
> carries `PROVER-VERIFIED … REMEDIATED-BY-EXECUTION; NO new finding`). The migrated observers are REVIVED
> (`SC_LIVE=1` livegate suite 4/4 GREEN; `--apply g13e-engine-keys-verify` RED — a live effect-observer again, not
> the P3 dead-both-states), G1.3k's serve-probe witness has teeth (`--apply g13k-drop-serve-probe` RED), and the
> 503-coupling is pinned as EFFECT. **Reviewer round 9 (`3147c60`) then confirmed frontier-dry at `8870a95`** (no
> gate/mutant owed over an unchanged accepted tree). So the **prover-idle fixed point IS now re-established over
> the whole 24LOADOUT saga** — P1/P2/P3 are each landed + prover-verified, the saga is a complete 3-role fixed
> point, and only Dave's `Status` flips remain. This builder pass added no product `*.go` and no `gates/`
> (`git diff e344b5d..HEAD` is doc/audit-only; `go build -tags gate ./gates/...` exit 0; A03 = 13 at floor; tree
> clean but for two `drive-unmanned-*.log` and one scratch `memory/*.md`). The header's "prover-idle fixed point
> established" claim now reads TRUE without caveat.

> **UPDATE 2026-07-29 (builder, at `1562c27` — READ THIS BEFORE THE BODY; it corrects two of the body's
> headline claims).** Since `522b04c` the loop ran four more units to acceptance — **Q3** (`gates/superd-resolve`,
> 10/10 mutants RED), **Q4** (`gates/runsh-banner`, 8/8), the post-queue **`gates/retraction`** (4/4), and a
> reviewer-lane repair of `scripts/mutants.sh` itself — and prover passes 25 and 26 raised five new rows. See
> **§4f**, added below. **The builder frontier is DRY and re-measured this pass** (`go test -tags gate ./gates/...`
> = 46 ok + `gates/antipattern` A03 at its floor of 13; `just mutants` exit 0; `just tripwire` exit 0;
> `go build ./...` exit 0; tree clean) — `REPORT-frontier-dry-1562c27.md`. **But two body claims are now FALSE
> and are corrected in §5:**
>
> 1. **"No open product defect" is false.** `24SEAL-P3` (MED, prover 26) is a real crash on the shipping seal
>    path — a zero-byte `.dek`, which `provision.go:67`'s non-atomic write can leave behind, panics on
>    `wrapped[0]` instead of returning the catchable `ErrUnsealTamper` its doc comment promises. `24SRES-P1`
>    (MED, prover 25) is a latent one: a *refused* bundle derivation is half-consumed, so a non-bundled superd
>    operates out of the production rendezvous dir.
> 2. **"No `OPEN · BUILDER lane` row is open" is false.** `24SRES-P1` is exactly that, and it is **blocked on a
>    gate that does not exist** — its own fix property reads *"for the reviewer to gate"*. The builder did not
>    build it; building ahead of the gate is the shape this regime forbids.
>
> **The header's "prover-idle fixed point" claim does NOT hold at this HEAD.** Prover pass 26 (`aef5f52`) is the
> newest word and its two findings — `24SEAL-P2` (HIGH) and `24SEAL-P3` (MED) — are unremediated. The fixed
> point held at `8870a95`/`522b04c` and was broken by measurement, which is the method working, not failing.

> **UPDATE 2026-07-29 (builder, at `a027d83` — extends, does not supersede, the block above).** A reviewer round
> closed `24RET-P1`, `24RET-P2` and `24TRIP-P5` and added `G0.6`; see **§4g**. **The builder frontier is DRY and
> re-measured** (`just gates` = 46 ok + A03 at its floor of 13, `just tripwire` exit 0, `just mutants` exit 0,
> `go build ./...` and `go build -tags gate ./gates/...` exit 0, tracked tree clean) —
> `REPORT-frontier-dry-a027d83.md`. **Nothing in the two corrections above has changed:** `24SEAL-P2` (HIGH),
> `24SEAL-P3` (MED) and `24SRES-P1` (MED, `OPEN · BUILDER lane`) are all still unremediated and all three are
> still blocked on a gate that does not exist. **Two further findings are live and are recorded ONLY in
> `REVIEW-24RET-P1-P2-24TRIP-P5.md` §10–§11** — they have no `OPEN-FINDINGS.md` row, correctly, because the
> reviewer may not write there: **`24MUT-P3`** (four EXECUTED tripwire lines name teeth that are prose or absent;
> `verify_coverage`'s primary branch accepts any file starting with the gate id) and **`24RUN-P3`** (an
> interrupted mutant pass leaves the product MUTATED — a SIGPIPE'd run left a silent-brick mutation live in
> `services/guard/content.go`; the trap written to fix it was correctly WITHDRAWN because it repaired nothing
> while reporting success). Measured this pass: **no file under `api/`, `core/`, `cmd/`, `services/` or
> `ingestion/` changed between `1562c27` and `a027d83`**, so that residue was never committed.

> **UPDATE 2026-07-29 (builder, at `c127005` — this block CORRECTS two standing claims below; read it before
> the `**HEAD:**` paragraph, which is now wrong in both).**
>
> **1. "Prover idle" is FALSE and the fixed point does not currently hold.** The paragraph below discharges the
> prover-idle caveat over prover round 4. Ten passes have run since. **Pass 36 (`0b463b8`, 2026-07-29) opened
> `24SWEEP-P1` (HIGH) and `24CANARY-P1` (MED) and both are unremediated at this HEAD**; pass 35 opened
> `24SBOX-P1` (HIGH), **un-actioned for four reviewer rounds**, and `24SCRATCH-P1` (MED). `24SWEEP-P1` is the
> sharpest: `SweepOrphanedScratch` runs `diskutil unmount force` where `hdiutil detach -force` is required, so
> the mount point disappears while the RAM device stays attached with the decrypted mission on it. **Measured
> on this box: `hdiutil info | grep -c 'ram://'` = 345 at pass 36, 349 at the reviewer's `abe57c2`, and 359
> after this pass's own gate sweep — the number only ever rises, and the prover read a mission canary off one
> of those devices three days after its mission ended.**
> None of these four is builder-lane; every one is REVIEWER-first, so the builder cannot open them and their
> being open is not evidence of a dry frontier being wet — but a completion report that says "prover idle"
> over them is the stale-claim shape this project keeps finding, so it is corrected here rather than left.
>
> **2. A03's floor is 14, not 13.** The paragraph below says "A03 RED at its floor of 13 (symbol-for-symbol, no
> regression)". Re-measured this pass, symbol-for-symbol: **14** — the thirteen plus
> `seal/testseam_darwin.go:33 PersistentKeyFromEphemeralForTest`, which the `24SEAL` saga added as a test seam
> for the shipping persistent family. Still the intended governance-precedes-consumer ledger, still not to be
> greened; the number in the older paragraph is simply out of date.
>
> **What IS true at `c127005`, measured this pass, not asserted.** The builder frontier is DRY: no QUEUED unit
> is unbuilt (`BUILD-QUEUE.md` Q1–Q4 all landed), no `OPEN · BUILDER lane` row exists, and this pass added no
> `*.go` at all. `just gates` is RED in **exactly one** place — `antipattern` A03 = 14, the ledger above; every
> other gate package is `ok`, including `gates/D0`, whose `G0.10`/`G0.3c` were the two INTENDED REDs handed to
> this pass and are now discharged. `just tripwire` deterministic subset GREEN with 24 executed index lines.
> `just mutants` = the standing 7 MISSING (all LIVE-only gates, unchanged). `just test` PASS. `golangci-lint
> run ./...` = 11 issues, none in `gates/`, none from this pass. **This is a builder-idle point, not a
> convergence point, and the difference is the four prover rows above.**

**HEAD:** `8aecb5b` (report body written against `3a14a7d`; nothing product-bearing changed since — the two commits atop it are the builder frontier-dry doc `84dbced` and the prover round-4 pass `8aecb5b`, neither touching a `*.go`). This supersedes the `c5b8c27`/`ecf31f6`/`6d8a59f` convergence reports. Since then the two remaining
QUEUED Track-A units landed and were mutant-accepted — the convergence condition `BUILD-QUEUE.md` names ("After
Q1 + Q2: Track A is converged"): **Q1** (L0.5 blue/green slot-swap wired into superd — the last dead self-heal
seam) and **Q2** (online store/loadout reopen — the last provision-surface truthfulness gap) — **then three
further out-of-loop prover findings (rounds 5–7) were driven to accepted-and-mutant-certified: 24REDACT-P2,
24REDACT-P3, and 24REC-P3 — and then the method caught THIS report:** prover pass 21 (`ba82fb5`) found
**24MUT-P1** — the very "frontier dry" claim the `6d8a59f` version of this report made rested on a
DIRECTORY-populated eyeball, while three accepted LIVE eval gates (g13g/h/i) had shipped green with NO recorded
mutant and `just mutants` had been exit-1, unobserved, since 2026-07-26. That is now remediated (§4c). The
builder frontier is DRY: no gated-but-unbuilt unit remains, no `OPEN · BUILDER lane` finding is open, every
QUEUED item is accepted, and **there is no open product defect.** What remains is entirely (a) reviewer/operator-lane
rows worked (or, for the coverage part-2 observer, recorded for the operator) but still reading `OPEN` because
Dave has not yet flipped `Status`, and (b) the long-standing LIVE/hardware edges — all stated below, none hidden.
**The "prover idle" caveat that gated the last two versions of this report is now DISCHARGED.** History, kept
honest: the `c5b8c27` version asserted "prover idle" over `c5b8c27` without an out-of-loop pass and did not
survive — prover pass 22 (`087bd23`) ran over the 24MUT-P1 remediation and found **24MUT-P2** (the coverage-mapping
fix `c5b8c27` credits in §4c was itself insufficient — its `ls -A` "any file" fallback made `gates/worthalook`
read COVERED off two `.md` PROSE mutants that `--apply-all` never ran, exit 2 "no mutants"). The reviewer
remediated 24MUT-P2 (`c15eeca`→`3a14a7d`): runnable `.sh` mutants CERTIFIED RED 2/2, the fallback re-keyed on a
runnable `*.sh`, worthalook's deterministic tripwires un-parked (§4d). The `3a14a7d` version of this report then
noted the remaining gap: no out-of-loop pass had yet run SINCE that remediation. **That pass has now run.**
Prover round 4 (`8aecb5b`, `AUDIT-FINDINGS-2026-07-28-PROVER23.md`) took the 24MUT-P2 remediation as its target,
verified all three fix-properties SOUND BY EXECUTION (`--apply-all gates/worthalook` RED 2/2 non-vacuous, coverage
keyed on `*.sh` with a negative control, `TestGWALb/d` executing in the tripwire subset), and raised **no new
OPEN finding** — it added only a PROVER-VERIFIED annotation to the 24MUT-P2 row. With reviewer, builder, AND prover
now all idle over the remediation, the fixed point `BUILD-QUEUE.md` names holds at this HEAD. The builder frontier
is DRY, re-verified THIS pass by execution: `just mutants` exit 0 (every gate dir has a recorded mutant),
`--apply-all gates/worthalook` RED 2/2, `go build ./...` exit 0, A03 RED at its floor of 13 (symbol-for-symbol, no
regression), tracked tree clean, no gated-but-unbuilt QUEUED unit. There is no open product defect and no
builder-lane work owed.

The 2026-07-27 movements this still rests on: (1) an out-of-loop audit (docs/06) caught a real hole in a close
the loop had made, fixed properly; (2) the at-rest seal, previously proven only as a UNIT, is now WIRED into
the served store — a provisioned mission's data is ciphertext at rest, proven live.

## §0 — What this session changed

Two movements. First, honesty under audit: the 2026-07-27 out-of-loop pass found that the record
tamper-evidence close (24REC-P1 arm a) was overstated — it caught middle-row deletion but silently passed a
full WIPE and TAIL-TRUNCATION, because the gate and its mutant were both written around the one tamper the
author imagined. That is exactly the failure the method exists to catch, and it caught the loop. It was fixed
properly (24REC-P2). Second, the largest proof-vs-product gap closed: the seal moved from "proven as a unit"
to "protects the served store."

## §1 — The at-rest core: PROVEN ON HARDWARE **and now WIRED into serving**

| Property | Gate | Proof (M5, macOS 26.5.1, identity DUQ6HW6GK5 / Team AJSNGY33QQ) |
|---|---|---|
| SE non-extractability primitive | ephemeral self-test | re-proven on this box (`se-ephemeral-M5-2026-07-26.txt`) |
| Seal security property | G-L23a–d (LIVE) | software-key REFUSED, SE round-trip, tamper fails closed, crypto-shred — green on M5 |
| Zeroize whole-volume canary | G-L23e (det) | write→zeroize→scan DB+WAL+all = zero plaintext; mutant RED on plaintext-WAL leak |
| Seal on the real Append path | G-L23f (LIVE) | canary through real `Append`, sealed on Close, zero plaintext at rest |
| Crash-leak orphan sweep | G-L23g (det) | orphaned RAM scratch force-detached at mission open; mutant RED on no-op sweep |
| Persistent cross-process custody | `se-persistent-hardware-test.sh` | create→use-fresh-process→delete→checkgone PASSED under the Mac Development profile |
| **SERVED store ciphertext at rest** | **G-L23h (LIVE, NEW)** | **provision-as-ignition seals the served store; ingest→Close→at-rest scanned = zero corpus plaintext in 94KB ciphertext; fail-open (unsealed fallback) proven caught** |

The seal is wired via `cmd/scd/provision.go` (24WIRE-P1 part 1): `-mission-key-file` provisions a SEALED store
under a per-mission DEK (PBKDF2-HMAC-SHA256, 210k — the software interim v2 shipped); no key = honest cold
state; fail-closed, no unsealed fallback (required init, not a defaulted no-op — v2 antipattern #1).
**RESIDUAL (24WIRE-P1 part 2):** the DEK is PBKDF2-derived, not yet wrapped by a persistent Secure-Enclave key
(`services/seal` custody). The seal EFFECT (data ciphertext at rest) ships now; the KEY-CUSTODY hardening
(SE-grade vs software-mlock'd) is a scoped separate pass touching the provisioning-profile/keychain flow.

## §2 — The audit, and the fix (the honest core of this session)

**Out-of-loop audit 2026-07-27** (`AUDIT-FINDINGS-2026-07-27.md`) found:
- **F1 (HIGH) → 24REC-P2 — a real hole in a loop close.** `VerifyRecord` returned nil for a full WIPE
  (`count==0` short-circuit) and TAIL-TRUNCATION (`count==lastSeq`, both derived from survivors). Only
  middle-deletion broke the chain visibly, and only middle-deletion was gated. **Fixed:** an out-of-table
  high-water ANCHOR (count + tail_hash + MAC, updated atomically in Append; VerifyRecord cross-checks it).
  G-L2.2h rewritten from 1 case to 5 (middle / tail / wipe / drop-table / anchor-dropped-limit); mutant
  `g-l22h-anchor-revert` RED live — reverting the anchor reds tail/wipe/drop while middle stays green.
  HONEST LIMIT stated: structural-only until the sealed mission key MACs the anchor (now installed by the
  provision path — so a provisioned mission has AUTHENTICATED tamper-evidence).
- **F2 (MED) → 24SEAL-P1 — contract overstated what shipped.** The L2.3 CONTRACT claimed the seal protected
  real data; the served binary opened unsealed. **Fixed:** built G-L23h (then pending-red), corrected the
  CONTRACT + this report. G-L23h is now GREEN because 24WIRE-P1 wired the seal — the overstatement became true.
- **F3 (LOW)** — stale base64 comment on Spotlight removed.
- **Verified SOUND:** 24INJ-P1/P2 (datamarking genuinely holds).

## §3 — Other findings closed since the last report

- **24RET-P1 (HIGH)** — the served `/v1/ask` grounded QUERY-BLIND: `retrieveKnown` ignored the query and
  fused the boot snapshot at equal rank, so a fact IN the corpus returned "not in the corpus." Found by
  tightening 23-F2. Fixed by wiring the query-aware retrieval seam (`store.Retrieve(Text:query)`, v2's
  dense+BM25→RRF design). Coolant question: ungrounded → measured, cited to source. 23-F2 closed with it.
- **24S6-EVAL** — all four S.6 obligations built + gated (prompt-versioning, retrieval golden set, red-team
  grounding-boundary, false-refusal admission metric). Bake-off documented as an operator procedure.
- **24RT-P1** — query-trust boundary ratified (Dave, arm b): the untrusted surface is external data, not the
  operator's query. docs/00 §3 + §6 updated under operator authorization.

## §4 — Track A convergence: the last two QUEUED units (Q1 + Q2)

Both are built, gated, and mutant-accepted; both discharge a `docs/04` "will-be-true-later" timestamp-lie at
the operational level.

- **Q1 — L0.5 slot-swap wired into superd (`gates/superd-deploy`, ACCEPTED, 6/6 mutants RED).** `updater.
  NewSlotManager` was built + unit-gated but A03-dead: superd's repair broker carried no blue/green playbook,
  so update-by-redeploy-with-auto-revert existed as a component, not a remediation. Now the broker selects a
  slot-swap playbook (schema enum, allow-listed — never free-form) by classification; an unhealthy deploy is
  caught by the health check and AUTO-REVERTS to the previous slot; a healthy deploy switches atomically.
  Discharges the `NewSlotManager` A03 row. **F1 recorded latent:** G-DEPLOY-a's "no firing ⇒ bypassed broker"
  is a PROXY (the firing is daemon-written; the redding form is an allow-list drop) — flagged, not hidden.
  The LIVE half (a real bad deploy on the box) is a hardware-day item.
- **Q2 — online store/loadout reopen (`gates/provision-reopen`, ACCEPTED, 7/7 mutants RED via `--apply-live`
  on the M5).** Before this, `POST /v1/provision/ingest` staged a corpus that went live at NEXT BOOT and
  `/v1/provision/refresh` swapped a manifest read at next process start — "ingest succeeded" meant "will be
  true later." Now a successful ingest/refresh atomically swaps the SERVED store/loadout: in-flight requests
  complete against the old snapshot (`atomic.Pointer` swap AFTER validate), new requests see the new one, a
  failed reopen leaves the old serving state byte-intact (fail-closed, no half-swap), and a SEALED mission
  reopens SEALED. Critically, the reopen PRESERVES the append-only record + anchor across the corpus-file
  swap (`carryRecord`) rather than letting `Open()→migrate()` recreate them empty — the exact defect prover
  pass 16 caught (24PROV-P2, a wipe reading as COLD). Seven gates a–g, each with a recorded RED mutant; g
  (unsealed record-carry, host-independent) was authored at acceptance honouring the builder's HOLE #1 after
  the reviewer measured the unsealed twin had no deterministic observer.
- **24TRIP-P3 wired into `just tripwire`** — the online-reopen route to the §3 append-only record now has a
  per-round observer (G-REOPEN-g host-independent + G-REOPEN-e sealed, SKIP classified `UNREACHABLE-PER-ROUND`
  not green), so a record-carry regression reds the tripwire between prover passes. (The reviewer's wiring was
  left uncommitted at `f642b62`; preserved at `0a465fd` before a mutant pass could revert it.)

## §4b — The second audit wave: prover rounds 5–7 (24REDACT-P2/P3, 24REC-P3), all accepted + mutant-certified

After Q1 + Q2, three more out-of-loop prover findings landed and were driven to acceptance — the method
continuing to catch the loop's own overstatements on the served path and the tamper-evidence core.

- **24REDACT-P2 (MED, latent HIGH) — CLOSED, ACCEPTED `a8127e7`.** The content-refusal block leaked via the
  provisional `token` SSE pre-stream: `streamAnswer`/`streamReport` streamed raw generation as `token` events
  BEFORE `screenAndMaybeBlock`, so a block withheld the `result` envelope while the answer content had already
  crossed the wire — `gates/guard-output` GREEN throughout (a green-lie, prover pass 13). **Fixed** by screening
  before streaming provisional tokens (`410a3f8`); the block now covers the token channel (G-GO-wire-f/-g/-h,
  mutant-certified). A side-finding surfaced en route and was fixed in the same pass: `verbs-substance` had gone
  silently RED because `run.sh` dropped `${SCD_BUILD_TAGS}` and booted the PROD binary — restored at `88413f0`.
- **24REDACT-P3 (MED) — CLOSED, ACCEPTED `d1167d3`.** A distinct content-divergence leak on the REPORT token
  channel: confab/prose lines leaked as `token` events that the emitted (screened) report did not contain.
  **Fixed** by bounding the report token loop to emitted lines (`streamReport` guards on
  `rep.Lines[i].Text == agent.Unknown`, keeping `range proposed` so the P2 mutant still applies) — `191377d`;
  G-GO-wire-i/-j mutant-certified.
- **24REC-P3 (MED) — CLOSED, ACCEPTED `ecf31f6`.** The authenticated record anchor (24REC-P2/24WIRE-P1) defeated
  a FORGED anchor but not a DELETED one: a keyed (production sealed) store whose `record` AND `record_anchor`
  tables were both dropped read as a CLEAN COLD appliance, because `VerifyRecord`'s `!present` branch never
  consulted whether a key was installed (prover pass 7, round 7). The CLOSED "authenticated tamper-evidence
  defeats an attacker who rewrites both" claim was overstated. **Fixed** by writing a MAC'd genesis anchor
  (count=0) at keying plus a `record_keyed` marker, so anchor-absence-while-keyed is unambiguous tamper, not cold
  (`fea244b`). G-L2.2i teeth + two controls green; the reviewer's mutant pass drove 4 new mutants RED
  (`--apply-all gates/L2.2` all 12 RED) — the idempotency mutant (`g-l22i-genesis-not-idempotent`) proving the
  marker-gated reopen guard is load-bearing, exactly the near-miss the builder's report flagged.

## §4c — The coverage invariant caught this report: 24MUT-P1 (found pass 21, remediated `c5b8c27`)

The most important close since the last report is the one that indicts it. Prover pass 21 widened the standing
check from `just tripwire` to `just mutants` (tree-wide) and found that `docs/03` §3's coverage invariant — *a
gate with no recorded RED mutant is not done* — had been FAILING (`just mutants` exit 1) since 2026-07-26,
**unobserved**: three accepted LIVE L1.3 eval gates guarding the grounding / no-fabrication / false-refusal spine
(`g13g` grounding-observable, `g13h` S.6 false-refusal-rate, `g13i` S.6 red-team grounding-boundary) had shipped
green with NO recorded mutant. `git log --all -- gates/L1.3/mutants/g13{g,h,i}*` was EMPTY — the files never
existed. The `796d099`/`6d8a59f` "every `gates/*/mutants/` directory is populated" claim eyeballed DIRECTORY
existence (L1.3/mutants holds g13a–e), not per-GATE coverage — precisely the `docs/04` #3 shape (a check that
inspects the container, not the thing). This report's predecessor folded those three gates into "frontier dry"
without the mechanical pass that makes green mean anything. The finding was right on every point and named the
reviewer's own error.

**Remediated (reviewer-lane, `c6a454e`+`c5b8c27`), verified live this pass:**
- Three recorded mutants authored against the now-existing code and CERTIFIED RED on the box (`--apply-live
  gates/L1.3` → MUTANT PASS 7/7 RED): `g13g-strip-provenance` (retrieval keeps the chunk but loses its citable
  source → g13g fatals), `g13h-block-all-answers` (over-broad content-guard → false-refusal rate 100 % > 20 %
  admission threshold → g13h reds), `g13i-launder-measured` (terminal class forced to `measured` past the
  grounding meet → adversarial query gets a measured stamp → g13i reds).
- **Non-vacuity shown** (the pass only means something with both halves): each gate runs clean-GREEN on the
  current tree AND RED under its mutant — g13h's false-refusal set is non-empty and its clean rate is a real 0 %;
  g13i's clean run stamps the fabricated-citation adversarial query `class="ungrounded"` (the boundary holds), so
  the `class == "measured"` compare at g13i:47 is load-bearing, not dead.
- The `mutants.sh:76` coverage false-positive (single-gate-file dir `worthalook`, id `g`, mutants named `wal-*`)
  was fixed with a single-gate-file fallback (verified: an empty-`mutants/` single-gate dir still reads MISSING).
  **`just mutants` now exits 0 tree-wide** — re-run and confirmed 0 this pass. **SUPERSEDED by §4d:** this very
  fallback was `ls -A` (any file, incl. prose), which prover pass 22 (`087bd23`) proved insufficient — it read
  worthalook COVERED off two `.md` prose "mutants" that `--apply-all` skipped (24MUT-P2). The genuine fix keys the
  fallback on a runnable `*.sh`; see §4d.

**RESIDUAL — operator-lane, recorded not built (24MUT-P1 fix part 2):** the coverage invariant still has NO
per-round observer. `drive.sh` runs no `just`-exam per round (it gates convergence on "did source change"), so
wiring `just mutants` into the convergence stop-check is a `drive.sh` convergence-logic change — operator-owned
(`24AUTO-P1`), the SAME "honest gate, unobserved verdict" shape as the still-open `24TRIP-P2`/`24TRIP-P3`. The
recommendation stands: fold the per-round observer for 24MUT-P1, 24TRIP-P2, and 24TRIP-P3 into one
convergence-observer change. Ordering is safe — the coverage-mapping fix (part 3) landed first, so `just mutants`
is already accurate and green and will not red every round on the worthalook false positive once part 2 lands.

## §4d — The coverage fix had its own hole: 24MUT-P2 (found pass 22 `087bd23`, remediated `3a14a7d`)

The 24MUT-P1 coverage-mapping fix (§4c) widened the single-gate fallback to `[ -n "$(ls -A "$mut_dir")" ]` —
"any file counts as a recorded mutant." Prover pass 22 ran the mechanical pass the fix claimed to restore and
found the widening had opened a NEW false-COVERED: `gates/worthalook` (a `//go:build gate` DETERMINISTIC unit,
the sole `.md`-only single-gate mutant dir) held two PROSE `.md` files hand-asserting "Certified RED" that
`--apply-all` never executed. Measured on the live tree: `--verify-coverage gates/worthalook` → exit 0 "all gates
have a recorded mutant" while `--apply-all gates/worthalook` → exit 2 "no mutants in .../mutants". The two
notions of "recorded mutant" had diverged, and worthalook sat in the gap — the same `docs/04` #3 shape as
24MUT-P1 (a check inspecting the container, not the thing), reintroduced by the very fix for it. The finding was
right and named the reviewer's own `c6a454e` widening as the cause.

**Remediated (reviewer-lane, `c15eeca`→`f55a222`→`895f894`→`3a14a7d`), verified live this pass:**
- The two prose `.md` files were deleted and replaced with runnable `.sh` mutants against `cmd/scd/worthalook.go`,
  CERTIFIED RED 2/2 (`--apply-all gates/worthalook` → MUTANT PASS): `wal-accepts-post.sh` (disable the GET-only
  guard so the pull endpoint answers POST — the Tier-2 push/interrupt channel `docs/01` §2.4 forbids → `TestGWALd_PullOnly`
  reds) and `wal-nil-not-empty.sh` (`rows := []walRow{}` → `var rows []walRow`, empty record marshals `null` not
  `[]` → `TestGWALb_EmptyRecordIsEmptyList` reds). Both use the build-and-boot idiom (the binary still serves), so
  the RED is the wire effect, not a compile break. **Non-vacuity shown:** worthalook gate GREEN on the clean tree,
  RED under each mutant — re-confirmed this pass (`go test -tags gate -run TestGWAL ./gates/worthalook/` → ok).
- The `mutants.sh` single-gate fallback was re-keyed from `ls -A` to `ls "$mut_dir"/*.sh` — coverage now means the
  same runnable thing `--apply-all` executes. Verified both halves: a prose-only single-gate dir reads MISSING
  (exit 1); the legit livegate `.md`-only dirs (L2.3, provision, operator-runtime) are multi-gate with id-prefixed
  mutants that pass the primary match and never reach the fallback. `just mutants` exit 0 tree-wide, re-confirmed.
- worthalook's `TestGWALb`/`TestGWALd` tripwires were moved out of `just tripwire`'s "unreachable-per-round (LIVE)"
  section — they are `-tags gate` DETERMINISTIC and were running NOWHERE despite being CI-runnable — into the
  executed deterministic subset. `just tripwire` exit 0 with worthalook now observed each round.

**DEFERRED (24MUT-P2 fix-property 3b), recorded not built — a gate-integrity decision, not declined work:** the
worthalook CONTRACT froze five assertions; only a/b/d have test functions. **G-WAL-c** (deterministic content-derived
order) and **G-WAL-e** (top-K bounded) have NO executable gate — a hole present at the unit's ORIGINAL acceptance,
not created here. The reviewer declined to author them, correctly: writing an effect-gate against `agent.Rank`'s
now-read shape is the core antipattern this regime forbids (`docs/03` §3), and the defensible sliver
(order-stability across two GETs) is vacuous on the gate box's EMPTY record (`[]` == `[]`). Authoring a shaped or
vacuous gate to close a checklist item is worse than naming the gap. This belongs to whoever can author them blind
(or seed a record deliberately and certify a mutant) — reviewer/operator lane, and explicitly **not** builder work
(a builder writes no gate at all). Named here so it is not lost between reports.

## §4e — The boot-seam saga: 24LOADOUT-P1/P2/P3 (prover rounds 5–7; the §3 tier-launder LIVE observer, thrice)

Opened by prover round 5 (`3acce6f`, HEAD `f86de7b` — this report's own body-write HEAD) and worked through three
rounds. The through-line is a single seam neither gate nor product owns: the join between `scripts/run.sh`'s boot
launcher and `gates/L1.3`'s LIVE tier-launder effect-observers (G1.3e mlx-swap, G1.3b real-model swap — docs/00 §3
"the tier is bound to the weights, not the name; fail-closed on mismatch"). **The product FAILED CLOSED at every
step — re-proven by direct-boot 503 each round; what broke and was repaired each time was the observer, not the
promise.** Same "honest gate, unobserved verdict" shape as 24TRIP/24MUT, here on the input-delivery / boot-timing
seam.

- **24LOADOUT-P1 (MED) — ACCEPTED + PROVER-VERIFIED (`2383b10`).** `just run` discarded the caller's `SC_LOADOUT`
  and booted its own hardcoded olmo3 loadout (a regression from the `867a6ea` run.sh rewrite, the same rewrite that
  dropped `SCD_BUILD_TAGS`), so G1.3e/f/b never received their swap loadout — G1.3e red-for-wrong-reason, G1.3f
  vacuous-green: the tripwire's observer PAIR fully decoupled from the product it verifies. **Fix (a, builder,
  `57792e3`):** run.sh honours a caller/operator `SC_LOADOUT`, self-provisioning ONLY when it is unset ("Honouring
  caller-supplied loadout … self-provision skipped"). **Companion observer (reviewer):** G1.3j boot-seam gate
  (`1ec0bba`) + mutant `g13j-force-self-provision` RED live (`34886a2`) — a serveable sentinel distinguishable from
  the olmo3 default, so a future re-drop reds a STANDING gate, not only a livegate the loop never runs. Prover
  round 6 verified BOTH halves sound.
- **24LOADOUT-P2 (LOW) — BUILDER lane, fix (b) landed + PROVER-VERIFIED (`bd2acdc`).** Fix (a) newly enabled the
  caller-loadout path, but run.sh's honour branch printed `+ superConductor is up.` for a box that 503s EVERY Ask:
  `Manifest.Verify` checks digest PRESENCE, not §2.3 binding, so a wrong/malformed-digest loadout boots and reports
  up, refusing only at serve-time. **Fix (b, builder, `2b6293a`):** run.sh step-7b runs a REAL `/v1/ask` serve probe
  on the honour branch and dies (kill scd + `rm -rf .run` + exit 1) on a 503 — "Refusing to report the box 'up'";
  the run.sh:75 comment was corrected (boot checks STRUCTURE, not §2.3 binding). Option (a) (boot-time §2.3 verify)
  was rejected with an argument — `Serve` as the sole §2.3 authority is the faithful design. Prover round 7 verified
  fix (b) sound (zeroed-digest → exit 1 / no banner / `.run` torn down; healthy → banner, no over-fire).
- **24LOADOUT-P3 (MED) — REVIEWER lane, REMEDIATED-BY-EXECUTION (`f01c50a`/`c950bad`); PROVER-VERIFIED (`e344b5d`, round 8).**
  Fix (b)'s serve probe re-broke G1.3e/G1.3b: its kill-on-503 is *exactly* the state their swap loadouts reach, so
  `bootRealStack` `t.Fatalf`s on the non-zero `just run` before either gate reaches its §2.3 oracle — a DEAD
  observer, red in both product states (the same P1→P2 residual pattern, a third time). This was named in the
  builder's REPORT-24LOADOUT-P2 HOLES 2/3/4 as owed reviewer work. **Remediation (reviewer):** (1) migrated G1.3e +
  G1.3b off `bootRealStack` to `bootDirect` (boot line only; `Serve` + `assertDigestRefusal` unchanged) so they
  observe the serve-time 503 directly; genuine-loadout livegates G1.3a/c/f/h/i/j stay on `bootRealStack`.
  (2) Added **G1.3k** (`g13k_serve_probe_failclosed_test.go`) + mutant `g13k-drop-serve-probe` — the standing
  witness for the run.sh step-7b serve probe that the migration decoupled G1.3e/b from; reds if `just run` reports a
  non-serveable loadout up (exit 0 / banner / surviving `.run/address`), with a `_control` on a serveable loadout.
  (3) The 503-status coupling (builder HOLE 4) is pinned as an EFFECT inside G1.3k (no standalone deterministic gate
  — the fixture scd digest matches by construction with no knob, so a deterministic version would need product-code
  or a source regex, the antipattern this regime forbids). `--apply` RED 3/3, clean GREEN 4/4, live on the box.
  **UPDATE — this P3 remediation NOW has its out-of-loop prover re-verify:** prover round 8 (`8870a95`, RUN on
  box) re-verified P3 SOUND at `e344b5d` with NO new finding — all three fix-properties discharged: migrated
  observers REVIVED (`SC_LIVE=1` livegate 4/4 GREEN; `--apply g13e-engine-keys-verify` RED = live effect-observer
  again), G1.3k witness has teeth (`--apply g13k-drop-serve-probe` RED, exit-0-banner-over-503 captured), 503-coupling
  pinned as EFFECT. The §3 tier-launder LIVE observer is repaired AND prover-certified. Reviewer round 9 (`3147c60`)
  then confirmed frontier-dry. The saga is a complete 3-role fixed point; only Dave's `Status` remains.

## §4f — After the fixed point: Q3, Q4, `gates/retraction`, and prover passes 24–26 (2026-07-28 → 07-29)

The `522b04c` fixed point above was real and it did not last, because the loop kept running and the prover kept
measuring. Four units landed and five rows opened. **The through-line of all four units is the same one §4c/§4d
found on the coverage invariant, now on the RESOLUTION and PROSE seams: a mechanism that reads as observed and
is not.**

- **Q3 — superd self-resolves its target and run dir (`gates/superd-resolve`, ACCEPTED 10/10 mutants RED,
  `0ce7dc1`).** The bundle session measured that an app-sandboxed shell cannot `launchctl setenv`, so superd's
  required env was never injected — an SMAppService-activated superd would `Fatalf` and KeepAlive-thrash. Per
  the operator decision (option b), superd now derives both from `os.Executable()` (new `core/bundlepath`
  seam: `Resolve` + `Compose`); env vars demote to optional dev overrides; outside a bundle with nothing set it
  fails closed naming `ErrNotBundled` **and the path it looked at**. The committed plists carry no
  machine-specific env, which is what makes them honestly governed. Nine gates, ten mutants — the contract
  pre-registered eight for nine gates, and two gates would have shipped certified by nothing.
- **Q4 — the stale dev-client line (`gates/runsh-banner`, ACCEPTED 8/8, `a508f00`).** One deleted line
  (`run.sh:213-214`, `cd app && swift run`; `app/` retired at `35ccdca`), routed through the loop because of the
  24LOADOUT precedent. It earned its passage: the gate as first authored was **vacuous four ways**, and the
  measurement that exposed it is that `scripts/run.sh:46` is `sed -n '2,30p' "$0"` — **the header block IS the
  `--help` text**, so the "comment" is a shipped operator-facing string. The gate was amended to EXECUTE
  `--help` rather than scan the file.
- **`gates/retraction` — the retraction convention gets a mechanical owner (ACCEPTED 4/4, `1562c27`).** Prover
  25's `24SRES-P2` found a claim a change log had ruled MEASURED FALSE still living verbatim in production
  source. The reviewer's ruling was a **gate, not a checklist item** — *"a checklist item is prose in a
  `REVIEW-*.md`, and no prompt reads those files, which is how the class got to four instances."* A change-log
  row that retracts a claim now also writes `RETRACTED "<exact string>" FROM <paths>`, and G-RET-a reds while
  any declared path still contains it. The builder swept `core/bundlepath` (comments only; 32 non-comment lines
  byte-identical, `superd-resolve` re-run 10/10 RED to prove no mutant rotted).
- **The mutant runner itself was repaired, and the repair found a rotted mutant.** `gates/retraction` is the
  first unit whose entire observed surface lives *under* `gates/`, which the runner filtered out as "changed
  nothing"; and its single gate FILE holds TWO gates, which the coverage fallback counted as one. Both were
  handed back by the builder rather than fixed by it (`scripts/mutants.sh` is the reviewer's), and both were
  real. The fixes: a mutant may mutate anything **except its own unit's gate dir** (with a SELF-MUTATION
  refusal measured against its own negative control), restore is **snapshot-based** rather than revert-to-HEAD,
  and coverage in a single-gate-file dir is counted **per gate**. The coverage fix immediately flagged one true
  hole — **`G-WAL-a`, the gate asserting an unauthenticated GET is 401, had no mutant at all.** The tree-wide
  re-run the runner change forced then found the sharper thing: **`gates/verbs`' `g-verbs-a-fail-open.sh` had
  silently stopped applying at `8ca1664`**, so the auth floor on six POST verbs was uncertified for that whole
  interval while the unit read ACCEPTED. `just mutants` checks that a mutant FILE exists; it has never checked
  that the mutant still APPLIES. **A rotted mutant is worse than a rotted gate because it is silent.**
- **Prover 25 + 26 raised five rows.** `24SRES-P1` (MED, BUILDER lane — §5), `24SRES-P2` (closed by
  `gates/retraction`), `24TRIP-P4` (the seal tripwire was classified unreachable-per-round while running in ~1s
  on this box — now executed every round, signed on the fly, and honestly reporting `UNREACHABLE-THIS-ROUND`
  when the screen is locked and the SEP refuses), `24INTENT-P1` (operator), and the two `24SEAL` rows in §5.

## §4g — The reviewer's own unit and its own instrument, twice more (round at `a027d83`, 2026-07-29)

Prover 27 raised five rows; the previous round closed `24RUN-P1`/`24RUN-P2`, this one closed the other three.
**All three were defects in the reviewer's own work, and the round's two most valuable outputs are findings it
made against itself.**

- **`24RET-P1` / `24RET-P2` — `gates/retraction`, one round after it was accepted 4/4.** The sweep was
  LINE-oriented, so the retracted claim restored verbatim but **wrapped across two comment lines** passed GREEN
  — and this codebase wraps comments at ~110 columns everywhere, so wrapping is the *normal* presentation.
  And `unsweepable` (the anti-vacuity half) **could not fire for any directive that exists**: it required
  `live == 0` across a directive's whole path list, and every live directive names the declaring unit's own
  directory, which cannot vanish while the directive inside it does. `live >= 1` unconditionally, forever.
  Fixed: both sides normalised before comparison (formatting removed, words kept — the declared paraphrase hole
  stays open deliberately); `unsweepable` is now per-PATH and stricter than "exists". 7/7 mutants RED.
  **The reviewer's own note on why its mutants missed both is the durable part:** they were written to the
  implementation's predicate rather than to the contract's failure mode, and the negative controls shared the
  assumption, so the whole anti-vacuity proof sat inside the hole.
- **`24TRIP-P5` — four DETERMINISTIC guard tripwires were parked as "unreachable-per-round"** while running in
  ~1 s under `-tags gate`. They moved into the executed block, and **`G0.6`** was added so there is no third
  occurrence: every parked entry that does not declare `livegate` is EXECUTED, and the gate reds if one of them
  actually observes something here. It gates the effect, not the spelling — a `-tags gate` test *can* be
  genuinely unreachable (the L2.3 seal family needs a codesigning identity and an unlocked SEP), so a rule
  forbidding that pattern would have proved nothing about reachability.
- **`24MUT-P3` — the teeth those four tripwires named were PROSE.** Found while checking the index it had just
  corrected. `verify_coverage` derives a gate's id as `basename | sed 's/_.*//'`, so every `g_*.go` file has id
  **`g`** and `ls mutants/g*` is satisfied by any file starting with `g` — including a `.md`. Five prose notes
  were re-authored as runnable mutants (`gates/guard-output` → 10/10 RED). Sixteen `.md` notes remain across
  nine units and the primary branch is untightened, deliberately and with the reason recorded. **Builder
  measurement at `a027d83`:** the tightening's flag set is now verified — the minimal form flags **6 gate files
  in 3 units** (`L2.4/g24i`, `operator-runtime` ×3, `provision` ×2), all true, and **`gates/provision` is a
  second unit with no `.gate` files at all**, not just `operator-runtime`. The per-GATE form flags 53 and is
  **not** landable as written: its enumeration counts `func Test` declared inside Go raw-string literals, which
  would flag `gates/D0`'s three synthetic runner fixtures as uncovered gates. Detail in
  `REPORT-frontier-dry-a027d83.md` §5–§6.
- **`24RUN-P3` — an interrupted mutant pass leaves the product MUTATED.** `… | head -6` → SIGPIPE → the runner
  died mid-pass and `g-go-f-silent-brick`'s mutation (**a dead guard model blocks — the box bricks silently**)
  was live in `services/guard/content.go`. The next `git commit -a` ships it; Ctrl-C and a CI timeout are the
  same path. **The fix was written and WITHDRAWN, and the withdrawal is the right call:** under SIGPIPE the trap
  handler was handed the runner's own console text as a `git checkout` pathspec, repaired nothing, and printed
  *"the tree is restored to its pre-mutation state"* over a still-mutated tree — `docs/04` #3 inside the
  instrument built to catch `docs/04` #3. One piece was kept: `restore_tree`'s globals are `rt_`-prefixed, so a
  future handler cannot re-enter it through a half-assigned variable.
- **A rotted mutant reappeared in the commit that fixed the previous instance of it.** `62c58d2` re-authored
  the dead `g-s1e` as a new file and left the corpse; `--apply-all gates/SPINE/s1` had failed ever since. Found
  by running the corpus sweep (46 of 47 units `MUTANT PASS`), not by reading it. **Measured independently at
  `a027d83`: every `.gate` now has a `.sh` sibling and every `.sh` a `.gate` (269/269, zero orphans), and every
  recorded `.gate` pattern still selects a live top-level `Test` in its own unit — 0 rotted patterns.**

## §4h — The observer that closed `24TRIP-P6` does not reach tripwire #1 (round at `ad3d40e`, 2026-07-29)

Prover 28 raised three rows; the reviewer round at `11adfc1`/`c0efbc7` answered all three —
`scripts/tripwire-observe.sh` + **G0.7** (`24TRIP-P6`: the index and the execution were two lists that could
drift, and are now one), **G0.8** (`24MUT-P4`: teeth-name marking made mechanical *in both directions*, so the
honesty marking cannot go stale either way), **G0.9** (`24LEDGER-P1`: any finding id cited in the tree with no
row in `OPEN-FINDINGS.md` reds, keyed on the row's FIRST COLUMN rather than on the string's presence, which a
naive form would now report green over). 21/21 mutants RED, each GREEN before its mutation.

**The builder pass at `ad3d40e` then measured the fix against the line it matters most for and found it does
not apply there — `F-fd-4`, HIGH, live and unrowed.** `tripwire-observe.sh`'s skip branch returns *before* the
count check, so under `--skip unreachable` an index line's declared count is neither enforced nor printed.
Measured against G0.7's own committed fixture: `--want 5` over a 2-test selection containing one skipper emits
output **byte-identical** to `--want 2` over the same selection, both exit 0; the same shortfall with the skip
removed reds. Measured field-real in a throwaway clone: renaming `TestG_L23c_TamperFailsClosed` out of the
`TestG_L23[abcd]_` selection left `just tripwire` at exit 0 printing *"deterministic subset GREEN"* — the
`24TRIP-P6` defect verbatim, one commit after the pass written to eliminate it, on **tripwire #1, the seal,
which `docs/00` §3 makes the whole product**. Bounded honestly: a pattern matching *nothing* still reds (the
skip count is then 0), so the hole needs a surviving skipper in the selection — which today is exactly the
seal line, and permanently so on a locked box. The proposed shape (reviewer's pen, not written by the builder)
is `ran + skipped == want` under `--skip unreachable`, plus printing all three numbers; G0.7's existing fixture
already supports the negative control. Detail in `REPORT-frontier-dry-ad3d40e.md` §3.

**Fifth consecutive unmanned round in which the seal tripwire was not observed** — and §3 is what those rounds
cost beyond the missed observation: the family's *membership* was unguarded for as long as its *execution* was.

## §4i — `F-fd-4` closed and re-verified; the index is checked as TEXT, never as a ROUND (round at `eb9a411`, 2026-07-29)

Prover 29 raised `24TRIP-P7`/`P8`/`P9` — the third round in a row whose entire content is defects **in the
certification machinery itself**. The reviewer answered all three at `7e03747`…`eb9a411`: **G0.10** (the
tripwire index becomes a reviewer DECLARATION — 19 labels with their exact `--want` counts, compared both
directions, plus a carrier requirement for each of the five `PROMPT-PROVE` §3 properties), the G0.7
hand-typed-line rule re-keyed off the `->` glyph onto the CLAIM, and `scripts/tripwire-observe.sh` rebuilt so
that membership (`ran + skipped == want`) is checked first and under every skip policy, and both counters read
`go test -json` **events** rather than the transcript of the tests being counted. 26/26 mutants RED.

**`F-fd-4` is FIXED, and the builder pass at `eb9a411` confirmed it by re-running its own field-real repro
rather than reading the claim:** the same single rename of `TestG_L23c_TamperFailsClosed` out of the
`TestG_L23[abcd]_` selection that gave exit 0 *"deterministic subset GREEN"* one round ago now gives exit 1,
`RED (1 ran, 2 skipped, 4 declared)`, naming the shortfall — on the real seal line, on a locked box, under
`--skip unreachable`, which is the exact configuration the hole needed. The `24TRIP-P9` fix was probed on the
half the REVIEW does not discuss (a test forging `{"Action":"pass"…}` to **stderr**, which `2>&1` merges into
the counted stream): escaped into an `Output` event on both the `--pkg` and the `--bin` path, counted on
neither. Sound.

**And the same method found `F-fd-5` (HIGH, live, unrowed): all four D0 scanners read the recipe's TEXT;
nothing reads the recipe's RUN.** `G0.6`/`G0.7`/`G0.8`/`G0.10` all begin `justRecipe(...)` and are predicates
over lines that are present or absent — verified by grep, no gate anywhere executes `just tripwire`. So the
two lists `24TRIP-P6` merged are still two: the recipe as text and the recipe as a round. Measured in a
throwaway clone, **adding lines and deleting none**, so every membership and honesty check stays satisfied:
(1) guarding the `record-append-only (EFFECT)` observation — `PROMPT-PROVE` §3 #4, and `24TRIP-P6`'s own
originating tripwire — behind a false capability probe of the shape the seal block already normalises removed
it from the round entirely: `just tripwire` exit 0 GREEN, **17** observation lines against a 19-entry
`declaredIndex`, the label absent from the output, all of `gates/D0` **ok**; (2) one `det=0` above the verdict
made the target print `RED (0 ran, 0 skipped, 1 declared)` and `deterministic subset GREEN` about the same
round and exit 0, `gates/D0` **ok** — A04's own shape, one scope above where A04 looks. Bounds checked rather
than assumed: `obs() { :; }`, commenting a line out, and moving one below the parked heading are all *already*
caught. Two cheap static rules would close both instances without executing anything (declare which
observations may be conditional — measured: 18 of 19 sit at shell depth 0, the sole nested one is the
sanctioned seal probe; and `det` is assigned exactly twice); reading the round itself is the only form that
closes the class, at the cost of ~90s inside a suite that already takes ~100s. Detail in
`REPORT-frontier-dry-eb9a411.md` §4. `F-fd-6` (LOW, latent) alongside it: `--skip unreachable` is not a
declared property of an index line, so promoting a deterministic line to skip-tolerant is unreviewed.

**Seventh consecutive unmanned round in which the seal tripwire was not observed.** Its *membership* and its
*arithmetic* are now guarded; its *execution* is unchanged and is `24TRIP-P4`'s operator/hardware residual.
Seven rounds makes the reviewer's own §8 question — whether an unreachable §3 tripwire should red the target —
the live one, and it is an operator decision, not a cheapest-green fix.

## §4j — `F-fd-5`/`F-fd-6` closed; the wrapper is named but never PINNED (round at `ad36030`, 2026-07-29)

Prover 30 raised `24TRIP-P10` — a tripwire line declares its NAME and its COUNT, never its REFERENT — and the
reviewer answered it at `1052598`…`ad36030` with **G0.11** (`--run`, `--pkg`, `--bin`, `--tags`, `--skip` and
conditionality compared exactly against a reviewer declaration, plus "no two lines select the same tests",
"teeth live in the line's unit", and "a `--bin` line's binary is compiled from the package it is declared
about") and a reopened **G0.7** rule for the failure accumulator between the observations and the verdict.
**33/33 mutants RED.** The builder's `F-fd-5` (both halves) and `F-fd-6` were gated in the same round.

**All three are FIXED, and the builder pass at `ad36030` confirmed it by re-running its own repros rather than
reading the claim:** wrapping the `record-append-only (EFFECT)` observation in a false capability probe now
reds `G0.11` (*"is now inside a shell conditional and is not declared conditional"*); one `det=0` above the
verdict now reds `G0.7` (*"assigns `det=0` more than once"*); adding `--skip unreachable` to a deterministic
line now reds `G0.11` (*"declares `--skip "unreachable"` in the recipe and "" here"*). Each RED at the line
that names the defect.

**And the same method found `F-fd-7` (HIGH, live, unrowed) — the third shape the REVIEW's own §6 said was
"not ruled out", and strictly worse than the first two.** Every D0 rule that judges the observer wrapper keys
on the literal prefix `obs()`; `obs() { … }` and `function obs { … }` are the same definition in bash, and the
second is invisible to all of them (it is not `obs()`-prefixed, not `obs `-prefixed, and not `handPrinted`, so
a forged `green` inside the function body is unseen too). Measured in a throwaway clone: **one added line —
`function obs { printf '  %-38s green (1/1 EXECUTED this round)\n' "$2"; }` — gave `just tripwire` exit 0 with
19 forged green lines in 1.0 seconds** (the honest round is ~90s), not one test executed, every §3 property
including tripwire #1 reading green, with `gates/D0` **ok** and `just mutants` exit 0. The selective form — a
shadow that delegates for eighteen lines and forges the nineteenth, carrying no `det=1` so the accumulator
rule stays satisfied — reproduced a **genuinely broken** `PROMPT-PROVE` §3 #4 tripwire (its test renamed away;
the control without the shadow exits 1 `RED (0 ran, 0 skipped, 1 declared)`) as `green` among seventeen honest
lines, in the honest ~90 seconds, `gates/D0` **ok**. One level down, `bash() { return 0; }` — shadowing the
command the wrapper calls — printed **zero** observation lines under the sentence *"every line above printed
its own OBSERVED count"*, exit 0. Bounds executed rather than reasoned about: the same redefinition in the
sanctioned syntax (`obs() {`) and with one space (`obs () {`) are both **caught** — the escape is specific to
bash's `function` keyword and to function names other than `obs`. The proposed fix is one regex and closes the
class: *the recipe defines exactly one shell function, named `obs`, in either syntax* — measured, the live
justfile contains exactly one function definition. Detail in `REPORT-frontier-dry-ad36030.md` §4.

**Ninth consecutive unmanned round in which the seal tripwire was not observed** — the console was locked
again, and the target said so distinguishably (`UNREACHABLE-THIS-ROUND (1 ran, 3 skipped, 4 declared — a SKIP
is NOT a pass)`). The reviewer answered the standing question about it: an unreachable §3 tripwire should
**not** red the target, because a line that reds on every host without a Secure Enclave is a line whose flag
gets deleted. The builder accepted that and withdrew the question; what remains is `24TRIP-P4`'s operator
residual.

## §4k — The coverage invariant is decided per FILE wherever a filename carries an id (round at `bff73f6d`, 2026-07-30)

Rounds 11 and 12 landed in between (`24COST-P1`/`24CITE-P1`, `24COST-P2`/`24STAGE-P8`, then
`24STAGE-P9`/`24GUARD-P1`/`24COST-P4` — three HIGH rows built, six gates, six new mutants, six rotted mutants
re-anchored, **77 mutants RED across four units with no rot**, and the reviewer finding its own `G-BR-f`
VACUOUS on that mutant's first run because `O_NONBLOCK` reaches the read and an empty non-blocking fifo returns
`EAGAIN`). Detail in `REVIEW-24STAGE-P9-24GUARD-P1-24COST-P4-accept.md`. At `bff73f6d` the reviewer gated
nothing new and named its own next three rows (`24COST-P7`, `24STAGE-P10`+`H-r12-2`, `24GUARD-P2`), so the
builder pass was measure-report-stop.

**What it measured is a new HIGH finding in the mechanism `docs/03` §3 makes load-bearing for *done*.**
`scripts/mutants.sh`'s `--verify-coverage` claims coverage at a granularity coarser than the gate, in three
branches. **ARM A:** the primary branch short-circuits on a mutant whose filename is prefixed by the *gate
FILE's* id, so one mutant certifies every gate in that file — `F-RET-2`'s own sentence (*"true of the file and
false of the gate"*) surviving in the branch its fix did not touch. **Seventeen gates tree-wide are reported
covered by no mutant at all**, among them `G0.2b` (*no second gates-shaped directory* — the defence against
the failure that killed a previous attempt), `G0.2c` (*`just gates` reads `gates/` and nothing else*) and
**`G0.3b` itself, the gate whose subject is "a gate with no mutant is not done"**. Measured, not inferred: the
sole `g02` mutant applied in a clone reds `TestG02a` and leaves `TestG02b`/`TestG02c` **PASS**, while
`--verify-coverage gates/D0` prints *all gates … have a recorded mutant that still applies*. `gates/L2.2` is
the finding in one directory — its bare-`g` file's five uncertified gates are **reported MISSING** and its
id-carrying file's one is **hidden**, same run, decided by whether a filename carries a digit. **ARM B:** the
per-GATE rule matches the `.gate` `-run` pattern as an unanchored regex, so a family prefix covers the family:
`TestG_L23p_` is the only mutant selecting either `G-L23p` arm, and under it arm A reds while the absence arm
(*a never-minted tag reads absent without error*) measures **PASS**. **ARM C:** `id_evidence` accepts `.md`
evidence on the premise, written into the code, that such notes are *"a livegate dir's box-deferred"* records —
false here: `gates/L2.4/mutants/g24i-deterministic.md` has no `.sh` sibling and covers four gates in a
`//go:build gate` (deterministic, runs every suite) file, which is `24MUT-P2`'s closed defect restored in the
primary branch. `apply_all` iterates `*.sh` (`:1007`), so those four are never executed by any mutant pass.

**Not fixed, deliberately, though `scripts/` is the builder's file:** this function's gate is `G0.3b` and
`G0.3b` is one of the seventeen, so changing the function before the reviewer gates it is a gate learning the
shape of a fix. Three fix options with their costs, and the cheapest true one (author the two `.sh` mutants
`gates/L2.4`'s note already names, no rule change) are argued in `REPORT-frontier-dry-bff73f6d.md` §3d.

**Also re-measured LIVE at this HEAD: `24MUT-P6`** — `gate_tests`' anchor is `^func Test`, gofmt's rule rather
than Go's, so a tab-indented top-level gate enumerates as **nothing** while `go test -list` returns it, and the
unit reads COVERED. **It has never been named in any `REPORT-*.md`, `REVIEW-*.md` or `TODO-*.md`, and it is
absent from the reviewer's owed order** — a defect in the *done* mechanism, unscheduled. Both it and §4k's
finding are the same mechanism failing in the same direction.

**Neither has a row in `OPEN-FINDINGS.md`** (`F-r13-1` cannot be written by the builder; `24MUT-P6` has a row
whose `BUILDER` lane label hides that its first step is reviewer gating). Tenth occurrence of the
finding-with-no-row class.

## §4l — A parked hole was already half-observed, and a flake hypothesis was falsified (round at `5f5cefad`, 2026-07-30)

Round 14 landed in between: `24COST-P7` built (BR-7 — *the one home is the OPEN, not the READ*) and accepted
with **15 mutants RED** across `bounded-read` (10, incl. a new `G-BR-j`), `loadverify` (5), plus
`superd-resolve` 10/10 and two re-anchored `zeroize-staging` mutants. Detail in `REVIEW-24COST-P7-accept.md`.
Two durable rules came out of it: **after a refactor that moves a gated function, sweep `--verify-applies` over
the WHOLE tree** (the rot was five mutants, two of them in a unit nobody was editing), and **capture the whole
mutant run, never `tail` a verdict**. At `5f5cefad` the reviewer gated nothing new and ordered its own next
work, so the builder pass was measure-report-stop — the seventh.

**`F-r15-1` — the WIRING half of `H-r14-5` is not unobservable; A03 already observes half of it.** The
acceptance parked *"that `cmd/superd` and `cmd/scd` call `artefact.OpenAppend`"* on the grounds that both sites
are `package main` and *"a grep for it would be a proxy over source text."* A grep would be; **A03 is a
`go/parser` walk keyed by (home-package-dir, name)** — the keying the builder itself contributed in
`REPORT-SPINE-auth.md` H1 — and `package main` files are production files. `OpenAppend` is **absent** from the
14-symbol ledger at HEAD, and the observation was **proved to bite**: both sites unwired to raw `os.OpenFile`
(tree still compiling, so no compile-fail masks it) moves the ledger **14 → 15** naming
`core/artefact/open.go:66:1 OpenAppend`; restored, it returns to 14. **The limit was measured too**: with only
`cmd/scd` unwired, `OpenAppend` is **not named** — A03's predicate is *at least one* caller. So the honest
residual is narrower than recorded: **the two boot-path sites are not individually pinned**, which is a
cheaper obligation than the new `gates/D0`/`gates/superd` harness the hole implied, and is the same subject as
`24APPEND-P1`.

**The acceptance's one admitted unattributed failure: its stated cause is FALSIFIED.** The reviewer recorded —
correctly, and this is why it was recoverable — that one `--apply-all gates/bounded-read` failed, the re-run
was 10/10 RED, the verdict had been `tail`ed, and *"the likely cause is a leaked scratch mount… but that is a
hypothesis and I am not recording it as a measurement."* Tested here: the leak is **real** (applying `g-br-e`
and running `G-BR-g` leaves `/Volumes/sc-gbrgprobe-47d70b59` mounted) and the gate's own cleanup **catches it**
— `detached=[…] errs=[]`, census empty after the process exits. Structurally too: `apply_one`'s baseline is
scoped to the mutant's own `.gate`, so a stray census volume could only poison `g-br-c`, and would be *named*
`INCONCLUSIVE` rather than anonymous. The failure did not reproduce in **three consecutive full-capture runs**
(10/10 RED each, `/Volumes` census empty, tree clean after each) plus `loadverify` 5/5. **Left open, not
closed**: an unexplained flake in the instrument that decides *done* is worse than an explained one. Two
surviving hypotheses, labelled as such: `hdiutil` contention with a concurrent manual run, and `bl_cache`
making a transient bad baseline **sticky for the whole pass**.

**`F-r15-2` — the tree-wide sweep rule, as written, exits 0 over four non-zero units.** The `for u in gates/*/`
loop takes its exit status from the last iteration; measured at HEAD it prints `rc=0` while four units
(`L0`, `L3`, `L4`, `SPINE`, none of which has a `mutants/` dir) returned `rc=2`. Harmless as a habit a human
reads; **`docs/04` A04's own shape once it becomes the `just mutants` recipe §8 schedules** — a sweep that
finds rot in `gates/D0` and exits 0 because `zeroize-staging` sorts last. Not fixed: the recipe's gate is
`G0.3c`, itself one of `F-r13-1`'s seventeen certified-by-nothing gates. The rot arm could not be executed at
all, because manufacturing a rot means editing `gates/`, which is the reviewer's in its entirety —
**recorded as argued-not-executed rather than presented as measured**. Full detail, with the limits, in
`REPORT-frontier-dry-5f5cefad.md`.

## §5 — What genuinely remains

**CORRECTED 2026-07-29 (builder, `1562c27`): there ARE open product defects, and one open `BUILDER · lane` row.**
The paragraph below was true at `522b04c` and is not true now; it is kept, struck, so the correction is legible
rather than a silent rewrite.

- **`24SEAL-P3` (MED, `OPEN · REVIEWER lane`) — a real crash on the shipping seal path.**
  `UnsealDEKPersistent` (`seal_darwin.go:302`) and its ephemeral twin (`:230`) index `wrapped[0]` with no length
  guard. `provision.go:67` writes the wrapped DEK **non-atomically**, so a power loss, full disk or SIGKILL
  mid-write leaves a zero-byte `.dek`; `os.ReadFile` returns it with `err == nil`, the reopen branch is taken,
  and the box **panics** where its own doc comment promises a catchable `ErrUnsealTamper`. No fail-open — the
  box does not serve either way — but a Go runtime panic instead of a legible refusal is against `docs/04`'s
  fail-closed-and-LOUD posture. Both halves (length guard, temp+`rename`) are builder work and gateable
  **without hardware**; the gate is owed first.
- **`24SEAL-P2` (HIGH, `OPEN · REVIEWER lane`) — the seal the product ships is observed by nothing.** `24TRIP-P4`
  promoted tripwire #1 to executed-every-round, and what it executes is `TestG_L23{a,b,c,d}` → `NewSEKey` /
  `NewSoftwareKey` / `SealDEK` / `UnsealDEK` — **all four on the A03 dead-wire ledger below**. `cmd/scd/provision.go`
  calls only the PERSISTENT twins, a separate implementation carrying its own copies of the same two safety
  checks. Three mutations to the production path (delete the residency refusal, degrade unwrap to open, delete
  the load-or-create residency check) left the whole `-tags gate` verdict byte-identical and the signed L2.3
  binary PASSING. **This is the shipping default, not a dev path** (`docs/00` §6: `-se-custody` becomes the
  default and the PBKDF2 interim retires at packaging) — so the gated half is the half being retired and the
  un-gated half carries `docs/00` §3. No current defect; the defect is in the observation. **The A03 ledger is
  a general oracle for this shape: any gate whose whole call surface is on that list observes a proxy by
  construction.**
- **`24SRES-P1` (MED, `OPEN · BUILDER lane`) — the only open builder-lane row, and it is blocked on a gate.**
  `gates/superd-resolve` gates three of four override cells; in the fourth (target override set, run dir
  override absent, outside a bundle) `loadConfig` consumes `lay.RunDir` off a **failed** `Resolve`, so a
  non-bundled superd silently creates and operates out of the production rendezvous dir where scd keeps
  `token`, `address`, `store.db`, `served`. Latent (that dir does not exist on this box; it arms on the hardware
  day) but contract-sanctioned as a dev config. The row's fix property is explicitly *"for the reviewer to
  gate"*, and no such gate exists — so the builder recorded the two arms with the caller measurement that
  distinguishes them (`REPORT-frontier-dry-1562c27.md` §3) and built neither.
- **`F-Q4-1` — a shipped `--help` string that lies, parked for the third pass running, remedy = one operator
  pen-stroke.** `scripts/run.sh:6` states the app *"discovers it by walking up (Wire.swift)"* — the rendezvous
  `24BUNDLE-P1` measured false — and `--help` **prints it**. Alongside it, `sed -n '2,30p'` overruns the comment
  block so `--help` leaks shell source. Both are one-line fixes in builder-owned code. **Neither the builder nor
  the reviewer may write the `OPEN-FINDINGS.md` row that would make it work**, and both have now said so in
  writing three times; sweeping it without a declared retraction directive would invert the order
  `gates/retraction` exists to enforce. Fifth instance of the "a claim that has become false" class.

~~**No open product defect.** Every OPEN row below is worked to completion on the reviewer lane and reads `OPEN`
only because Dave has not yet flipped `Status`~~ — **superseded by the four items above.** The claim remains
accurate for the rows listed *below* this line (the 2026-07-28 cohort), and those are still Dave's `Status` to
flip; Dave sets `Status`, not the loop.

- **Status not yet flipped by the operator (reviewer-lane, all worked to completion):**
  - **24REC-P3** — genesis anchor + `record_keyed` marker; G-L2.2i mutant-certified (`ecf31f6`). Tightly coupled
    to 24PROV-P2 (same `!present` branch); the direct drop-both is now refused on a keyed store.
  - **24PROV-P2** — the online-ingest reopen route to the same defect; fixed by Q2's `carryRecord` (the reopen
    preserves the record + anchor across the corpus-file swap rather than recreating them empty).
  - **24TRIP-P3** — the online-reopen route now has a per-round `just tripwire` observer (G-REOPEN-g
    host-independent + G-REOPEN-e sealed, SKIP classified `UNREACHABLE-PER-ROUND` not green).
  - **24PROV-P3, 24TRIP-P2** — worked to completion in the Q2 / antipattern-tripwire passes; awaiting Status.
  - **24MUT-P1** — coverage-invariant substance (mutants for g13g/h/i authored + RED-certified live, `mutants.sh`
    false-positive fixed) REMEDIATED + CERTIFIED (`c5b8c27`, §4c); `just mutants` exit 0. Its part-2 per-round
    observer is OPERATOR-lane, coupled to 24TRIP-P2/P3, and recorded — not a builder-lane gap.
  - **24LOADOUT-P1** (reviewer companion + builder fix a) and **24LOADOUT-P2** (builder fix b) — the run.sh
    boot-seam honour-loadout + serve-probe (§4e); both landed and PROVER-VERIFIED (`2383b10`, `bd2acdc`), awaiting
    Status.
  - **24LOADOUT-P3** (reviewer-lane, §4e) — G1.3e/b migrated to `bootDirect` + new G1.3k serve-probe witness,
    REMEDIATED-BY-EXECUTION (`c950bad`) AND **PROVER-VERIFIED** (round 8, `e344b5d`, no new finding — migrated
    observers revived 4/4 GREEN, G1.3k teeth RED, 503-coupling pinned). No longer distinct from the others:
    like P1/P2 it is now landed + prover-certified, awaiting only Status.
  Their bodies are authoritative; the fixes shipped. This is bookkeeping the loop cannot self-close (`23META-M1`
  doctrine: the loop finds and fixes; the operator sets `Status`) — every OPEN row is now both worked and
  prover-certified; only Dave's `Status` flips remain.
- **24WIRE-P1 part 2** — SE key-custody upgrade (the seal effect ships; SE-grade custody is the next pass).
- **A03 at its floor (13, expected-RED, no regression from Q1/Q2):** grounding/prompts/agent API surface,
  plugin (L4 deferred), a `MakeOrphanScratchForTest` seam, `guard.Unspotlight` (24INJ-P2), and the *ephemeral*
  seal-family constructors (`NewSealedStore`/`SealDEK`/`UnsealDEK`/`NewSEKey`/`NewSoftwareKey`) — production
  seals via `OpenSealed` + `SealDEKPersistent`, so the ephemeral variants have no production caller. Each is
  governance-precedes-consumer or deferred-unit; none was introduced by Q1/Q2. Do not green it.
- **24DONE-P1** — this standing report instruction (a process invariant, not a defect).
- **Optional hardware UAT, not on the critical path:** thermal `powermetrics` hot/cool experiment, tier-swap
  under real load, and Q1's real-bad-deploy slot-swap — operator-at-the-box, none blocks the core promise.

## Bottom line

**Track A is converged, and the builder frontier is dry with no open product defect.** The at-rest security
core — the product's central promise — is built, proven on the M5 at every layer, and wired into the served
store (a provisioned mission's data is ciphertext at rest, proven live via G-L23h, fail-open caught). The record
is tamper-evident against wipe/truncation/drop as well as edits, and — since round 7 — against the drop-BOTH
(record + anchor) attack on a keyed store, which formerly read as cold. The served retrieval is query-aware.
Injection defence is on the served path with a correct, readable data-frame, and the content-refusal block now
covers EVERY answer channel including the provisional `token` SSE pre-stream on both the answer and report paths
(24REDACT-P2/P3) — the green-lie the previous report named as its one open hole is closed. With Q1 + Q2 the last
two operational timestamp-lies are closed: the blue/green self-heal seam is a real broker remediation with
auto-revert, and provisioning takes effect on the RUNNING box without a restart — in-flight-safe, fail-closed,
seal-preserving, and record-preserving (the append-only audit trail survives an online re-ingest, the exact
wipe-reads-as-cold defect prover pass 16 caught). Every closed finding has a gate that reds against its exact
defect; A03 sits at its expected floor (13) with no Q1/Q2/round-5–7 regression.

**What is not closed, stated plainly — CORRECTED 2026-07-29 at `1562c27`:** ~~nothing on the product~~. **Three
things on the product**, all named in §5 and none hidden: `24SEAL-P3` (a zero-byte `.dek` panics where it must
refuse — real, small, gateable without hardware), `24SEAL-P2` (the seal family the product ships is observed by
no gate, while the round reports tripwire #1 green off the dead ephemeral twin — HIGH, and over what `docs/00` §6
made the shipping default), and `24SRES-P1` (a refused bundle derivation half-consumed into the production
rendezvous dir — latent until the hardware day). All three are gate-blocked, which is the correct state and not
an excuse: the reviewer authors, the builder builds, and neither may skip the other. **The builder frontier is
dry; the loop is NOT at a prover-idle fixed point** — prover pass 26 is the newest word and is unremediated. The
older `OPEN` rows (24REC-P3, 24PROV-P2,
24PROV-P3, 24TRIP-P2, 24TRIP-P3, 24MUT-P1, and the 24LOADOUT-P1/P2/P3 boot-seam saga of §4e) are all
reviewer/builder-lane, worked to completion and mutant-certified, awaiting only Dave's `Status` flip — a
bookkeeping act the loop cannot perform for itself. *(The "one live exception" this sentence used to name —
24LOADOUT-P3 owing an out-of-loop re-verify — was discharged by prover round 8 at `e344b5d`; what unsettled the
fixed point since is prover 26, not the boot-seam saga.)* Two genuine residuals
are OPERATOR-lane, recorded not buildable: the coverage invariant's per-round observer (24MUT-P1 part 2, coupled
to 24TRIP-P2/P3 — a `drive.sh` convergence-logic change the loop does not own). The genuine remaining product
edges are the LIVE/hardware items that were never loop work: SE-grade key custody (24WIRE-P1 part 2, the seal
EFFECT ships; the KEY-custody hardening is the next scoped pass), and the optional hardware UAT (thermal
experiment, tier-swap under load, Q1's real-bad-deploy slot-swap). The most honest thing in this report remains
its posture: the method caught the loop overstating closes before (24REC-P1), again on the tamper-evidence core
(24REC-P3, the "defeats an attacker who rewrites both" claim was overstated for the drop-both case), and again on
THIS report's own "frontier dry" claim (24MUT-P1 — three eval gates green with no recorded mutant, the coverage
invariant silently exit-1 for two days) — each recorded as truth, fixed, and mutant-certified rather than
defended or buried.
