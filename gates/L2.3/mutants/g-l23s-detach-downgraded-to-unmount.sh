#!/usr/bin/env sh
# MUTANT (G-L23s) — THE SAME MUTATION as `g-l23r-detach-downgraded-to-unmount`, DELIBERATELY POINTED AT A
# DIFFERENT OBSERVER, and the duplication is the point rather than an oversight.
#
# 24SWEEP-P1 happened because ONE proxy had THREE observers and no mutant between them. The remedy is not
# a single well-placed assertion — it is deliberate over-observation with each observer separately
# certified. G-L23r follows a NAMED DEVICE through one teardown; G-L23s counts the whole box's `ram://`
# images either side of a cycle and can see a leak G-L23r's device-by-device view would miss (a teardown
# that releases the device it was given while stranding one it made). If a future edit makes one of them
# vacuous, this pair is what says so: they must BOTH red under this mutation, and if only one does, the
# other has stopped observing.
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
# G-L23s must go RED.
set -eu

f="services/knowledge/ramscratch_darwin.go"

# Anchored on `.CombinedOutput()`, NOT on the argument list: the SAME `hdiutil detach -force node` call
# appears a few lines above in the erasevolume failure path (`.Run()`), and that one is not this gate's
# subject. `#` is the s/// delimiter — Go braces inside a pattern unbalance perl's brace form.
#
# RE-ANCHORED 2026-08-14 (r130) — the same movement, the same reason, as its pair; the full diagnosis is in
# g-l23r-detach-downgraded-to-unmount.sh. In one line: 24SWEEP-P4 (`88fe88e8`) pinned the disk tools to
# their SIP-protected absolute paths, `exec.Command("hdiutil", …)` became `exec.Command(hdiutilBinary, …)`,
# the anchor stopped matching and this mutant ROTTED (r129 §6). Substance unchanged — the release verb is
# downgraded to `diskutil unmount force`, 24SWEEP-P1 verbatim — and the downgraded call goes through
# `diskutilBinary` so the mutation is about the VERB and not also about the pinning.
#
# AND A PRE-COUNT, WHICH THIS SCRIPT DID NOT HAVE: every check below reads the MUTATED spelling, so a
# departed anchor could surface only as "the tree did not change", never as a refusal naming its cause.
before='exec.Command(hdiutilBinary, "detach", "-force", node).CombinedOutput()'
n="$(grep -cF "${before}" "${f}" || true)"
if [ "${n}" != "1" ]; then
    echo "g-l23s-detach-downgraded-to-unmount: newRAMScratch's cleanup closure does not release the device" >&2
    echo "  with exec.Command(hdiutilBinary, \"detach\", \"-force\", node).CombinedOutput() exactly once" >&2
    echo "  (found ${n}) — this mutant has ROTTED against the source it targets; re-author it against" >&2
    echo "  whatever call now releases the device there." >&2
    exit 1
fi

perl -0pi -e 's#\Qexec.Command(hdiutilBinary, "detach", "-force", node).CombinedOutput()\E#exec.Command(diskutilBinary, "unmount", "force", dir).CombinedOutput()#' "${f}"

# --- Verification, POSITIONALLY and by COUNT. -----------------------------------------------------------
#
# The comment block above the closure still says "cleanup DETACHES the volume and RETURNS ITS ERROR" and is
# left there ON PURPOSE: a self-check that read it would report success over a closure that no longer
# detaches (docs/04 #5 — the reviewer's own mutant #5 was fooled exactly that way, by a comment).
if [ "$(grep -cF 'exec.Command(diskutilBinary, "unmount", "force", dir).CombinedOutput()' "${f}")" != "1" ]; then
    echo "g-l23s-detach-downgraded-to-unmount: mutation did not apply — the cleanup closure still detaches." >&2
    exit 1
fi
# The OTHER call site — the erasevolume failure path — must be untouched. A mutation that took both would
# red the gate for a second reason (a ram disk that fails to format would leak too), and a mutant that
# reds for a reason it did not name certifies nothing about the gate.
if [ "$(grep -cF 'exec.Command(hdiutilBinary, "detach", "-force", node)' "${f}")" != "1" ]; then
    echo "g-l23s-detach-downgraded-to-unmount: over-applied — the erasevolume failure path's detach at" >&2
    echo "  ramscratch_darwin.go:40 should still be present exactly once." >&2
    exit 1
fi
# And the closure must still RETURN ITS ERROR (24ZERO-P3 fix property 3). A mutation that also swallowed
# the error would red G-PT-g as well, and this mutant is about the VERB, not about the reporting.
if ! grep -qF 'if derr != nil {' "${f}"; then
    echo "g-l23s-detach-downgraded-to-unmount: over-applied — the closure no longer reports its error." >&2
    exit 1
fi
# The SWEEP is a different site and a different gate (G-L23q / G-L23t). It must be UNTOUCHED.
#
# RE-ANCHORED 2026-07-29 — see the same guard in g-l23r-detach-downgraded-to-unmount.sh for the full
# diagnosis. In one line: the old guard asserted the sweep still contained the `diskutil unmount force`
# defect that G-L23q exists to remove, so fixing the live row made BOTH mutants report a false
# "over-applied". An anti-over-application guard must be anchored on something INVARIANT — here, that the
# sweep's file is byte-identical to HEAD, because this mutation edits ramscratch_darwin.go and nothing else.
if ! git diff --quiet HEAD -- services/knowledge/scratch_sweep_darwin.go; then
    echo "g-l23s-detach-downgraded-to-unmount: over-applied — services/knowledge/scratch_sweep_darwin.go" >&2
    echo "  (the sweep: G-L23q's and G-L23t's subject) is modified relative to HEAD. This mutant edits" >&2
    echo "  ramscratch_darwin.go only." >&2
    exit 1
fi
exit 0
