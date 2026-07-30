#!/usr/bin/env sh
# MUTANT for G-STG-l (an artefact the destruction cannot process is refused AND LEFT WHERE IT IS —
# 24STAGE-P5). The builder's defect class 5, and it is the version a code review passes.
#
# THE DEFECT: the refusal is computed, recorded as a cause — and the unlink runs anyway. One `return` becomes
# an append. Everything that LOOKS like the fix is present: the artefact is measured, the volume is consulted,
# the refusal names the path and says the artefact was NOT destroyed. Then the entry is removed, the Lstat
# oracle downstream sees an absence, and the whole call returns nil.
#
# WHAT IT COSTS: an entry removed WITHOUT its bytes being overwritten is 24STAGE-P2 exactly — the directory
# entry goes, the plaintext stays on the medium, and nothing is left to name it. It is strictly worse than the
# defect this obligation was written for: there, the artefact survived and the operator was told nothing;
# here, the artefact's bytes survive on the disk, the artefact's NAME does not, and the operator is told
# {"zeroized":true}. "Refusing means leaving it exactly where it is and SAYING SO" is the sentence in the
# product that this mutant deletes.
#
# EFFECT: the unprocessable artefact is gone from the directory, ShredStagingDir reports nil, and Gone answers
# TRUE over a staging dir whose plaintext is on the medium -> G-STG-l RED.
set -eu

f="services/knowledge/seal_db.go"
[ -f "${f}" ] || { echo "mutant g-stg-l-unlinked-anyway: ${f} missing" >&2; exit 1; }

anchor='			return refusal'
if [ "$(grep -cxF "${anchor}" "${f}")" != "1" ]; then
    echo "mutant g-stg-l-unlinked-anyway: the refusal's early return is not where this mutant expects it — it" >&2
    echo "  has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q			_ = f.Close()\E\n\Q			return refusal\E#\t\t\t_ = f.Close()\n\t\t\tcauses = append(causes, refusal) // MUTANT g-stg-l-unlinked-anyway: recorded, and unlinked anyway#' "${f}"

# --- Verify against CODE ------------------------------------------------------------------------------
grep -qF 'MUTANT g-stg-l-unlinked-anyway' "${f}" || { echo "mutant g-stg-l-unlinked-anyway: marker not present" >&2; exit 1; }
# The DELETION post-check: there must be no early return left on the refusal branch.
if grep -qxF '			return refusal' "${f}"; then
    echo "mutant g-stg-l-unlinked-anyway: the early return SURVIVES — the mutation did not land." >&2
    exit 1
fi

# Over-application: the refusal must still be COMPUTED and the unlink must still be there, or this stops being
# "the report is perfect and the bytes are gone" and becomes g-stg-l-as-shipped's mutation.
if ! grep -qF 'if refusal := overwriteInfeasible(path, fi); refusal != nil {' "${f}"; then
    echo "mutant g-stg-l-unlinked-anyway: over-applied — the feasibility check itself was disturbed" >&2
    exit 1
fi
if ! grep -qF 'if need := fi.Size() - allocated; need > available {' "${f}"; then
    echo "mutant g-stg-l-unlinked-anyway: over-applied — the refusal's own condition was disturbed" >&2
    exit 1
fi
if ! grep -qF 'if rerr := os.Remove(path); rerr != nil && !errors.Is(rerr, fs.ErrNotExist) {' "${f}"; then
    echo "mutant g-stg-l-unlinked-anyway: over-applied — the unlink was disturbed" >&2
    exit 1
fi
if ! grep -qF 'window := int64(shredWindowBytes)' "${f}"; then
    echo "mutant g-stg-l-unlinked-anyway: over-applied — the bounded window (G-PT-j) was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: one line out, one in, nothing else in the file. (Measured at authoring: the anchored
# `_ = f.Close()` line is re-emitted unchanged, so git reports -1/+1. The first version of this guard asserted
# -2/+2 and the runner correctly refused the mutant.)
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant g-stg-l-unlinked-anyway: the mutation's diff against HEAD is -${removed}/+${added} lines; the" >&2
    echo "  intended mutation replaces the refusal's early return with a recorded cause:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-l-unlinked-anyway: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-stg-l-unlinked-anyway applied: the refused artefact is unlinked without being overwritten"
