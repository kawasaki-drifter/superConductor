#!/usr/bin/env sh
# MUTANT for G-L23v's REPORT half (a scratch the sweep DECLINED to release is NAMED).
#
# THE DEFECT: the decline is silent. The device is left alone — correctly — and nothing says so. `continue`.
#
# WHY IT IS A REAL BUG SOMEONE SHIPS: with the release verb doing the observing, a failed detach is the NORMAL
# outcome over a live scratch, and "don't report an expected condition as an error" is a reasonable-sounding
# instinct. It is wrong here for two reasons the file itself gives: a teardown the operator cannot see is not one
# they can rely on (24SWEEP-P1 fix property 3), and this particular report is also the appliance's ONLY
# single-instance signal — "something is using a mission scratch" means another appliance process may be alive
# and serving off it, which docs/00's one-workspace invariant has nowhere else to be observed.
#
# An operator reading a silent sweep cannot tell "left alone because it is in use" from "never looked at", and
# those have opposite remedies. That is the same defect as a shred that reports nil over a survivor
# (24ZERO-P2/24STAGE-P1), one subsystem over, in the direction where the destruction correctly did NOT happen.
#
# EFFECT: the live scratch survives the sweep (correct) and the sweep says nothing about it -> G-L23v RED on the
# "was left attached (correct) and the sweep said NOTHING about it" assertion.
set -eu

f="services/knowledge/scratch_sweep_darwin.go"
[ -f "${f}" ] || { echo "mutant g-l23v: ${f} missing" >&2; exit 1; }

anchor='			errs = append(errs, &sweepError{vol: released(img, name), msg: strings.TrimSpace(string(out)),'
if ! grep -qxF "${anchor}" "${f}"; then
    echo "mutant g-l23v-silent: the sweep's decline report not found — the mutant has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q			errs = append(errs, &sweepError{vol: released(img, name), msg: strings.TrimSpace(string(out)),\E\n\Q				err: derr, inUse: detachRefusedAsBusy(derr)})\E\n#\t\t\t// MUTANT g-l23v-silent: the decline is SILENT — the device is left alone and nothing is reported, so\n\t\t\t// "left alone because it is in use" cannot be told from "never looked at".\n\t\t\t_ = out\n#' "${f}"

# --- Verification: the deleted thing must be GONE, and nothing else may have moved ---------------------
grep -qF 'MUTANT g-l23v-silent' "${f}" || { echo "mutant g-l23v-silent: marker not present after mutation" >&2; exit 1; }
# A DELETION-shaped mutation (H-p3-7): the report must be GONE from the sweep loop, not merely reworded.
if grep -qF 'errs = append(errs, &sweepError{' "${f}"; then
    echo "mutant g-l23v-silent: the decline report SURVIVES — the mutation did not land." >&2
    exit 1
fi
# The release verb must be UNTOUCHED: the device must still be left attached by a gentle detach, or this mutant
# reds G-L23v for 24SWEEP-P3's reason instead of the report's.
#
# RE-DERIVED 2026-08-14 at r131. This guard read `exec.Command("hdiutil", "detach"` — which names the PROGRAM
# EXPRESSION, not the property. `24SWEEP-P4` (`88fe88e8`) pinned the tool (`hdiutilBinary`) without touching the
# release semantics at all, and the guard went to 0 and rotted this mutant against a commit that changed nothing
# it cares about. It is re-derived onto the ARGUMENT LIST — a detach of the device with no `-force` between —
# which is exactly and only what "gentle" means here, and which survives any further re-pinning of the binary.
if [ "$(grep -cF ', "detach", img.dev)' "${f}")" != "1" ]; then
    echo "mutant g-l23v-silent: the sweep's gentle release verb (a detach of the device, unforced) is not" >&2
    echo "  present exactly once — this mutant deletes the REPORT only." >&2
    exit 1
fi
# GUARD THE DIFF: two lines out, three in, nothing else in this file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "2" ] || [ "${added}" != "3" ]; then
    echo "mutant g-l23v-silent: the mutation's diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation removes exactly the two-line errs append and adds a two-line comment plus \`_ = out\`:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if ! git diff --quiet HEAD -- services/knowledge/ramscratch_darwin.go; then
    echo "mutant g-l23v-silent: over-applied — services/knowledge/ramscratch_darwin.go is modified relative to HEAD." >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-l23v-silent: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-l23v-silent applied: a device the sweep declined to release is reported to nobody"
