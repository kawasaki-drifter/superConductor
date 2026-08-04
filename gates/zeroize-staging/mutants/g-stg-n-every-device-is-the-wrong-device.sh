#!/usr/bin/env sh
# MUTANT for G-STG-n's ANTI-VACUITY CONTROL (an ordinary single-volume staging dir is still destroyed and
# reported clean — 24STAGE-P5 obligation 10). The builder's defect class 7, and the direction the builder
# warned about before this gate was written.
#
# THE DEFECT: every entry is on the wrong filesystem. The refusal is real and its message is honest — "a
# directory tree is not a filesystem, unmount it" — and no staging directory on the box can ever be swept
# again. It is not a silly mutation: a device comparison done against the CONFIGURED path rather than the
# RESOLVED root produces exactly this on macOS, because /var -> /private/var means a t.TempDir is reached
# through a symlinked ancestor, and that mistake already cost this contract one round. The reviewer measured
# /var/folders, /tmp and the repo working directory as ONE device precisely so that the control below is
# satisfiable and this direction is observable.
#
# WHAT IT COSTS: the worse version of 24STAGE-P1 rather than a cautious one. Every zeroize returns non-nil,
# every boot sweep reports failure over a directory it has not touched, and the mission's plaintext stays
# where it is — with the operator told, correctly, that the appliance would not destroy it.
#
# EFFECT: the ordinary single-volume staging dir is refused and its canaries stay readable -> G-STG-n RED on
# its control subtest.
set -eu

# RE-ANCHORED 2026-08-04 (r61): THE OVER-APPLY SELF-CHECK ROTTED, NOT THE MUTATION. This script's mutation
# — the filesystem bound (24STAGE-P5's fifth axis) — is untouched by 24SPILL-P19/P22/P23 and still applies
# exactly. What stopped it was the guard-the-diff block below, which asserts that the OTHER bounds this
# mutant must not disturb are still in place: it named `containmentRefusal(root, p, info)` (and, in one
# script, the in-walk `sc.plaintext = append(sc.plaintext, entry)`), and 24SPILL-P19's census moved both out
# of the walk. The checks now name them as they now stand — the bound they guard is the same one.
#
#   ⭐ IT IS THE OVER-APPLY SELF-CHECK THAT ROTS, NOT THE MUTATION.


f="services/knowledge/staging_shred.go"
[ -f "${f}" ] || { echo "mutant g-stg-n-every-device: ${f} missing" >&2; exit 1; }

anchor='	if dev != rootDev {'
if [ "$(grep -cxF "${anchor}" "${f}")" != "1" ]; then
    echo "mutant g-stg-n-every-device: the device comparison is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	if dev != rootDev {\E#\tif dev != rootDev || true { // MUTANT g-stg-n-every-device: every entry is on the wrong filesystem#' "${f}"

# --- Verify against CODE ------------------------------------------------------------------------------
grep -qF 'MUTANT g-stg-n-every-device' "${f}" || { echo "mutant g-stg-n-every-device: marker not present" >&2; exit 1; }
if ! grep -qF 'if dev != rootDev || true {' "${f}"; then
    echo "mutant g-stg-n-every-device: the device comparison is unchanged — the mutation did not land." >&2
    exit 1
fi

# Over-application: the refusal must still WITHHOLD the entry (that is what makes this the too-strong
# direction rather than a second copy of g-stg-n-recorded-anyway), and the other two axes are untouched.
if ! grep -qF 'return filepath.SkipDir' "${f}"; then
    echo "mutant g-stg-n-every-device: over-applied — the withhold-and-skip was disturbed" >&2
    exit 1
fi
if ! grep -qF 'if refusal := containmentRefusal(root, e, nameCensus[e.id], censusComplete); refusal != nil {' "${f}"; then
    echo "mutant g-stg-n-every-device: over-applied — the link-count bound (24STAGE-P4) was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: one line out, one in, nothing else in the file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant g-stg-n-every-device: the mutation's diff against HEAD is -${removed}/+${added} lines:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-n-every-device: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-stg-n-every-device applied: no staging directory is on its own filesystem"
