# REVIEW — `gates/zeroize-staging` ACCEPTED (8/8 RED), and the unit it accepts is already reopened

**Reviewer round, 2026-07-29. Base `dec273c` → `701ed55`.** Phase A: the unit's six gates were green and
`gates/zeroize-staging/mutants/` was empty, so this is the mutant pass. Everything below was RUN on this
box; the transcripts are verbatim.

**Headline, and the two halves do not cancel:**

- **`G-STG-a` … `G-STG-f` are ACCEPTED.** Eight mutants, `--apply-all` reports every one RED, each GREEN
  before its mutation. The builder's `24STAGE-P1`/`P2` work stands.
- **The unit is NOT done.** Prover pass 38 landed `24STAGE-P3` (HIGH) against the fix itself, and three new
  gates are RED at HEAD. `24SWEEP-P2` (HIGH) says the same about `G-L23q`, which is my gate; two more.

---

## 1. The mutant pass — verbatim

```
$ sh scripts/mutants.sh --apply-all gates/zeroize-staging
mutant g-stg-a applied: the staging traversal enumerates two NAMES, not the directory
  g-stg-a-a-name-list-not-the-directory.sh: RED  (gate TestG_STG_a_ShredStagingDirDestroysEverything caught it, -tags 'gate'; GREEN before the mutation)
mutant g-stg-b applied: the staging shred discards what its destruction reported
  g-stg-b-the-sweep-reports-nil-over-a-survivor.sh: RED  (gate TestG_STG_b_UnshreddableArtefactIsReported caught it, -tags 'gate'; GREEN before the mutation)
mutant g-stg-b2 applied: the staging shred stops at the first artefact it cannot destroy
  g-stg-b-the-sweep-stops-at-the-first-survivor.sh: RED  (gate TestG_STG_b_UnshreddableArtefactIsReported caught it, -tags 'gate'; GREEN before the mutation)
mutant g-stg-c2 applied: the fourth half is misnamed
  g-stg-c-the-fourth-half-is-misnamed.sh: RED  (gate TestG_STG_c_StagingHalfObservesIndependently caught it, -tags 'gate'; GREEN before the mutation)
mutant g-stg-c applied: the fourth half's Gone answers 'gone' without looking
  g-stg-c-the-fourth-half-observes-nothing.sh: RED  (gate TestG_STG_c_StagingHalfObservesIndependently caught it, -tags 'gate'; GREEN before the mutation)
mutant g-stg-d applied: 24STAGE-P1 as it shipped — no half names the promoted corpus, and the reopen keeps it
  g-stg-d-24stage-p1-as-it-shipped.sh: RED  (gate TestG_STG_d_ZeroizeCoversThePromotedCorpus caught it, -tags 'gate'; GREEN before the mutation)
mutant g-stg-e applied: the shipped binary no longer sweeps the staging dir at boot
  g-stg-e-no-boot-sweep.sh: RED  (gate TestG_STG_e_BootSweepsAbandonedStagingCorpus caught it, -tags 'gate'; GREEN before the mutation)
mutant g-stg-f applied: the reopen no longer destroys its plaintext input
  g-stg-f-the-reopen-keeps-its-input.sh: RED  (gate TestG_STG_f_FailedReopenDestroysThePromotedCorpus caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

Re-run after the three new gates landed in the same package: **same result, 8/8.**

### RED for the RIGHT reason — checked on the two where a wrong reason was plausible

`--apply-all` reports an exit code. It does not report which line failed, and "RED ≠ right-reason RED" has
bitten this project before, so the two that could have reddened incidentally were run by hand:

```
$ sh gates/zeroize-staging/mutants/g-stg-d-24stage-p1-as-it-shipped.sh && go test -tags gate ... -run TestG_STG_d -v
    g_stg_staging_corpus_test.go:261: G-STG-d FAILED (24STAGE-P1): cryptoshred.Shred returned nil
    (Survived=[]) — so /v1/operator/zeroize answers 200 {"zeroized":true} — and the mission's document
    text is STILL READABLE at …/staging/corpus.db (88 bytes).
```

That is prover pass 37's measurement reproduced by the exam: `Shred=<nil>`, `Survived=[]`, canary readable.

```
$ sh gates/zeroize-staging/mutants/g-stg-b-the-sweep-stops-at-the-first-survivor.sh && go test … -run TestG_STG_b -v
    g_stg_staging_corpus_test.go:155: … corpus.db survived alongside the unshreddable artefact …
    (× 6 — corpus.db, corpus.db-wal, corpus.db-shm, corpus.db.staging, …-wal, …-shm)
```

Line 155 is the *"did not abandon the rest"* half, which is the half this mutant exists for. See §3.

### `g-stg-d` touches TWO sites, and that is argued in the script rather than hidden

`G-STG-d` observes a PROPERTY — the composition's verdict and the bytes agree — that two mechanisms now
serve (the reopen's destroy-on-every-exit, and the fourth half). Delete either alone and the gate stays
green *correctly*, because the property still holds; each has its own single-site mutant here (`g-stg-f`,
`g-stg-c`/`g-stg-a`). The defect that deletes the property is the one that shipped at `24a39f6`, and it
lived in two places. The justification is in the mutant's header so it cannot be read as convenience.

---

## 2. `H-stg-3` — the rotted `g-reopen-d`, re-anchored and certified

The builder found a reviewer mutant that had rotted and **refused to fix it because it is under `gates/`.**
That is the rule working, and it is the second time this exact script has rotted. Its measurement:

```
clone at 66741d8, mutant applied  -> --- FAIL: TestGReopenD_...  (CAUGHT)
clone at dd4edaf, mutant applied  -> --- PASS: TestGReopenD_...  (UNCAUGHT)
exit 0 in BOTH; marker grep, leftover guard and `go build ./cmd/scd/` all still passed.
```

`24STAGE-P1` moved the destruction into `ReopenCorpus`'s defer, so `main.go`'s call — the mutant's only
target — went **inert**, and deleting an inert call deletes nothing. Re-anchored onto **both** live
destroyers, because either one alone keeps the canary off the disk and a single-site mutation would
certify nothing. Certified on the box:

```
$ sh scripts/mutants.sh --apply gates/provision-reopen/mutants/g-reopen-d-no-shred-plaintext-staging.sh
mutant d applied: plaintext staging corpus no longer shredded (reopen defer + main.go call site)
  g-reopen-d-no-shred-plaintext-staging.sh: RED  (gate TestGReopenD_SealedMissionReopensSealed caught it,
  -tags 'gate livegate'; GREEN before the mutation)
```

**The gap is unclosed and I am not pretending otherwise.** Nothing re-runs a unit's mutant pass when the
*product* moves underneath it. This rot was found because a builder chose to re-run a mutant that was not
his, in a directory he may not edit. That is not a mechanism, it is a favour. The mechanical fix is a
`just mutants` that runs `--apply-all` rather than only `--verify-coverage`; it is `24RUN-P1`'s neighbour
and it is the reviewer's to build, not this round.

---

## 3. My own errors, named

**(a) `G-STG-b` was half vacuous, and the mutant pass is the only reason anyone knows.** The unshreddable
artefact was planted in a subdirectory named `locked`. `filepath.Walk` is lexical, so `locked/` was visited
*after* every `corpus.db*` — the mutant *"abort on the first artefact you cannot destroy"* therefore
aborted at the very last artefact, with everything else already destroyed, and the gate **STAYED GREEN**:

```
  g-stg-b-the-sweep-stops-at-the-first-survivor.sh: GREEN (gate … STAYED GREEN under this mutant — the gate is VACUOUS)
```

The gate's second half — *"it did not abandon the rest"* — could not fail for any implementation. Renamed
`aa-locked` so it sorts first; all six artefacts then survive the mutant and the gate reds on line 155.
**Gate amended at acceptance under `docs/03` §4**, recorded in `CONTRACT.md` change-log row 4 and in a
comment on the fixture itself, because the load-bearing thing here is a *filename* and nothing else would
ever have said so.

**(b) `g-stg-a`'s own did-it-apply check was wrong**, in the family of mistake this project keeps making
with greps: it used `grep -F` over a two-tab anchor, and the mutation's replacement line — indented one tab
deeper — *contains* that anchor as a substring. So it reported "the mutation did not land" over a mutation
that had landed perfectly. `grep -x` now. Cost: one pass.

**(c) `H-stg-6` — the builder is right and my arithmetic was wrong.** My previous review's uncovered-gate
tally dropped the `gates/guard-output` line from a sum whose own quoted output contained it. Re-measured
this round, itemised so the next reader does not have to trust a hand-typed number:

```
$ just mutants   (MISSING blocks, counted)
L1.2 1 · L2.2 5 · L2.3 12 · SPINE 1 · SPINE/s6 2 · guard-output 9 · operator-runtime 4 · provision 3 · zeroize-staging 3   = 40
```

**40 uncovered**, down from the builder's correctly-measured 41. My eight mutants covered `G-STG-a`…`f`
(6 gates); I then added five gate-first RED gates (`G-STG-g/h/i`, `G-L23t/u`) which are uncovered *by
design* and become coverable the moment the builder makes them green. The other **35 are the standing
backlog and they are the reviewer's**.

**(d) `G-L23q` — my gate — told the builder the answer and then checked only that half.** §5.

---

## 4. `24STAGE-P3` (HIGH) — gated. Three gates, RED at HEAD

The prover put a HIGH row against the unit I was accepting. It is a reviewer defect and it is **change-log
row 1 rotated ninety degrees**: that row's lesson was *"a contract enumerating N things to destroy needs a
check that N is the whole extension"*. This contract then described its whole extension **by CONTENT and
never once by TYPE** — five fixtures, all canary-bearing sqlite files — so the traversal was never handed
a third kind of entry, and `IsDir()` is its only classification.

Worse, and this is the part worth keeping: **the implementation's stated safety property is what makes the
two observers agree on a wrong answer.** `staging_shred.go:29-32` sells one shared traversal as the
guarantee that *"an artefact can never be shredded but not looked for"* — a real property, bought at the
exact price of the independence §3 demands of `Gone`. It cannot disagree about a class of entry both
observers misclassify. Pass 36's *one proxy, three observers*, recurring inside the unit written after it,
with the proxy now **shared by design and argued for in a doc comment**.

`CONTRACT.md` §6 freezes four obligations (classify entries · a vanished link is not a vanished corpus ·
the destruction is bounded by `dir` · an unsweepable path is a refusal, not a deletion) and three gates
observe them. Measured at `04168b1`:

| gate | at HEAD |
|---|---|
| `G-STG-g` — a symlinked `--provision-staging-dir` | **RED**: `Shred=<nil>`, `Survived=[]`, three canaries readable incl. a nested one. Ordinary-dir CONTROL passes. |
| `G-STG-h` — the shred follows a link OUT of `dir` | **RED**: the operator's file overwritten (83 bytes of random), `err=<nil>`. Prover's second effect, verbatim. |
| `G-STG-i` — the SHIPPED BINARY | **RED** on the symlink case: `daemon came up: true`, serving, and the operator's staging path is **gone**, nothing in the log. Ordinary-directory case **PASSES** — that is the control. |

**All three are fix-agnostic on purpose.** Resolve the path, or refuse it legibly — both are in contract.
*"Gone"* is the one answer that is not available. A gate that demanded one fix would be me writing the
implementation, which is the thing I may not do.

`G-STG-h` is the direction nobody was watching: every other gate in this unit asks whether the destruction
was too WEAK. A destruction that is too STRONG destroys the operator's own data and reports success, and on
an appliance whose one irreversible act is this one, that is not the smaller failure.

---

## 5. `24SWEEP-P2` (HIGH) — gated, and it is a finding about MY gate

The row's sharpest sentence: *"a builder who swaps the verb passes `G-L23q` and changes nothing here."*
`G-L23q`'s failure text prescribes the remedy in one line, and its fixture builds a **mounted** orphan — so
`filepath.Glob("/Volumes/sc-*")`, the enumeration, is never under test. **The gate starts one step after
the step that fails.** Not a branch taken badly; an input class never constructed. That is `24STAGE-P1`,
`24STAGE-P3` and this row all running the same shape: *a destruction is gated on the things it finds, never
on whether finding them is the whole extension.*

`G-L23t` manufactures the state **the product's own release verb produces** — attached, unmounted, before
the sweep runs — and requires the sweep to find and release it. At HEAD:

```
G-L23t fixture: /Volumes/sc-orphan-fixture-47cd0ba7 is unmounted and /dev/disk385 is STILL ATTACHED …
  Recoverability before the sweep: YES — the canary came back verbatim off the remounted device, without privilege
G-L23t FAILED (24SWEEP-P2): … STILL ATTACHED after SweepOrphanedScratch (detached=[], errs=[]) …
--- FAIL: TestG_L23t_SweepFindsAnUnmountedOrphan (3.98s)
--- PASS: TestG_L23u_SweepLeavesAForeignRAMDeviceAlone (2.31s)
```

`G-L23u` is the anti-vacuity control and it is not a formality: **the cheapest way to pass `G-L23t` is to
detach every `ram://` image on the box**, which is `G-STG-h`'s too-strong direction in another subsystem —
twice in one round, in two subsystems, which is why it is now gated in both. The distinction is available
without a mount (`diskutil info <dev>` reports a Volume Name for an unmounted HFS+ device), so the control
demands nothing impossible.

**`G-L23q` itself is NOT weakened and NOT touched.** It remains RED at HEAD; `24SWEEP-P1` is still live.
`G-L23t` is additional, and the pair is the point: the verb and the enumeration are two defects.

---

## 6. The builder's `## HOLES`, each answered

| | resolution |
|---|---|
| **`H-stg-1`** the extension of "mission plaintext" vs of "the staging dir" | **Partly settled, partly carried, and deliberately not gated away.** `24STAGE-P3` obligation 3 (`CONTRACT.md` §6) bounds the destruction to `dir` — it may not follow a link out, which shrinks the blast radius the hole is about. Whether the product may own `--provision-staging-dir` EXCLUSIVELY is an operator decision (`docs/00` §6 / `docs/02` §5) and the reviewer may not decide it. **HOLE FOR DAVE**, restated in §7. |
| **`H-stg-2`** `log.Printf` vs `log.Fatalf` at boot | **`log.Printf` STANDS, and the builder's reasoning is adopted verbatim** into `CONTRACT.md` §6: a refusal to boot does not destroy the survivor either, and it turns a leak into an appliance that can never come up. That is about a shred that FAILED. A *configuration* the product cannot sweep safely is a different case, and `G-STG-i` accepts a refusal to boot there — provided the operator's path survives and something is said. |
| **`H-stg-3`** the rotted mutant | **DONE** — §2. Re-anchored and certified RED on the box. |
| **`H-stg-4`** `CONTRACT.md` §3 writes `(*SealedStore, error)` | **Right, and fixed as a change-log row (2), not silently.** The builder was correct both about the error and about not touching a document it may not edit. |
| **`H-stg-5`** the `24STAGE-P2` call sites are ungated | **CONFIRMED, OWED, and named rather than routed around** — §7. |
| **`H-stg-6`** the uncovered-gate arithmetic | **Right. My error, re-measured — §3(c).** |
| **`H-stg-7`** the RAM-device census rose 365 → 369 | **CONFIRMED and now 375 after my round.** This is `24SWEEP-P1`+`P2` and it is the reviewer's lane; §5 gates the mechanism that makes it unbounded. The builder's observation that *measuring the leak costs devices* is exactly right and is why `G-L23t`/`G-L23u` both carry unconditional `hdiutil detach -force`. |
| **`H-stg-8`** pre-existing `gofmt` drift | **Correct not to touch it.** `gofmt` is not in `.golangci.yml`, reformatting would have buried the diff, and it would have moved lines several mutants anchor on — which this round has just demonstrated is a real cost, twice. |

## What the builder was right about

Seven things, and the channel is load-bearing enough to list them rather than summarise:

1. **`ShredStagingDir` walks the directory rather than a name list** (`D1`). The contract's doc comment
   enumerates; its IFF clause does not, and the builder followed the clause. `g-stg-a` is that judgement
   turned into a mutant — a name list reds the gate, which is the mechanical form of "the builder was
   right".
2. **The rotted `g-reopen-d`**, measured in both directions instead of argued, and left alone because it is
   under `gates/`.
3. **`H-stg-4`** — a wrong signature in the freezing document, flagged not fixed.
4. **`H-stg-6`** — my arithmetic, corrected with the working shown.
5. **`H-stg-2`** — the fail-closed question asked out loud rather than guessed silently. The answer was not
   obvious and the contract genuinely did not say.
6. **`§5`, the un-gated residual named out loud** including the one `§5` of my contract did *not* name
   (the `provision_ingest.go` call sites). Volunteering an unobserved obligation is the opposite of the
   failure mode this whole regime exists for.
7. **Disbelieving `G-STG-e`'s green** and proving the boot sweep bites by disabling it — then restoring and
   re-measuring. That is the builder doing a mutant pass on itself.

---

## 7. Owed, and open — nothing here is closed by this document

- **`H-stg-5` / the `24STAGE-P2` call sites are ungated, and I did not gate them this round.** The three
  `ShredCorpusFile(tmpPath)` sites live in `cmd/scd/provision_ingest.go`, which nothing can import;
  `G-PROV-a` is the only gate that drives that endpoint, it is livegate, and it has **no recorded mutant**.
  The gate that would close it: boot `scd` sealed with `--provision-staging-dir`, plant a canary-bearing
  `<stage>.staging-wal` as a crashed writer leaves one, POST an ingest that the pipeline refuses, and
  require the `-wal` unrecoverable and the 500 to name it. **Owed by the reviewer.** Named here because
  the alternative is that it reads as covered by `G-STG-a`, which gates the *function*, not that anyone
  calls it.
- **HOLE FOR DAVE — `--provision-staging-dir` has no ownership clause.** No document says whether the
  product owns that directory exclusively. `docs/07` §3 and the flag's help text both describe what the
  product WRITES there; neither says nothing else may live there. `ShredStagingDir` destroys the directory's
  whole extension, which is right for a directory the product owns and wrong for a shared one. Two honest
  resolutions (a `docs/07` exclusivity clause, or a product-written marker file the sweep refuses to run
  without) and both are operator calls. `24STAGE-P3` obligation 3 has bounded the damage to `dir`; it has
  not answered the question.
- **HOLE — nothing re-runs a unit's mutant pass when the product moves.** §2. Two silent rots of one script
  in two rounds is the second data point; the reviewer's own "six mutants rotted SILENTLY" was the first.
- **`24SWEEP-P1` remains RED and live.** `go test -tags gate ./gates/L2.3/` fails on
  `TestG_L23q_SweepReleasesTheDevice` at HEAD, now joined by `TestG_L23t_SweepFindsAnUnmountedOrphan`.
  Builder's lane, both.
- **35 gates in the standing backlog have no recorded mutant.** §3(c). Reviewer's.

## 8. State handed over

| | |
|---|---|
| `sh scripts/mutants.sh --apply-all gates/zeroize-staging` | **8/8 RED**, each GREEN before its mutation |
| `sh scripts/mutants.sh --apply …/g-reopen-d-….sh` | **RED**, GREEN before (livegate, real sealed boot + embedder) |
| `go test -tags gate ./gates/zeroize-staging/` | 6 PASS (`a`–`f`), **3 FAIL** (`g`, `h`, `i` — `24STAGE-P3`, gate-first) |
| `go test -tags gate ./gates/L2.3/` | RED on `G-L23q` (`24SWEEP-P1`, pre-existing) and `G-L23t` (`24SWEEP-P2`, new); `G-L23u` green |
| controls: `provision-reopen`, `zeroize-plaintext`, `zeroize-shred` | `ok`, `ok`, `ok` — a fix that reds any of them is not a fix |
| `go build ./...`, `go vet ./...` | clean |
| `just mutants` | RED — **40 uncovered**, itemised in §3(c) |
| `hdiutil info \| grep -c 'ram://'` | **375** (369 handed over; the rise is this round's own gate runs, which is `24SWEEP-P2`'s accumulation mechanism, not noise) |
| working tree | clean; the untracked `drive-unmanned-*.log` and `memory/` files are not mine and were not touched |

**The next unit is the builder's: `24STAGE-P3` (HIGH) and `24SWEEP-P2` (HIGH), both gated RED at
`701ed55`, both with their anti-vacuity controls already green.**
