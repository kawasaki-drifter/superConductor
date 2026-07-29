#!/usr/bin/env sh
# MUTANT for G-L23t (the sweep finds an orphan that is attached and UNMOUNTED — 24SWEEP-P2, the ENUMERATION).
#
# THE DEFECT: the sweep enumerates the device layer and then throws away everything that has no mount point.
# One `continue`. It restores 24SWEEP-P2 exactly while leaving the FIX for 24SWEEP-P1 (the release verb, now
# `hdiutil detach -force`) in place — which is the whole reason G-L23t exists as a separate gate from
# G-L23q: swapping the verb passes G-L23q and changes nothing about the enumeration.
#
# It is not a hypothetical shape. It is what "keep the old /Volumes semantics, just get the device node from
# hdiutil now" produces, and it is a ratchet: the sweep's own release verb is what MANUFACTURES the
# attached-but-unmounted state, so every orphan it fails to see this boot is invisible on every future one.
# Measured in the wild across four prover passes: 345 -> 363 -> 372 -> 375 attached ram:// devices, NONE
# mounted, therefore none reachable by any sweep; /dev/disk381 sampled = sc-p38-0f0b5a91, remounted
# UNPRIVILEGED, the mission canary recovered verbatim by `strings`.
#
# EFFECT: the fixture's unmounted orphan is left attached, and its plaintext is recoverable by an
# unprivileged `diskutil mount` -> G-L23t RED.
set -eu

f="services/knowledge/scratch_sweep_darwin.go"
[ -f "${f}" ] || { echo "mutant g-l23t: ${f} missing" >&2; exit 1; }

anchor='	for _, img := range images {'
if ! grep -qxF "${anchor}" "${f}"; then
    echo "mutant g-l23t: the sweep's device loop not found — the mutant has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	for _, img := range images {\E#\tfor _, img := range images {\n\t\tif img.mountPoint == "" { // MUTANT g-l23t: 24SWEEP-P2 restored — only MOUNTED images are visible to the sweep\n\t\t\tcontinue\n\t\t}#' "${f}"

# --- Verification, against CODE and by COUNT ------------------------------------------------------------
grep -qF 'MUTANT g-l23t' "${f}" || { echo "mutant g-l23t: marker not present after mutation" >&2; exit 1; }
if [ "$(grep -cF 'if img.mountPoint == "" {' "${f}")" != "1" ]; then
    echo "mutant g-l23t: the mount-point filter is not in the sweep exactly once — the mutation did not land." >&2
    exit 1
fi
# The RELEASE VERB must be untouched: this mutant is about the ENUMERATION, and a mutation that also
# downgraded the verb would red the gate for 24SWEEP-P1's reason instead of this one.
if [ "$(grep -cF 'exec.Command("hdiutil", "detach", "-force", img.dev)' "${f}")" != "1" ]; then
    echo "mutant g-l23t: over-applied — the release verb (G-L23q's subject) was disturbed." >&2
    exit 1
fi
# ...and so must the OWNERSHIP test, which is G-L23u's subject and a different mutant's.
grep -qF 'if !strings.HasPrefix(name, scratchVolumePrefix) {' "${f}" ||
    { echo "mutant g-l23t: over-applied — the ownership test (G-L23u's subject) was disturbed." >&2; exit 1; }
# The mission's own teardown is a different file and a different gate (G-L23r/G-L23s). Byte-identical to
# HEAD, which is the invariant form of this guard — see g-l23r-detach-downgraded-to-unmount.sh for why the
# content form rots.
if ! git diff --quiet HEAD -- services/knowledge/ramscratch_darwin.go; then
    echo "mutant g-l23t: over-applied — services/knowledge/ramscratch_darwin.go is modified relative to HEAD." >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-l23t: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-l23t applied: the sweep skips every RAM-backed image that is not mounted"
