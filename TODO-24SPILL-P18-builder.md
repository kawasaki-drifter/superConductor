# TODO — 24SPILL-P18 (builder)

**Gated by:** `REVIEW-r59-accept-trackb-seal-s2-gate-24SPILL-P18-repair-the-rot.md` §2 / §8.
**The gate:** `gates/rest-plaintext` `G-REST-d` (CONTRACT amendment 1, §7). RED at HEAD — reproduced here
before any edit, not read off the row:

```
$ go test -tags gate -count=1 -run TestGRestD ./gates/rest-plaintext/
G-REST-d: a REAL Seatbelt run completed "ok"; …/compute/run-1/l12run-2833855455/job.py
G-REST-d: compute working plaintext — Destroy() err=<nil> · Gone()=true (err=<nil>)
G-REST-d CONTROL OK: …/run-1/scratch/result.txt was OVERWRITTEN in place
G-REST-d FAILED: THE MODEL-GENERATED CODE'S BYTES SURVIVED THE APPLIANCE'S OWN DESTRUCTION.
FAIL  superconductor/gates/rest-plaintext  1.983s
```

---

## The property to satisfy (contract §7, gate failure text — stated without an implementation)

> *the last writer to touch mission-derived bytes must be a destroyer that OVERWRITES them. No best-effort
> unlink may run inside a region whose destruction another component has taken responsibility for — an
> unlink there is not a tidy-up, it is a DISARMING action.*

## The seam, as measured

- `services/sandbox/sandbox.go:219` — `defer os.RemoveAll(work)`, fires when `Run` returns.
- `cmd/scd/compute.go:154` — `defer cleanup()`, fires when the HANDLER returns → `ShredStagingDir(runRoot)`.
- `Run` returns first. So `ShredStagingDir` walks a tree `l12run-*` has already left. Both lines correct;
  the ORDER is the defect. Confirmed by the gate above: `Gone()=true` and the bytes readable through an fd.

## Decision — which of the two shapes, and why (the part worth arguing)

Two fixes make the gate green. They are not equivalent.

**(A) — CHOSEN. The jail does not remove a work dir it created inside a CALLER-SUPPLIED base.**
`workBase != ""` is not an inference: `WithWorkBase`'s own doc says the base exists *"to bring the generated
code inside the caller's destroyable tree"*. Supplying a base **is** the act of taking responsibility for
the region's destruction, so the condition and the property's second clause are the same sentence. The
caller's `ShredStagingDir` then reaches `l12run-*/job.py` at a path and overwrites it — the appliance keeps
ONE destroyer with ONE idea of "gone", which is `ComputeHalf`'s own argument for reusing `ShredStagingDir`.
Unrebased (`workBase == ""`, process temp dir, no other component coming) the removal STAYS: there the jail
is the only party and removing nothing would leave generated code in `$TMPDIR` forever, which is worse and
is the CENSUS-TRACKB-SEAL-S1 §4 defect resurrected.

**(B) — REJECTED. The jail overwrites its own work dir before unlinking.** It greens the same gate and
covers the unrebased path too, but it puts a SECOND destroyer on the same bytes — precisely what
`WithWorkBase`'s doc argues against and what `ComputeHalf` avoids by reusing `ShredStagingDir`. Worse, that
second destroyer would not carry the pin/`O_NOFOLLOW`/identity discipline `shredFile` grew over nine
rotations (24STAGE-P3/-P7/-P8/-P9): a naive `crypto/rand` overwrite in `services/sandbox` is a weaker
destruction wearing the same word, and the difference is invisible to every existence-based arm. It would
also mean `services/sandbox` — a package with ZERO superconductor imports today (`go list -deps`) —
depending on `services/knowledge`, inverting jail-under-store.

**The cost of (A), stated up front, not discovered later.** Between `Run` returning and `cleanup()` running,
`job.py` is at a path instead of unlinked. That window is *strictly better* than today: today the bytes are
unlinked-and-recoverable and reachable by NOTHING; after the fix they are at a path reachable by the per-run
shred, the boot sweep AND the zeroize half. If the process is SIGKILLed inside the window the file survives
at a named path — which is the condition all three mechanisms exist for, and it is the trade
`CENSUS-TRACKB-SEAL-S1` §4 already made when it moved the work dir into the swept tree.

---

## Items, in order

1. **[done-when: gate red for the right reason]** Reproduce `G-REST-d` RED at HEAD. ✅ above.
2. **[blocks 3]** `services/sandbox/sandbox.go` — make the work-dir teardown conditional on `r.workBase`,
   and rewrite the `:215-218` justification, which is the sentence `24SPILL-P18` falsified. The comment
   currently reads *"the guarantee is cmd/scd's per-run shred … Overwriting here as well would put a second
   destroyer …"* — the second half stays true, the first half was true only for a tree this line had already
   emptied.
3. **[blocks 4]** `cmd/scd/compute.go` `runDirs`' cleanup comment — it claims the shred *"covers the
   sandbox's own l12run-* work dir"*. That claim becomes TRUE with item 2 and is false without it; record
   which line makes it true so the next mover sees the coupling.
4. **[after 2]** `cmd/scd/compute_plaintext_test.go:173` (MY test, not a gate) asserts `job.py` is gone
   *after the run*. That assertion is the fix's own defect written down: the honest property is that it is
   gone after `cleanup()`, and that its BYTES are gone, not its name. Re-derive it — measured, not moved.
5. **[after 2]** Run `G-REST-d`, then all four arms of `gates/rest-plaintext`, then the units that drive the
   same seam: `gates/compute` (gate half), `gates/zeroize-staging`, `gates/zeroize-plaintext`, `gates/L1.2`
   (livegate — the unrebased path, the one arm that must be unaffected).
6. **[after 5]** Prove the fix BITES: re-apply the seam by hand (restore the unconditional
   `defer os.RemoveAll(work)`) and watch `G-REST-d` go RED again. A green I have not seen go red is a green
   I have not tested. **Restore the product before committing.**
7. Scoped regression: `cmd/scd` unit tests, `services/sandbox` unit tests, `go vet`, `gofmt -e` on touched
   files only (40 tracked files are NOT gofmt-clean at HEAD, pre-existing — do not sweep).
8. `REPORT-24SPILL-P18-builder.md` with `## HOLES`.

## HOLES

- **H-P18-1 — the owed mutant is named for a defect this fix does not create.** CONTRACT §6 names
  `G-REST-d`'s owed mutant as `ComputeHalf.Destroy` → bare `os.RemoveAll`. That mutation reds `G-REST-d`
  through the CONTROL arm (`bytes survive + path GONE` → product failure), which is correct and which I
  measured the reviewer already measured. But it does NOT exercise the line this fix changes: the seam
  defect (`sandbox`'s own unlink) is reachable only by mutating `services/sandbox`. **Recorded as an
  argument for a SECOND owed mutant, not as a request to change §6** — the reviewer's pen, the reviewer's
  call. Filed with the argument in the report.
- **H-P18-2 — `24REST-P1`'s reach is five halves and this fix touches one.** CONTRACT §7's own closing
  paragraph says `ShredHalf` and `StagingHalf` are still graded on existence alone. Nothing in
  `24SPILL-P18` changes that and I have not extended the instrument (it is `gates/`, not mine).
- **H-P18-3 — the unrebased path still ends in an unlink.** `workBase == ""` is not a production path (the
  handler refuses rather than falling back — `compute.go:167`), but the property's first clause is
  unconditional and this fix satisfies it only where a caller-owned tree exists. Stated, not hidden.
