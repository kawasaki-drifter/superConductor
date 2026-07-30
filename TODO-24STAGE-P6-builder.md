# TODO — `24STAGE-P6` (the bound belongs to the DESTRUCTION), builder

**Unit:** `gates/zeroize-plaintext`. **Gate:** `G-PT-k` (`g_pt_no_follow_test.go`), reviewer-authored RED at
`c3c72b3`. **Obligations:** 11 and 12, `gates/zeroize-plaintext/CONTRACT.md` §6. Handed over by
`REVIEW-24STAGE-P5-accept.md` §9.

## 0. Measured at HEAD before a character of product code changed

```
$ go test -tags gate -count=1 -run TestGPTk ./gates/zeroize-plaintext/
--- FAIL  a_symlink_at_the_artefacts_own_name_is_not_followed            operator file OVERWRITTEN, verdict <nil>
--- FAIL  a_symlink_at_a_sidecar_name_...                                operator file OVERWRITTEN, verdict <nil>
--- FAIL  a_second_name_for_the_bytes_is_refused_by_the_destruction_itself
                                                                         OVERWRITTEN, verdict <nil>, entry REMOVED
     ok   an_ordinary_in_bound_corpus_and_every_sidecar_...              (anti-vacuity control PASSES)
```

Right-reason RED, three arms, control green. 0.04 s, as the reviewer said.

**Kernel behaviour measured on this box (throwaway probe, `/tmp/nfprobe`), because the fix's mechanism must
not be reasoned:**

| entry | `O_WRONLY\|O_NOFOLLOW\|O_NONBLOCK` |
|---|---|
| regular file | opens; `fstat` gives `regular=true`, `nlink` |
| symlink (target exists) | **`ELOOP`** |
| symlink (dangling) | **`ELOOP`** — no ENOENT, so a dangling link is not mistaken for an absence |
| hard link, `Nlink=2` | **opens**; `fstat` gives `nlink=2` — obligation 11 cannot see this, which is why 12 exists |
| fifo, no reader | **`ENXIO`** (instead of blocking forever) |
| absent | `ENOENT` |
| regular file, `WriteAt` + `Sync` under `O_NONBLOCK` | `n=5`, `<nil>`, `<nil>` — no effect on regular-file I/O |

**AND A SIXTH ESCAPE OF THIS ROW'S OWN SHAPE, WHICH THE ROW DOES NOT LIST (measured, builder probe):**

```
ShredCorpusFile over a FIFO at <staging>/corpus.db.staging  ->  HAS NOT RETURNED after 8s
```

`G-STG-k` gates exactly this hang — *in the traversal*. `ShredCorpusFile` performs no traversal, so the ONE
IRREVERSIBLE ACT hangs forever at `provision_ingest.go:74` over an entry anyone who can write the staging dir
can plant at a fixed name. It is `24STAGE-P6`'s own sentence ("a bound in the TRAVERSAL does not travel to the
DESTRUCTION") on a seventh axis. See item 3 and `## HOLES` `H-p6-1`.

## 0b. DONE at `a61d5b2` — see `REPORT-24STAGE-P6-builder.md`

D1–D5 all landed. `G-PT-k` GREEN; `just gates` **50 ok / 1 FAIL** (A03=14 only); `--apply-all` 16/16 +
12/12 RED for `zeroize-plaintext`/`zeroize-shred`; `zeroize-staging` **19 RED / 4 GREEN / 1 rot**, all five
changes caused by this fix and each one MEASURED to the decision that holds it (report §4). `H-p6-1`, `-2`,
`-4` and `-5` are the ones the reviewer needs; the rest are recorded.

## 1. The work, in order

1. **[D1] `openNoFollow` / `openNonBlock` platform seam** in `staging_links_{unix,other}.go` (the file pair
   that already owns `hardLinkCount`/`deviceOf`/`allocatedBytes` — no new build-tag split). `seal_db.go`
   carries no build tag and `syscall.O_NOFOLLOW` does not exist on every platform Go builds for, so the flag
   and the errno predicates cannot live in `seal_db.go`. Blocks D2 and D3.
2. **[D2] Obligation 11 — the destruction never OPENS a name that is a link.** `shredFile`'s
   `os.OpenFile(path, os.O_WRONLY, 0)` gains the flags; an `ELOOP` failure becomes a refusal that NAMES the
   path and **returns before `os.Remove`**. The return-before-unlink is the whole of it: today the open fails,
   the cause is recorded, `os.Remove` unlinks THE LINK, `os.Lstat` reads `ErrNotExist` — and `shredFile`
   returns **`nil`**. That is `24STAGE-P3`'s measured defect verbatim, one call site over.
3. **[D3] Obligation 12 — the bound is decided about the OBJECT.** `fstat` the descriptor
   (`f.Stat()` is already there and already fed to `overwriteInfeasible`): it must be a REGULAR file and have
   exactly ONE name. Refusal returns before the unlink, for the reason `gates/zeroize-staging` §7 records —
   unlinking the extra name without overwriting leaves the bytes readable at a name the product cannot tell
   apart from the mission's own corpus. Three arms: not regular · `nlink > 1` · a count that could not be
   READ (`"I could not establish it" is never "it is gone"`, and it is the same sentence
   `containmentRefusal` already uses).
   - Also `statErr != nil` becomes a refusal-before-unlink rather than a recorded cause: if the descriptor
     cannot be `fstat`ed, obligation 12's bound cannot be DECIDED, and unlinking anyway is the same defect.
   - `ENXIO` (the fifo/device that cannot be opened for writing at all) is the same refusal: the bound cannot
     be decided about an object that never yields a descriptor. `O_NONBLOCK` is what makes that a refusal
     instead of a hang — item 0's sixth escape.
4. **[D4] The two of my own tests the reviewer named** (`REVIEW` §9): `staging_shred_cost_test.go:48` peeks at
   the overwrite through `os.Link`, which obligation 12 turns into a refusal. Replace with the HELD
   DESCRIPTOR instrument `G-PT-j` now uses. `staging_shred_containment_test.go:47,104` plant hard links to
   drive the TRAVERSAL's refusal, which fires before `shredFile` — check, do not assume.
5. **[D5] Re-run every gate that touches this function** — `zeroize-plaintext`, `zeroize-staging`,
   `zeroize-shred`, `L2.3`, `provision-*`, `record-survives-reopen` — plus `--apply-all` on all three zeroize
   units and `--verify-applies` tree-wide. A change to `shredFile` is a change under FOUR contracts.

## 2. What blocks what

D1 → D2, D3. D3 → D4 (the tests only break once the refusal exists). D2+D3 → D5.
Nothing blocks the gate: `G-PT-k` compiles and runs at HEAD.

## 3. Not in scope, deliberately

- **Obligation 10 (`st_dev`) at this entry point.** §6 says out loud it stays with the traversal because
  `ShredCorpusFile` has no root to compare against. Do not invent a bound the frozen signature cannot express.
- **The TOCTOU race arm.** §6: deliberately not the fixture; the deterministic plant is the same defect at the
  same line, and the two obligations close the window.
- **`gates/`, in its entirety.**

## HOLES

- **`H-p6-1` — the fifo hang travels to the destruction, and NOTHING gates it here.** Measured above:
  `ShredCorpusFile` over a fifo never returns. `G-PT-k` has no arm for it and `24STAGE-P6`'s row does not list
  it. The fix (D3, via `O_NONBLOCK` + the not-regular refusal) is implemented because obligation 12 cannot be
  DECIDED about an object that never yields a descriptor — but it is implemented **unobserved by any gate in
  this unit**, which is precisely the state `24STAGE-P5` §5 says no fix should be left in. Owed: an arm on
  `G-PT-k`, or a `G-PT-l`, with the 15 s bound `G-STG-k` already uses. **Reviewer's, not mine.**
- **`H-p6-2` — D3 may make a certified mutant of the OTHER unit measure GREEN, and I will hand back the
  measurement rather than the reasoning.** `g-stg-k-the-fifo-is-opened-like-a-file` mutates the traversal so a
  fifo reaches `shredFile`, and its RED depends on `shredFile` HANGING. Once `shredFile` refuses a fifo, the
  composition contains that defect — the `D5+D1+D2` shape of `REVIEW-24STAGE-P5-accept.md` §2 exactly. To be
  MEASURED with `--apply-all`, never predicted, and reported either way.
- **`H-p6-3` — `overwriteInfeasible`'s free-space read is still PATH-based** (`availableBytes(path)` →
  `statfs(2)` on the path), while obligation 12 says every property a bound rests on is decided about the
  object. It is a feasibility question rather than a containment bound and being wrong about it is not a
  destruction hazard (it decides only whether to refuse), so I am NOT changing gated behaviour for it — but
  `fstatfs` on the descriptor is strictly more faithful and it is one line. Recorded, not done.
