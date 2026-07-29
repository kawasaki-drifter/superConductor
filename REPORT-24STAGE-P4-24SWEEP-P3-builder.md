# REPORT — `24STAGE-P4` + `24SWEEP-P3` built; a FIFTH rotation of one diagnosis MEASURED

**Builder pass, 2026-07-29/30. Base `f7cf8e9` → `225d2c7` → `965bc37` → `f4bc76f` + this file.**
Everything below was RUN on this box. **No file under `gates/` was created, edited or deleted at any point in
this pass** — `git diff f7cf8e9..HEAD --stat` touches only `services/knowledge/`, `cmd/scd/main.go`, my own
`TODO`/`REPORT`, and nothing else.

---

## 1. What I built

| row | gate | state |
|---|---|---|
| `24STAGE-P4` (HIGH) | `G-STG-j` | **GREEN**, both halves — the refusal AND the ordinary-staging-dir control |
| `24SWEEP-P3` (MED) | `G-L23v` | **GREEN**, both halves — the live scratch survives AND the real orphan is released by the same call |

### `24STAGE-P4` — the bound is an INODE, not a PATH

`services/knowledge/staging_shred.go` + two new platform files. `scanStagingDir`'s
`case info.Mode().IsRegular():` is the only place a regular file joins `sc.plaintext`, and `sc.plaintext` is
the only set `shredFile` is ever pointed at — so the check sits **between that classification and that
append**, and `ShredStagingDir` and `stagingPlaintextGone` both inherit the bound from the ONE traversal
rather than each deciding it. That is the shape change-log row 6 settled: one traversal, correct
classification, temporal independence.

`containmentRefusal` refuses a regular file with **more than one name**, and refuses one whose **count could
not be read**, on the same sentence — obligation 5's own: *"I could not establish it" is never "it is gone."*
Mechanism (§7 hands it to the builder explicitly): `hardLinkCount` splits `//go:build unix`
(`syscall.Stat_t.Nlink`, converted — `uint16` on darwin, `uint64` on linux) from `!unix` (`0, false`).

### `24SWEEP-P3` — the release verb IS the liveness observation

`services/knowledge/scratch_sweep_darwin.go`: `hdiutil detach -force img.dev` → **`hdiutil detach img.dev`**.
The name test stays and is now only an OWNERSHIP test.

**MEASURED FIRST, three states, real RAM disks — I will not swap a verb on the strength of a sentence in a
gate comment:**

```
mounted, no holder       -> rc 0   "disk10" ejected.                                  device gone
mounted, ONE open handle -> rc 16  hdiutil: couldn't unmount "disk10" - Resource busy
                                   device ATTACHED · mount point PRESENT · handle STILL WRITABLE
attached, never mounted  -> rc 0   "disk10" ejected.                                  device gone
```

So **`-force` is needed by no legitimate orphan class.** Three reasons this beats a separate holder check,
all in the file:

1. **No TOCTOU.** A check followed by a destruction has a window in which a mission can open the scratch.
2. **`lsof` cannot see it.** Unprivileged `lsof` reports only the invoking user's processes — it would answer
   "nobody" for the holder this sweep most needs to fear.
3. **The failure mode is the VISIBLE one.** `diskutil unmount` + `hdiutil detach -force` (which *would have
   preserved three mutant anchors* — §4) leaves an unmounted-but-attached device behind if the second verb
   fails: precisely the invisible state `24SWEEP-P2` showed the sweep was ratcheting into existence. A failed
   gentle detach leaves the volume mounted and visible to the next sweep.

**The sweep never escalates.** A device it cannot release is NAMED, left attached/mounted/intact, and the
operator escalates or does not. **No new exported API** — `H-p3-5`'s report shape is frozen *after* this row,
with `G-L23v`'s NAMED assertion as its first requirement, so the decline goes in the existing `errs`.
`sweepError` distinguishes the two declines **in its message**, because they are opposite instructions.
`cmd/scd/main.go`'s boot log stops asserting the `24SWEEP-P2` reading over both classes — that wrapper would
now be false half the time.

---

## 2. The gates' state, and the exact commands

```
$ go test -tags gate -count=1 -p 1 ./gates/zeroize-staging/   -> ok   11/11  (was 10 PASS + 1 FAIL)
$ go test -tags gate -count=1 -p 1 ./gates/L2.3/              -> ok   23/23  (was 22 PASS + 1 FAIL)
$ just gates          -> 50 ok, 1 FAIL: gates/antipattern only (A03).  WAS 48 ok / 3 FAIL.
$ A03 count           -> 14, UNCHANGED and item-for-item identical to the reviewer's itemisation.
                         My change exports nothing (containmentRefusal, hardLinkCount,
                         detachRefusedAsBusy are all unexported).
$ just tripwire       -> EXIT 0, deterministic subset GREEN, every line printed its own OBSERVED count
$ just mutants        -> RED, 36 uncovered: 1·5·10·1·2·9·4·3·1 — EXACTLY the handover tally.
                         G-STG-j and G-L23v are uncovered BY DESIGN until the reviewer's pass.
$ sh scripts/mutants.sh --apply-all gates/zeroize-staging  -> 12/12 RED, each GREEN before its mutation
$ sh scripts/mutants.sh --apply-all gates/L2.3             -> 11/14 RED; 3 FAILED TO APPLY (§4)
$ sh scripts/mutants.sh --apply-all gates/operator-runtime -> mutation APPLIES; 1 livegate DEFERRED
$ sh scripts/mutants.sh --apply-all gates/provision-reopen -> 5 RED; 2 livegate DEFERRED
$ go build ./... ; go vet ./...   -> clean
$ go test ./...                    -> all pass
$ golangci-lint (just lint)        -> 11 issues, NONE in a file I touched. Worktree-verified AT MY HEAD:
                                      still 11, the baseline the last round re-measured.
$ gofmt -l <my seven files>        -> empty. Repo-wide drift is 30 files and it is 30 at the BASE f7cf8e9
                                      too — pre-existing, H-stg-8's territory, left alone.
$ /v1/status (real boot)           -> call 1 {"status":"never-fired"}, call 2 {"status":"exercised"}
                                      (the first call is what fires D0's one runtime capability)
$ hdiutil info | grep -c 'ram://'  -> 0, before and after every single run in this pass
```

Both mutant passes and both gate units were **re-run at the final HEAD `f4bc76f`**, so nothing above
certifies an earlier tree. `git diff 965bc37 f4bc76f` is two new `_test.go` files and nothing else.

**Controls a fix must not red, each run:** `G-L23g`/`G-L23q`/`G-L23r`/`G-L23s`/`G-L23t`/`G-L23u`
individually PASS; `zeroize-plaintext`, `zeroize-shred`, `provision-reopen` `ok`.

---

## 3. The reach the findings actually named — both fixes on the SHIPPED BINARY at the boot seam

Neither gate observes this end-to-end, and the boot path is where both defects were measured: automatic,
unauthenticated, no operator in the loop.

**`24STAGE-P4`** — a hard link at `<stage>/corpus.db.staging` whose other name is an operator file outside,
a canary-bearing `corpus.db` beside it, real `scd`:

```
entry is regular file? Regular File links=2
the daemon came UP:    {"status":"never-fired"}   <- it did not refuse to boot
the operator's file:   BYTE-IDENTICAL (f6760680b94f…)      [at HEAD: random bytes]
the artefact beside it: destroyed
the boot log: scd: BOOT SWEEP FAILED (24STAGE-P1) — … stage/corpus.db.staging: is a regular file with 2
  names (hard links), so these bytes are reachable from somewhere this destruction is not scoped to …
  the file was NOT overwritten and NOT destroyed … Remove the extra name, or point
  --provision-staging-dir at a directory the product owns
```

**`24SWEEP-P3`** — one live `sc-` RAM scratch with a handle held **by a separate process**, one dead `sc-`
orphan beside it, real `scd`:

```
device STILL ATTACHED: OK      mount point PRESENT: OK
working data INTACT and readable: OK          held handle STILL WRITABLE: OK
the dead orphan: released
the boot log: boot sweep released 1 orphaned mission scratch device(s) …: [/Volumes/sc-bootp3dead-bbbb]
              BOOT SWEEP left a RAM-backed mission scratch device attached (24SWEEP-P2 / 24SWEEP-P3) —
              … sweep DECLINED to release /Volumes/sc-bootp3live-cccc: something is using it, so it is NOT
              an orphan of a crashed predecessor … another appliance process may be alive and serving off
              it (docs/00: ONE workspace) … this sweep never forces: hdiutil: couldn't unmount "disk10" -
              Resource busy: exit status 16
```

A first run of the second probe reported *"working data LOST"* and **that was my own fixture**: the holder was
`work.db` itself and `echo >&9` overwrote the canary at offset 0. Re-run with the holder on `work.db-wal`.
Recorded because a fixture artefact read as a product defect for about a minute, and this project's rule is
that a measurement I have not disbelieved once is not a measurement.

---

## 4. MUTANT ROT — predicted before building, then measured. **Three, and it is the reviewer's channel**

Anchors were read **before** either shape was chosen, so what follows is the rot that could not be avoided
without distorting a fix.

### `gates/zeroize-staging` — ZERO rot, and it cost nothing

Five mutants (`g-stg-a`, `g-stg-d`, `g-stg-h`, `g-stg-i`, `g-stg-k`) anchor on the exact lines
`\t\tcase info.Mode().IsRegular():` and `\t\t\tsc.plaintext = append(sc.plaintext, p)`, and `g-stg-h`/`g-stg-k`
run `perl` with `/s` and a lazy `.*?` between them. Putting the containment check *between* those two lines —
where it independently belongs — leaves every anchor byte-identical. **12/12 RED.** No line was preserved by a
comment: prose describing absent code is what defeated two reviewer mutants, and it is not available to me.

### `gates/L2.3` — three mutants ROTTED, and the cause is `H-p3-6`'s class one subsystem over

```
g-l23q: the sweep's release verb not found — the mutant has ROTTED against the source it targets; re-author it
g-l23t: over-applied — the release verb (G-L23q's subject) was disturbed.
g-l23u: over-applied — the release verb (G-L23q's subject) was disturbed.
```

All three require `exec.Command("hdiutil", "detach", "-force", img.dev)` to be present in
`scratch_sweep_darwin.go` — `g-l23q` as its **anchor**, `g-l23t`/`g-l23u` as an **anti-over-application
guard** (`grep -cF … != 1`). **That is the exact line `24SWEEP-P3` exists to change.**

**This is the defect the reviewer diagnosed and repaired for `g-l23r`/`g-l23s` last round, still present in
three neighbours, anchored on the release verb — and the OPEN row that deletes that verb was handed over in
the same commit.** `g-l23q` fails **loudly and honestly** ("has ROTTED … re-author it"): that is the design
working. `g-l23t`/`g-l23u` fail with **a false statement naming the wrong cause** — nothing over-applied;
the mutation is confined to the enumeration and the ownership test exactly as intended, and it is HEAD that
moved. A guard that reports "over-applied" when the product was fixed is a guard that accuses the fix.

**The general repair, and it is not the `git diff --quiet HEAD -- <file>` form the reviewer used for
`g-l23r`/`g-l23s`.** That form works there because those mutants edit a *different* file from the one they
guard. Here the guarded line lives in the file being mutated, so a whole-file diff can never be quiet. The
form that cannot rot is **to guard the DIFF rather than the CONTENT**: take `git diff -U0 HEAD -- <file>` and
assert that the removed/added hunks are exactly the intended ones. It is anchored on HEAD, so it moves with
the product; it is strictly stronger than line presence, because it also catches a mutation that *adds*
something the mutant did not intend; and it cannot pin a defect a live OPEN row will delete, because it names
no defect at all. **`g-l23q`'s own third check (*"the detach must be GONE from the sweep"*, `H-p3-7`'s
deletion post-check) is right and should survive re-authoring — it just has to name the new verb.**

**I have not touched any of the three.** `gates/` is the reviewer's in its entirety.

### And one consequence for `24TRIP-P4` — its unblocking condition REGRESSED this pass

`REVIEW-…-accept.md` §7 records `24TRIP-P4` as *partly unblocked* because *"`G-L23q` has a runnable certified
mutant, so the referent can move to a gate whose oracle is the DEVICE."* **At my HEAD `g-l23q`'s mutant no
longer applies**, so that sentence is no longer true and I did not move the line. Moving it would have meant
writing `--teeth` naming a rotted mutant, and `G0.8` gates exactly that marking. The justfile is my file and
the edit was offered to me; **the blocker is now the re-authoring, not the referent.** `G-L23v` would be the
better long-term referent — it is the only gate observing both directions — but it has no mutant at all yet.
Parked, with the reason, rather than half-done.

---

## 5. A FIFTH ROTATION OF THE SAME DIAGNOSIS, MEASURED — and I did not fix it

**`24STAGE-P4`'s fix is sound and the axis rotates again.** Row 1 asked whether N artefacts were the whole
EXTENSION. Row 3 said the extension was described by CONTENT and never TYPE (`IsRegular()`). Row 4 said
containment was described by PATH and never by INODE (this pass). **Row 5: containment is now described by
PATH and NAME-COUNT, and never by FILESYSTEM. A directory tree is not a filesystem.**

**MEASURED, at HEAD `f4bc76f`, with the 24STAGE-P4 fix in place, product code unmodified:**

```
$ diskutil mount -mountPoint /tmp/nested-mount/stage/archive /dev/disk10   # UNPRIVILEGED. no sudo.
$ stat: archive entry links=1 dev=16777251   |   staging root dev=16777230     <- DIFFERENT VOLUME
$ ShredStagingDir("/tmp/nested-mount/stage") -> <nil>
$ stagingPlaintextGone(...)                  -> (true, <nil>)
$ the operator's file on the OTHER volume    -> UNLINKED — gone
```

`filepath.Walk` descends into the mount point because it is an **ordinary directory, not a symlink**; every
file under it is `IsRegular` with **exactly one name**, so both existing bounds say "contained"; `withinDir`
is lexical and agrees. So the shred overwrites and unlinks **an entire other volume's contents** and
`cryptoshred.Shred` returns nil → `200 {"zeroized":true}`. Reached twice, exactly as `24STAGE-P4` was: every
`/v1/operator/zeroize`, **and every boot, unauthenticated.** Blast radius is larger than row 4's — a whole
filesystem rather than one extra name — and the naturally occurring version needs no adversary at all: a DMG,
a network share or an external disk mounted anywhere under the operator's staging path.

**And `G-STG-j`'s fixture holds the FILESYSTEM constant exactly as `G-STG-h`'s held the LINK KIND constant
and §4's five held the entry TYPE constant.** All four fixtures in this contract are built inside one
`t.TempDir()`. **There is no line to mutate:** every mutant in the unit perturbs classification or the
link count, which is the code that exists.

**I have NOT fixed it, deliberately.** A unit built before its gate exists is a unit whose gate learns its
shape, and that is how all fifteen antipatterns shipped. The row is the reviewer's to gate and the fix is then
mine. **Two things the reviewer will need that I can hand over now:**

- **The mechanism is already half-present.** `hardLinkCount` extracts the `*syscall.Stat_t` that carries
  `Dev` beside `Nlink`, so the same helper answers both — no new platform split.
- **The measurement it needs first, because this is where the too-strong direction bites.** macOS APFS volume
  groups and firmlinks mean a device comparison can differ across paths that are *not* an operator mount
  (`/var` → `/private/var` already cost this contract one round). The bound must be measured on a real
  staging path and on `t.TempDir()` before it is required, or the anti-vacuity control — *an ordinary staging
  dir still shreds clean* — is what breaks.

---

## 6. Anything in `GATES.md` / `CONTRACT.md` I think is wrong

**One, and it is small: `gates/zeroize-staging/CONTRACT.md` §7's obligation 5 does not cover the case §5
measures, and its wording is why.** Obligation 5 is scoped to *"any byte reachable ONLY from outside the
resolved staging root."* The nested-mount file's bytes are reachable only from **inside** it, so obligation 5
is literally silent about them — yet §6 obligation 3 (*"a shred that is too strong destroys the operator's own
data and reports success; that is not the smaller failure"*) plainly is not. **The obligation is written on
REACHABILITY and the property it wants is OWNERSHIP.** Not a defect in what §7 froze — `G-STG-j` is right and
green — but the next amendment should say what the destruction may own rather than what is reachable from
where, or row 6 will rotate onto the same joint again.

**And one precision that belongs in the contract rather than in my report, because it bounds obligation 5
itself.** `containmentRefusal` reads the link count at SCAN time and `shredFile` opens by PATH afterwards, so
the guarantee is TOCTOU-bounded: a name created between the two is not seen, and a path replaced between the
two is followed. Every honest version of this obligation has that shape — the alternative is opening every
entry `O_NOFOLLOW` and re-`fstat`ing it, which is a different contract. **What makes it acceptable is exactly
the question §8 carries to Dave** — whether the product owns `--provision-staging-dir` exclusively. If it
does, there is no concurrent writer and the bound is total. If it does not, obligation 5 is a bound against
accident and never against an adversary, and it should say so. **The exclusivity question is not a loose end
beside this axis; it is the premise the whole axis rests on.**

---

## HOLES

- **`H-p4-1` — a non-unix host can never complete a zeroize.** `hardLinkCount` returns `!ok` there and
  obligation 5 makes that a refusal. Correct per the obligation and free today (that host cannot provision a
  mission at all — `newRAMScratch` needs `/dev/shm`), but "the appliance can never finish" is precisely the
  shape §7's anti-vacuity control forbids. It wants either a stated platform bound in the contract or a
  `//go:build darwin` on `staging_shred.go`. Stated in `staging_links_other.go` rather than left silent.
- **`H-p4-2` — a genuine orphan held by a NON-appliance process is now never released.** Spotlight/`mds` on a
  mounted volume is the realistic case. The gentle detach cannot tell "a live mission" from "the indexer", so
  it declines both. It is REPORTED with the manual remedy and the next boot retries — but the too-weak
  direction of `24SWEEP-P1`/`P2` is **traded** against the too-strong direction, not closed. Nothing gates the
  trade, and I would rather it were named than discovered.
- **`H-p4-3` — nothing observes the sweep's report SHAPE.** `G-L23v`'s NAMED half is a `strings.Contains` over
  `errs`. The deferral is right (`H-p3-5`), but until the shape is frozen, "declined because in use" and
  "failed to release" are one channel that only prose distinguishes, and they are opposite instructions.
- **`H-p4-4` — `24INTENT-Q3` moved, slightly, and nobody decided that it should.** The boot sweep is an
  automatic unauthenticated destruction; it now DECLINES rather than forces, and refuses rather than destroys
  a container it cannot bound. That is one notch toward *"the only wipe is operator-initiated"* — reached as a
  side effect of two unrelated rows, which is how a property becomes true by accident and one commit from
  false again. It is Dave's question, not mine, and it is still open.
- **`H-p4-5` — the un-mechanised gap, for the FOURTH round.** Nothing re-runs a unit's mutants when its
  product file moves. I ran four units' passes by choice and found three rots. **And `just mutants` cannot
  find them: `verify_coverage` counts mutant FILES, and a rotted mutant is a file.** The uncovered tally was
  36 before and after, with three of the "covered" gates certified by scripts that no longer apply. The
  measured `--apply-all` cost the reviewer cited (~4 and ~6 minutes for two units) is real; a cheaper
  mechanism that closes this specific hole is **apply-only, verdict-free**: run every mutant's mutation and
  check it lands, without running any gate. That is seconds per unit, it is exactly the failure class here
  (all three rots are apply-time), and it is a justfile change — mine — that I am not making blind, because
  `--apply-all` restores the tree and an apply-only mode does not exist yet.
- **`H-p4-6` — `24TRIP-P4` is re-blocked by my own fix**, §4. Not stalled: parked with the blocker named.
- **`H-p4-7` — the fifth axis is unfixed and reachable at HEAD**, §5. Handed over rather than routed around.

---

## 7. State

| | |
|---|---|
| `f7cf8e9` → `225d2c7` (24STAGE-P4) → `965bc37` (24SWEEP-P3) → `f4bc76f` (builder tests) → this file | nothing under `gates/` touched |
| `go test -tags gate ./gates/zeroize-staging/` | **11/11 PASS** |
| `go test -tags gate ./gates/L2.3/` | **23/23 PASS** |
| `just gates` | **50 ok, 1 FAIL** — A03 only (**14**, unchanged, itemised) |
| `sh scripts/mutants.sh --apply-all gates/zeroize-staging` | **12/12 RED**, zero rot |
| `sh scripts/mutants.sh --apply-all gates/L2.3` | **11/14 RED**, 3 ROTTED — `g-l23q`/`g-l23t`/`g-l23u`, §4 |
| `just tripwire` | **EXIT 0** |
| `just mutants` | RED, **36 uncovered** (`1·5·10·1·2·9·4·3·1`) — unchanged |
| `go build ./...` · `go vet ./...` · `go test ./...` | clean |
| `golangci-lint` | **11**, worktree-verified at HEAD; no new issue |
| `/v1/status` | `{"status":"exercised"}` |
| `hdiutil info \| grep -c 'ram://'` | **0**, before and after everything |
