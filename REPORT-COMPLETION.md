# REPORT-COMPLETION — superConductor (updated 2026-07-28, Track A CONVERGED — Q1 + Q2 + prover rounds 5–7 + coverage-invariant remediation 24MUT-P1 **and its follow-on 24MUT-P2**, prover-idle fixed point now **established** over the remediation)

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

## §5 — What genuinely remains

**No open product defect.** Every OPEN row below is worked to completion on the reviewer lane and reads `OPEN`
only because Dave has not yet flipped `Status` — Dave sets `Status`, not the loop; the row bodies are
authoritative and the fixes have shipped.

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

**What is not closed, stated plainly:** nothing on the product. The remaining `OPEN` rows (24REC-P3, 24PROV-P2,
24PROV-P3, 24TRIP-P2, 24TRIP-P3, 24MUT-P1, and the 24LOADOUT-P1/P2/P3 boot-seam saga of §4e) are all
reviewer/builder-lane, worked to completion and mutant-certified, awaiting only Dave's `Status` flip — a
bookkeeping act the loop cannot perform for itself — **with one live exception: 24LOADOUT-P3's reviewer repair
(`c950bad`, the newest word) still owes an out-of-loop prover re-verify** before this report can honestly re-claim
the prover-idle fixed point its header names. The builder frontier is dry; the loop is not yet at a re-established
prover-idle convergence over the boot-seam saga. Two genuine residuals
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
