#!/usr/bin/env sh
# MUTANT (G-L23r) — 24SWEEP-P1's OWN NAMED MUTANT: "detach downgraded to unmount", applied to the
# mission's OWN teardown.
#
# `newRAMScratch`'s cleanup closure (ramscratch_darwin.go:45) runs `hdiutil detach -force <node>`, which
# releases the DEVICE. This mutant downgrades it to `diskutil unmount force <dir>` — the verb the SWEEP
# three files over already uses, under a comment claiming it "detaches the underlying RAM disk image too".
#
# It is not a hypothetical bug. It is the state `SweepOrphanedScratch` is in at this commit, and the prover
# measured what it costs (pass 36, real hardware): the sweep returned `detached=[…] errs=[]`, the mount
# point was gone, and the device was still attached with the mission's decrypted plaintext on it —
# recoverable by an UNPRIVILEGED `diskutil mount` and by a raw `dd` of the device. 345 such images, ~34 GB
# nominal, were already on the box when the finding was filed, one of them still holding a canary written
# three days earlier.
#
# WHY THIS MUTANT WAS UNWRITABLE BEFORE G-L23r EXISTED, which is the whole lesson of 24SWEEP-P1:
# `os.Stat("/Volumes/…")` was the "gone" oracle in THREE places at once — G-L23g's assertion, the product's
# `SealedStore.ShredHalf().Gone`, and the orphan fixture's own cleanup net. `diskutil unmount` satisfies all
# three. Applied against the frozen exam alone, this mutation is INVISIBLE: G-PT-g still passes, because its
# effect assertion is `os.Stat(scratch)` and the mount point really is gone. One proxy, three observers, no
# mutant between them (docs/06 §0).
#
# G-L23r must go RED.
set -eu

f="services/knowledge/ramscratch_darwin.go"

# Anchored on `.CombinedOutput()`, NOT on the argument list: the SAME `hdiutil detach -force node` call
# appears twelve lines above in the erasevolume failure path (line 40, `.Run()`), and that one is not this
# gate's subject. `#` is the s/// delimiter — Go braces inside a pattern unbalance perl's brace form.
perl -0pi -e 's#\Qexec.Command("hdiutil", "detach", "-force", node).CombinedOutput()\E#exec.Command("diskutil", "unmount", "force", dir).CombinedOutput()#' "${f}"

# --- Verification, POSITIONALLY and by COUNT. -----------------------------------------------------------
#
# The comment block above the closure still says "cleanup DETACHES the volume and RETURNS ITS ERROR" and is
# left there ON PURPOSE: a self-check that read it would report success over a closure that no longer
# detaches (docs/04 #5 — the reviewer's own mutant #5 was fooled exactly that way, by a comment).
if [ "$(grep -cF 'exec.Command("diskutil", "unmount", "force", dir).CombinedOutput()' "${f}")" != "1" ]; then
    echo "g-l23r-detach-downgraded-to-unmount: mutation did not apply — the cleanup closure still detaches." >&2
    exit 1
fi
# The OTHER call site — the erasevolume failure path — must be untouched. A mutation that took both would
# red the gate for a second reason (a ram disk that fails to format would leak too), and a mutant that
# reds for a reason it did not name certifies nothing about the gate.
if [ "$(grep -cF 'exec.Command("hdiutil", "detach", "-force", node)' "${f}")" != "1" ]; then
    echo "g-l23r-detach-downgraded-to-unmount: over-applied — the erasevolume failure path's detach at" >&2
    echo "  ramscratch_darwin.go:40 should still be present exactly once." >&2
    exit 1
fi
# And the closure must still RETURN ITS ERROR (24ZERO-P3 fix property 3). A mutation that also swallowed
# the error would red G-PT-g as well, and this mutant is about the VERB, not about the reporting.
if ! grep -qF 'if derr != nil {' "${f}"; then
    echo "g-l23r-detach-downgraded-to-unmount: over-applied — the closure no longer reports its error." >&2
    exit 1
fi
# The SWEEP is a different site and a different gate (G-L23q / G-L23t). It must be UNTOUCHED.
#
# RE-ANCHORED 2026-07-29 at the 24STAGE-P3/24SWEEP-P2 acceptance, and this guard is a mutant-rot CLASS the
# builder found and named (REPORT-24STAGE-P3-24SWEEP-P2-builder.md §4(b)); it is right and this is the fix.
#
# The old form asserted the sweep still CONTAINED `exec.Command("diskutil", "unmount", "force", vol)` — the
# literal 24SWEEP-P1 defect, which the reviewer had gated (G-L23q) and handed to the builder as live work in
# the same round. So the moment the fix landed, both this mutant and g-l23s reported `over-applied — the
# sweep was disturbed`: a FALSE statement naming the wrong cause, and a mutant that cannot apply certifies
# nothing. An anti-over-application guard anchored on a defect that an OPEN row exists to remove is
# guaranteed to rot the moment its own project succeeds.
#
# The honest anchor is invariance, not content: this mutation edits ramscratch_darwin.go and nothing else,
# so the check is that the sweep's file is byte-identical to HEAD. That stays true across every future fix
# to the sweep, and it is strictly stronger than the line-presence form it replaces.
if ! git diff --quiet HEAD -- services/knowledge/scratch_sweep_darwin.go; then
    echo "g-l23r-detach-downgraded-to-unmount: over-applied — services/knowledge/scratch_sweep_darwin.go" >&2
    echo "  (the sweep: G-L23q's and G-L23t's subject) is modified relative to HEAD. This mutant edits" >&2
    echo "  ramscratch_darwin.go only." >&2
    exit 1
fi
exit 0
