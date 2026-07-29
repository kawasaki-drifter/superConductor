# TODO — 24STAGE-P3 (HIGH) + 24SWEEP-P2 (HIGH)

> **DONE at `64264a3`** — `24STAGE-P3` in `6f974ce`, `24SWEEP-P2` in `64264a3`. `G-STG-g/h/i` and
> `G-L23t` were RED at base and are green; `G-L23q` (`24SWEEP-P1`, pre-existing RED) is green too;
> zeroize-staging 9/9 and L2.3 22/22 with no skips; `just gates` = A03 only; `just tripwire` EXIT 0;
> `ram://` census **375 → 0**. **FIVE reviewer mutants ROTTED against the fix and were NOT touched** —
> diagnosed in `REPORT-24STAGE-P3-24SWEEP-P2-builder.md` §4, including one that is a new class (an
> over-application guard anchored on the very defect `G-L23q` exists to remove). All holes below plus
> five new ones are carried in the report's `## HOLES`. **Neither row is DONE — the reviewer's mutant
> pass over the five newly-green gates is what makes green sufficient.**

**Builder pass, 2026-07-29, base `d77b35e`.** Handed over by `REVIEW-24STAGE-accept.md` §8: *"The next unit
is the builder's: `24STAGE-P3` (HIGH) and `24SWEEP-P2` (HIGH), both gated RED at `701ed55`, both with their
anti-vacuity controls already green."*

Both rows are the SAME SHAPE and the reviewer says so: *a destruction is gated on the things it finds, and
never on whether finding them is the whole extension.* 24STAGE-P3 = the extension by TYPE (a symlink is
neither a directory nor the plaintext it names). 24SWEEP-P2 = the extension of "orphan" (a mount point is
not a device).

## RED confirmed at HEAD (`d77b35e`), before touching anything

```
$ go test -tags gate ./gates/zeroize-staging/ -count=1
--- FAIL: TestG_STG_g_ASymlinkedStagingPathIsNotAVanishedCorpus (0.00s)
    Shred returned nil (Survived=[]) — canary readable in real-staging/{corpus.db,corpus.db.staging-wal,nested/corpus.db}
--- FAIL: TestG_STG_h_TheShredDoesNotReachOutsideTheStagingDir (0.01s)
    the operator's file … was OVERWRITTEN (83 bytes …). Reported nil (err=<nil>).
--- FAIL: …/G-STG-i/a_symlinked_staging_path_survives_the_boot (3.54s)
    THE OPERATOR'S STAGING PATH IS GONE … daemon came up: true
```
(`G-STG-i/an_ordinary_directory_survives_the_boot` PASSES — that is the control, green before I start.)

---

## A. 24STAGE-P3 — `services/knowledge/staging_shred.go`

`CONTRACT.md` §6 freezes four obligations. The root cause is named in §6 and it is a doc comment I wrote:
`staging_shred.go:29-32` sells ONE shared traversal as the safety property, and buys it at the cost of the
independence §3 demands of `Gone`. **The traversal stays shared — the fix is that it CLASSIFIES.** Two
observers agreeing is only a defect when they agree about a class they both get wrong; a shared *correct*
classification is still the property that nothing is shredded-but-not-looked-for.

| # | obligation | plan |
|---|---|---|
| A1 | the traversal classifies entries | `stagingScan` returns `plaintext []string` (regular files ONLY) + `irregular []string` + `unknown []error`. `info.Mode().IsRegular()` is the test, not `!IsDir()`. |
| A2 | `Gone` must not read a vanished LINK as a vanished corpus | falls out of A1 + A4: the root link is never unlinked, so the re-walk never gets `ErrNotExist` over a live corpus. |
| A3 | the destruction is BOUNDED BY `dir` | `shredFile` opens `O_WRONLY` and `open(2)` follows links — so a non-regular entry is NEVER passed to `shredFile`. That single rule is the bound. |
| A4 | an unsweepable path is a REFUSAL, never a silent deletion | resolve the ROOT (`filepath.EvalSymlinks`) and sweep the real directory's CONTENTS; the operator's path itself is never an artefact. |

### A5 — the decision I am making, and why (contestable, for the report)

Obligation 4 says **either** fix is in contract: *resolve* or *refuse*. I am choosing **resolve for the
ROOT, refuse for an INNER link that leaves the bound**:

- **Root symlink → resolve.** Refusing bricks a legitimate configuration (an operator symlinking the staging
  dir onto another volume for space) and `G-STG-i` case 2 requires the abandoned corpus behind the link to
  be destroyed if the daemon comes up. Resolving does both: path intact, plaintext gone.
- **Inner link whose target is INSIDE the bound (or dangling) → remove the LINK only.** It carries no bytes;
  its target is destroyed on its own walk entry. Removing a link is bounded (`os.Remove` does not follow).
  This is what keeps `Gone` able to reach `true`.
- **Inner link whose target is OUTSIDE the bound → REFUSE, named, target untouched.** This is the one that
  matters and it is 24STAGE-P1 verbatim: if the ingested corpus was written *through* that link, mission
  plaintext is on the box at a place the zeroize cannot reach, and reporting `nil` over it is exactly the
  lie this unit exists for. `docs/00` §3 — *"one zeroize renders the whole workspace unrecoverable."*

**The cost, stated rather than discovered later:** an operator who puts an out-of-bound symlink in the
staging dir gets a zeroize that cannot complete (500 naming the path) until they remove it. That is the
fail-closed direction, but it IS a trade → `## HOLES`.

**GOTCHA measured, not assumed:** macOS `/var` → `/private/var`, and `t.TempDir()` hands back `/var/folders/…`.
The bound MUST be `EvalSymlinks`-resolved too or every inner link reads as out-of-bound and `G-STG-h`'s
anti-vacuity half breaks. Both sides resolved before comparison.

**Free bonus of A1, worth naming:** a FIFO under the staging dir currently HANGS the whole zeroize —
`shredFile`'s `os.OpenFile(p, O_WRONLY, 0)` blocks forever on a named pipe with no reader. Classifying
non-regular entries removes an unbounded hang from the one irreversible path in the product. Not gated; not
invented either — it is obligation 1's literal text ("a non-regular entry").

---

## B. 24SWEEP-P2 — `services/knowledge/scratch_sweep_darwin.go`

`SweepOrphanedScratch` globs `/Volumes/sc-*` — MOUNT POINTS. `G-L23t`: an attached-but-UNMOUNTED orphan is
invisible on this boot and every future one, and the sweep's own release verb is what manufactures that
state, so it is a ratchet producing precisely what it cannot see.

**Two defects, and the reviewer is explicit that fixing one is not fixing the other:** the VERB (`G-L23q`,
`24SWEEP-P1`, still RED) and the ENUMERATION (`G-L23t`). Both here.

| # | item | plan |
|---|---|---|
| B1 | enumerate at the DEVICE layer | `hdiutil info` → the set of `ram://`-backed device nodes. |
| B2 | decide ownership without a mount | `diskutil list -plist` → whole-disk `VolumeName`; ours iff `sc-` prefix. |
| B3 | release the DEVICE | `hdiutil detach -force <dev>`, not `diskutil unmount force` (`G-L23q`). |
| B4 | do not widen the blast radius | `G-L23u`: RAM-backed **AND** `sc-`-named. Both filters, so neither an operator's `ram://` disk nor a real USB volume they happened to name `sc-…` is reachable. |
| B5 | name what was released | `G-L23g`/`G-L23q` match `d == dir` (the MOUNT POINT), `G-L23t` matches on device node or volume name. Report the mount point when mounted, `"/dev/diskN (sc-…)"` when not. |

### B6 — measured on this box before writing a line

```
$ hdiutil info | grep -c 'ram://'                      → 375
$ diskutil list -plist  (0.08s, 410 disks)             → whole-disk VolumeName present for UNMOUNTED RAM
                                                          disks: disk10 'sc-uat-mission-f187d5ac' mp=None,
                                                          disk11 'sc-orphan-fixture-6008e224' mp=None, …
                                                          375 sc- volumes — exactly the ram:// count
$ time hdiutil detach -force /dev/disk11               → "disk11" ejected. 0.020 total
```
So the whole census is two cheap calls, and clearing all 375 costs ~8s ONCE. `diskutil info <dev>` per
device (the route the gate's prose suggests) would be 375 × ~60ms and is not needed.

**Note for the report:** the first sweep on this box will detach ~374 leaked devices. That is the accumulated
`24SWEEP-P1`+`P2` backlog being discharged by the fix, not a side effect I chose.

### B7 — checked, NOT a new hazard

The sweep runs inside `OpenSealed` *before* `newRAMScratch`, so it cannot reach the mission it is about to
mount. `ReopenCorpus` reuses the SAME scratch and never calls `OpenSealed` (verified: `sealed_open.go:115`
takes `s.sealed.WorkPath()`), so the online-reopen path does not sweep a live mission out from under itself.
A live mission is always MOUNTED, so device-layer enumeration reaches nothing the glob did not already reach.

---

## C. Order of work

1. **A** — `stagingScan` + `ShredStagingDir` + `stagingPlaintextGone`. Gate: `G-STG-g`, `G-STG-h`.
2. **A** — re-run `G-STG-a`…`f`: they must stay green (`G-STG-b`'s `aa-locked` fixture is the one at risk).
3. **A** — `G-STG-i` (builds + boots the real `scd`; ~7s).
4. **B** — `scratch_sweep_darwin.go`. Gate: `G-L23t`, `G-L23u`, `G-L23q`, `G-L23g`, `G-L23r`, `G-L23s`.
5. Controls that a fix must not red: `provision-reopen`, `zeroize-plaintext`, `zeroize-shred`.
6. `go build ./...`, `go vet ./...`, `golangci-lint` baseline 10, `just tripwires`.
7. `REPORT-…-builder.md` with `## HOLES`.

**Do NOT touch** anything under `gates/` — including `CONTRACT.md` change-log rows. Two contract corrections
I already believe are owed go in the report with the argument (see `## HOLES`).

## HOLES

- **`H-p3-1` — the out-of-bound inner link makes a zeroize uncompletable.** A5. Fail-closed and I believe
  correct, but the contract does not say, and the alternative (remove the link, report clean) is defensible
  if the operator is held to own the directory. Coupled to the reviewer's own carried
  `--provision-staging-dir` exclusivity HOLE FOR DAVE (`REVIEW-24STAGE-accept.md` §7) — if the product owns
  the directory exclusively, an inner link is a violation and refusing is unambiguously right.
- **`H-p3-2` — nothing gates the FIFO hang.** A1 removes it as a consequence, not because anything asked.
  If it is worth having, it needs a gate, and I may not write one.
- **`H-p3-3` — `G-L23u`'s ownership test is a NAME.** `sc-` prefix on a volume the operator can also create
  by hand. There is no cryptographic marker on a mission scratch. Structurally the same gap as the reviewer's
  "product-written marker file" idea for the staging dir, one subsystem over.
- **`H-p3-4` — the 375 leaked devices are the box's state, not the repo's.** After my first sweep the census
  drops to ~1. `G-L23s` is a DELTA so it neither passes because of nor fails because of that.
