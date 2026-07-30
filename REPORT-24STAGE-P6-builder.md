# REPORT — `24STAGE-P6` BUILT: the bound belongs to the DESTRUCTION, and it is decided on the DESCRIPTOR

**Builder pass, 2026-07-30. Base `c3c72b3` (`REVIEW-24STAGE-P5-accept.md`). Built at `a61d5b2`. Every number
below was RUN on this box; the transcripts are quoted where they matter.**

---

## 1. What was built

One gate, `G-PT-k`, in `gates/zeroize-plaintext`. Obligations 11 and 12 of that unit's `CONTRACT.md` §6. The
fix is three decisions in `services/knowledge`, and **no frozen signature changed**.

| | decision | where |
|---|---|---|
| **D1** | `destructionOpenFlags` = `O_NOFOLLOW \| O_NONBLOCK`, plus `openRefusedALink` / `openFoundNothingWritable` errno predicates | `staging_links_{unix,other}.go` — the platform pair that already owns `hardLinkCount`/`deviceOf`, because `seal_db.go` carries **no build tag** and `syscall.O_NOFOLLOW` is not portable |
| **D2** | **obligation 11** — the open never follows a link, and `ELOOP` is a refusal that **names the path and its target** and **returns BEFORE the unlink** | `shredFile` |
| **D3** | **obligation 12** — `descriptorRefusal(path, fi)` takes the `FileInfo` **of the open descriptor** and never a path: regular file, exactly ONE name, and a count that could not be READ is refused on the same sentence | `shredFile` + a new helper |

**The return-before-the-unlink is the half that does the work, and it is not decoration.** Before this fix
the open of a symlink failed, the cause was appended, `os.Remove` unlinked **the link**, and `os.Lstat` then
read `ErrNotExist` as an **absence** — so `shredFile` returned **`nil`**. `24STAGE-P3` obligation 2's own
sentence ("a vanished link is not a vanished corpus") was true again at a function that performs no traversal.
Two other paths were changed for the same reason and they are the ones a reviewer should look at hardest:

- an **unexaminable descriptor** (`f.Stat()` fails) now RETURNS instead of appending a cause and falling
  through to the unlink. Obligation 12's bound cannot be DECIDED about an object that cannot be examined, and
  removing it anyway is `24STAGE-P2` with a better excuse;
- `descriptorRefusal` runs **before** `overwriteInfeasible`. Containment is a question about whether these
  bytes may be touched at all; feasibility is a question about whether the touching would work.

## 2. State — every command, run at `a61d5b2`

```
$ go test -tags gate -count=1 -run TestGPTk ./gates/zeroize-plaintext/     ok  0.397s   (3 arms + control)
$ just gates                                    -> 50 ok, 1 FAIL   (A03 = 14, item-for-item the ledger)
$ sh scripts/mutants.sh --apply-all gates/zeroize-plaintext   -> 16/16 RED
$ sh scripts/mutants.sh --apply-all gates/zeroize-shred       -> 12/12 RED
$ sh scripts/mutants.sh --apply-all gates/zeroize-staging     -> 19 RED, 4 GREEN, 1 FAILED TO APPLY   <- §4
$ sh scripts/mutants.sh --verify-applies <every unit>         -> 1 rot tree-wide, and it is the same one
$ just mutants                                  -> RED: 35 uncovered (G-PT-k among them, owed at ITS
                                                   acceptance) + the 1 rot
$ go test -count=1 -p 1 ./...                   -> all ok
```

`G-PT-k` was the second `just gates` FAIL last round (gate-first RED); the count moves 49 ok/2 FAIL → **50
ok/1 FAIL**, and the remaining FAIL is A03 at its floor.

**Read RED first, as last round.** Before a character of product code changed, `G-PT-k` failed on its three
arms with its anti-vacuity control PASSING: the operator's file OVERWRITTEN (132 bytes, verdict `<nil>`) via
the artefact's own name, via the `-wal` SIDECAR name, and via a hard link — the third also with the entry
REMOVED. 0.04 s, exactly as §9 said.

## 3. The mechanism was MEASURED, not reasoned (throwaway probe, `/tmp/nfprobe`)

| entry | `O_WRONLY\|O_NOFOLLOW\|O_NONBLOCK` |
|---|---|
| regular file | opens; `fstat` → `regular=true`, `nlink` |
| symlink, target exists | **`ELOOP`** |
| symlink, **dangling** | **`ELOOP`** — *not* `ENOENT`, so a dangling link cannot be mistaken for an absence |
| **hard link, `Nlink=2`** | **opens**, `fstat` → `nlink=2`. Obligation 11 cannot see this; that is obligation 12's whole reason |
| **fifo, no reader** | **`ENXIO`** — instead of blocking forever |
| absent | `ENOENT` |
| regular file, `WriteAt` + `Sync` under `O_NONBLOCK` | `n=5`, `<nil>`, `<nil>` — no effect on regular-file I/O |

Five builder tests (`seal_db_destruction_bound_test.go`), **each run against the UNFIXED `shredFile` first:
4/4 RED** — one by hanging 10 s, three by returning `nil` — with the anti-vacuity test green in **both**
directions. They do not count; a check that has never been seen to bite is not evidence.

---

## 4. THE FOUR MUTANTS OF THE OTHER UNIT THAT NOW MEASURE GREEN — MEASURED, AND HANDED BACK

`gates/zeroize-staging` went from the reviewer's certified **24/24 RED** to **19 RED / 4 GREEN / 1 rot**, and
**all five changes are mine.** None of them is a gate that stopped working; every one is a traversal mutant
whose defect the DESTRUCTION now contains — which is the thing obligation 12 asked for, arriving as a
measurement instead of as a claim.

I did not reason about which decision holds which. **I measured it**, in a throwaway clone, with the mutation
applied and one decision at a time switched off:

| mutant (`gates/zeroize-staging`) | now | fix REVERTED | flags off (D1/D2) | fstat off (D3) | **held by** |
|---|---|---|---|---|---|
| `g-stg-h-a-symlink-is-the-plaintext-it-names` | GREEN | RED | **RED** | GREEN | **D2** — `O_NOFOLLOW` |
| `g-stg-j-24stage-p4-as-it-shipped` | GREEN | RED | GREEN | **RED** | **D3** — the link count on the descriptor |
| `g-stg-j-the-refusal-is-recorded-and-shredded-anyway` | GREEN | RED | GREEN | **RED** | **D3** |
| `g-stg-k-the-fifo-is-opened-like-a-file` | GREEN | RED | **RED** | GREEN | **D2** — `O_NONBLOCK`/`ENXIO` |

**Exactly one decision holds each, they do not overlap, and with the whole fix reverted all four are RED
again.** The traversal's bounds are now belt-and-braces on these four axes: each mutant removes ONE of the two
independent mechanisms, and `REVIEW-24STAGE-P5-accept.md` §2's law says what that measures — *a mutant that
removes only PART of a multi-decision fix MEASURES GREEN.* Re-authoring them means removing **both**
mechanisms, as `g-stg-m` had to become `D5+D1+D2`.

**A methodology note that cost me two wrong tables and is worth more than the tables.** My first probe
harness used `git checkout <sha> -- <paths>` to revert the fix and `git checkout -- .` to restore it. **`git
checkout <sha> -- <path>` writes the INDEX as well as the worktree**, so every arm after the first ran with
the fix absent in *both* rows and I got a clean, self-consistent, completely wrong table that disagreed with
`--apply-all`. The disagreement is what caught it. `git reset --hard <sha>` per arm is the fix, and
**disagreeing with a transcript you already have is the cheapest error detector in this loop.**

### And the rot — one, and its cause is exact

```
g-stg-l-the-refused-artefact-is-unlinked-anyway.sh: ROTTED — the mutation no longer applies
```

Its anchor is `[ "$(grep -cxF '			return refusal' "${f}")" != "1" ]` — **exactly one** early return of that
shape in `seal_db.go`. Obligation 12 adds a SECOND (`descriptorRefusal`'s), so the count is 2 and the script
refuses to apply. **That is a count guard on an idiom that now recurs, and it is the reviewer's own §7.1
error from last round recurring at a different line** — *"a count is only evidence if the thing counted occurs
nowhere else."* It failed **loudly and with an accurate cause**, which is the behaviour to want. The runner's
own words: *this is the reviewer's file; the builder reports it and does not repair it.* I have not touched it.

---

## 5. THE SIXTH ESCAPE THE ROW DOES NOT LIST, AND NOTHING GATES IT HERE

`24STAGE-P6` lists four escapes at this layer. **There is a fifth shape and I measured it at HEAD before
building anything:**

```
ShredCorpusFile over a FIFO at <staging>/corpus.db.staging   ->   HAS NOT RETURNED after 8s
```

`G-STG-k` gates exactly this hang — **in the traversal.** `ShredCorpusFile` performs no traversal, so the ONE
IRREVERSIBLE ACT IN THE PRODUCT hangs forever, with no timeout, context or deadline anywhere on the path, over
an entry planted at a **fixed predictable name** by anyone who can write the operator-supplied staging
directory. `/v1/provision/ingest` never answers; `provision_ingest.go:74` runs at the start of **every**
ingest; at boot the same helper is reached before the daemon serves. **It is this row's own sentence on a
seventh axis: a bound in the TRAVERSAL does not travel to the DESTRUCTION.**

It is fixed here because **obligation 12 cannot be DECIDED about an object that never yields a descriptor** —
`O_NONBLOCK` turns the block into `ENXIO` and the refusal names it — and because `descriptorRefusal`'s first
clause is obligation 12's own words ("it is a regular file"). But **no gate in this unit observes it**, which
is precisely the state `24STAGE-P5` §5 says no fix may be left in. It is `H-p6-1` below and it is the
reviewer's.

---

## 6. What I did NOT do, said out loud

- **Obligation 10 (`st_dev`) at this entry point.** §6 says it stays with the traversal because
  `ShredCorpusFile` has no root to compare against. I did not invent a bound the frozen signature cannot
  express.
- **The TOCTOU arm.** §6 chose the deterministic plant deliberately; a gate whose verdict depends on winning
  a race reports flake. Obligations 11 and 12 close the window — the classification and the write are now the
  same descriptor — and I added nothing further.
- **The rotted mutant, and the four that measure GREEN.** `gates/` in its entirety, including
  `mutants/`. Diagnosed above, precisely, and handed back.

---

## HOLES

**`H-p6-1` — the fifo hang at the destruction is FIXED AND UNOBSERVED.** §5. Nothing in `gates/` reaches it at
this entry point: `G-PT-k` has no arm for it, and `G-STG-k`'s arm is in the other unit and now measures GREEN
(§4). So the product currently holds a property that only a builder test pins. Owed: an arm on `G-PT-k` or a
`G-PT-l`, with the 15 s bound `G-STG-k` already uses and a fifo WITH a reader as the second arm — that one
opens successfully, so it separates the `fstat` decision from the open one. **Highest-value item in this
report.**

**`H-p6-2` — the four GREENs need re-authoring as PAIRS, and the shape is now general.** §4's table gives the
decision each one needs to remove alongside the traversal's. Worth stating as a rule rather than four repairs:
**every containment bound this product has is now held in TWO places — the traversal and the destruction — so
every single-site containment mutant in `gates/zeroize-staging` will measure GREEN from here on.** That is not
a weakening; it is what `24STAGE-P6` asked for, and `g-stg-j-every-file-has-too-many-names` (the *inverse*
mutant — every file has too many names, so nothing is ever destroyed) is still **RED**, which is the arm that
keeps the anti-vacuity half honest.

**`H-p6-3` — `overwriteInfeasible`'s free-space read is still PATH-based.** `availableBytes(path)` is
`statfs(2)` on the path, while obligation 12 says every property a bound rests on is decided about the object.
It is a feasibility question rather than a containment bound, and being wrong about it is not a destruction
hazard — it decides only whether to REFUSE — so I did not change gated behaviour for it. `fstatfs` on the
descriptor is strictly more faithful and it is one line. Recorded, not done.

**`H-p6-4` — a dangling symlink at a sidecar name now makes `ShredCorpusFile` non-nil, and I chose that
deliberately.** `ELOOP` does not distinguish dangling from outbound (measured, §3), and telling them apart
requires resolving the link, which is the thing obligation 11 forbids. The traversal calls a dangling link
`prunable` (`classifyLink`) because it has a resolved root to judge against; the destruction has none, so it
refuses. **The consequence is real:** an operator who leaves a stale `corpus.db-wal` symlink in the staging
directory gets a refusal from every ingest until they remove it. That is the fail-closed direction and the
message names the path, but it is a behaviour change no gate observes, and the two units now answer
DIFFERENTLY about the same entry. If the reviewer wants them to agree, the agreement belongs in the contract.

**`H-p6-5` — the non-`unix` platform now refuses EVERY shred, including the mission's own working plaintext.**
`hardLinkCount` returns `(0,false)` there, so `descriptorRefusal` refuses before a byte is written — an
appliance that can never complete a zeroize, which is the shape §7's anti-vacuity control exists to forbid.
`staging_links_other.go` already carried this consequence for the staging traversal (`H-p4-1`); obligation 12
extends it to `Zeroize` and `Scrub`. It costs nothing today (the platform cannot provision a mission at all —
`ramscratch_other.go`), it is stated in that file rather than left silent, and **a platform bound belongs in
the contract rather than in a comment.** Carried forward, not new.

**`H-p6-6` — the two `os.Link` plants in `staging_shred_containment_test.go` still work, and that is worth
knowing rather than assuming.** They drive the TRAVERSAL's refusal, which fires before `shredFile`, so
obligation 12 never sees them. Only the cost test's peek instrument (`staging_shred_cost_test.go:48`) had to
change, and it is now the held descriptor `G-PT-j` uses — the reviewer called both of these in §9 and was
right about one of the two.

---

## 7. On `GATES.md` / `CONTRACT.md`

Nothing in §6 is wrong and I am not asking for an amendment. Two observations for the change log if the
reviewer wants them, neither of which changes an obligation:

1. **§6's escape table has a fifth row** (§5 above): the entry that cannot be opened at all. It is the same
   finding, it is measured, and the contract currently reads as though the four listed escapes are the set.
2. **§6's "What §6's gate does NOT observe" is now short by one line.** It names the FILESYSTEM axis and the
   remaining call sites; it does not name the fifo, which is the one thing at this entry point that hangs
   rather than destroys. `H-p6-1`.
