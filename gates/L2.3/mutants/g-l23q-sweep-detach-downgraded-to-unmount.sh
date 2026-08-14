#!/usr/bin/env sh
# MUTANT for G-L23q (the sweep releases the DEVICE, not just the mount point — 24SWEEP-P1, THE VERB).
#
# WRITTEN 2026-07-29 at the 24SWEEP-P2 acceptance, discharging the debt recorded in the sibling
# g-l23q-sweep-detach-downgraded-to-unmount.md. That file said the mutant could not be written while the
# gate was RED at HEAD, because an already-RED gate certifies 100% of its mutants (OPEN-FINDINGS 24RUN-P1) —
# a green tick that means nothing. `64264a3` turned the gate green, so the debt is now payable and paid; the
# .md is kept beside this script as the provenance of the decision.
#
# THE DEFECT, verbatim as it shipped: `diskutil unmount force` where `hdiutil detach -force` is required.
# The mount point is not the thing that holds the bytes. Prover pass 36 measured the sweep reporting
# `detached=[/Volumes/sc-orphan-fixture-3e2ead2e] errs=[]` with `/dev/disk373` still attached, still HFS+,
# and an UNPRIVILEGED `diskutil mount` bringing the prior mission's decrypted plaintext straight back. 375
# such devices had accumulated on this box by pass 39.
#
# The comment above the call — "the mount point is not the thing that holds the bytes" — is left in place
# ON PURPOSE. A self-check that read it would report success over a sweep that no longer detaches, which is
# docs/04 #5 and is how the reviewer's own mutant #5 was once fooled.
#
# EFFECT: the mount point goes away, the device stays attached, the canary is recoverable by an unprivileged
# remount, and the sweep reports it released -> G-L23q RED.
#
# RE-AUTHORED 2026-07-30 at the 24SWEEP-P3 acceptance, and the reason is the point. This script's anchor was
# `hdiutil detach -force img.dev` — THE EXACT LINE 24SWEEP-P3 EXISTS TO CHANGE. The fix dropped `-force` (the
# release verb IS the liveness observation) and the anchor stopped matching, so the mutant reported
# `has ROTTED against the source it targets; re-author it` and the pass went 11/14. It failed LOUDLY and
# honestly, which is the design working; the two siblings that anchored on the same line as an
# ANTI-OVER-APPLICATION guard failed with a sentence that named the wrong cause, which is the defect
# (see g-l23t / g-l23u, and REPORT-24STAGE-P4-24SWEEP-P3-builder.md §4 — the builder's diagnosis, correct).
#
# The mutation is UNCHANGED in substance: `diskutil unmount force` over the mount point, which is 24SWEEP-P1
# verbatim. Only the anchor and the deletion post-check move to the verb that is now there.
set -eu

f="services/knowledge/scratch_sweep_darwin.go"
[ -f "${f}" ] || { echo "mutant g-l23q: ${f} missing" >&2; exit 1; }

# RE-ANCHORED 2026-08-14 (r130), and for the third time this script's anchor has moved because the line it
# targets is the line the project keeps improving. 24SWEEP-P4 (`88fe88e8`) PINNED the disk tools —
# `exec.Command("hdiutil", …)` became `exec.Command(hdiutilBinary, …)`, `const hdiutilBinary =
# "/usr/bin/hdiutil"` — so that a decoy tool off the daemon's ambient PATH could not make `hdiutil info`
# enumerate zero orphans and the sweep report a clean box over a live one. The anchor stopped matching and
# this mutant ROTTED (r129 §6), loudly and honestly, exactly as the 2026-07-30 note below describes.
#
# THE MUTATION IS AGAIN UNCHANGED IN SUBSTANCE: `diskutil unmount force` over the mount point, 24SWEEP-P1
# verbatim. The downgraded call is spelled through `diskutilBinary` DELIBERATELY — a mutation that also
# un-pinned the tool would red for a second reason (24SWEEP-P4's substitution hole) and the RED would
# attribute to nothing in particular. Only the two program expressions move.
anchor='		if out, derr := exec.Command(hdiutilBinary, "detach", img.dev).CombinedOutput(); derr != nil { // #nosec G204 -- pinned absolute (hdiutilBinary), device node from hdiutil'"'"'s own output'
if ! grep -qxF "${anchor}" "${f}"; then
    echo "mutant g-l23q: the sweep's release verb not found — the mutant has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q		if out, derr := exec.Command(hdiutilBinary, "detach", img.dev).CombinedOutput(); derr != nil {\E#\t\t// MUTANT g-l23q: 24SWEEP-P1 restored — the MOUNT POINT is released and the device is left attached.\n\t\tif out, derr := exec.Command(diskutilBinary, "unmount", "force", img.mountPoint).CombinedOutput(); derr != nil {#' "${f}"

# --- Verification, against CODE and by COUNT ------------------------------------------------------------
grep -qF 'MUTANT g-l23q' "${f}" || { echo "mutant g-l23q: marker not present after mutation" >&2; exit 1; }
if [ "$(grep -cF 'exec.Command(diskutilBinary, "unmount", "force", img.mountPoint)' "${f}")" != "1" ]; then
    echo "mutant g-l23q: the downgraded verb is not in the sweep exactly once — the mutation did not land." >&2
    exit 1
fi
# A DELETION-shaped half (H-p3-7): the detach must be GONE from the sweep, not merely joined by an unmount.
if grep -qF 'exec.Command(hdiutilBinary, "detach", img.dev)' "${f}"; then
    echo "mutant g-l23q: the sweep still detaches the device — the mutation did not land." >&2
    exit 1
fi
# --- The anti-over-application guard, and it GUARDS THE DIFF rather than any other gate's line -----------
#
# The old form here was `grep -qF '<G-L23t's line>'` and `grep -qF '<G-L23u's line>'`: a guard that PINS
# two neighbouring lines of the product, so a legitimate fix to either one makes this mutant fail with
# "over-applied" — an accusation against the fix. The rot-proof form asserts the SHAPE OF THE MUTATION
# instead: the diff against HEAD must be exactly the one hunk this script intends. It is anchored on HEAD,
# so it moves with the product; it is strictly stronger than line presence (it also catches a mutation that
# ADDS something unintended); and it names no defect, so no future row can delete what it depends on.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "2" ]; then
    echo "mutant g-l23q: the mutation's diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation replaces exactly ONE line (the release verb) with TWO (a marker comment and the" >&2
    echo "  downgraded verb). Either it under-applied or it disturbed something else in ${f}:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
# The mission's OWN teardown (ramscratch_darwin.go:45) is g-l23r/g-l23s's subject. Byte-identical to HEAD.
if ! git diff --quiet HEAD -- services/knowledge/ramscratch_darwin.go; then
    echo "mutant g-l23q: over-applied — services/knowledge/ramscratch_darwin.go is modified relative to HEAD." >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-l23q: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-l23q applied: the sweep releases the MOUNT POINT and leaves the device attached"
