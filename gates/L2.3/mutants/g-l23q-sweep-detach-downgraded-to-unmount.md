# OWED, NOT WRITTEN — `G-L23q`'s runnable mutant waits for the fix

**Reviewer, 2026-07-29. OPEN-FINDINGS `24SWEEP-P1`.**

`G-L23q` (`TestG_L23q_SweepReleasesTheDevice`) is **RED at HEAD**, by design and for the right reason:
`SweepOrphanedScratch` runs `diskutil unmount force` where `hdiutil detach -force` is required.

**A mutant cannot certify it yet, and this file exists so that absence is a recorded decision rather than a
gap someone finds later.** `OPEN-FINDINGS` **`24RUN-P1`** (HIGH, open) is exactly this: *"the mutant runner
never establishes that a gate was GREEN before it mutates, so a gate that is already RED certifies 100% of
its mutants."* Writing one now would produce a green tick that means nothing — the project's own named
failure mode, manufactured on purpose.

**The mutant that is owed, in full, so it can be written mechanically at acceptance:**

- **Mutation.** `services/knowledge/scratch_sweep_darwin.go:29` — restore the defect this gate was authored
  against: `exec.Command("hdiutil", "detach", "-force", …)` back to
  `exec.Command("diskutil", "unmount", "force", vol)`, leaving the comment that claims it *"detaches the
  underlying RAM disk image too"* in place. The comment is load-bearing: it is what made this defect
  survive, and a self-check that reads it reports success over a sweep that no longer detaches
  (`docs/04` #5).
- **Guards.** The mission's own teardown (`ramscratch_darwin.go:45`) must be untouched — that is
  `g-l23r-detach-downgraded-to-unmount`'s subject, and a mutation taking both would red `G-L23q` for a
  reason it did not name.
- **`.gate`.** `TestG_L23q_SweepReleasesTheDevice`.

**MEASURED at authoring** (`1dea648`, this box): the sweep reported
`detached=[/Volumes/sc-orphan-fixture-3e2ead2e] errs=[]`, the mount point was gone, `/dev/disk373` was still
attached, and the gate's own recovery probe returned *"YES — the canary came back verbatim off the
remounted device."*

The two sibling mutants in this directory — `g-l23r-…` and `g-l23s-…` — apply the same downgrade to the
teardown site that is currently CORRECT, and are certified RED. Between them they establish that this
property's observers have teeth; what they cannot do is establish it for the observer that is already
failing.
