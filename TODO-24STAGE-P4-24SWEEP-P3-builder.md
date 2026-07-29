# TODO — `24STAGE-P4` (`G-STG-j`) + `24SWEEP-P3` (`G-L23v`)

**Builder pass, 2026-07-29, base `f7cf8e9`.** Both rows handed over by
`REVIEW-24STAGE-P3-24SWEEP-P2-accept.md` §7, both gate-first and RED at HEAD. Gap analysis is against
`gates/zeroize-staging/CONTRACT.md` §7 obligation 5 and `gates/L2.3/CONTRACT.md`'s `24SWEEP-P3` change-log row.

---

## 0. RED at HEAD — measured before writing a line, both for the right reason

```
$ go test -tags gate -count=1 -run TestG_STG_j ./gates/zeroize-staging/
G-STG-j FAILED (24STAGE-P4): the operator's file at …/operator/notes.txt was OVERWRITTEN with random
bytes (158 bytes now, want the original 158), and the zeroize reported <nil> (Survived=[])

$ go test -tags gate -count=1 -run TestG_L23v ./gates/L2.3/
G-L23v fixture: LIVE /Volumes/sc-orphan-fixture-5c42a9f9 (/dev/disk10, one open handle held) and
             ORPHAN /Volumes/sc-orphan-fixture-1822287d (/dev/disk11, no holder)
G-L23v FAILED (24SWEEP-P3): SweepOrphanedScratch DETACHED the scratch this process is serving off …
  mount point stat: no such file or directory · write to the held handle afterwards: input/output error
```

`hdiutil info | grep -c 'ram://'` = **0** before and after (census kept at the 0 the reviewer handed over).

---

## 1. `24STAGE-P4` — the bound is an INODE, not a PATH

**Obligation 5 (frozen):** the destruction must not modify any byte reachable ONLY from outside the resolved
staging root; for a regular file, PATH containment does not establish that. A link count > 1 ⇒ another name
exists ⇒ containment cannot be established ⇒ **refused, NAMED, not destroyed**, with the artefacts beside it
still destroyed.

**Where it goes.** `scanStagingDir`'s `case info.Mode().IsRegular():` is the one place a regular file is
promoted to `sc.plaintext`, and `sc.plaintext` is the only set `shredFile` is ever pointed at. So the check
belongs *inside that branch, before the append* — nowhere else classifies, and `ShredStagingDir` /
`stagingPlaintextGone` then both inherit it from the single traversal (which is the shape §6 row 6 settled:
one traversal, correct classification, temporal independence).

**Mechanism (the contract explicitly leaves this to me).** `os.FileInfo` has no portable link count and
`staging_shred.go` carries no build tag, so:

- `staging_links_unix.go` (`//go:build unix`) — `hardLinkCount(fi) (uint64, bool)` via
  `fi.Sys().(*syscall.Stat_t)`. `Nlink` is `uint16` on darwin and `uint64` on linux, so the return converts.
- `staging_links_other.go` (`//go:build !unix`) — `(0, false)`.
- **`!ok` is a REFUSAL, not a pass.** "I could not establish it" is never "it is gone" (obligation 5
  verbatim). Cost: on a non-unix host `ShredStagingDir` can never return nil — see `## HOLES` `H-p4-1`;
  that host cannot provision a mission today either (`ramscratch_other.go` needs `/dev/shm`).

**Both link-count branches refuse uniformly, including "the other name is also inside the dir"** — §7
explicitly leaves that case ungated and permits either answer, and refusing needs no second traversal to
decide it. Recorded as a decision, not an accident.

## 2. `24SWEEP-P3` — liveness must be OBSERVED, not inferred from a name

**MEASURED FIRST (`/tmp/probe-detach.sh`, real RAM disks on this box), because the whole fix is one verb and
I will not swap a verb on the strength of a sentence in a gate comment:**

| state | `hdiutil detach <dev>` (no `-force`) | device | mount point | held handle |
|---|---|---|---|---|
| mounted, no holder | `rc=0` `"disk10" ejected.` | gone | — | — |
| mounted, ONE open handle | **`rc=16` `hdiutil: couldn't unmount "disk10" - Resource busy`** | **still attached** | **present** | **still writable** |
| attached, never mounted | `rc=0` `"disk10" ejected.` | gone | — | — |

So **`-force` is not needed by any legitimate orphan class**, and the gentle detach *is* the liveness
observation: it releases exactly the devices nothing is using and refuses exactly the ones something is.

**Fix:** `SweepOrphanedScratch`'s release verb becomes `hdiutil detach <dev>`; a failure is REPORTED with the
device named and the device LEFT ATTACHED. **No escalation to `-force` anywhere in the sweep.** The mission's
own teardown (`ramscratch_darwin.go`) keeps `-force` and is untouched — different file, different gates
(`G-L23r`/`G-L23s`), and it runs when this process is the holder.

**Why the release verb rather than a separate holder check** (recorded so it can be contested):

1. **No TOCTOU.** A holder check followed by `-force` has a window in which a mission can open the scratch
   between the observation and the destruction. Here the observation and the action are one syscall path.
2. **`lsof` cannot see it.** Unprivileged `lsof` reports only the invoking user's processes, so it would
   answer "nobody" for any holder the sweep most needs to fear.
3. **The failure mode is the VISIBLE one.** `diskutil unmount` + `hdiutil detach -force` (which would have
   preserved three mutant anchors — §4) leaves an unmounted-but-attached device behind if the second verb
   fails: precisely the invisible state `24SWEEP-P2` showed the sweep was ratcheting into existence. A
   failed gentle detach leaves the volume mounted and visible to the next sweep.

**The name test STAYS** (`!strings.HasPrefix(name, scratchVolumePrefix)` → `continue`). It bounds the blast
radius and is `G-L23u`'s subject; liveness is an ADDITIONAL condition, not a replacement.

**No new exported API.** `H-p3-5`'s report shape is frozen AFTER this row is built, with `G-L23v`'s soft
"NAMED" assertion as its first requirement (`REVIEW-…-accept.md` §5), so the declined device goes into the
existing `errs` channel and nothing new is exported. `cmd/scd/main.go`'s boot-sweep log line must stop
asserting *"a PRIOR mission's … may still be recoverable"* over it, because that sentence is false for a
live scratch — the error text now says which case it is.

---

## 3. Order of work

1. ~~Measure both gates RED at HEAD.~~ done, §0.
2. ~~Measure the three detach states.~~ done, §2.
3. `staging_links_unix.go` + `_other.go`, then the `IsRegular` branch. Run `G-STG-j` + the whole unit.
4. The sweep's release verb + `main.go`'s log wording. Run `G-L23v`, then `G-L23q`/`G-L23t`/`G-L23u`/`G-L23g`
   (the sweep's other observers) and the whole unit.
5. `go build ./...` · `go vet ./...` · `just gates` · lint baseline (**11**, re-measure in a worktree) ·
   `just mutants` · `just tripwire` · census.
6. **Re-run every mutant pass anchored in a file I touched** — `gates/zeroize-staging` and `gates/L2.3` —
   because nothing mechanises that (the reviewer records it as a favour, not a mechanism, for the third
   round running: `REVIEW-…-accept.md` §5 `H-p3-7`).
7. `REPORT-24STAGE-P4-24SWEEP-P3-builder.md`.

---

## 4. MUTANT ROT — predicted BEFORE building, then measured

Anchors were checked before choosing either shape, so the rot below is what remains after avoiding all the
rot that could be avoided without distorting a fix.

**`gates/zeroize-staging` — zero rot, and it cost nothing.** Five mutants (`g-stg-a`, `g-stg-d`, `g-stg-h`,
`g-stg-i`, `g-stg-k`) anchor on the exact lines `\t\tcase info.Mode().IsRegular():` and
`\t\t\tsc.plaintext = append(sc.plaintext, p)`, and `g-stg-h`/`g-stg-k`'s `perl` uses `/s` with a lazy `.*?`
between them. Putting the containment check *between* those two lines — where it independently belongs —
leaves every anchor byte-identical. **No line is preserved by a comment: prose that describes absent code is
the thing two reviewer mutants were defeated by.**

**`gates/L2.3` — three mutants WILL rot, and it is unavoidable.** `g-l23q` (anchor), `g-l23t` and `g-l23u`
(over-application guards) all require
`exec.Command("hdiutil", "detach", "-force", img.dev)` to be present in the sweep — **the exact line
`24SWEEP-P3` exists to change.** `g-l23q` fails loudly at its anchor ("has ROTTED … re-author it"), which is
the design working; `g-l23t`/`g-l23u` fail with **"over-applied — the release verb (G-L23q's subject) was
disturbed"**, a false statement naming the wrong cause.

**This is `H-p3-6`'s class exactly, one subsystem over, and it was repaired for `g-l23r`/`g-l23s` in the same
commit that handed me the row that breaks it here.** Diagnosis and proposed repair go in the REPORT for the
reviewer to land. **I do not touch `gates/`.**

---

## HOLES

- **`H-p4-1` — a non-unix host can never complete a zeroize.** `hardLinkCount` returns `!ok` there and
  obligation 5 makes that a refusal. Correct per the obligation and free in practice (that host cannot
  provision a mission at all), but it is a real "the appliance can never finish" branch and the contract's
  anti-vacuity argument is about exactly that shape. It should be either a stated platform bound in the
  contract or a `//go:build darwin` on the file.
- **`H-p4-2` — a genuine orphan held by a NON-appliance process is now never released.** Spotlight/`mds` on
  a mounted volume is the realistic case. The gentle detach cannot distinguish "a live mission" from "the
  indexer", so it declines both. It is REPORTED (with the manual remedy in the text) rather than silent, and
  the next boot retries — but the too-weak direction of `24SWEEP-P1`/`P2` is not fully closed, it is traded
  against the too-strong direction `24SWEEP-P3` is about. Nothing gates the trade.
- **`H-p4-3` — nothing observes the sweep's report SHAPE.** `G-L23v`'s "NAMED" assertion is
  `strings.Contains` over `errs`. The deliberate deferral in `REVIEW-…` §5 is right, but until that shape is
  frozen, "declined because in use" and "failed to release" are one channel that only prose distinguishes.
- **`H-p4-4` — `24INTENT-Q3` touches this fix.** The boot sweep is an automatic unauthenticated
  destruction; the sweep now *declines* rather than forces, which moves one notch toward operator-initiated
  without answering the operator question. Noted, not acted on.
- **`H-p4-5` — the same un-mechanised gap for the third round.** Nothing re-runs a unit's mutants when its
  product file moves. I do it by choice; a builder who did not would have shipped three silently-false
  "over-applied" reports.
