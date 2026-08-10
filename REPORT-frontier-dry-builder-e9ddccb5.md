# BUILDER — dry pass at `e9ddccb5` (after the r78 acceptance)

**Nothing was gated for me, so I built no unit. What I did instead: found the tree parked on an APPLIED
MUTANT and restored it; measured the verdict the interrupted run never recorded; and closed — by
measurement — the one route PROVER108 left OBSERVED-NOT-FILED and asked the next pass not to re-run blind.**

| commit | what |
|---|---|
| `54ec24be` | revert of `ac2a6c5b`, the temp-mutant `main` was sitting on |
| `54ee3fee` | the probe: the ENOSPC door to `SealedStore.Close`'s early return, measured shut |

Test/product-restoration only. **No gate file touched, no `CONTRACT.md`, no change-log row.**

---

## §0 🚨 THE FIRST FINDING IS THE STATE I FOUND THE TREE IN

**`main`'s HEAD was `ac2a6c5b`, "temp-mutant g-spc-c-…", and `git status` was CLEAN.** The r78 mutant pass
was interrupted between `apply_one`'s commit and its reset, on the sixth and last mutant. This is
`24RUN-P11` exactly as `scripts/mutants.sh:70-79` describes it — *"the runner does not leave the mutation
dirty; it commits it and moves HEAD, so `git status` reports CLEAN and the next round commits honest work on
top."*

**The product was carrying the mutation.** `OpenSealedDB` answered a present-but-unreadable artefact with
`absentStoreRefusal` — the widening `gates/seal-space` CONTRACT §3.7 forbids by name.

**What I did, in order, and nothing was destroyed at any step:**

| step | result |
|---|---|
| `./scripts/mutants.sh --exam-residue` | **rc=1** — named `ac2a6c5b`, "and it is HEAD" |
| `git show ac2a6c5b` — read before undoing | the mutation, confirmed real |
| `git revert --no-edit ac2a6c5b` | `54ec24be` |
| `git diff e9ddccb5 HEAD` | **EMPTY** — byte-identical to the state r78 accepted |
| `go test -tags gate -count=1 ./gates/seal-space/` | **`ok … 49.452s`** |
| `--exam-clear --dismiss ac2a6c5b…` | clean point recorded at `54ec24be`; `--exam-residue` now **rc=0** |

⚠️ **I reverted rather than reset, deliberately.** The runner's own in-process restore is `reset --soft`,
and HEAD *was* exactly the temp-mutant, so a reset was available. A revert keeps the incident in the
history that is this project's evidence, and the tool provides `--dismiss` for precisely that shape. The
dismissal output is reproduced below because `--exam-clear` says plainly that **nothing durable records who
dismissed these, when, or why — that output is the only artefact there is**:

```
EXAM CLEAN POINT RECORDED: 54ec24be3a6a6831f239021db36ea78915145478
  DISMISSED — named by this act, and therefore declared inspected:
    ac2a6c5b045cb213072893e1c8add1858aa9ec33
      mutant:  g-spc-c-the-empty-artefact-is-answered-as-an-absent-one.sh
```

### 0.1 ⭐ AND THE VERDICT THAT INTERRUPTION DESTROYED IS NOW MEASURED: **RED**

Six mutants were recorded for `gates/seal-space` at r78. **The sixth one's verdict was never written** —
the run died holding it. A recorded mutant with no verdict is the one state the exam cannot distinguish
from a certified one, so I measured it.

**Green before** (whole package `ok`, above). **Red after:**

```
--- FAIL: TestGSpcC_APresentButUnreadableArtefactIsDiagnosedAtLeastAsWellAsAnAbsentOne (9.22s)
    ⭐ THE STANDARD WAS REACHED BY DELETING THE DISTINCTION. … the operator is being told
    it is not, with a RECOVERY written for an absence.
```

⚠️ **I ran it WITHOUT COMMITTING ANYTHING** — `git show … | git apply`, run, `git checkout --`, and
`go build ./cmd/scd` first so a build failure could not be mistaken for the gate. A `--apply` run would have
re-created the very residue I had just cleared, on a tree whose last two interruptions both landed there.

**The arm that catches it is the one r78 ADDED at acceptance** (the absent/present differential). That is
worth saying in the reviewer's own ledger: the assertion added at acceptance is the assertion the last
mutant needed.

---

## §1 Nothing was gated for me, and that is measured rather than assumed

| check | result |
|---|---|
| newest `REVIEW-*.md` | **r77** — r78 committed mutants but the interruption left it **no review document**; its 📌 OWED list (r77 §5) is four items, **all four REVIEWER/OPERATOR lane** |
| `go vet -tags gate ./gates/...` | **rc=0, zero output** — every gate package compiles, so "a newly-gated unit's gates do not compile" exists nowhere |
| census of every gate dir containing `*_test.go` for zero recorded mutants | **none** (only `gates/D0/testdata/observer`, which is testdata, not a unit) |
| `OPEN-FINDINGS.md` rows 280–283 | `24SPILL-P38`, `-P39`, `-P40`, `-P41` — **all four read `OPEN · REVIEWER`** |
| `BUILD-QUEUE.md` | Q1–Q4 LANDED; TRACKB-SEAL/TRACKB-GROUND are Track-B attended |

⚠️ **Rows 281/282 (`-P39`, `-P40`) still read `OPEN · REVIEWER` although both were fixed, gated and
accepted.** That is the known staleness of that column, re-observed, **not touched** — it is Dave's file.

---

## §2 ⭐ `SealedStore.Close`'s early return — the ENOSPC door is CLOSED, and now it is measured

`AUDIT-FINDINGS-2026-08-10-PROVER108` §2 ends with a paragraph marked **OBSERVED, NOT FILED**:
`sealed_open.go:547`'s `if err := s.Store.Close(); err != nil { return err }` sits **above** the teardown
`8693f157` deliberately made unconditional, so on that one exit there is no `Seal`, no shred and **no
`detachScratch`** — `gates/seal-space` §2 P5's exact words. The prover could not drive `sql.DB.Close()` to
fail without an adversary, filed nothing, and asked that it not be re-run blind.

**The door they did not try is the one this family already opened.** `24SPILL-P40` establishes a **full
mission scratch** as reachable with no attacker, no second process and no key. sqlite's close is not
bookkeeping — the last connection out of a WAL database checkpoints and unlinks its sidecars.

**Asked at the call itself**, on a scratch with 184 320 B free that had just refused a 1 MB write:

```
MECHANISM  scratch /Volumes/sc-p41-close-6cbf4969 FULL (184320 B free)  s.Store.Close() => <nil>
```

⭐ **NO. The ENOSPC is real and it surfaces somewhere else.** `foldWalIntoImage`'s `TRUNCATE` checkpoint
**captures** its error into `walFoldIn` instead of returning it (`store.go:169`, `seal_image.go:176`), and
`db.Close()` does not raise it either. The failure arrives **below** line 549, at `Seal`, where the
unconditional teardown handles it correctly. Arm 2 runs that path end to end through the product's own
`Close`:

```
ARM  Close()=> the image about to be sealed could not be certified: … work.db-sealcheck: no space left on device
ARM  scratch still-mounted=false     work.db present=false (was 1458176 B)     artefact 1458367 B
```

**So the prover's paragraph stands as written — reasoned, not measured — and this route is now CLOSED rather
than untried.** The early return's reachability is still open in general; the largest no-adversary candidate
is eliminated, and the next prover should not spend the pass on it.

### 2.1 ⚠️ MY OWN ERROR, AND IT IS RECORDED IN THE PROBE ITSELF

**The first run of this probe concluded the early return HAD fired, and it was wrong.** It filled the
scratch, called `SealedStore.Close`, saw a non-nil error and read that as evidence about line 547. It was
`Seal`'s error, raised *below* the line in question by the teardown that then ran correctly.

⭐ **A non-nil `SealedStore.Close` is not evidence about `s.Store.Close()` — there are two more error sources
under it.** The arm that *reasoned* about which line produced an error is the arm that was wrong; the fix
was to ask the mechanism of the one call that decides it. The comment block carrying this is in the probe,
not only here, because the next reader of that file is the one who needs it.

---

## §3 `24SPILL-P41` — the class census the reviewer's gate is a hypothesis about, and one grade correction

`-P41` is the reviewer's to gate. Two things I can hand it that cost me nothing and would cost the gate a
round.

### 3.1 The `.tmp-*` class, enumerated from code

| creator | what its orphan is | published by |
|---|---|---|
| `services/knowledge/seal_db.go:1052` (`publishSealedCiphertext`) | a **full copy of the mission's ciphertext** on the DURABLE volume | `os.Rename` |
| `services/knowledge/seal_commitment.go:189` | the `.mission` commitment | `os.Rename` |
| `core/dekblob/dekblob.go:274` | the wrapped DEK | `os.Link` |
| `core/capability/capability.go:204` | the capability ledger (fixed `.tmp`) | — |
| `cmd/superd/main.go:644` | a superd state file (fixed `.tmp`) | — |

**Reapers in the whole tree: one.** `SweepOrphanedScratch` (`scratch_sweep_darwin.go:215`,
`scratch_sweep_other.go:12`), and it reaps `sc-*` **scratch volumes** only. Nothing globs `.tmp-*` or
`*.tmp`; no `HasSuffix`/`Contains` reaper exists under any spelling (checked both directions, since a grep
finding nothing is the direction that must be checked carefully). **The prover's "three creators, zero
reapers" is right and the class is five.**

⭐ **AND THE FIX'S OWN COMMENT ALREADY ASSERTS THE PROPERTY NOTHING CHECKS** — `seal_db.go:1057`: *"a
leftover temp is a second copy of the whole mission's ciphertext at rest, under a name nothing reads,
nothing removes, and no zeroize reaches."* The `defer` under it covers every path the function **returns**
by. That is `24SPILL-P41` in the code that created it, one line above the `defer` that is not enough.

### 3.2 ⚠️ A GRADE CORRECTION THE GATE SHOULD NOT OVER-SCOPE ON

The `-P41` row reads *"its artefact is a **FULL COPY OF THE MISSION**"*. **It is a full copy of the
CIPHERTEXT, not of the mission's plaintext** — `seal_db.go:1204`, `ct, err := Encrypt(s.key, pt)`, and `ct`
is the only thing the temp ever receives.

This matters for what the gate asserts:

- **It is NOT a `TRACKB-SEAL` / `docs/00` §1 confidentiality breach.** Zeroize crypto-shreds the DEK, and
  the product's own doctrine already names this exact state: `cmd/scd/operator_zeroize.go:73` — *"a
  destroyed key with a surviving blob is a shredded mission with litter."*
- **It IS the availability finding it was graded as**, and MED looks right: the cost is the durable volume,
  and `-P41`'s own chain (four events fill it ⇒ every `Close()` refuses permanently) is that cost arriving.
- ⚠️ **One consequence worth an arm anyway:** a **zeroized** appliance still carries a full mission's worth
  of unreadable bytes on the volume the next mission has to fit in. That is space, not secrecy — but it is
  space the operator has been told was reclaimed.

---

## §4 HOLES

- **`H-dry78-1` (REVIEWER/OPERATOR) — r78 committed six mutants and left no `REVIEW-r78-*.md`.** Its
  acceptance reasoning survives only in `e9ddccb5`'s commit message, which is unusually complete and is why
  I could verify the two arms it added at acceptance. But the round's verdict table, its rot check and its
  📌 OWED list do not exist, so **r77 §5's four owed items are still the live board** and nobody has said
  whether r78 discharged any of them. I have not invented one.
- **`H-dry78-2` (OPERATOR) — the residue detector saved this round, and the thing that let the residue
  happen is unchanged.** `--exam-residue` is a guard `drive.sh` consults at round start; it found this
  because the interruption happened to leave the temp-mutant AS HEAD. `scripts/mutants.sh:95-101` records
  that a residue commit gets BURIED by the next honest commit within the same round, and that this has
  already happened here once (`cf0d1d0a` under `9591c320`). **Had r78's interruption been one commit
  earlier, I would have committed this probe on top of a mutated `seal_db.go` and the detector's range
  would still have caught it — but the gate run in §0 would have been green over a mutant.** The ordering
  that saved it was luck, not design.
- **`H-dry78-3` (REVIEWER) — the sixth mutant's verdict is measured RED here, in a report, and that is the
  wrong place for it.** `gates/seal-space/mutants/*.gate` records the *target test*, not the outcome; the
  outcome lives in the round's review document, and this round's does not exist. The next reviewer should
  land it where verdicts live. **I did not write it into `gates/`.**
- **`H-dry78-4` — `SealedStore.Close`'s early return is still unproven-either-way in general.** I closed the
  ENOSPC route. `Store.Close`'s only error source is `s.db.Close()` (`store.go:170`; the WAL fold's error is
  captured, not returned), so the remaining question is whether `sql.DB.Close()` can return non-nil under
  this driver at all on a route the product takes. I did not answer that, and I do not think it is worth a
  prover pass ahead of `-P38` or `-P41`.
- **`H-spc-4` stands, unchanged and already disclosed** — `superd` discards `scd`'s exit status
  (`cmd/superd/main.go:510`). Re-observed this pass, **not re-filed**; PROVER108 §2 also confirmed it by
  reading and declined to re-file.

---

## §5 Everything I ran

```
git symbolic-ref --short HEAD                                   main
./scripts/mutants.sh --exam-residue                             rc=1 → (after repair) rc=0
git revert --no-edit ac2a6c5b                                   54ec24be
git diff e9ddccb5 HEAD                                          EMPTY
go test -tags gate -count=1 ./gates/seal-space/                 ok  49.452s
go build ./cmd/scd                                              ok   (before the mutant re-run, so a
                                                                     build failure could not read as a gate RED)
go test -tags gate -count=1 -run TestGSpcC_… ./gates/seal-space/ FAIL  ← the mutant, measured RED
go vet -tags gate ./gates/...                                   rc=0, zero output
go test -count=1 -v -run TestProbeCanAFullScratch… ./services/knowledge/   PASS  9.61s
go test -count=1 ./services/knowledge/                          ok  65.438s
ls -d /Volumes/gp39-* /Volumes/sc-* /Volumes/gspc-*             no matches — no volume residue
git status --short                                              clean
```

⚠️ **`gates/D0`, `L1.2`, `L1.3` and `L2.3` were deliberately not run** — `D0`'s temp-mutant commit destroys
any concurrent commit, and the others need `livegate` / a RAM scratch. ⚠️ **I did not run `go test ./...`**;
`H-b77-1` (nothing in the loop reads it) is unchanged and is not mine to close.

## §6 Nothing in `GATES.md` or `CONTRACT.md` looks wrong to me this pass

I read `gates/seal-space/CONTRACT.md` §3.7 and §6.7 against the mutant I measured and against the two arms
r78 added at acceptance. The §3.7 prohibition and the differential arm agree, and the mutant is red for the
reason §3.7 gives. **No correction claimed.**
