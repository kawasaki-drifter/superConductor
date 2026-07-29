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
set -eu

f="services/knowledge/scratch_sweep_darwin.go"
[ -f "${f}" ] || { echo "mutant g-l23q: ${f} missing" >&2; exit 1; }

anchor='		if out, derr := exec.Command("hdiutil", "detach", "-force", img.dev).CombinedOutput(); derr != nil { // #nosec G204 -- device node from hdiutil'"'"'s own output'
if ! grep -qxF "${anchor}" "${f}"; then
    echo "mutant g-l23q: the sweep's release verb not found — the mutant has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q		if out, derr := exec.Command("hdiutil", "detach", "-force", img.dev).CombinedOutput(); derr != nil {\E#\t\t// MUTANT g-l23q: 24SWEEP-P1 restored — the MOUNT POINT is released and the device is left attached.\n\t\tif out, derr := exec.Command("diskutil", "unmount", "force", img.mountPoint).CombinedOutput(); derr != nil {#' "${f}"

# --- Verification, against CODE and by COUNT ------------------------------------------------------------
grep -qF 'MUTANT g-l23q' "${f}" || { echo "mutant g-l23q: marker not present after mutation" >&2; exit 1; }
if [ "$(grep -cF 'exec.Command("diskutil", "unmount", "force", img.mountPoint)' "${f}")" != "1" ]; then
    echo "mutant g-l23q: the downgraded verb is not in the sweep exactly once — the mutation did not land." >&2
    exit 1
fi
# A DELETION-shaped half (H-p3-7): the detach must be GONE from the sweep, not merely joined by an unmount.
if grep -qF 'exec.Command("hdiutil", "detach", "-force", img.dev)' "${f}"; then
    echo "mutant g-l23q: the sweep still detaches the device — the mutation did not land." >&2
    exit 1
fi
# The ENUMERATION is G-L23t's subject and the OWNERSHIP test is G-L23u's. Both untouched, or this mutant
# reds G-L23q for a reason it did not name.
grep -qF 'images, err := ramBackedDevices()' "${f}" ||
    { echo "mutant g-l23q: over-applied — the device-layer enumeration (G-L23t's subject) was disturbed." >&2; exit 1; }
grep -qF 'if !strings.HasPrefix(name, scratchVolumePrefix) {' "${f}" ||
    { echo "mutant g-l23q: over-applied — the ownership test (G-L23u's subject) was disturbed." >&2; exit 1; }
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
