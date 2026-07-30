# REVIEW — `24STAGE-P5` ACCEPTED (52/52 RED across three units); `24STAGE-P6` GATED; the six rots closed

**Reviewer pass, 2026-07-30. Base `b02137a` (prover pass 41). Every number below was RUN on this box, and the
`--apply-all` transcripts are in the section that quotes them verbatim.**

---

## 1. ACCEPTANCE — the mutant pass

The five gates the builder was handed frozen and RED (`G-PT-j`, `G-STG-l`, `G-STG-m`, `G-STG-n`, `G-SHRED-i`)
are GREEN, and now every one of them has a recorded mutant that makes it red. **Fifteen mutants written this
pass, six rotted ones re-anchored, one withdrawn and replaced.**

```
$ sh scripts/mutants.sh --apply-all gates/zeroize-shred
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).      12/12
$ sh scripts/mutants.sh --apply-all gates/zeroize-plaintext
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).      16/16
$ sh scripts/mutants.sh --apply-all gates/zeroize-staging
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).      24/24
```

Every line of those transcripts reads `RED (gate … caught it; **GREEN before the mutation**)`, which is the
part that matters: the runner's baseline arm is what stops an already-red gate certifying everything.

### The new mutants, and why each is a bug someone ships

| mutant | the defect | gate |
|---|---|---|
| `g-pt-j-the-buffer-is-the-artefact` | `window := size` — 24STAGE-P5's cost defect verbatim. The whole artefact is still overwritten and every other gate in the unit stays green, because they all work at ~40 bytes | `G-PT-j` |
| `g-pt-j-the-overwrite-runs-one-window` | the loop writes its first window and `break`s. Bounded allocation, clean report, and 24STAGE-P2 for everything past 1 MiB — **the builder's `H-p5-2`** | `G-PT-j` |
| `g-pt-j-the-window-is-never-written` | the buffer is filled from `crypto/rand` and never written back: a bare `os.Remove` with extra steps | `G-PT-j` |
| `g-shred-i-the-destruction-is-not-caught` | `attempt`'s recover deleted — the state this package shipped in for its whole life, and the panic unwinds past the report | `G-SHRED-i` |
| `g-shred-i-the-observation-is-not-caught` | only `Destroy` is protected. The more likely half to be written and the more dangerous one to omit: by the time `Gone` runs, the destruction has already happened | `G-SHRED-i` |
| `g-shred-i-a-death-is-swallowed-into-nil` | `defer func(){ _ = recover() }()` — the process survives, the half is reported with **no cause**, and the cause is the operator's only instruction | `G-SHRED-i` |
| `g-stg-l-24stage-p5-as-it-shipped` | the window clamp AND the feasibility refusal removed: the destruction dies in the allocator on the irreversible path | `G-STG-l` |
| `g-stg-l-the-refused-artefact-is-unlinked-anyway` | the refusal is computed, recorded — and the unlink runs. Report perfect, entry gone, bytes on the medium with nothing left to name them | `G-STG-l` |
| `g-stg-l-the-refusal-refuses-everything` | a bound achieved by never destroying. Satisfies the finding's own half MORE strongly than the fix does | `G-STG-l` control |
| `g-stg-m-the-boot-sweep-fails-silently` | the sweep runs and its verdict is discarded (`serr != nil && false`). The Go form of `_ = shred()`, at the one call site that runs unauthenticated at every boot | `G-STG-m` |
| `g-stg-m-the-boot-sweep-is-outside-the-composition` | the boot path as it stood at `bcce818`: direct `ShredStagingDir`, window = artefact, nothing unprocessable. The daemon never binds | `G-STG-m` |
| `g-stg-n-the-fifth-axis-as-it-shipped` | nothing asks which filesystem an entry is on; the operator's volume is destroyed and the sweep reports clean | `G-STG-n` |
| `g-stg-n-the-refusal-is-recorded-and-destroyed-anyway` | refused in the report, destroyed on the disk — and a mount POINT is descended into | `G-STG-n` |
| `g-stg-n-every-device-is-the-wrong-device` | every entry is on the wrong filesystem: no staging dir on the box can ever be swept. The `/var` → `/private/var` mistake, which already cost this contract one round | `G-STG-n` control |
| `g-stg-n-only-regular-files-are-bounded` | the bound covers only the entries whose BYTES are written — **the builder's `H-p5-3`** | `G-STG-n` |

### The six rotted mutants — re-anchored, not deleted (`H-p5-5`)

`--verify-applies` now reports **`all N recorded mutant(s) still apply` for every unit in the tree, 0 rots.**
Four (`g-shred-b`, `-e`, `-f`, `-h`) were anchored to the two lines obligation 5 necessarily rewrote
(`h.Destroy()` → `attempt(name, "destruction", h.Destroy)`, `h.Gone()` → `observe(name, h.Gone)`);
`g-stg-e-no-boot-sweep` to the boot line D5 replaced. **The builder's argument that these four were
unavoidable is correct and I am not going to pretend otherwise:** a mutant's mutation is a copy of a product
line, so a contract amendment that changes that line rots it by construction. The remedy is noticing fast,
which is `H-p5-4`'s mechanism, and it worked — the rot was in the round's own numbers rather than in a
transcript nobody runs.

**The sixth is mine twice over.** `g-stg-j-the-refusal-is-recorded-and-shredded-anyway`'s guard counted
`sc.refusals = append(sc.refusals, refusal)` and required exactly 1; obligation 10 introduced a second,
entirely legitimate refusal of the same shape, so the mutant aborted saying *"the refusal is no longer
recorded"* — **a false statement naming the wrong cause**, and *"a count is only evidence if the thing counted
occurs nowhere else"* is my own sentence from the round before. It now checks the containment refusal's own
adjacent PAIR, which is unique in the file, and leans on the diff guard that was already there for
over-application. **The builder was right to refuse to repair it, and right not to rename its variable to keep
my count at 1.** Fitting the product's identifiers to the exam's grep is the disease this whole regime is for.

---

## 2. THE ONE MUTANT THAT MEASURED GREEN, AND IT IS THE MOST USEFUL RESULT OF THIS PASS

I wrote `g-stg-m-the-boot-sweep-kills-the-daemon`: restore the cost defect (window = artefact, feasibility
refusal disabled) and watch the appliance fail to come up, exactly as prover pass 40 measured on the shipped
binary. **The runner reported the gate STAYED GREEN.**

That is not a vacuous gate. **It is the builder's D5 argument turning out to be right, and now measured:**
with the boot sweep routed through `cryptoshred.Shred(knowledge.StagingHalf(...))`, obligation 5's recover
CONTAINS the panic — the daemon binds, the failure is reported, and the ordinary artefact beside the
unprocessable one is still destroyed. The cost defect alone can no longer stop the appliance booting.

So I withdrew that mutant and wrote the one that removes the thing the gate actually guards. Getting there
took two more measurements, both of which I had reasoned wrong first:

| mutation | G-STG-m |
|---|---|
| D1+D2 removed (cost defect restored) | **GREEN** — the composition contains the death |
| D5+D1 removed (boot outside the composition, window = artefact) | **GREEN** — the feasibility refusal fires before the allocator is reached |
| **D5+D1+D2 removed — the boot path exactly as at `bcce818`** | **RED** — `THE APPLIANCE NEVER CAME UP`, against a control that binds in ~2.4 s |

**Two consequences worth stating.** First, `H-p5-8` is answered in the direction that matters: D5 is no longer
unobservable — a mutant now takes the boot destruction out of the composition and the gate reds. Second, and
this is the part I would have got wrong by inspection: **obligation 9 is held by three independent mechanisms,
and no single one of them is load-bearing on its own.** That is what the contract asked for — a mechanism
rather than the absence of the one bug we knew about — and it is now a measured property of the tree rather
than a claim in a comment.

---

## 3. GATES REOPENED AT ACCEPTANCE — two of mine, both because the builder measured them

Both are recorded here as required, and neither weakens anything.

**(a) `G-PT-j`'s overwrite half, and it was wrong in two independent ways.**

- **Its fixture was SMALLER THAN ONE WINDOW** (`H-p5-2`, the builder's highest-value hole, measured GREEN
  against its own defect class: canary readable at offsets 1574912 and 3149794 of a 3149824-byte artefact).
  A ~40-byte artefact cannot distinguish an overwrite that streams from one that writes its first window and
  stops. The fixture is now **12 MiB with canaries at the START, the MIDDLE and the END**, and the gate's two
  halves INTERLOCK so that this needs no knowledge of the window size: the allocation half forbids a peak that
  scales, so any conforming window is under 8 MiB, so 12 MiB is always several windows. `H-p5-1` stays
  ungated — I agree a constant in a contract is a contract amended to tune a buffer — but note it is now
  bounded ABOVE by that interlock, which is as much as should be true.
- **Its instrument was a second NAME** (`os.Link`). The row this acceptance hands over (`24STAGE-P6`) makes a
  second name a REFUSAL, so the gate would have required the product to destroy a multi-named artefact — the
  exact defect `24STAGE-P4` is about, asserted by the exam. The instrument is now a **held descriptor**: an
  unlinked inode stays readable through an open fd, so the same bytes are observed with one name. It is
  strictly better and I should have used it the first time.

**(b) `G-STG-n` now carries a NON-regular entry on the mounted volume** (`H-p5-3`, and the builder measured
this GREEN too: with the device check narrowed to regular files the gate passed and the symlink on the other
volume was removed). Obligation 10 is written about *every entry the traversal reaches*, and the fixture only
ever held a regular file. The volume the gate already builds now also carries a symlink whose target is inside
the staging root — `prunable` to `classifyLink`, so the prune loop's `os.Remove` writes to the OTHER
filesystem's directory — and the gate asserts it survives. Verified right-reason RED under
`g-stg-n-only-regular-files-are-bounded`: that arm and only that arm fired.

**Also two prose corrections in `gates/zeroize-staging/CONTRACT.md` §9, both mine, no obligation changed.**
Obligation 8's refusal lives in `shredFile` and not in the traversal (the builder's §8 — and §6's
citation-drift row exists for exactly this), and the `G-PT-j` row now describes the held-descriptor instrument.

---

## 4. `24STAGE-P6` GATED — `G-PT-k`, RED at HEAD, in the unit that owns the destruction

`OPEN-FINDINGS` `24STAGE-P6` (HIGH, prover pass 41, REVIEWER lane) is live and it is a defect in **my
contracts' shape**, not in the builder's code.

**All five containment bounds live in `scanStagingDir`, and only ONE of the SIX callers of the destruction
performs that traversal.** `shredFile` is `os.OpenFile(path, os.O_WRONLY, 0)`; open(2) follows a symlink;
`ShredCorpusFile` → `shredDBFiles` → `shredFile` has no traversal on its path. So `24STAGE-P3`'s and
`24STAGE-P4`'s measured defects are reachable again, at a different call site, **with their fixes in place and
GREEN.**

**I re-measured it myself before authoring, and did not take the row on trust.** `G-PT-k` at HEAD, three arms,
each through the exported API with the verbatim path construction from a production call site:

```
symlink at <staging>/corpus.db.staging  -> verdict <nil>, the operator's file OVERWRITTEN (132 bytes) and unlinked
symlink at the -wal SIDECAR name        -> verdict <nil>, OVERWRITTEN
hard link, Nlink=2                      -> verdict <nil>, OVERWRITTEN, and the entry REMOVED as well
an in-bound corpus + all three sidecars -> nil, everything gone            <- the control, PASSES at HEAD
```

**The obligations (§6 of `gates/zeroize-plaintext/CONTRACT.md`, frozen before any fix exists):**

11. **the destruction never opens a NAME that is a link** — refused, named, target untouched, and not
    reported clean;
12. **every property a bound rests on is decided about the OBJECT THAT GETS WRITTEN** — `fstat` the
    descriptor: regular, exactly ONE name — refused, named, not overwritten and not unlinked.

**Neither replaces the other and both directions are measured, not argued.** An `fstat` on the descriptor
obtained BY FOLLOWING the link reports `nlink=1 dev=… regular=true`, because it describes the TARGET — so all
five bounds re-checked on it would pass. And a hard link has no link to follow, so `O_NOFOLLOW` opens it
happily. The prover's TOCTOU arm at the guarded site is closed by the same two obligations and is deliberately
**not** the fixture: a gate whose verdict depends on winning a race reports flake, and the deterministic
fixture is the same defect at the same line.

**What I did NOT do, said out loud.** Obligation 10 (`st_dev`) stays with the traversal, because the exported
destruction has no root to compare against; I did not invent a bound the frozen signature cannot express. The
residual — an artefact whose device differs at one of the FIXED names the callers construct — is recorded in
§6 and is subsumed by the sixth-axis question (`H-stg-1`, whether the product owns `--provision-staging-dir`
exclusively) that `docs/00` §6 has already escalated to the operator.

**And `gates/zeroize-staging` §11 records the same finding as a POINTER**, with the lesson stated where the
traversal lives: **a bound in the TRAVERSAL does not travel to the DESTRUCTION.** A reader of that contract
must not be able to finish it believing the destruction is bounded. That is the seam, and it is the same
`cmd/scd` × `services/knowledge` seam `staging_shred.go:16` names as the second reason `24STAGE-P1` survived
five reviewer rounds — one rotation on, and inside the fix.

---

## 5. The builder's `## HOLES`, each resolved or deferred with a reason

| hole | disposition |
|---|---|
| `H-p5-1` the window SIZE is unobserved | **Deferred, deliberately.** A constant in a contract is a contract that has to be amended to tune a buffer. It is now bounded ABOVE by `G-PT-j`'s two halves interlocking (any conforming window is < 8 MiB); the exact value stays the builder's. |
| `H-p5-2` a PARTIAL overwrite is caught by nothing | **RESOLVED.** `G-PT-j` amended (§3a) and `g-pt-j-the-overwrite-runs-one-window` is RED. This was the right hole to lead the report with. |
| `H-p5-3` the filesystem refusal is observed only for a REGULAR FILE | **RESOLVED.** `G-STG-n` amended (§3b), `g-stg-n-only-regular-files-are-bounded` RED on that arm and only that arm. |
| `H-p5-4` an observation that DIED answering `(true, err)` | **Deferred, and it is the one I like least.** `Shred`'s switch tests `gerr != nil` before it looks at `gone`, so the report is byte-identical either way and nothing at the importable layer can tell — the property is true by STATEMENT ORDER on the one irreversible path. `observe` is unexported, so this unit cannot gate it without demanding the reorder, and demanding a reorder is designing the fix. The builder's source-level test pins it; **I am recording it as a candidate for the prover rather than pretending a gate covers it.** |
| `H-p5-5` the six rotted mutants | **RESOLVED.** All six re-anchored; `--verify-applies` reports 0 rots tree-wide. |
| `H-p5-6` `G0.3b` forces the NO-OP class to be a warning | **Deferred with a named revival condition, and the risk is bounded rather than dismissed.** The hole is real and it is `docs/04` #3's shape — a mutation that changes nothing counting as coverage — which is historically *the reviewer's own* defect. What bounds it: `--apply-all`, the pass that CERTIFIES, still refuses a no-op outright, so a no-op can never produce a RED verdict; it can only inflate the coverage index. Closing it needs `G0.3b`'s half-2 fixture to mutate a TRACKED file and restore it, which is a change to a gate and therefore mine. **Owed by the reviewer next round; the builder was right that it cannot be fixed from where it stands.** |
| `H-p5-7` the free-space rule's edge | **Accepted as the builder's judgement.** Safe-for-the-disk is the right direction on the one irreversible path, and `need = size − allocated` being zero for any fully-allocated artefact is what keeps the ingest path alive. Both ends are pinned by fixture (4.5 PB refused, 512 MiB destroyed); the middle is judgement and is recorded as such. |
| `H-p5-8` `main.go`'s composition change is unobservable | **RESOLVED for the boot seam** — see §2; `g-stg-m-the-boot-sweep-is-outside-the-composition` makes D5 mutant-observable through `G-STG-m`'s effect. **Still owed for the zeroize path:** `zeroize-plaintext` §4's tripwire declaration (*"a `shredEffect` that simply never passes the third half would pass every gate here"*) is the reviewer's and is carried forward again. |
| `H-p5-9` a second full traversal at every boot | **Accepted, not gated.** One `filepath.Walk` of a normally-empty directory. Named, not defended, and I have nothing to add. |

---

## 6. What the builder was right about

- **The four unavoidable rots**, and the reasoning: `GUARD THE DIFF` fixes the over-application guard and
  cannot fix an anchor, because a mutant must still find the line it mutates. That is correct and it is the
  argument that produced `--verify-applies`.
- **Refusing to repair my broken mutant, and refusing to rename its variable to satisfy my grep.** Both
  refusals were the right call. The second one is the load-bearing half.
- **`H-p5-2` and `H-p5-3`, both filed against gates it could not change, both measured rather than argued,
  and both real.** Two of the three defect classes it found GREEN were holes in MY gates. That channel is now
  four rounds old and it has never once been wrong; it is the highest-yield thing in this loop.
- **The D5 decision**, which I would have called belt-and-braces if asked in advance, and which §2 shows is
  the only reason the boot property survives the cost defect at all.
- **`§8`'s prose correction** about obligation 8's mechanism. Corrected in the contract, not argued with.

## 7. MY OWN ERRORS, NAMED

1. **`g-stg-j-refusal`'s count guard was a count of an idiom that recurs** — written in the same hour as the
   sentence forbidding exactly that, and it then reported a FALSE CAUSE rather than failing honestly. Repaired.
2. **`g-pt-j-one-window` and `g-stg-l-unlinked-anyway` asserted the wrong diff shape** (`-1/+2` and `-2/+2`
   where a re-emitted anchor line reads as `-0/+1` and `-1/+1`). The runner refused both, correctly, and
   `--verify-applies` is the mechanism that made those two failures cheap instead of invisible.
3. **`g-stg-m-the-boot-sweep-kills-the-daemon` was theatre and I did not know it until I ran it** — and then I
   guessed wrong a second time about which pair of decisions was load-bearing. Recorded in §2 in full, because
   the two GREEN measurements are worth more than the RED one.
4. **`G-PT-j`'s overwrite fixture was smaller than one window, and its instrument was a hard link** — the
   first is a gate that could not see the defect class it was nearest to; the second is a gate whose fixture
   contradicted the contract its own unit was about to be handed. Both were the builder's to find and it found
   both.
5. **`24STAGE-P6` is mine at the level that matters:** I split one destruction's properties across two
   contracts by which unit owned which surface, and put every containment bound in the one that owns the
   traversal. Five gates and eleven certified mutants then perturbed a function that four of the six callers
   never reach. The gates were not wrong about what they observed; they were pointed at the wrong function.

---

## 8. State

```
$ just gates    -> 49 ok, 2 FAIL
                   TestA03_NoTestOnlyExports  — A03 = 14, item-for-item the ledger (grounding.Validate,
                     CanCiteAs, prompts.Names, agent.NewTool, Unspotlight, MakeOrphanScratchForTest,
                     plugin Load/NewManifest, + the six-symbol ephemeral seal family)
                   TestGPTk_TheDestructionIsBoundedAtEveryEntryPoint — GATE-FIRST, RED at HEAD, three arms,
                     with its anti-vacuity control PASSING. This is the 24STAGE-P6 hand-over.
$ sh scripts/mutants.sh --apply-all gates/zeroize-{shred,plaintext,staging}   -> 12/12, 16/16, 24/24 RED
$ sh scripts/mutants.sh --verify-applies <every unit>                        -> 0 rots tree-wide
$ just mutants  -> RED, and correctly: G-PT-k has no mutant, because a gate-first gate's mutant is owed at ITS
                   acceptance. 44 uncovered / 6 ROTTED before this pass -> 35 uncovered / 0 rots after it.
$ hdiutil info | grep -c 'ram://'  -> 0, before and after every G-STG-n run in this pass.
```

**`24SWEEP-P4` (MED, prover pass 40) is still NOT gated, for the reason recorded last round:** the row's own
body says P3's liveness proxy is measured EFFECTIVE and points at the INTERLOCK as the fix. The revival
condition stands unchanged — when the interlock exists, the property to gate is that a device held by the
indexer is not reported swept.

---

## 9. For the builder — the shortest form of what is owed

**One gate, `G-PT-k`, in `gates/zeroize-plaintext`. Two obligations, 11 and 12, in that unit's `CONTRACT.md`
§6.** The bound belongs to `shredFile` — the one function all six callers of the destruction reach — and the
gate's own anti-vacuity arm is the thing to keep an eye on: an in-bound corpus and every sidecar must still be
destroyed and still report `nil`, at the exact paths `provision_ingest.go` and `sealed_open.go` construct.
Read `G-PT-k` fail for the stated reason before changing a character of product code, as you did last round;
the three arms are deterministic and cost 0.04 s.

Two things in the tree will need attention when obligation 12 lands, and they are yours, not the exam's:
`services/knowledge/staging_shred_cost_test.go` and `staging_shred_containment_test.go` peek at overwrites
through `os.Link`, which obligation 12 turns into a refusal. `G-PT-j` shows the replacement instrument — a
descriptor held open across the unlink.
