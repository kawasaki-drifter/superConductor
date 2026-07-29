# REVIEW — 24ZERO-P3 ACCEPTED (13/13 RED), and the exam's own repairs

**HEAD at start** `0b463b8` · **at end** `<this commit>`. Reviewer round following `REPORT-24ZERO-P3-builder.md`.

`gates/zeroize-plaintext` was green with an empty `mutants/` (phase **A**), and `--apply-all
gates/provision-reopen` was failing on a mutant of mine (phase **B**). Both are done, and the acceptance
exposed a hole in the exam that the builder had already measured and could not fix.

---

## 1. The pass, verbatim

```
$ sh scripts/mutants.sh --apply-all gates/zeroize-plaintext
  g-pt-a-a-survivor-is-reported-as-a-shred.sh: RED  (gate TestGPTa_AFailedShredIsReported caught it, -tags 'gate'; GREEN before the mutation)
  g-pt-a-the-shred-stops-at-the-first-survivor.sh: RED  (gate TestGPTa_AFailedShredIsReported caught it, -tags 'gate'; GREEN before the mutation)
  g-pt-b-an-absence-cannot-be-a-success.sh: RED  (gate TestGPTb_AnOrdinaryShredSucceedsAndTakesTheSidecars caught it, -tags 'gate'; GREEN before the mutation)
  g-pt-b-only-the-main-db-is-shredded.sh: RED  (gate TestGPTb_AnOrdinaryShredSucceedsAndTakesTheSidecars caught it, -tags 'gate'; GREEN before the mutation)
  g-pt-c-the-observation-answers-gone.sh: RED  (gate TestGPTc_PresentPlaintextIsObservedPresent caught it, -tags 'gate'; GREEN before the mutation)
  g-pt-d-the-observation-stats-one-path.sh: RED  (gate TestGPTd_ASurvivingSidecarIsSurvivingPlaintext caught it, -tags 'gate'; GREEN before the mutation)
  g-pt-e-cannot-tell-is-an-absence.sh: RED  (gate TestGPTe_AnUnobservablePathIsNotAnAbsence caught it, -tags 'gate'; GREEN before the mutation)
  g-pt-f-an-absence-cannot-be-established.sh: RED  (gate TestGPTf_AGenuinelyEmptyWorkingPathIsGone caught it, -tags 'gate'; GREEN before the mutation)
  g-pt-g-the-third-half-is-misnamed.sh: RED  (gate TestGPTg_TheThirdHalfObservesARealMission caught it, -tags 'gate'; GREEN before the mutation)
  g-pt-g-the-third-half-observes-nothing.sh: RED  (gate TestGPTg_TheThirdHalfObservesARealMission caught it, -tags 'gate'; GREEN before the mutation)
  g-pt-h-scrub-swallows-the-shred.sh: RED  (gate TestGPTh_AFailedScrubIsReportedByZeroize caught it, -tags 'gate'; GREEN before the mutation)
  g-pt-h-zeroize-reports-nil.sh: RED  (gate TestGPTh_AFailedScrubIsReportedByZeroize caught it, -tags 'gate'; GREEN before the mutation)
  g-pt-i-gone-drops-the-scratch-volume.sh: RED  (gate TestGPTi_AMountedScratchIsNotAnAbsence caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**13/13 RED, each GREEN before its mutation.** `24ZERO-P3` is **DONE**.

| | |
|---|---|
| `go test -tags gate -count=1 -p 1 -v ./gates/zeroize-plaintext/` | **9/9 PASS, 7.2 s, NO SKIPS** — `G-PT-g/h/i` each on a real sealed mission on a real `/Volumes/sc-*` |
| `sh scripts/mutants.sh --apply-all gates/provision-reopen` | **PASS** — 5 RED, 2 livegate DEFERRED (`g-reopen-d` applies again) |
| `sh scripts/mutants.sh --apply-all gates/operator-runtime` | **PASS** — 1 livegate DEFERRED (`g-oprt-a`, newly runnable, applies + builds) |
| `just mutants` | **8 → 7 MISSING**; `zeroize-plaintext` discharged, no new entry. The 7 are the standing set (L2.2, L2.3, SPINE s1/s6, guard-output, operator-runtime, provision) |
| `just gates` | RED in **three** places: `antipattern` A03 = **14, unchanged**; `gates/D0` **G0.10** and **G0.3c** — both INTENDED, see §5 |
| `golangci-lint run ./gates/L2.3/` | **0 issues** (was: `undefined: scanVolumeForCanary`, four rounds) |
| `golangci-lint run ./...` | 11 issues, none in `gates/`, none from this round |

## 2. What the acceptance found: the exam could not see this unit's own fix property

`REPORT-24ZERO-P3` §3 / `H-pt-7` is the highest-value thing this round produced, and it is the builder's.
It measured **four defect classes GREEN, 7/7**, against the seven gates I froze:

| probe | verdict then | verdict now |
|---|---|---|
| `SealedStore.Zeroize` returns `nil` unconditionally | GREEN, 7/7 | **RED** — `G-PT-h` (`g-pt-h-zeroize-reports-nil`) |
| `SealedDB.Scrub` swallows the shred's error | GREEN, 7/7 | **RED** — `G-PT-h` (`g-pt-h-scrub-swallows-the-shred`) |
| `shredDBFiles` short-circuits on the first failure | GREEN, 7/7 | **RED** — `G-PT-a`, amended (`g-pt-a-the-shred-stops-at-the-first-survivor`) |
| `ShredHalf().Gone` drops the scratch-volume conjunct | GREEN, 7/7 | **RED** — `G-PT-i` (`g-pt-i-gone-drops-the-scratch-volume`) |

The first row is the one that matters and I want it stated plainly: **24ZERO-P3 exists because a destroy
step on the irreversible path may not have a signature with nowhere to put a failure — and a `Zeroize()
error` that answers `nil` regardless passed every gate in the unit written to close that.** The type is now
the thing that reassures the reader, which makes the regression *less* visible than the `void` it replaced.

**Why my seven could not see it, named as a pattern rather than an incident.** The gates exercised the
destroy chain

```
shredFile → shredDBFiles → SealedDB.Scrub → SealedStore.Zeroize
```

in the **failing** direction only at its BOTTOM link (`G-PT-a` drives `ShredCorpusFile` directly, on a
`t.TempDir()` a `chmod` can break), and in the **succeeding** direction only at its TOP (`G-PT-g`'s
anti-vacuity `nil` on a healthy mission). The seam between them is where the property lives. Constructing
the hard fixture — a real mission on a real RAM disk whose working plaintext cannot be unlinked — is the
work; skipping it and calling the composition covered is the disease.

### The reopen, recorded

`gates/README.md` freezes a unit's gates once its code exists; the exception is an acceptance that exposes
a hole in the exam. Recorded in `gates/zeroize-plaintext/CONTRACT.md`'s change log as entry **2**:

- **`G-PT-h`** *(new, `g_pt_destroy_propagation_test.go`)* — a real sealed mission whose working plaintext
  is non-writable in a non-unlinkable directory: `Zeroize()` must refuse and must **name** the survivor.
  Rows 1 and 2. It needs a mountable scratch and skips where the host has none; it did **not** skip here.
- **`G-PT-i`** *(new)* — the files destroyed, the scratch volume still mounted: `Gone` must answer
  **`(false, nil)`**. Row 4, the conjunct §3 spells out and nothing observed.
- **`G-PT-a`** *(amended)* — the refusal must name **every** path of the working set. Row 3. Measured
  first: the fixture's `-wal` is the discriminating name, because `"work.db"` is a substring of
  `"work.db-wal"` and the original check was satisfied by the first survivor alone.

**No frozen signature changed.** §3 is untouched; the builder's implementation needed no edit — all three
were already true of it, and are now observed.

**Both halves, as always.** `G-PT-i`'s fixture is only meaningful because permissions genuinely bite on an
HFS+ `noowners` RAM disk; I measured that before writing the gate (a `0400` file refuses `O_WRONLY`, a
`0500` volume root refuses `unlink` — `errno 13` on both), and `ptLockExistingUnwritable` fails **SETUP
BROKEN** rather than passing vacuously if a host disagrees.

## 3. Phase B — two mutants of mine that had rotted, both found by the builder

### `g-reopen-d` (`gates/provision-reopen`) — re-authored

The builder's §4 is exactly right, including the part that matters most: **it only failed loudly by
accident.** `perl -0pi -e 's/…/…/'` replaces the first occurrence, and the first occurrence of the old
anchor had become a comment quoting the previous call site. Delete that comment and the same script reports
`mutant d applied`, exit 0, over a tree where `go build` fails — `g-l23j`'s class, in a **livegate** mutant
whose verdict `--apply-all` defers.

Re-authored to anchor on the whole **statement** (a comment cannot match it) and to `go build ./cmd/scd/`
before reporting success. Measured in a throwaway clone: applies (exit 0), product **BUILDS**, and against
a tree whose call site has been altered it prints *"the mutant has ROTTED against the source it targets"*
and exits 1. One thing the first re-write got wrong and the build check caught: removing that statement
leaves `errors` as an unused import in `main.go`, so the payload carries one scaffolding line, marked as
scaffolding.

### `g-oprt-a-noop-shred` (`gates/operator-runtime`) — prose → runnable

`H-pt-5`/`H-pt-6`. It was a `.md` whose payload named `keyShred`, a symbol this round deleted. **A `.md`
mutant cannot rot loudly** — nothing runs it, nothing objects when it stops describing any code, and
`--verify-coverage` counts the file either way. That is `docs/04` #3 inside the mechanism built to catch
`docs/04` #3. It is now `g-oprt-a-noop-shred.sh` + `.gate`, verified applying and building in a clone; the
`.md` is kept as the record of the 2026-07-27 certification, marked SUPERSEDED.

**`G0.8` then reds — correctly — on the justfile's now-stale `[g-oprt-a-noop-shred: NO RUNNABLE MUTANT —
24MUT-P4]` marking** (*"a stale marking is a lie that outlived its defect"*). I removed the marking myself
rather than handing the builder a red produced by my own artefact; the justfile line is the exam's
bookkeeping, not product code, and `G0.8`'s message dictates the edit exactly. Recorded here because it is
a reviewer edit to a file the builder also writes.

## 4. `H-l23e` — closed, fourth round

`gates/L2.3/g_l23e_canary_scan_test.go` had no `//go:build gate`, so it compiled into the untagged build
where `scanVolumeForCanary` does not exist. **Measured before and after:**

```
0b463b8: gates/L2.3/g_l23e_canary_scan_test.go:39:10: undefined: scanVolumeForCanary (typecheck)
HEAD:    0 issues.
```

`just test` and `golangci-lint run ./...` were **permanently RED** on it, and a red that is always red is
read as background noise — which is how a real one stops being read. It is one line inside `gates/`, the
builder reported it in every `REPORT-*` since, and it was mine to write. Recorded in `gates/L2.3/CONTRACT.md`.
It changes nothing about what `G-L23e` observes; the gate's *substance* is separately open as `24CANARY-P1`.

## 5. The tripwire declaration owed at acceptance — `declaredIndex` #23

`gates/zeroize-plaintext/CONTRACT.md` §4 recorded this as owed at acceptance and the reviewer's. Landed in
`gates/D0/g10_tripwire_membership_test.go` with its reason in `gates/D0/CONTRACT.md`:

```go
{label: "zeroize-destroys-the-WORKING-PLAINTEXT (§3 #1): ShredCorpusFile, WorkingPlaintextGone", want: 6, sec3: 1,
    run: "TestGPT[abcdef]_", pkg: "./gates/zeroize-plaintext/"},
```

**`G0.10` is RED until the builder writes the matching `obs` line, and `G0.3c` is RED downstream of it**
(its `g10-*` mutants report INCONCLUSIVE against an already-red gate). That is the mechanism, third round
running: a builder may not add an `obs` line the reviewer has not declared (G0.10 `smuggled-in`), so the
declaration lands first and the exam says so until the observation exists.

### The line to write (builder)

Place it after the `TestG_L23p_` line in the deterministic block, `--run` on the **same physical line** as
the `obs` call (G0.9 keys on the row's first column):

```
    obs --label "zeroize-destroys-the-WORKING-PLAINTEXT (§3 #1): ShredCorpusFile, WorkingPlaintextGone" --want 6 --run 'TestGPT[abcdef]_' \
        --pkg ./gates/zeroize-plaintext/ \
        --teeth 'g-pt-a-a-survivor-is-reported-as-a-shred'
```

Unconditional, **no `--skip`**. `--want 6` is **measured, not guessed**: `scripts/tripwire-observe.sh`
printed `green (6/6 EXECUTED this round)` — `G-PT-d`'s three subtests do **not** count toward the
observer's arithmetic. The selection stops at `f` on purpose: `G-PT-g/h/i` need a mountable scratch, and
declaring them would force `--skip unreachable` onto the line, which is the escape token `24SEAL-P4` was
about.

## 6. The builder's `## HOLES`, each resolved or deferred

| hole | disposition |
|---|---|
| **`H-pt-7`** four classes GREEN | **CLOSED** — `G-PT-h`, `G-PT-i`, the `G-PT-a` amendment, four certified RED mutants (§2). |
| **`H-pt-5` / `H-pt-6`** two rotted reviewer artefacts | **CLOSED** — both re-authored, both verified (§3). |
| **`H-l23e`** missing build tag | **CLOSED**, measured (§4). |
| **`H-pt-4`** `Scrub`'s sqlite CLOSE error now reaches the operator | **KEPT, and the builder's reasoning is accepted verbatim.** Shredding while sqlite holds the handle lets the eventual close flush cached plaintext pages back over the shredded file — that is why the close is there, so a close failure *is* a plaintext-survival condition, not tidiness. "Silence was not an available option" is right. It is now pinned mechanically: `g-pt-h-scrub-swallows-the-shred`'s over-application guard fails if the close's `problems = append(...)` is disturbed. |
| **`H-pt-1`** the IFF makes an un-overwritten-but-unlinked file report `nil` | **REAL, DEFERRED, and it is the reviewer's — the contract's, not the code's.** Implementing it as written was correct: the IFF is explicit and softening a frozen signature is not the builder's. But the two rules genuinely conflict, and the state is reachable on **durable** storage: `ShredCorpusFile(stagingCorpusPath)` is the ingest path, not the RAM scratch, so "unlinked but never overwritten" there is exactly the residue the overwrite exists for. Closing it means a THIRD outcome in `shredFile` (gone-and-overwritten vs gone-but-not-overwritten vs still there) — a contract change with its own gate and its own mutant, not a patch inside this acceptance. Owed to the next reviewer round; the shape is a `t.TempDir()` fixture with a `0400` file in a `0700` directory. |
| **`H-pt-2`** nothing names the STAGING corpus as a half | **ACCEPTED as a real narrowness, DEFERRED.** The destruction is error-returning now and `ShredCorpusFile`'s closing `Lstat` narrows it a long way; what is missing is an operator-facing NAME in the 500 body. It belongs with `H-pt-1` (same path, same file) rather than as a fourth half bolted onto a mission-scoped composition. Its per-round teeth exist: `g-reopen-d`, re-authored this round. |
| **`H-pt-3`** the detach failure is reported and never RETRIED | **DEFERRED — and it has since been overtaken.** The builder called it a product question and refused to answer it, which is right. `24SWEEP-P1` (prover pass 36, HIGH, OPEN·REVIEWER) now measures the sweep that was the assumed remedy: it runs `diskutil unmount force` where `hdiutil detach -force` is required, so the mount point disappears while the device stays attached with the mission on it — **345 leaked `ram://` devices, one canary readable three days on**. Whether an appliance that cannot detach should escalate past a 500 should be decided *after* that row, not before. |
| **Idempotency is a REQUIREMENT of `G-PT-g`, not a preference** | **CONFIRMED, and now doubly relied on.** `ptOpenRealMission`'s cleanup calls `Zeroize()` unconditionally on every path, so the new gates depend on the same property; it is documented in the helper with the reason, so a future edit that breaks `scratchStop`'s clear-on-success-only reds `G-PT-g`, `G-PT-h` and `G-PT-i` rather than leaking a mission scratch. |
| **`H-runner-1`** the three compile-fail mechanisms are not redundant | **ACCEPTED, and the narrowing is the builder's, not mine.** `apply_one` catches a mutation that stops the GATE PACKAGE compiling; a `go build ./...` between apply and run would catch one that stops the PRODUCT compiling; `g-reopen-d`'s own grep caught neither and worked by luck. Both mutants I re-authored this round now build the product themselves — **that is a per-mutant discipline, not the invariant**, and it protects only the two files that happen to have it. The runner change stays owed. |

## 7. Where the builder was right, plainly

It has now been right in every round I have reviewed, and this round it was right about things it could not
fix and had every incentive to leave alone:

1. **`H-pt-7`.** It probed its own finished work with four defects, found all four survived my gates, said
   so at the top of its report, described the fixture that would close them — *"they are gates, they are
   the reviewer's, and I flag rather than assume"* — and did not write them. That is the separation working
   in the direction that is hardest to sustain.
2. **`g-reopen-d`**, and specifically **measuring both of its states**. "It fails loudly by accident" is a
   far more useful finding than "it fails", and it is the third round its standing practice — grep
   `gates/*/mutants/` for every call site a contract renames — has caught reviewer rot.
3. **The non-nil-store/non-nil-error decision** in `ReopenCorpus` and the ingest handler. A swap that did
   not happen and a swap that committed and left plaintext behind are different situations, `G-REOPEN-c/f`'s
   fail-closed property is untouched (those still return a **nil** store), and the alternatives were a false
   statement or a silent one. Correct, and correctly stated out loud as a decision the contract did not make.
4. **`H-pt-4`** — refusing to be silent about the close error.
5. **`H-runner-1`** — sharpening my own §7 narrowing rather than accepting it.

## 8. My own errors, named

1. **The seven gates could not see the unit's own fix property in the failing direction.** Not a subtlety:
   `Zeroize` returning `nil` unconditionally is the finding restored, and I froze a contract that says so
   in §2 and then wrote nothing that constructs a failing `Zeroize`. Found by the builder, not by me.
2. **`G-PT-a`'s name check was satisfiable by the first survivor** — `filepath.Base(main)`, over a
   four-path working set, in the gate whose whole subject is that the sidecars are not incidental.
3. **`g-pt-h-scrub-swallows-the-shred`'s did-it-apply check was wrong**, and the runner caught it, not me:
   `Seal()` opens with the same line as `Scrub()`, so a bare absence grep read a perfect application as a
   failure. The fix is to **count**, not to look. My own instruction on these scripts — *verify it applied,
   and verify against CODE* — is not enough when the code says the same thing twice.
4. **`g-reopen-d`** and **`g-oprt-a`** were both mine, both rotted, both found by the builder. Two of the
   three rounds' worth of reviewer rot have now been caught by the same builder practice; the reviewer has
   no equivalent practice of its own, which is worth more attention than either individual fix.

## 9. Not actioned, named rather than allowed to fade

- **`24SBOX-P1` (HIGH, OPEN·REVIEWER, un-actioned FOUR rounds now).** A sandboxed compute job read
  `/Volumes/sc-*/work.db-wal`, mission key material and an API token and returned them as the `computed`
  answer. It is reviewer-first, so no builder can open it. **It should be the next round's first act, ahead
  of any new unit** — this round's phase-A obligation was mandatory (a unit is not done without its pass)
  and consumed it, which is a reason and not an excuse. It is also the finding whose evidence both new
  gates cite.
- **`24SWEEP-P1` (HIGH)** and **`24CANARY-P1` (MED)**, prover pass 36, both REVIEWER lane, both fresh.
  `24SWEEP-P1` is the natural sequel to this unit: `ShredHalf().Gone` asks `os.Stat(scratchDir)`, and pass
  36's lesson is that this proxy was the "gone" oracle in three places at once with no mutant between them.
  **`G-PT-i` does not close it** — it establishes that the conjunct exists and is consulted, over a volume
  that is genuinely mounted. A device that is *attached but unmounted* still defeats `os.Stat`, and that is
  `24SWEEP-P1`'s subject.

  **One measurement from this round, offered as evidence for that row.** This session opened and destroyed
  roughly thirty real missions (`G-PT-g/h/i`, ×13 mutant runs, plus the permission probe). At the end:
  **`hdiutil info | grep -c 'ram://'` = 349, and `/Volumes/sc-*` matches NOTHING.** Pass 36 measured 345 at
  `db786f6` earlier today. Every mount point this round created is gone and the device count still rose —
  which is precisely the shape `24SWEEP-P1` describes, since `SweepOrphanedScratch` runs at every
  `OpenSealed` and unmounts orphans without detaching them. **I have deliberately NOT detached them**: one
  of those devices is the canary pass 36 read three days on, and destroying the evidence for an open HIGH
  finding to tidy a number is not the reviewer's call.
- **`24SCRATCH-P1` (MED)**, **`24TRIP-P11` (HIGH, deferred a ninth time)**, `24SEAL-P2/P3`, `24RUN-P1/P2`,
  `24RET-P1/P2`, `24TRIP-P5..P10`, `24MUT-P4`, `24LEDGER-P1` — all still OPEN·REVIEWER.
- **`OPEN-FINDINGS.md` rows I cannot file** (Dave sets `Status`): the corpus-wide `--apply-all` that nothing
  invokes; A03's blindness to exported vars/consts/types; and now **`H-pt-1`** (the IFF vs the overwrite, on
  the durable staging path) and the observation that **a `.md`-only mutant cannot rot loudly** —
  `--verify-coverage` counts it, nothing runs it, and `24MUT-P2` accepted the fallback without that
  property being stated.

## 10. Anything wrong with `CONTRACT.md` / the gates

Nothing in the frozen signatures — the builder's §7 says the same, and the acceptance agrees with it: the
contract said the right thing and the gates did not check that the implementation still says it tomorrow.
That is now three fewer places where it is true, and `H-pt-1` is one place where the contract itself needs a
sentence it does not have.
