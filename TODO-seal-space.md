# TODO — gates/seal-space (24SPILL-P39 HIGH, 24SPILL-P40 MED)

Builder memory for the unit `REVIEW-r77` gated and handed over. Gate authored first, four arms, **all four
RED at HEAD** — that is the correct starting state.

`gates/seal-space/CONTRACT.md` is the definition of done. This file is my working memory and counts for
nothing.

---

## PHASE 1 — the gap analysis

Four arms, four independent defects, one interlock between two of them.

| arm | property | what is missing at HEAD |
|---|---|---|
| `G-SPC-a` | §2 P1 ∧ P2 ∧ P5 — a seal that cannot write must not cost the mission | `seal_db.go:1038` `os.WriteFile(s.sealedPath, ct, 0o600)` is `O_TRUNC`: the old ciphertext is released before a byte of the new one lands |
| `G-SPC-b` | §2 P2 at the delivery — the box does not exit 0 without a word | `cmd/scd/main.go:417` `defer func() { _ = sealed.Close() }()` |
| `G-SPC-c` | §2 P3 — present-but-unreadable diagnosed at least as well as absent | `seal_db.go:814` accuses the KEY over a 0-byte store and never consults the commitment beside it |
| `G-SPC-d` | §2 P4 — a mission the appliance accepted is a mission it can seal | `certifySealedImage` needs a SECOND full copy of the mission on a FIXED-SIZE scratch, and nothing asks at the promotion whether that will fit |

### D1 — the shape of the P39 fix, and the two frozen things it has to thread

The publish becomes **temp + fsync + rename in the same directory** (`publishCommitmentPlaintext`'s own
construction, one artefact over; `core/dekblob.Create` uses `os.Link` because it must REFUSE to replace, and
this must ALWAYS replace, so rename is the right primitive here — that argument is already written out at
`seal_commitment.go:154`).

**And the failed publish must not return early**, because CONTRACT §3.3 requires a `Seal` that returned early
to still shred. But two frozen things constrain the rewrite, and both were read before a line was changed:

1. 🚨 `gates/seal-image/mutants/g-img-b-the-seal-refuses-instead-of-completing.sh` greps
   **`return errors.Join(serr, cerr, merr, cmerr, ferr, ierr)`** verbatim (`grep -qF`), so **`perr` may not
   be added to that expression**. Shape used instead: an *earlier* `if perr != nil { return errors.Join(...) }`
   after the shred, with the frozen line left standing as the clean path's return.
2. 🚨 The same mutant asserts `line(ierr := certifySealedImage(pt, s.workPath)) < line(if err := shredDBFiles(s.workPath); err != nil {)`.
   **The certification may not move below the shred.** This is what forecloses the obvious `24SPILL-P40` fix
   — see D3.

### D2 — P3 without widening the absent branch (§3.7)

A new refusal for the **present-and-unreadable** state, built in `seal_db.go` (not moved out of it:
`g-abs-b`'s over-apply self-check greps `cannot decrypt sealed store (wrong or destroyed key)` **in that
file**), which consults `readSealCommitment` and names the commitment, what state the pair is in, and the
route. `absentStoreRefusal` and `missionWasSealedHere` are **untouched** — the absent branch keeps its seam.

### D3 — P40: the fix is a refusal at the promotion, and the better fix is BLOCKED

The peak on the scratch is `work.db` + `-sealcheck` = **2×** the mission (3× when the `P37` recovery limb
fires). Three ways to remove the doubling, and each is refused for a recorded reason:

- **shred the working plaintext before the certification** — ⭐ **ROTS `g-img-b` BY EFFECT.** That mutant's
  red depends on plaintext still being on the scratch when its early return fires; shredding earlier makes
  the mutant GREEN over a defect it was written to catch. (`REVIEW-r73`'s law: a mutant rots by EFFECT as
  well as by anchor.)
- **certify the file in place under a before/after hash** — weakens `24SPILL-P36`, whose whole content is
  that the certified thing is `pt` and not a path.
- **skip the certification when the scratch is tight** — CONTRACT §6.7's forbidden mutant by name.

So P40 is answered where the contract explicitly permits it (§2 P4 ⚠️, §3.10): **the promotion refuses a
corpus this box could not seal**, with a sentence about the box's own sizing, and §6.1/§6.6's numbers get
measured and written down. The ratio is computed against the volume, never against `provisionScratchMB`.

## PHASE 2 — the order of work

1. **[P39-a] the publish is whole or not at all** — `seal_db.go`. Unblocks `G-SPC-a`.
2. **[P39-d] the present-but-unreadable refusal** — `seal_db.go`. Unblocks `G-SPC-c`.
3. **[P40] the promotion refuses what the seal cannot certify** — `sealed_open.go`. Unblocks `G-SPC-d`.
4. **[P39-c] the shutdown verdict and the exit status** — `cmd/scd/main.go`. Unblocks `G-SPC-b`.
5. **regression sweep** — every unit that seals, promotes a corpus, or reads the sealed store, plus
   `--verify-applies` on every unit whose files this touched.

Commit at every green. Nothing is done until the reviewer's mutant pass says so.

## STATE

- [x] PHASE 1 — plan written
- [x] 1 · P39-a publish — `G-SPC-a` GREEN (`92b99d80`)
- [x] 2 · P39-d refusal — `G-SPC-c` GREEN (`b427e2fe`)
- [x] 3 · P40 promotion — `G-SPC-d` GREEN (`1a275f48`)
- [x] 4 · P39-c exit status — `G-SPC-b` GREEN (`13a63bf0`) — whole package **ok 51.1 s, 4/4**
- [x] 5 · regression sweep — 40 gate units re-run green, `go test ./...` clean, 21 units' mutants
      re-verified; **1 forced rot (`g-abs-d`), 2 avoidable rots paid** (`d9df2e35`, `ee216970`)
- [x] all six owed mutants written as probes and EXECUTED — **four cannot be red**, REPORT §4/6.7
- [x] `REPORT-seal-space-builder.md`

## HOLES

Everything the docs and the contract did not answer. Carried into the REPORT.

- **H-spc-1 — CONTRACT §3.2 wants the durable peak stated; the fix makes it 2× and nothing enforces it.**
  A temp-then-rename publish needs `old + new` on the durable volume at one instant. A durable volume more
  than half full of *this mission's own artefact* now fails to seal where it previously succeeded — safely
  (the old artefact survives and the failure is reported), but it is a new refusal. §5's second bullet says
  no arm can see this; measured numbers are in the REPORT.
- **H-spc-2 — `g-img-b` forecloses the P40 fix that would actually remove the doubling.** D3. This is a
  frozen accepted mutant of ANOTHER unit constraining a fix in this one, and the constraint is on the
  ORDERING, not on any property either contract states. Reviewer's call, not mine.
- **H-spc-3 — the promotion check cannot see the record's growth.** A corpus accepted at the promotion can
  still outgrow the scratch later through `Append` — the record rows are written after the promotion and
  nothing re-asks. `G-SPC-d` drives the promotion only. Priced in the REPORT.
- **H-spc-4 — `superd` discards `scd`'s exit status** (`cmd/superd/main.go:510`, `_ = c.Wait()`), so the
  exit-status half of §2 P2 has, today, **no reader in the product**. It reaches launchd and an operator at
  the box; it does not reach the supervisor. CONTRACT §6.4 asks the question and this is the answer.
- **H-spc-5 — `os.Rename` over a symlinked sealed path replaces the LINK, where `os.WriteFile` followed it.**
  Nothing in the tree symlinks `store.db`, and `dekblob.Create` chose `os.Link` partly for this reason. It is
  a behaviour change on a path no arm drives.
- **H-spc-6 — four of the six owed mutants cannot be red by these arms, MEASURED not reasoned.** REPORT
  §4/6.7 has each one, its probe and a proposed arm. The one the contract said mattered most
  (`the-publish-is-atomic-only-for-enospc`) is among them, and so is one owed by `gates/seal-image`.
- **H-spc-7 — `gates/provision` and `gates/operator-runtime` cannot be run under `-tags gate` at all**, so
  no `--verify-applies` covers their arms and `just gates` reports `[setup failed]` for both.
- **H-spc-8 — `gates/antipattern`'s A03 arm is committed-RED and only a memory file says so.** I established
  it was pre-existing by checking out `762590db` and re-running it.
