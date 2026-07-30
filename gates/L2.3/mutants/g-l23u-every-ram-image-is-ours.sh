#!/usr/bin/env sh
# MUTANT for G-L23u (the sweep does not detach a RAM device that is not the product's — the ANTI-VACUITY
# half of 24SWEEP-P2, and the too-strong direction).
#
# THE DEFECT: the ownership test is deleted. Every RAM-backed image on the box is treated as a mission
# scratch, so the sweep detaches all of them at every boot — including the operator's own RAM disk, whatever
# is on it, on a box they installed to protect ONE mission (docs/00 §1 makes the box theirs, not the
# product's).
#
# IT IS THE CHEAPEST WAY TO PASS G-L23t, which is precisely why G-L23u was authored in the same file: an
# enumeration of "every ram:// image" finds every orphan there is and reads as thorough. This project has now
# measured the too-strong direction twice in one round (24STAGE-P3's second effect overwrote 83 bytes of the
# operator's notes) and both times the gate that saw it was the anti-vacuity half, not the finding's own gate.
#
# A DELETION MUTANT, so it carries the post-check H-p3-7 asks for (the builder's, and it is right): a
# deletion that did not happen looks exactly like one that did, which is how g-reopen-d rotted SILENTLY for
# a whole round. The `if` must be GONE, by count, and the marker must be present.
#
# EFFECT: the foreign RAM device the gate attaches (volume name `opr-l23u-…`, formatted HFS+, mounted) is
# detached by SweepOrphanedScratch -> G-L23u RED.
set -eu

f="services/knowledge/scratch_sweep_darwin.go"
[ -f "${f}" ] || { echo "mutant g-l23u: ${f} missing" >&2; exit 1; }

anchor='		if !strings.HasPrefix(name, scratchVolumePrefix) {'
if ! grep -qxF "${anchor}" "${f}"; then
    echo "mutant g-l23u: the sweep's ownership test not found — the mutant has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q		if !strings.HasPrefix(name, scratchVolumePrefix) {\E\n\Q			continue // not a mission scratch. Not ours, not touched.\E\n\Q		}\E#\t\t// MUTANT g-l23u: the ownership test is DELETED — every RAM-backed image on the box is treated as\n\t\t// the product'"'"'s own, which passes G-L23t by destroying things the sweep was never given.#' "${f}"

# --- Verification: the deleted thing must be GONE, and nothing else may have moved --------------------
grep -qF 'MUTANT g-l23u' "${f}" || { echo "mutant g-l23u: marker not present after mutation" >&2; exit 1; }
if grep -qF 'strings.HasPrefix(name, scratchVolumePrefix)' "${f}"; then
    echo "mutant g-l23u: the ownership test SURVIVES — the mutation did not land (a deletion that did not" >&2
    echo "  happen looks exactly like one that did; that is why this check exists)." >&2
    exit 1
fi
# Exactly TWO `continue`s must survive — the unreadable-volume-name skip and the stuck-detach skip — and
# the deleted one is the ownership test's. A count, so a mutation that took the wrong branch is caught.
if [ "$(grep -cF 'continue' "${f}")" != "2" ]; then
    echo "mutant g-l23u: expected exactly two surviving 'continue's (unreadable volume name, stuck detach), found" >&2
    grep -nF 'continue' "${f}" >&2
    exit 1
fi
# The device whose volume name cannot be READ must still be left alone: that is the OTHER half of bounding,
# and removing it too would make this a second defect. (Kept as CONTENT, deliberately: this line is part of
# what THIS mutant must leave standing to be the single-defect mutation it claims to be, and it is the
# refusal's own text, not another gate's subject.)
grep -qF 'so it was left attached' "${f}" ||
    { echo "mutant g-l23u: over-applied — the unreadable-name refusal is gone; this mutant deletes the NAME TEST only." >&2; exit 1; }
# The ENUMERATION and the RELEASE VERB are other gates' subjects (G-L23t, G-L23q) and must be untouched —
# GUARDED AS A DIFF, NOT AS CONTENT (re-authored 2026-07-30). The old form was
# `grep -cF 'exec.Command("hdiutil", "detach", "-force", img.dev)' != 1`, which pinned the exact line
# 24SWEEP-P3 exists to change: when the fix dropped `-force`, this mutant failed with "over-applied — the
# release verb was disturbed", a false statement naming the wrong cause. Nothing over-applied; HEAD moved.
# The rot-proof form asserts the SHAPE of this script's own mutation against HEAD — three lines removed (the
# `if`, its `continue`, its `}`) and two added (the marker comment) — which is stronger than line presence
# and names no line a future row could legitimately delete.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "3" ] || [ "${added}" != "2" ]; then
    echo "mutant g-l23u: the mutation's diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation REMOVES exactly three (the ownership test, its continue, its brace) and ADDS two (the" >&2
    echo "  marker comment). Either it under-applied or it disturbed something else in ${f}:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if ! git diff --quiet HEAD -- services/knowledge/ramscratch_darwin.go; then
    echo "mutant g-l23u: over-applied — services/knowledge/ramscratch_darwin.go is modified relative to HEAD." >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-l23u: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-l23u applied: the sweep treats every RAM-backed image on the box as a mission scratch"
