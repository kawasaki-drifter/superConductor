#!/usr/bin/env sh
# MUTANT for G-STG-n (obligation 10 is asked of EVERY entry, not only of regular files — 24STAGE-P5). The
# builder's defect class 8, filed as hole H-p5-3 against a gate it could not change, and MEASURED GREEN
# against the accepted gate. The gate was amended at acceptance; this mutant is the certification that the
# amendment does something (REVIEW-24STAGE-P5-accept.md §3).
#
# THE DEFECT: the filesystem bound is applied to the entries whose BYTES get overwritten, and to nothing else.
# It is the version of obligation 10 anyone writes who is thinking about the overwrite — the whole finding was
# about a regular file being overwritten on another volume — and it reads as a precise, minimal fix.
#
# WHAT IT COSTS, and there are two distinct losses:
#
#	the PRUNE loop. A symlink on the mounted volume whose target lies inside the staging root is `prunable`
#	to classifyLink, and the prune loop's os.Remove writes to the OTHER FILESYSTEM'S DIRECTORY. Nothing was
#	overwritten, and the operator's entry is gone — on an appliance whose one irreversible act is this one,
#	"there were no bytes to destroy" is not a licence.
#
#	the MOUNT POINT. A directory on another filesystem is no longer refused, so it is no longer
#	filepath.SkipDir'd — the boot sweep, which runs unauthenticated at every boot, DESCENDS INTO a network
#	share or a Time Machine volume mounted anywhere under the operator's staging path and walks all of it.
#
# EFFECT: the symlink on the mounted RAM volume is REMOVED while every other assertion in the gate still
# passes -> G-STG-n RED on the H-p5-3 arm specifically.
set -eu

f="services/knowledge/staging_shred.go"
[ -f "${f}" ] || { echo "mutant g-stg-n-only-regular: ${f} missing" >&2; exit 1; }

if ! perl -0ne 'exit(index($_, "\t\tif p != root {\n\t\t\tif refusal := filesystemRefusal(root, p, info, rootDev); refusal != nil {") >= 0 ? 0 : 1)' "${f}"; then
    echo "mutant g-stg-n-only-regular: the per-entry filesystem check is not where this mutant expects it — it" >&2
    echo "  has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q		if p != root {\E#\t\tif p != root \&\& info.Mode().IsRegular() { // MUTANT g-stg-n-only-regular: the bound covers only the entries whose BYTES are written#' "${f}"

# --- Verify against CODE ------------------------------------------------------------------------------
grep -qF 'MUTANT g-stg-n-only-regular' "${f}" || { echo "mutant g-stg-n-only-regular: marker not present" >&2; exit 1; }
if ! grep -qF 'if p != root && info.Mode().IsRegular() {' "${f}"; then
    echo "mutant g-stg-n-only-regular: the narrowing did not land." >&2
    exit 1
fi

# Over-application, and it is what makes this mutant precise: the check must STILL RUN for regular files, so
# the operator's notes.txt on the other volume is still refused and the gate's FINDING arm still passes. If
# that broke, this would be g-stg-n-as-shipped's mutation under another name.
if ! grep -qF 'if refusal := filesystemRefusal(root, p, info, rootDev); refusal != nil {' "${f}"; then
    echo "mutant g-stg-n-only-regular: over-applied — the filesystem refusal itself was disturbed" >&2
    exit 1
fi
if ! grep -qF 'return filepath.SkipDir' "${f}"; then
    echo "mutant g-stg-n-only-regular: over-applied — the withhold-and-skip was disturbed" >&2
    exit 1
fi
if ! grep -qF 'sc.prunable = append(sc.prunable, e)' "${f}"; then
    echo "mutant g-stg-n-only-regular: over-applied — classifyLink's prune path was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: one line out, one in, nothing else in the file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant g-stg-n-only-regular: the mutation's diff against HEAD is -${removed}/+${added} lines:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-n-only-regular: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-stg-n-only-regular applied: only the entries whose bytes are written are bounded"
