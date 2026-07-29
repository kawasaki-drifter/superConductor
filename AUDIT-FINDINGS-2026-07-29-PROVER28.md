# Prover pass 28 — out-of-loop falsification

**HEAD audited:** `ffb2e1e` (last prover commit `872ecaf`; 15 commits of delta, **zero product files changed**).
**Toolchain:** Go 1.26.4 present. Every verdict below is **RUN, not READ**, in throwaway clones
(`/tmp/pv28`, `/tmp/pv28b`), except where explicitly marked unreachable-by-prover.

The entire delta since the last pass is the certification machinery itself — the mutant runner
(`scripts/mutants.sh`: baseline-green 24RUN-P1, CI apply-and-restore 24RUN-P2, re-entrant restore),
the coverage checker and the tripwire target (`justfile`), and gate/mutant re-authoring. So this pass
probed the machinery, from outside, by execution.

---

## F1 (HIGH) — the tripwire target never checks its tripwires ran; one build-tag line silently removes an append-only tripwire from the exam, the tripwire list, and the mutant runner at once

**Where.** `justfile:57-136` (the `tripwire` recipe), specifically the seven executed `go test -run`
invocations at `justfile:68-70, 73, 83, 94, 97, 113, 132-134`, against the index they certify at
`justfile:193-212`.

**Property claimed.** `justfile:43-56` and `PROMPT-PROVE.md` §3: these are "the properties whose SILENT
regression is unrecoverable in the field — re-checked EVERY round, unconditionally". The recipe's own
words: *"The deterministic subset EXECUTES here and reds if any tripwire regresses."*

**Mechanism actually observed.** A `-run` regex selection, judged **only by `go test`'s exit code**.
`go test -run` that matches **no test exits 0** (`ok ... [no tests to run]`). Nothing in the recipe asserts
that any selected test executed — with exactly one exception, the seal family, which does count
(`justfile:160` `seal_ran`, `justfile:181` `seal_ran -lt 4` → RED). **18 of the 19 executed index lines
have no such assertion.** Three of `PROMPT-PROVE` §3's five tripwires sit in the unguarded set
(append-only, provenance-never-launders, no-unauthenticated-file-read); the seal is the guarded one, and
sandbox-denies-network is parked LIVE.

**Effect measured.**

*Probe 1 — rename (clone `/tmp/pv28b`, one `perl -i` per test):*

| renamed away | `just tripwire` |
|---|---|
| `TestG22g_RecordRefusesRawDML` (record-append-only, EFFECT) | exit **0**, `TRIPWIRE: deterministic subset GREEN` |
| `TestG12g_SandboxProvenanceIsComputedOnly` (provenance-never-launders) | exit **0**, GREEN |
| `TestGReopenE_RecordSurvivesCorpusReopen` (record-survives-reopen, sealed) | exit **0**, GREEN — and the index line printed **`green (observed this round)`** for a test that no longer exists |
| all three §3 tripwires at once (`TestGStoreI_…`, `TestG22g_…`, `TestG12g_…`) | exit **0**, GREEN; index still lists all three with their bracketed teeth |

The `[no tests to run]` marker does appear in the target's own output in the rename case, so a careful human
reader *could* catch it. Probe 2 removes even that.

*Probe 2 — the build tag. **ONE LINE**, `gates/L2.2/g22g_raw_dml_test.go:1`, `//go:build gate` →
`//go:build gate && livegate`* (a plausible re-author; the reviewer moved gates between tag sets twice in
this very round). Measured, all four mechanisms, on the committed change:

```
just gates          ->  ok  superconductor/gates/L2.2   0.448s        GREEN (no marker at all)
just tripwire       ->  exit 0, "TRIPWIRE: deterministic subset GREEN"
                        index still prints:  record-append-only (EFFECT) -> L2.2/TestG22g_RecordRefusesRawDML [g22g-drop-triggers]
just mutants        ->  "all gates in gates/L2.2 have a recorded mutant"   (verify-coverage is file-existence)
mutants.sh --apply-all gates/L2.2
                    ->  exit 0.  g22g-drop-triggers.sh: DEFERRED to the box (livegate)
                        "MUTANT PASS (PARTIAL): 12 mutant(s) made their gate RED."
```

`PROMPT-PROVE` §3's *"The record is append-only. No deletion, no in-place edit, reaches it"* is now observed
by **nothing**, and there is no `[no tests to run]` marker anywhere because the package's `gate`-tagged
siblings still run. Note the runner does not error — it **reclassifies the deterministic tripwire as a
livegate one and defers it indefinitely**, so the deferral channel 24RUN-P2 just widened becomes the
disposal route. (Probe 2 on `gates/L1.2` instead *does* red, but only incidentally: `g12g` is that package's
only `gate`-tagged file, so the move empties the package and `go test` fails to build. That is luck, not a
guard.)

**Why the gate and its mutant both missed it (docs/06 §0).** A mutant certifies that a **gate observes the
product**. Nothing owns the binding between a **tripwire index entry and the test that is supposed to run
for it** — the `24TRIP-P2` / `23META-M1` "the verdict is never looked at" shape, one layer up. The runner
has this guard, written down as load-bearing, three times over (`mutants.sh:21` build-tag misclassification,
`:365` `base_ran -eq 0` → `NORUN`, `:487` `ran -eq 0` → return 4). **Direct contrast, same tree, same
rename:**

```
sh scripts/mutants.sh --apply gates/L2.2/mutants/g22g-drop-triggers.sh
  -> exit 4:  "GATE DID NOT EXECUTE — the -run pattern 'TestG22g_RecordRefusesRawDML' matches no
               test in gates/L2.2 ... Runner/gate error, NOT a passing mutant."
just tripwire
  -> exit 0:  "TRIPWIRE: deterministic subset GREEN."
```

The guard exists, is correct, and is in the wrong file. This is 24RUN-P1's own shape recurring: a check
enforced on the synthetic path and omitted from the load-bearing one. It is also the **mirror of the
invariant G0.6 was just built to hold** (`gates/D0/g06_tripwire_honesty_test.go`): G0.6 catches *parked but
observable*; nothing catches *claimed-executed but not observed*. The parked list is a **capability**
statement; the executed list is a **proof** statement — the second is the one that must not lie.

**Reachability / blast radius.** No hardware needed; a one-line edit anywhere in the round. Under the
unmanned loop nothing runs `--apply-all` (`just mutants` is verify-coverage only), so the runner's guard
never fires automatically — the only automatic reader is the tripwire target itself. Affects 18 of 19
executed index lines, including three of `PROMPT-PROVE` §3's five. Field consequence of the measured case:
the append-only record — `docs/00` §3 *"The system reports its own truth"* and the whole tamper-evidence
story — regresses with every dashboard green.

**Shape of the fix (property, for the REVIEWER — not code).** *Every tripwire index line that claims to have
been executed this round must be backed by an observation the round actually made: for each executed `-run`
selection, the number of tests that ran must be asserted against the number of index lines it certifies, and
a shortfall is RED, never green.* The seal block at `justfile:156-186` already implements exactly this
(`seal_ran -lt 4` → RED) and is the in-repo pattern to generalise. The durable half — and the one that stops
a third recurrence in this list — is that **the count is declared per line, so adding an index entry without
adding an observation is itself the failure.** G0.6 is the natural home: it already parses this recipe.

---

## F2 (HIGH) — `24MUT-P3` and `24RUN-P3` were "recorded" into prose; neither has a row in `OPEN-FINDINGS.md`, and one of them is a live product-mutating defect with no lane

**Where.** `OPEN-FINDINGS.md` (absent), vs `REVIEW-24RET-P1-P2-24TRIP-P5.md` §10-§12, `scripts/mutants.sh:274-286`,
`justfile:61-67, 196, 200, 207-208`, `gates/guard-output/CONTRACT.md`, `REPORT-COMPLETION.md`,
`REPORT-frontier-dry-a027d83.md`.

**Property claimed.** Commit `a027d83`: *"REVIEW §10-§12 — 24MUT-P3 … and 24RUN-P3 … "*; commit `9fd6185`:
*"the interrupt-restore trap is WITHDRAWN and **recorded as 24RUN-P3**"*; `mutants.sh:285`: *"**Recorded as
24RUN-P3** with the reproduction in REVIEW-…§11, to be built deliberately"*. `OPEN-FINDINGS.md` is the ledger
the loop reads to assign lanes.

**Effect measured.** Exhaustive grep at `ffb2e1e`:

```
grep -c '24MUT-P3' OPEN-FINDINGS.md   -> 0
grep -c '24RUN-P3' OPEN-FINDINGS.md   -> 0

files mentioning 24MUT-P3: justfile, REPORT-frontier-dry-a027d83.md, REVIEW-24RET-P1-P2-24TRIP-P5.md,
                           REPORT-COMPLETION.md, drive-unmanned-20260729-0633.log, gates/guard-output/CONTRACT.md
files mentioning 24RUN-P3: REPORT-frontier-dry-a027d83.md, REPORT-COMPLETION.md,
                           REVIEW-24RET-P1-P2-24TRIP-P5.md, drive-unmanned-20260729-0633.log, scripts/mutants.sh
```

Every ID the *prover* filed in pass 27 (`24RUN-P1`, `24RUN-P2`, `24RET-P1`, `24RET-P2`, `24TRIP-P5`) has a
ledger row. Neither ID the *reviewer* self-recorded mid-round does. The routing works in one direction only.

**Why nothing caught it.** No gate observes the ledger; "recorded" is satisfied by writing the string
anywhere. This is the **2026-07-23 META SEVERE recurring** (`AUDIT-FINDINGS-2026-07-23-META.md`: the
`docs/06` §3 reopen channel had no receptacle and no reader) — the receptacle now exists and was simply not
used, which is harder to see than its absence was.

**Reachability / blast radius.** `24RUN-P3` is not a documentation nit: it is a **live defect that leaves the
product mutated**. `mutants.sh:274-286` records the measurement — `--apply-all gates/guard-output | head -6`
SIGPIPEs the runner and `g-go-f-silent-brick`'s mutation (a dead guard model returning `Blocked:true`, the
silent brick) *stayed live in `services/guard/content.go`*; only `git status` noticed, and the next
`git commit -a` ships it. Ctrl-C and a CI timeout are the same path. The current mitigation is a **comment
telling the operator not to pipe the runner into `head`**. With no ledger row it is in no builder lane and
no reviewer lane. `REPORT-COMPLETION.md` counts "three open product defects" from the REVIEW prose rather
than from the ledger, so the completion report and the ledger now disagree about what is open.

**Shape of the fix (REVIEWER).** File both rows with their measured reproductions and lanes. The durable
property worth gating: *an OPEN-FINDINGS id cited anywhere in the tree (`REVIEW-*.md`, `REPORT-*.md`,
`justfile`, `scripts/`, `gates/*/CONTRACT.md`) must exist as a row in `OPEN-FINDINGS.md`* — mechanical,
greppable, and it closes the reviewer-self-record direction that the prover-filed direction already has.

---

## F3 (MED) — the parked LIVE tripwire block names seven bracketed "teeth" that do not exist as runnable artifacts; the `PROSE ONLY` marking was applied to four lines and not to these

**Where.** `justfile:225-236` (the `unreachable-per-round` block) × `gates/provision/mutants/`,
`gates/operator-runtime/mutants/`.

**Property claimed.** `justfile:61-62`: *"A bracketed `[name]` in the index below is the mutant that proves
the line has teeth."* Four executed lines are honestly annotated `PROSE ONLY, no runnable mutant — 24MUT-P3`.
The parked block carries seven bracketed names with **no such annotation**: `g-oprt-a-noop-shred`,
`g-oprt-b-engage-noop`, `g-oprt-b-engage-skips-gatematch`, `g-prov-a-hollow-200`,
`g-prov-a-promote-on-failure`, `g-prov-b-refresh-nonatomic`, `g-prov-c-dark-invents-lockout`.

**Effect measured.** All seven are `.md` prose. Both units hold **zero** `.sh` and **zero** `.gate` files:

```
gates/provision/mutants/         -> 4 files, all .md
gates/operator-runtime/mutants/  -> 3 files, all .md

sh scripts/mutants.sh --apply-live gates/provision
  -> "mutants: no mutants in /tmp/pv28/gates/provision/mutants"      exit 2
```

`just mutants` nonetheless passes both units — `verify_coverage`'s PRIMARY branch (`mutants.sh:92`,
`ls "${mut_dir}/${id}"*`) matches any file starting with the gate id, `.md` included. That half is the
already-known 24MUT-P3; what is **not** recorded is that these are the tripwires certified *only* on the
hardware day, so the discovery that the named teeth do not exist lands at the moment they are needed and
nowhere earlier.

**Shape of the fix (REVIEWER).** Extend the `PROSE ONLY` marking to the parked block — the marking is the
honesty mechanism and it must be complete or it implies the unmarked lines are backed. Then the same
invariant as F1's, one field over: *a bracketed teeth-name in the index must resolve to a runnable
`<name>.sh` + `<name>.gate` pair, or be explicitly marked as not doing so.* Greppable over the recipe.

---

## §4b — the intent pass

**Self-check first.** Re-read `docs/00-PRODUCT.md` from the file before judging any unit. My working summary
did **not** materially disagree with it. The thing I had under-weighted this pass is `docs/00` §6's
2026-07-27 row defining the **v1.0 completion set** and its one-sentence UAT — relevant because it is the
frozen answer to "what is left", and I would otherwise have inferred scope from `BUILD-QUEUE.md` alone.

**Units traced.** The certification machinery (runner, coverage checker, tripwire target) justifies itself
via `docs/03-METHOD.md` §3 and `docs/02` D0.3 → `docs/00` §3 *"The system reports its own truth… `never-fired`
is a runtime state"*. That chain bottoms out in a **frozen doc, not a loop-introduced artifact**. Not drift.
L5 / bundle / Docling / L2.5 / ASR / L4-wiring are all deferred in `BUILD-QUEUE.md`'s NOT-QUEUED table with
named `docs/00` §6 or `docs/02` §5 authority, and the deferrals match the frozen rows. **No drift finding.**

**One question for Dave (OPERATOR lane, not a gateable defect).** `BUILD-QUEUE.md` says, in the operator-
authorised queue: *"**After Q3 + Q4:** Track A re-converges… **Then the loop stops** — everything else on the
project is NOT loop work."* Q1–Q4 are all accepted and the builder has reported frontier-DRY twice
(`1562c27`, `a027d83`) with the queue exhausted. Since then the loop has run four further rounds, and
**zero product files have changed in 15 commits** — every commit repairs the loop's own certification
machinery. Each of those repairs is real (I confirmed the 24RUN-P1 baseline fix works, and this pass found
three more defects in the same machinery), so this is not busywork. But the frozen queue's own stopping
condition appears to have been met four rounds ago, and the loop is now auditing the auditor while the
completion set's remaining members are all Track B / hardware-day. **Is continued self-repair the intended
use of the loop here, or should Track A have stopped at `1562c27` with these findings handed to the
hardware-day list?** I cannot adjudicate this — it is a scope call on an operator-authorised file.

---

## Cleared — what I could NOT break (recorded so the next pass does not re-run it blind)

- **C1 — the 24RUN-P1 baseline fix holds, corpus-wide.** `--apply-all` across **all 47 mutant directories
  that hold a runnable mutant** (49 exist; 2 hold only `.md` — F3), in a clean clone at `ffb2e1e`:
  **235 certified RED + 34 DEFERRED (livegate) = 269 = every recorded `.sh` mutant in the tree, with
  0 INCONCLUSIVE, 0 VACUOUS, 0 FAILED-TO-APPLY, 0 GATE-DID-NOT-EXECUTE, 0 SELF-MUTATION.** 42 units
  reported the full `MUTANT PASS`, 5 `PARTIAL` (livegate deferrals only). Every certified line carries the
  new `GREEN before the mutation` clause. No pre-existing gate was silently already-RED — the accounting
  closes exactly, which is the strongest statement available that the fix did not merely add a message.
- **C2 — no mutant rot since the runner changes.** The project's own prescribed check after any runner
  change (*"re-run `--apply-all` across ALL units"*) had not been run corpus-wide since `29138c0`/`9fd6185`/
  `a027d83`. It is clean. Nothing has rotted the way `g13j` did for 39 commits.
- **C3 — `restore_tree` is sound on the non-signal paths.** `git status --porcelain` was **0 lines after
  every one of the 47 units swept**, including units whose mutants target `scripts/`, `justfile` and
  `gates/*/CONTRACT.md`. The `git diff HEAD` (not `git diff`) fix and the snapshot-restore both hold. The
  SIGPIPE/interrupt path is **not** cleared — that is 24RUN-P3, which is real and unrouted (F2).
- **C4 — the deterministic tripwires pass on an unmodified tree.** `just tripwire` at `ffb2e1e` in a clean
  clone: exit 0, all deterministic blocks green, `TestGReopenE` genuinely observed (not skipped — this host
  has `hdiutil`).
- **C5 — mutating a gitignored/untracked file would escape both the no-op check and the restore**
  (`git diff HEAD` sees neither, so `pre_sig == post_sig` and `snapshot_dirty` records nothing), leaving a
  permanent mutation and serving a stale cached baseline to later mutants. I grepped all 269 mutant scripts:
  **no current mutant targets a gitignored path** (`/provisioning/`, `/.run/`) — the hole is latent, not
  live. Recorded, not filed.
- **C6 — the SELF-MUTATION guard false-positives on pre-existing dirt.** `mutants.sh:429` tests
  `git diff HEAD --name-only`, which includes work that was already uncommitted, so *any* uncommitted edit
  inside a unit's gate dir makes **every** mutant of that unit return 3. Measured. It fails **safe** (refuses
  and fails the pass) and matches the project's standing "commit first" rule, so it is not filed.

## Tripwires — §3 status this pass

| Tripwire | This pass |
|---|---|
| The seal fails closed | **unreachable-by-prover** — signed binary built, but the SEP refuses while the console session is locked (`UNREACHABLE-THIS-ROUND`, the target correctly says so). Last genuinely proven **2026-07-28**, 4/4 EXECUTED, `REVIEW-Q4-runsh-banner-accept.md` §4. |
| The sandbox denies network | **unreachable-by-prover** (LIVE, `-tags 'gate livegate'`, real Seatbelt). Parked honestly by the target. |
| Provenance never launders | **GREEN this pass** (`TestG12g`, executed) — **but see F1: this line has no execution assertion and I removed it silently, twice.** |
| The record is append-only | **GREEN this pass** (`TestG22a`, `TestG22g`, `TestG_L22h_`) — **F1 case study; the EFFECT half was removed by one build-tag character with every target still green.** |
| No unauthenticated file read on loopback | **GREEN this pass** (`TestGStoreI_TraversalTagFailsClosed`) — same unguarded invocation as F1. |

**Staleness note (§3's own rule).** The seal tripwire has now been unreachable to the automated round on
consecutive passes for an environmental reason (screen lock), not a capability one. The target distinguishes
these correctly, which is exactly right — but an unmanned schedule that fires against a locked box will
never observe `docs/00` §3's load-bearing property. That belongs in front of Dave as a scheduling
constraint, and is already recorded under `24TRIP-P4`.

## Probe classes run this pass

1. **Harness self-falsification** — apply the loop's own defect classes to the machinery that certifies the
   loop (F1: the false-green guard the runner has and the tripwire target does not).
2. **Selection-vs-observation** — where a check selects by pattern, delete the target and ask whether the
   check notices (F1, rename ×4 and build-tag ×2).
3. **Cross-mechanism seam** — run the *same* defect past all four mechanisms (`just gates`, `just tripwire`,
   `just mutants`, `--apply-all`) and look for the one that absorbs it (F1: the runner defers it forever).
4. **Ledger/claim reconciliation** — grep every id claimed as "recorded" against the receptacle that routes
   work (F2).
5. **Artifact-existence vs artifact-claim** — resolve every bracketed teeth-name to a runnable file (F3).
6. **Corpus-wide rot re-check by execution** — the project's own prescribed post-runner-change sweep,
   46 units (C1, C2, C3).
7. **Latent-reach probe** — gitignored/untracked mutation targets, graded by whether any current mutant
   reaches them (C5).
8. **§4b intent trace** — `docs/00` re-read from file, self-check first, then unit justification chains.

**Not run this pass** (so a coverage drop is visible, not silent): no LIVE-hardware probe (no Ollama session,
locked SEP), no product-code probe — **no product file has changed since `1562c27`**, so the §1 "units
accepted since last pass" set was empty and this pass deliberately spent its budget on the machinery.
