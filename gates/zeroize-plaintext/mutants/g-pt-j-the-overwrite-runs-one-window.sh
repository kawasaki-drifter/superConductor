#!/usr/bin/env sh
# MUTANT for G-PT-j (the bounded overwrite is still an overwrite, EVERYWHERE — 24STAGE-P5 / builder hole
# H-p5-2), and this is the defect class the builder measured GREEN against the accepted gate and filed
# against a file it could not change. The gate was amended at acceptance; this mutant is the certification
# that the amendment does something (REVIEW-24STAGE-P5-accept.md §3).
#
# THE DEFECT: the loop streams its FIRST window and stops. `break` at the bottom of the range, or an `off`
# that never advances, or a `for` written as an `if` — the shape a bounded-overwrite fix arrives in when the
# author is thinking about the ALLOCATION and not about the file. Everything reads correct: the buffer is
# fixed, the write happens, Sync runs, the unlink follows, the report is nil.
#
# WHAT IT COSTS: 24STAGE-P2 for everything past the first window. The directory entry goes and the mission's
# plaintext stays on the medium — measured by the builder against its own version of this mutation, canary
# still readable at offsets 1574912 and 3149794 of a 3149824-byte artefact, with a clean report and a bounded
# allocation. On the real path that artefact is a corpus: provision_ingest.go:74 shreds a prior run's
# COMPLETE ingested corpus at the start of every ingest, so the surviving part is all but the first megabyte
# of the mission.
#
# WHY THE ORIGINAL G-PT-j COULD NOT SEE IT, and it is the reviewer's blind spot: its overwrite fixture was
# ~40 bytes — SMALLER THAN ONE WINDOW — so "the first window" and "the whole artefact" were the same bytes.
# The fixture is now 12 MiB with canaries at the start, the middle and the end.
#
# EFFECT: the canary is readable at the MIDDLE and the END of the artefact through a descriptor held open
# across the unlink -> G-PT-j RED.
set -eu

f="services/knowledge/seal_db.go"
[ -f "${f}" ] || { echo "mutant g-pt-j-one-window: ${f} missing" >&2; exit 1; }

anchor='		off += n'
if [ "$(grep -cxF "${anchor}" "${f}")" != "1" ]; then
    echo "mutant g-pt-j-one-window: the windowing loop's advance is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q		off += n\E#\t\toff += n\n\t\tbreak // MUTANT g-pt-j-one-window: the overwrite runs ONE window — everything past it is unlinked unoverwritten#' "${f}"

# --- Verify against CODE ------------------------------------------------------------------------------
grep -qF 'MUTANT g-pt-j-one-window' "${f}" || { echo "mutant g-pt-j-one-window: marker not present after mutation" >&2; exit 1; }

# Over-application: the window must still be FIXED (that is G-PT-j's other half and g-pt-j-buffer's subject),
# the write must still happen, and the feasibility refusal is a different obligation entirely.
if ! grep -qF 'window := int64(shredWindowBytes)' "${f}"; then
    echo "mutant g-pt-j-one-window: over-applied — the fixed window was disturbed" >&2
    exit 1
fi
if ! grep -qF 'if _, werr := f.WriteAt(buf[:n], off); werr != nil {' "${f}"; then
    echo "mutant g-pt-j-one-window: over-applied — the overwrite itself was disturbed" >&2
    exit 1
fi
if ! grep -qF 'if refusal := overwriteInfeasible(t.display, fi); refusal != nil {' "${f}"; then
    echo "mutant g-pt-j-one-window: over-applied — the feasibility refusal was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: a pure INSERTION — nothing removed, one line added, nothing else in the file. (Measured at
# authoring: the anchor line is re-emitted unchanged, so git reports -0/+1 rather than -1/+2. The first
# version of this guard asserted the latter and the runner correctly refused the mutant.)
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "0" ] || [ "${added}" != "1" ]; then
    echo "mutant g-pt-j-one-window: the mutation's diff against HEAD is -${removed}/+${added} lines; the" >&2
    echo "  intended mutation adds a break after the loop's advance:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-pt-j-one-window: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-pt-j-one-window applied: only the artefact's first window is overwritten"
