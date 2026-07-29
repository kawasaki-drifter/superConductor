# REVIEW — `24STAGE-P3` + `24SWEEP-P2` (and `24SWEEP-P1`) ACCEPTED; two HIGH/MED rows gated against the fix

**Reviewer pass, 2026-07-29. Base `27facc8` → `b082610` + this file.** Everything below was RUN on this box.
Nothing here is inferred, and no line of product code was written or touched: `git status` shows no
modification under `services/`, `cmd/` or `core/` at any point in this pass, and the only tracked files this
pass changed are under `gates/` plus this review.

---

## 1. Verdict

| row | state |
|---|---|
| `24STAGE-P3` (HIGH) | **DONE.** `G-STG-g`/`G-STG-h`/`G-STG-i` green, each certified by a mutant that reds it. |
| `24SWEEP-P2` (HIGH) | **DONE.** `G-L23t`/`G-L23u` green, each certified. |
| `24SWEEP-P1` (HIGH) | **DONE, and this is the one the builder could not close** (`H-p3-9`). `G-L23q` went green with `64264a3`; its mutant was recorded as OWED in an `.md` and is now written and certified RED. |
| `H-p3-6` — five rotted mutants | **REPAIRED**, all five, all certified. The builder found and diagnosed every one. |
| `H-p3-2` — the fifo hang | **CLOSED with a gate** (`G-STG-k`, green at authoring + certified). Only the reviewer could. |
| `24STAGE-P4` (HIGH) | **GATED, RED at HEAD** — `G-STG-j`, contract §7 obligation 5. Builder's. |
| `24SWEEP-P3` (MED) | **GATED, RED at HEAD** — `G-L23v`. Builder's. |

`just gates`: **48 ok, 3 FAIL** — `antipattern` (A03, the committed ledger, **count 14, unchanged and
itemised**), plus `zeroize-staging` and `L2.3` failing **only** on the two gate-first rows above. Every other
gate in both units is green.

---

## 2. The mutant pass, verbatim

```
$ sh scripts/mutants.sh --apply-all gates/zeroize-staging
  g-stg-a-a-name-list-not-the-directory.sh: RED  (gate TestG_STG_a_ShredStagingDirDestroysEverything caught it, -tags 'gate'; GREEN before the mutation)
  g-stg-b-the-sweep-reports-nil-over-a-survivor.sh: RED  (gate TestG_STG_b_UnshreddableArtefactIsReported ...; GREEN before the mutation)
  g-stg-b-the-sweep-stops-at-the-first-survivor.sh: RED  (gate TestG_STG_b_UnshreddableArtefactIsReported ...; GREEN before the mutation)
  g-stg-c-the-fourth-half-is-misnamed.sh: RED  (gate TestG_STG_c_StagingHalfObservesIndependently ...; GREEN before the mutation)
  g-stg-c-the-fourth-half-observes-nothing.sh: RED  (gate TestG_STG_c_StagingHalfObservesIndependently ...; GREEN before the mutation)
  g-stg-d-24stage-p1-as-it-shipped.sh: RED  (gate TestG_STG_d_ZeroizeCoversThePromotedCorpus ...; GREEN before the mutation)
  g-stg-e-no-boot-sweep.sh: RED  (gate TestG_STG_e_BootSweepsAbandonedStagingCorpus ...; GREEN before the mutation)
  g-stg-f-the-reopen-keeps-its-input.sh: RED  (gate TestG_STG_f_FailedReopenDestroysThePromotedCorpus ...; GREEN before the mutation)
  g-stg-g-the-walk-follows-the-configured-path.sh: RED  (gate TestG_STG_g_ASymlinkedStagingPathIsNotAVanishedCorpus ...; GREEN before the mutation)
  g-stg-h-a-symlink-is-the-plaintext-it-names.sh: RED  (gate TestG_STG_h_TheShredDoesNotReachOutsideTheStagingDir ...; GREEN before the mutation)
  g-stg-i-tidy-the-staging-dir-away.sh: RED  (gate TestG_STG_i_TheBootSweepDoesNotDeleteTheOperatorsStagingPath ...; GREEN before the mutation)
  g-stg-k-the-fifo-is-opened-like-a-file.sh: RED  (gate TestG_STG_k_TheShredTerminatesOverAnUnopenableEntry ...; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).      [12/12]

$ sh scripts/mutants.sh --apply-all gates/L2.3
  g-l23a … g-l23p (10 pre-existing): RED, each GREEN before its mutation
  g-l23r-detach-downgraded-to-unmount.sh: RED  (gate TestG_L23r_ZeroizeReleasesTheDevice ...; GREEN before the mutation)
  g-l23s-detach-downgraded-to-unmount.sh: RED  (gate TestG_L23s_CleanCycleLeaksNoDevices ...; GREEN before the mutation)
  g-l23t-only-mounted-images-are-visible.sh: RED  (gate TestG_L23t_SweepFindsAnUnmountedOrphan ...; GREEN before the mutation)
  g-l23u-every-ram-image-is-ours.sh: RED  (gate TestG_L23u_SweepLeavesAForeignRAMDeviceAlone ...; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).      [14/14]

$ sh scripts/mutants.sh --apply gates/L2.3/mutants/g-l23q-sweep-detach-downgraded-to-unmount.sh
  g-l23q-sweep-detach-downgraded-to-unmount.sh: RED  (gate TestG_L23q_SweepReleasesTheDevice ...; GREEN before the mutation)

$ sh scripts/mutants.sh --apply gates/L2.3/mutants/g-l23t-only-mounted-images-are-visible.sh   # re-run after amending G-L23t
  g-l23t-only-mounted-images-are-visible.sh: RED  (... GREEN before the mutation)
```

**Both passes were run again after every gate edit in this pass**, so no certification above predates the
tree it certifies. `hdiutil info | grep -c 'ram://'` = **0** before and after all of it: the census the
builder handed over at 0 stayed at 0, and nothing in this pass leaked a device.

### The six new mutants

| mutant | the defect it reproduces |
|---|---|
| `g-stg-g` | the bound is resolved and the WALK is not — `filepath.Walk(dir)` instead of `(root)`, so the operator's staging symlink is classified prunable, removed, and the re-walk reads its absence as the mission being gone. The shippable form of 24STAGE-P3, not a caricature. |
| `g-stg-h` | `case !info.IsDir():` — one word, as it shipped at `4597e00`. `shredFile` follows the symlink and overwrites the operator's file outside the bound. |
| `g-stg-i` | `os.RemoveAll(dir)` once the artefacts are destroyed — "the staging dir is empty now, tidy it away". The single most plausible line anybody would add, and it bricks every subsequent ingest. |
| `g-stg-k` | the SAME `!IsDir` word as `g-stg-h`, pointed at its OTHER effect: a fifo is opened `O_WRONLY` and the destruction never returns. |
| `g-l23t` | `if img.mountPoint == "" { continue }` — 24SWEEP-P2 restored in one line, with 24SWEEP-P1's fix left in place. |
| `g-l23u` | the ownership test deleted: every `ram://` image on the box treated as ours. |
| `g-l23q` | the owed one: `diskutil unmount force` back in the sweep. |

`g-stg-h`/`g-stg-k` and `g-l23r`/`g-l23s` are deliberate pairs — one mutation, two observers, each separately
certified. That is the discipline 24SWEEP-P1 taught (one proxy, three observers, no mutant between them), and
if a future edit makes one of a pair vacuous, the pair is what says so.

---

## 3. What I added, and why each was allowed

**`G-STG-j`** (`gates/zeroize-staging/g_stg_hard_link_test.go`, contract §7 obligation 5) — `24STAGE-P4`,
an OPEN reviewer-lane row. **RED at HEAD, measured on my own fixture rather than taken from the row:**

```
the operator's file … was OVERWRITTEN with random bytes (158 bytes now, want the original 158),
and the zeroize reported <nil> (Survived=[])
```

Its anti-vacuity control — four single-named artefacts, one nested — is **GREEN**, so "refuse anything you
cannot prove" does not pass. §7 records the one alternative fix it forecloses (unlink the extra name and
report clean) **with the argument**, because a gate that forecloses a defensible answer silently is a gate
that learned a shape.

**`G-L23v`** (`gates/L2.3/g_l23v_live_scratch_test.go`) — `24SWEEP-P3`. **RED at HEAD:**

```
detached=[<live> <orphan>] … write to the held handle afterwards: input/output error
```

Two scratches minted by the product's own `newRAMScratch`, identical in everything the sweep examines,
differing only in whether a handle is held. The dead one IS released in the same call, so the anti-vacuity
half passed at HEAD — the gate cannot be satisfied by sweeping nothing.

**I probed that the property is SATISFIABLE before requiring it**, which is a step I have skipped before: with
one handle held, `hdiutil detach <dev>` (no `-force`) fails `Resource busy` (rc 16) and the device stays
attached; with the handle closed the same command ejects it. So there is at least one unprivileged
observation of liveness available today, and the gate names it without prescribing it.

**`G-STG-k`** (contract §8 obligation 6) — the builder's `H-p3-2`, **green at authoring**, like `G-L23r`/`s`.
Adding a gate at acceptance is legitimate only when the acceptance exposed a hole in the protocol
(`docs/03` §4); this is that case, and it is the builder's hole rather than my discovery. The 15-second bound
lives **in the gate**, not in the product: `mutants.sh` has no timeout, there is no `timeout(1)` on macOS,
and a mutant that hangs the runner is worse than no mutant.

---

## 4. The builder was right, five times, and one of them is a NEW ROT CLASS

**This section is the load-bearing one.** The builder has now been right about the reviewer's own gates in
every round I can find, and it refused to fix any of it because it is under `gates/`. Both halves of that are
correct.

1. **`g-l23r`/`g-l23s`'s over-application guard pinned the very defect its neighbour gate exists to remove.**
   The guard asserted the sweep still contained `exec.Command("diskutil", "unmount", "force", vol)` — 24SWEEP-P1
   itself, which I had gated (`G-L23q`) and handed over as live work **in the same round**. So the moment the
   builder fixed it, both mutants reported `over-applied — the sweep was disturbed`: a false statement naming
   the wrong cause. **The class, and the builder stated it generally and correctly: an anti-over-application
   guard must be anchored on something INVARIANT; anchored on a defect a live OPEN row will delete, it is
   guaranteed to rot the moment its own project succeeds.** Both are now anchored on
   `git diff --quiet HEAD -- <the file this mutation must not touch>`, which is strictly stronger than the
   line-presence form and cannot rot. The three new mutants that need the same guard use the same form.
2. **`§5(a)` — §6's diagnosis blamed the SHARED traversal, and that was wrong.** Taken literally it
   prescribes duplicating the walk, and two subtly different traversals is a worse defect in the same family.
   Two observers agreeing is only a defect when they agree about a class they BOTH misclassify; the
   independence §3 demands is **temporal** (`Gone` re-reads the filesystem after `Destroy`), not structural.
   §6's obligations never required two traversals, so the fix — one traversal, correct classification — is
   in-contract, and the diagnosis is now corrected in the contract with change-log row 6. My sentence pointed
   at the shape when the defect was in what the shape was asked.
3. **`§5(c)` — `G-L23t`'s `strings.Contains(d, devNode)`.** `/dev/disk38` is a substring of `/dev/disk385`,
   in a file whose own `deviceAttached` helper matches the first field exactly *and says why in a comment*.
   Amended to a first-field equality (the volume name stays a `Contains` — it is a full unique name, and the
   sweep wraps it as `<dev> (<name>)`), and `g-l23t` was re-run afterwards to prove the amendment did not
   make the gate vacuous.
4. **`§5(d)` — the stale `staging_shred.go:29-32` citation in §6.** Corrected, and now cites the SYMBOL:
   line numbers rot, and that one rotted inside a single round.
5. **`H-p3-7` — a DELETION mutant needs its own post-check that the deleted thing is gone.** This is exactly
   right and it is the diagnosis of `g-reopen-d`'s silent rot last round. Applied: `g-stg-h`, `g-stg-k`,
   `g-l23u` and `g-l23q` each assert the removed construct is ABSENT by content and by count, not merely
   that a marker arrived. The builder also measured that `--apply-all` in `just mutants` would have caught
   5/5 of this round's rots and still missed `g-reopen-d` — see §6 for what I am and am not doing about that.

The builder also declined to touch `gofmt` drift it did not cause (`H-stg-8`), re-measured the lint baseline
in a worktree before claiming a regression (**11, not 10 — my own memory of 10 was stale**), and re-ran every
mutant pass anchored in a file it edited *without being asked*. That last one is the only reason the five
rots were found this round instead of in three rounds' time.

---

## 5. The builder's `## HOLES`, each answered

- **`H-p3-1` — an out-of-bound inner symlink makes the zeroize uncompletable until the operator removes it.**
  **ACCEPTED as correct, and §7 now makes the same trade explicitly for hard links** rather than leaving it
  to a gate's silence. Fail-closed is right: the alternative is `{"zeroized":true}` over reachable mission
  plaintext. The trade is now IN the contract (§7, "the one thing this section forecloses"), which is where
  the builder said it belonged.
- **`H-p3-2` — nothing gates the fifo hang.** **CLOSED**: §8 obligation 6 + `G-STG-k` + its mutant. §3 above.
- **`H-p3-3` — the sweep's ownership test is a NAME.** **CONFIRMED and DISTINGUISHED from `24SWEEP-P3`.**
  `G-L23v` gates LIFETIME (is this scratch live?); `H-p3-3` is IDENTITY (is this scratch ours?), and nothing
  on a mission scratch is cryptographically ours. A product-written marker is the same answer the staging
  directory's exclusivity question wants, one subsystem over — **so both go to Dave together** (§8) rather
  than being settled by a gate. `G-L23v` deliberately does not narrow it: its live and dead fixtures are
  both `sc-`-named, so a fix may answer liveness without touching ownership.
- **`H-p3-4` — the 375 devices were the BOX's state, not the repo's.** Acknowledged. Every measurement in
  this pass started and ended at **0**, and `G-L23s` remains a delta so it neither passes because of a
  backlog nor hides a leak behind one.
- **`H-p3-5` — the pre-mount sweep's notes are still unreported between boot and provision.** **DEFERRED,
  with a reason, and the reason is `24SWEEP-P3`.** The builder is right that closing it properly needs new
  exported API and right that the shape is mine. But the liveness fix must report what it DECLINED to
  release — that is `G-L23v`'s "NAMED" assertion — and that is the same channel `H-p3-5` needs. Freezing two
  shapes for one channel is how the `cmd/scd`↔`services/knowledge` seam came to be compared by nothing
  (§2 of the contract). **So: the sweep's report shape is frozen ONCE, after `24SWEEP-P3` is built, and
  `G-L23v`'s soft assertion is the first requirement on it.** Wiring the boot seam (which needed no new API)
  and naming the residual in the code was the right call in the meantime.
- **`H-p3-6` — five rotted mutants owed.** **PAID**, all five, §2 and §4.
- **`H-p3-7` — `--apply-all` would catch 5/5 and still miss `g-reopen-d`.** **ACCEPTED as a conclusion and
  half-acted-on.** The post-check discipline is now in every mutant I wrote this pass. **I am NOT changing
  `just mutants` to run `--apply-all`**, and the reason is measured rather than aesthetic: this pass's two
  `--apply-all` runs took ~4 and ~6 minutes on real hardware for two units, so a corpus-wide `--apply-all`
  in the loop's own `mutants` target would put tens of minutes on every pass and 35 livegate mutants would
  DEFER anyway. The justfile is the builder's file in any case. **The residual is real and stays open:
  nothing mechanises "re-run the mutants of any unit whose product file moved."** What made it work this
  round was the builder choosing to do it. That is a favour, not a mechanism, and I am recording it as such
  for the third round running rather than pretending the post-checks closed it.
- **`H-p3-8` — 35 gates with no recorded mutant, 5 newly coverable.** **Six discharged** (`G-STG-g/h/i`,
  `G-L23t/u`, `G-L23q`). `just mutants` uncovered count: **40 → 36**, per-block `1·5·10·1·2·9·4·3·1`. Of the
  36, **two are the gate-first rows authored this pass** (`G-STG-j`, `G-L23v`) and 34 are the standing
  backlog. It is mine, and it is not shrinking fast enough.
- **`H-p3-9` — cannot mark either row done.** Resolved: three rows done, §1.

---

## 6. My own errors, named

1. **`G-STG-h`'s fixture holds the LINK KIND constant — that is `24STAGE-P4`, and it is mine.** Its own
   comment says *"it does not matter how it got there — an operator's symlink, a restore, a shared
   directory"* and then expresses the property with **one** link mechanism. §6's obligation 3 said the
   destruction "is bounded by `dir`" and never said what a bound IS, so the implementation answered PATH and
   was not wrong to. **This is the third rotation of one diagnosis in one contract** — row 1 EXTENSION, row 3
   TYPE, row 4 INODE-vs-PATH — and each rotation was found by the prover, not by me.
2. **`G-L23u` varies the NAME.** It is the anti-vacuity control for `G-L23t` and it is a good one, but by
   varying the volume name it made the ownership axis the only one under test, which is why neither gate
   could see that the name is the wrong question. `24SWEEP-P3` is the cost.
3. **The `g-l23r`/`g-l23s` guard was mine**, and it was written *carefully* — it is the "guard
   over-application POSITIONALLY" discipline from the 24SEAL round, pointed at the wrong referent. Careful
   and wrong is the combination this project keeps producing at the reviewer's end.
4. **`g-stg-k`'s first draft refused to apply**, asserting the switch's `default:` branch was gone when the
   mutation leaves it in place and merely unreachable. It failed LOUDLY, which is the design working, and
   the check is now a count of the surviving cases. Recorded in the script.
5. **My memory said the lint baseline was 10.** It is 11 and was already 11 before the builder's change. The
   builder measured it in a worktree; I had been carrying a stale number that could have been used to accuse
   a clean change of a regression.

---

## 7. Handed to the builder

Two gates, both RED at HEAD, both with their obligation frozen and their controls green:

| row | gate | the fix property, and where it is written |
|---|---|---|
| `24STAGE-P4` (HIGH) | `G-STG-j` | `gates/zeroize-staging/CONTRACT.md` §7 obligation 5. A link count > 1 means another name exists and containment cannot be established: **refused, NAMED, not destroyed**, with the artefacts beside it still destroyed. §7 also names the platform question the reviewer cannot answer for you — `staging_shred.go` carries no build tag and `os.FileInfo` has no portable link count. **The gate observes the effect and says nothing about the mechanism.** |
| `24SWEEP-P3` (MED) | `G-L23v` | `gates/L2.3/CONTRACT.md` change log. Liveness must be OBSERVED, not inferred from the volume name; the gate accepts a holder check or an interlock the sweep is downstream of, and requires that what is declined is REPORTED. `H-p3-5`'s report shape should be frozen with that report, not before it. |

**Not handed over, and deliberately:** the tripwire line `seal-orphan-scratch-swept -> TestG_L23g` is still
`24TRIP-P4` (OPEN, REVIEWER) and is now *partly* unblocked by this pass — `G-L23q` has a runnable certified
mutant, so the referent can move to a gate whose oracle is the DEVICE. The justfile is the builder's file, so
the line move is yours if you want it, but **the mechanical half is mine and I have not built it.** The naive
form — "a tripwire referent may not be a test named in an OPEN row" — is unsound: `24TRIP-P4`'s own row names
`TestG_L23q` approvingly, so that rule would forbid the very fix. It needs a source of truth about which gate
observes which property, which does not exist yet. Recorded here so the next reviewer pass starts from the
dead end rather than rediscovering it.

---

## 8. HOLES FOR DAVE (carried, unresolved, not gated away)

- **Does the product own `--provision-staging-dir` exclusively?** Carried from `REVIEW-24STAGE-accept.md` §7.
  Every entry class this contract now refuses — a symlink out, a hard link out, a fifo — is an artefact the
  product does not write and no document forbids. If the answer is "exclusively", refusing is unambiguously
  right and the refusals could become louder. If not, `H-p3-1`'s trade is a real operational cost.
- **Is a mission scratch cryptographically ours?** `H-p3-3`. Both this and the question above want the same
  answer — a product-written marker — and both are one subsystem apart. Neither is gateable without deciding
  an operator question, so neither is gated.
- **`24INTENT-Q3`** (prover pass 39, OPERATOR lane): the boot sweep is an automatic unauthenticated
  destruction, against `docs/00` §3's *"no automatic trigger"*. Not touched. Note that `G-STG-i`,
  `G-STG-j` and `G-STG-k` all now constrain what that boot sweep may destroy, which bounds the blast radius
  without answering the question.

---

## 9. State

| | |
|---|---|
| `27facc8` → `ad0e1e3` (mutants + rot repair) → `027c136` (`g-l23q`) → `b082610` (the two new gates) → this file | tree clean; nothing outside `gates/` modified |
| `go test -tags gate ./gates/zeroize-staging/` | 10 PASS, **1 FAIL = `G-STG-j` only** (gate-first) |
| `go test -tags gate ./gates/L2.3/` | 22 PASS, **1 FAIL = `G-L23v` only** (gate-first) |
| `sh scripts/mutants.sh --apply-all gates/zeroize-staging` | **12/12 RED**, each GREEN before its mutation |
| `sh scripts/mutants.sh --apply-all gates/L2.3` | **14/14 RED**, plus `g-l23q` certified separately |
| `just gates` | 48 ok, 3 FAIL: A03 (**14**, unchanged, itemised) + the two gate-first rows |
| `just tripwire` | **EXIT 0**, deterministic subset GREEN |
| `just mutants` | RED, **36 uncovered** (`1·5·10·1·2·9·4·3·1`) — was 40; 2 of the 36 are this pass's gate-first gates |
| `go build ./...` · `go vet ./...` | clean |
| `hdiutil info \| grep -c 'ram://'` | **0**, before and after every run in this pass |
