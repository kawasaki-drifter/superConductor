# REPORT — `24STAGE-P5` BUILT: the cost of the destruction, the fifth axis, and the report that survives a half that dies

**Builder pass, 2026-07-30. Base `bcce818` (reviewer acceptance of 24STAGE-P4 + 24SWEEP-P3).**
Five gates were frozen RED in three units. All five are GREEN. Every number below was RUN on this box.

---

## 1. The RED baseline, measured by me BEFORE touching anything

The reviewer's §10 hands over five obligations. I re-ran all five at `bcce818` and read every failing line
before writing a character of product code — a gate I have not seen fail for the stated reason is a gate I
cannot claim to have fixed.

| gate | measured RED at `bcce818` |
|---|---|
| `G-PT-j` | 64 KiB → 69,912 B allocated; 512 MiB sparse (4096 B on disk) → 536,880,464 B; **delta 536,810,552** against a bound of 8,388,608. Both anti-vacuity halves PASSED in the same run |
| `G-STG-l` | *"the destruction DIED on the irreversible path — runtime error: makeslice: len out of range"*. Its 512 MiB control PASSED |
| `G-STG-m` | control bound in **2.44 s**; the subject **exited in 21.7 ms**, `panic-in-log=true`, stack `shredFile → ShredStagingDir → main.main() at main.go:120` |
| `G-STG-n` | `notes.txt` on `dev=16777251` **UNLINKED** by a shred of a root on `dev=16777230`; `Shred=<nil>`, `Gone=(true,<nil>)`. Its single-volume control PASSED |
| `G-SHRED-i` | both finding subtests: *"the panic ESCAPED cryptoshred.Shred"*. Its three controls PASSED |

---

## 2. What I built — five decisions, and the argument for each

### D1 — the overwrite streams through a FIXED window (`seal_db.go`)

`buf := make([]byte, fi.Size())` → `overwriteInWindows`, `min(size, 1 MiB)` per `WriteAt`, one `Sync` at the
end. Obligation 5 (`zeroize-plaintext` §5) and obligation 7 (`zeroize-staging` §9). **It is a bound on the
working set and the whole artefact is still overwritten** — the anti-vacuity half the gates assert, and the
thing this unit exists for.

### D2 — an overwrite the VOLUME cannot carry out is a refusal that does NOT unlink (`seal_db.go`)

Obligation 8 names two honest answers and picks neither. **I took free space, expressed as the overwrite's
own cost:** the overwrite must write `fi.Size()` bytes over an artefact currently occupying
`st_blocks × 512`, so what it must NEWLY allocate is `size − allocated`. If that exceeds `f_bavail × f_bsize`
the overwrite cannot be carried out, and `overwriteInfeasible` refuses it, **returning before the unlink**.

Why this and not a ceiling: **`size − allocated` is ZERO for every fully-allocated artefact however large**,
so a 10 GB corpus is never refused and `provision_ingest.go:74` is never bricked — which is the anti-vacuity
clause. It is 4.5 PB for `G-STG-l`'s fixture. That is the contract's own sentence made computable: *a size
the volume cannot hold is not a corpus; a size it can is.*

**The refusal lives in `shredFile`, not in `scanStagingDir`, and that was a change of plan I want on the
record.** My TODO planned both. One is enough and one is better: `shredFile` is the helper all FIVE
production call sites reach, and putting the check there protects `provision_ingest.go:74/90/111`,
`sealed_open.go:87` and `main.go:238` — none of which go through the staging traversal — while
`ShredStagingDir` still gets obligation 8's exact shape, because `shredFile`'s early return leaves the entry
in place and the survivor is recorded by the loop that was already there. Two checks would have been two
places to disagree.

### D3 — the bound is a FILESYSTEM (`staging_shred.go`, `staging_links_*.go`)

Obligation 10. `deviceOf` reads `st_dev` from the same `*syscall.Stat_t` `hardLinkCount` already extracts —
the reviewer's hand-over was right, no new platform split was needed. **Checked for EVERY entry the
traversal reaches, not only regular files**, and a DIRECTORY whose device differs is refused **and
`filepath.SkipDir`ped**: a symlink on a mounted volume is `os.Remove`d by the prune loop (a write to the
other filesystem's directory), and descending a mount point would drag a network share or a Time Machine
volume into a sweep that runs unauthenticated at every boot. The root's own device is read once and a root
whose filesystem cannot be established refuses everything under it — the treatment obligation 5 already
gives a link count that cannot be read.

### D4 — the composition survives a half that DIES (`core/cryptoshred`)

Obligation 5 + Forbidden #5. `attempt()` and `observe()` wrap `Destroy` and `Gone` separately; a panic
becomes a `*deathError` in the ORDINARY place (`survivor.cause`), so `Error()`, `Unwrap()`, `Survived()` and
the `errors.Is` chain `G-OP-e` depends on needed no change at all. That is the argument for putting the
recovery in the composition rather than in the halves: **the report's shape does not change.** `Gone` is
still asked after a `Destroy` that died, because a destruction that stopped half-way is exactly the state
the observation exists to describe. **The word "panic" is deliberately not in the operator-facing text** —
and `G-STG-m` greps the daemon log for `panic:`, which is a second reason.

### D5 — the boot sweep goes THROUGH the composition (`cmd/scd/main.go:120`)

**`G-STG-m` was already GREEN after D1+D2. I did D5 anyway and the distinction matters: D5 is not what makes
the gate pass.** Obligation 9 is stated unconditionally — *the boot sweep cannot stop the appliance coming
up* — and `main.go:120` called `ShredStagingDir` DIRECTLY, so it was the one destruction in the product
outside the composition, and D4's recover did not cover it. Any other panic in the traversal would still
have been a permanent `KeepAlive` crash loop. Three ways to close that: a recover in `main` (unobservable), a
recover in `ShredStagingDir` (the per-half panic-proofing `zeroize-shred` §5 explicitly REFUSES as the
answer), or route the sweep through `cryptoshred.Shred(knowledge.StagingHalf(dir))` — the mechanism the
contract already chose. Third one. **It also gives the boot sweep the INDEPENDENT observation (`Gone`) it
has never had**, so *"the sweep returned nil"* stops being the only thing between a prior mission's
plaintext and a new mission served over the top of it.

---

## 3. I did not trust the green: eleven defect classes in a throwaway clone

The rule that has held these rounds is that a check must be shown to bite. So before reporting anything I
cloned the tree to `/tmp/p5cert`, applied eleven defect classes one at a time — the plausible WRONG versions
of this fix — and ran the accepted gates against each. **8 RED, 3 GREEN.**

| # | the defect class | verdict |
|---|---|---|
| 1 | the window is allocated but never WRITTEN (a bare `os.Remove` with extra steps) | **RED** `G-PT-j` |
| 2 | **only the FIRST window is overwritten — everything past 1 MiB survives the unlink** | **GREEN — not caught** |
| 3 | the feasibility refusal deleted (the shipped defect restored) | **RED** `G-STG-l`, and by the TIMEOUT arm (20.35 s), not the panic arm — with the buffer bounded, an unprocessable artefact stops being a crash and becomes an unbounded write, which is exactly the second failure `G-STG-l`'s deadline was written for |
| 4 | the refusal refuses EVERYTHING (a bound achieved by never destroying) | **RED** `G-PT-j` + `G-STG-l` |
| 5 | the refused artefact is UNLINKED anyway (report perfect, bytes gone) | **RED** `G-STG-l` |
| 6 | the filesystem refusal deleted (the fifth axis restored) | **RED** `G-STG-n` |
| 7 | the filesystem refusal refuses EVERY device (bricks every staging dir) | **RED** `G-STG-n` control |
| 8 | **the device check applied to REGULAR FILES only** | **GREEN — not caught** |
| 9 | `Gone` unguarded again (only `Destroy` recovered) | **RED** `G-SHRED-i` |
| 10 | a death swallowed into `nil` | **RED** `G-SHRED-i` |
| 11 | **an observation that DIED answering `(true, err)`** | **GREEN — not caught** |

The three GREEN ones are `H-p5-2`, `H-p5-3` and `H-p5-4` below. Each now has a BUILDER test
(`services/knowledge/staging_shred_cost_test.go`, `core/cryptoshred/death_test.go`) — **which does not count
and is not a gate**; each was proved to go RED against its own defect class before I trusted it.

---

## 4. THE MUTANT ROT — six certified mutants no longer apply, and it is mine to report, not to repair

`sh scripts/mutants.sh --apply-all` over the three units found **six mutants that FAILED TO APPLY.** They
are the reviewer's files. Each diagnosis below is exact; none of them is repaired.

| mutant | what its anchor is | why it rotted |
|---|---|---|
| `g-shred-b-destroy-error-discarded` | `derr := h.Destroy()` | obligation 5 makes it `attempt(name, "destruction", h.Destroy)` |
| `g-shred-e-observation-error-discarded` | `gone, gerr := h.Gone()` | obligation 5 makes it `observe(name, h.Gone)` |
| `g-shred-f-first-failure-short-circuits` | `derr := h.Destroy()` | same line |
| `g-shred-h-observed-before-destroyed` | BOTH lines, positionally | same two lines |
| `g-stg-e-no-boot-sweep` | `if serr := knowledge.ShredStagingDir(*provisionStagingDir); serr != nil {` | D5 routes the boot sweep through `cryptoshred.Shred(knowledge.StagingHalf(...))` |
| `g-stg-j-the-refusal-is-recorded-and-shredded-anyway` | its GUARD: `grep -cF 'sc.refusals = append(sc.refusals, refusal)' != 1` | obligation 10's refusal is a SECOND instance of that idiom, so the count is 2 |

**Four of the six could not have been avoided by any repair to the mutants, and that is the part worth
arguing.** A mutant's mutation is a COPY OF A PRODUCT LINE. `GUARD THE DIFF` — the general repair from last
round, and it is a good one — fixes the *over-application guard*; it cannot fix the *anchor*, because a
mutant must still find the line it mutates. **A contract amendment that changes a line rots every mutant
anchored to it, by construction.** The remedy is not a better guard; it is noticing quickly. Which is
`H-p4-5`, and it is now built (§5).

**The sixth is a different animal and it is the reviewer's own §3(a), one round later.**
`g-stg-j-the-refusal-is-recorded-and-shredded-anyway` fails with *"the refusal is no longer recorded — this
mutant deletes the BREAK only"* — **a FALSE STATEMENT naming the wrong cause.** The refusal IS recorded; the
product grew a second, legitimate refusal of the same shape. That is *"a count is only evidence if the thing
counted occurs nowhere else"* — §3(a)'s own sentence — reappearing in a mutant written in the same hour as
the sentence. **I did not rename my variable to keep the count at 1**, and I want that said out loud: fitting
the product's identifiers to a mutant's grep is fitting the product to the exam.

---

## 5. `H-p4-5` BUILT — the apply-only rot check, with coverage downstream of it

§5 of the review authorises the mechanism explicitly and names its one requirement. Both halves are done.

**`sh scripts/mutants.sh --verify-applies gates/<unit>`** — apply every mutation, assert it still lands,
restore, **run no gate**. It found all six rots in **1.9 s for `gates/zeroize-shred`** and **68 s tree-wide
over 282 recorded mutants**, against `--apply-all`'s tens of minutes. No hardware; livegate mutants are
checked the same way, because whether a mutant still finds its target is a property of the SOURCE.

**`--verify-coverage` is now DOWNSTREAM of that sweep and consults the same cached result** — the review's
requirement, and it is the `24TRIP-P6` hazard it names: an index and an execution that can drift apart is two
lists. There is one list now.

**What it changed, measured:**

```
just mutants   BEFORE (bcce818):  39 uncovered, 0 rots reported   <- six mutants had ALREADY rotted at HEAD
               AFTER:             44 uncovered, 6 ROTTED named    <- +4 gates in zeroize-shred, +1 (G-STG-e)
```

The five newly-uncovered gates are exactly the ones whose only mutants rotted. `G-STG-j` stays COVERED and
correctly so — two of its three mutants still apply — **which is why the sweep must run over every recorded
mutant and not only over the ones coverage happens to rest on.** That rot would otherwise be invisible.

**And the mechanism does not cry wolf:** 276 of 282 mutants applied cleanly, and every other unit in the tree
reported *"all N recorded mutant(s) still apply"*. `gates/D0`'s own runner gates (`G0.3`, `G0.3b`, `G0.3c`,
`G0.3d`) are GREEN over the change, and the tree is byte-identical after every sweep.

**`just mutants` is now RED on a rot, deliberately** — a gate certified by a mutant that cannot land is
certified by nothing, which is the state `docs/03` §3 calls not done. It will stay red until the six are
re-authored. That is the mechanism reporting a true thing, and it is the first round in which the rot is
visible in the round's own numbers rather than in a `--apply-all` transcript nobody runs tree-wide.

---

## 6. The gates' state, and the exact commands

```
$ go test -tags gate -count=1 -p 1 -run 'TestGPTj|TestGShredI' ./gates/zeroize-plaintext/ ./gates/zeroize-shred/
$ go test -tags gate -count=1 -p 1 -timeout 20m ./gates/zeroize-staging/ ./gates/zeroize-plaintext/ ./gates/zeroize-shred/
  ok  gates/zeroize-staging  21.57s      ok  gates/zeroize-plaintext  6.95s      ok  gates/zeroize-shred  0.28s

$ just gates     -> 50 ok, 1 FAIL   (was 47 ok / 4 FAIL)
      the ONLY failing test in the whole suite is TestA03_NoTestOnlyExports.
      A03 = 14, item-for-item identical to the ledger. Nothing else regressed: every unit the
      cryptoshred / seal_db / staging_shred / main.go changes reach is green in the same run
      (gates/operator, gates/L2.3, gates/provision-reopen, gates/provision-dek, gates/D0, gates/L5).
$ just mutants   -> RED: 44 uncovered, 6 ROTTED named with their diagnosis (§4, §5)
$ just lint      -> RED, 11 issues — IDENTICAL at bcce818 in a clean clone (errcheck 8, staticcheck 1,
                    unused 2), none in a file this pass touched. Pre-existing, not mine, not actioned.
$ hdiutil info | grep -c 'ram://'  -> 0, before and after every run in this pass, G-STG-n's own volume
                                      and my own nested-mount builder test included.
$ GOOS=windows go build ./services/knowledge/  -> fails on seal_crypto.go's x/sys/unix Mlock, IDENTICALLY
                                      at bcce818. The !unix half of the platform split compiles.
```

---

## 7. `## HOLES`

**`H-p5-1` — the overwrite's window SIZE is unobserved, and unobservable by the gate as written.**
Obligation 5 bounds SCALING (`O(1)` in `fi.Size()`), and `G-PT-j` measures the DIFFERENCE between a 64 KiB
artefact and a 512 MiB one, so any fixed window satisfies it. 1 MiB is my choice on syscall-efficiency
grounds and nothing observes it. I do not think it should be gated — a constant in a contract is a contract
that has to be amended to tune a buffer — but it is recorded so the number is not mistaken for a requirement.

**`H-p5-2` — a PARTIAL overwrite is caught by NOTHING (defect class 2), and this is the highest-value hole
in the report.** A loop that streams only its first window leaves everything past 1 MiB of a corpus readable
on the medium after the unlink: `24STAGE-P2` for all but the first megabyte, with a bounded allocation and a
clean report. `G-PT-j`'s overwrite half plants a file SMALLER THAN ONE WINDOW and reads it back through a
hard link, so it cannot see it; `G-STG-l`'s 512 MiB fixture is UNLINKED at the end, so its canary is
unreachable either way. **The gateable property:** an artefact of several windows, canary-bearing at the
START, the MIDDLE and the END, hard-linked so the inode outlives the unlink — no canary readable off the
surviving name. My builder test does exactly that and I measured it RED against the first-window-only
mutation (canary still readable at offsets 1574912 and 3149794 of a 3149824-byte artefact). **The mutant
that should exist:** *"the overwrite loop runs one window"*.

**`H-p5-3` — the filesystem refusal is observed only for a REGULAR FILE (defect class 8).** `G-STG-n`'s
subject is a regular file, so the arms that refuse a SYMLINK on the mounted volume (the prune loop's
`os.Remove` writes to the other filesystem's directory) and the mount POINT itself (`filepath.SkipDir`, so a
network share is not walked by the boot sweep) are unobserved. **Measured**: with the check narrowed to
regular files, `G-STG-n` stays GREEN and the symlink on the other volume is REMOVED. The fixture is the same
unprivileged nested mount `G-STG-n` already builds, plus two entries on it; my builder test carries it.

**`H-p5-4` — an observation that DIED answering `(true, err)` is caught by nothing (defect class 11).**
`Shred`'s switch tests `gerr != nil` BEFORE it looks at `gone`, so the report is byte-identical either way
and `G-SHRED-i` cannot tell. The property — *"I cannot tell" is never "it is gone"* — is therefore true by
STATEMENT ORDER rather than by design, one reordering away from false on the one irreversible path in the
product. Pinned at the source in a builder test (`observe()` returns `false`), not gateable through `Shred`
without reordering the switch, which I have not done.

**`H-p5-5` — the six rotted mutants (§4).** The reviewer's to re-author. The four `zeroize-shred` ones need
new anchors (`attempt(` / `observe(`); `g-stg-e-no-boot-sweep` needs the boot line's new shape; and
`g-stg-j-the-refusal-is-recorded-and-shredded-anyway`'s count guard needs to count something that occurs
once — the `containmentRefusal(` call is already in the file as a second post-check and is unique.

**`H-p5-6` — `G0.3b` forces the NO-OP class to be a warning rather than a disqualifier, and it cannot be
fixed from where I stand.** My first version of the apply check treated *"applied and changed nothing"* as
not-coverage. `G0.3b`'s half 2 — the anti-vacuity direction of `--verify-coverage`, and a gate I may not
edit — proves the covered direction with a synthetic mutant that is literally `#!/bin/sh\nexit 0`, so it went
RED. **The fixture cannot express a landing mutation either:** its scratch dir is created under the repo but
is UNTRACKED, so nothing written there appears in `git diff HEAD`. So NO-OP is now REPORTED and counted and
does not fail the sweep, while ROTTED and SELF-MUTATION do. `--apply-all` still refuses a no-op outright, so
the class is enforced where it always was. **If the reviewer wants it load-bearing in coverage too**, `G0.3b`
needs a synthetic mutant that edits a TRACKED file (and restores it), which is a change to a gate.

**`H-p5-7` — the free-space rule has an edge I chose deliberately and cannot gate.** A PARTIALLY sparse
legitimate artefact — say a 400 GB-apparent corpus with 4 KB allocated on a volume with 10 GB free — is
refused, and it should be; but the same rule refuses a genuinely legitimate artefact when the volume is
nearly full, and on that path the operator's remedy (*make room and re-run*) is in the message but the
zeroize does not complete. The alternative (refuse only past the volume's TOTAL capacity) never blocks a
legitimate destruction and lets a 400 GB stream fill the disk before failing. I took the safe-for-the-disk
one. Neither end is gated: `G-STG-l` pins 4.5 PB and 512 MiB, and everything between them is my judgement.

**`H-p5-8` — `main.go`'s composition change is unobservable at the importable layer, and that is now TWO
lines rather than one.** `zeroize-plaintext` §4 already records that *"a `shredEffect` that simply never
passes the third half would pass every gate here"* and that a tripwire declaration is owed at acceptance.
D5 adds the same shape at the boot seam: a `main.go` that stopped passing `StagingHalf` to the boot
composition would be caught by `G-STG-e`/`G-STG-m` only through their EFFECT (which is genuine, and is more
than the zeroize path has). Saying it out loud because the row's own worst outcome lives on that line.

**`H-p5-9` — `stagingPlaintextGone` now runs a second full traversal at every boot.** Deliberate (D5), and
the cost is one `filepath.Walk` of a directory that is normally empty. On a staging dir holding a large tree
it is not free, and nothing measures it. Named, not defended.

---

## 8. What I think is wrong in `gates/`, with the argument

**Nothing in the five gates.** I read all five before building and all five are right, including the two
things I expected to argue with: `G-STG-l`'s 20-second deadline (which turned out to be the arm that catches
the post-fix failure mode — defect class 3 reds through the TIMEOUT, not the panic) and `G-STG-m`'s
skip discipline (the host certification is what stops the finding presenting as a skip; I could not find a
way to make the subject fail that the control does not also catch).

**One correction, and it is in a CONTRACT's prose rather than in a gate.** `zeroize-staging` §9's table row
reads *"`cryptoshred.Shred(StagingHalf)` … RETURNS inside 20 s, non-nil naming the artefact, the artefact
still THERE"* and attributes the refusal to the traversal. As built, the refusal is `shredFile`'s
(`services/knowledge/seal_db.go`), reached through the traversal — the observable effect the gate asserts is
identical, and §9 says explicitly that it says nothing about the mechanism, so nothing is blocked. Recorded
because §6's citation-drift row exists for exactly this: a contract that describes a mechanism the product
does not have is a contract that stops meaning what its gates observed.

**And one thing the reviewer said that I want to confirm from the other side.** §6's *"whether the product
owns `--provision-staging-dir` exclusively"* (`H-stg-1`) is, from in here, the whole question. Obligation 10
is the first bound written as OWNERSHIP and it is still ownership-by-proxy: `st_dev` says *"the same
filesystem as the root"*, which is not *"the mission's"*. A sixth axis exists as long as the answer is no —
the next one I can name without measuring is an artefact the product did not create sitting in the staging
root on the SAME device with ONE name, which every bound in this contract now accepts and destroys. That is
not a gate I can ask for; it is the operator decision §6 already escalated.
