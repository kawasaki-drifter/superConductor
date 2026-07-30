#!/usr/bin/env sh
# MUTANT for G-PT-j (the overwrite is bounded by a BUFFER, not by the ARTEFACT — 24STAGE-P5).
#
# THE DEFECT, verbatim as it shipped: the window IS the artefact. `buf := make([]byte, fi.Size())`, one
# allocation of whatever the file CLAIMS, filled from crypto/rand and written back. It is not a hypothetical
# and it is not exotic — it is what this helper did for its whole life, and it was SOUND while its only input
# was work.db on a RAM scratch whose size the product itself chose. Five production call sites now reach it
# with an operator-supplied path (provision_ingest.go:74/90/111, sealed_open.go:87, main.go's boot sweep).
#
# MEASURED before the fix: 64 MB->74.6 MB, 256 MB->266.7 MB, 1 GB->1035.8 MB, 8 GB->8212.6 MB peak RSS over
# SPARSE artefacts occupying nothing on disk, every one returning <nil>; and past the allocator it is not an
# error but `panic: makeslice: len out of range` on the one irreversible path in the product.
#
# THE POINT OF THIS MUTANT is that the whole artefact is still overwritten and every existing gate in this
# unit stays green: G-PT-a…G-PT-i work at ~40 bytes, so no fixture in the unit can tell a bounded destruction
# from an unbounded one. The COST is the property, and this mutation deletes exactly the cost.
#
# EFFECT: allocation tracks the artefact's apparent size again -> G-PT-j RED on the allocation half.
set -eu

f="services/knowledge/seal_db.go"
[ -f "${f}" ] || { echo "mutant g-pt-j-buffer: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'window := int64(shredWindowBytes)' "${f}")" != "1" ]; then
    echo "mutant g-pt-j-buffer: the fixed window is not where this mutant expects it — it has ROTTED; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	window := int64(shredWindowBytes)\E\n\Q	if size < window {\E\n\Q		window = size\E\n\Q	}\E#\twindow := size // MUTANT g-pt-j-buffer: the window IS the artefact — 24STAGE-P5 as it shipped#' "${f}"

# --- Verify against CODE ------------------------------------------------------------------------------
grep -qF 'MUTANT g-pt-j-buffer' "${f}" || { echo "mutant g-pt-j-buffer: marker not present after mutation" >&2; exit 1; }
if grep -qF 'window := int64(shredWindowBytes)' "${f}"; then
    echo "mutant g-pt-j-buffer: the fixed window SURVIVES — the mutation did not land." >&2
    exit 1
fi

# Over-application: the overwrite must still HAPPEN, in full. This mutant is about what the destruction
# SPENDS, not about whether it overwrites — if the write went too, it would red G-PT-j for the reason
# g-pt-j-window-never-written owns and certify neither honestly.
if ! grep -qF 'if _, werr := f.WriteAt(buf[:n], off); werr != nil {' "${f}"; then
    echo "mutant g-pt-j-buffer: over-applied — the overwrite itself was disturbed" >&2
    exit 1
fi
if ! grep -qF 'for off := int64(0); off < size; {' "${f}"; then
    echo "mutant g-pt-j-buffer: over-applied — the windowing loop was disturbed" >&2
    exit 1
fi
# ...and the feasibility refusal is a DIFFERENT obligation with its own gate (G-STG-l). Untouched here.
if ! grep -qF 'if refusal := overwriteInfeasible(t.display, fi); refusal != nil {' "${f}"; then
    echo "mutant g-pt-j-buffer: over-applied — the feasibility refusal was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: four lines out, one in, nothing else in the file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "4" ] || [ "${added}" != "1" ]; then
    echo "mutant g-pt-j-buffer: the mutation's diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation removes the four-line window clamp and adds one line:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-pt-j-buffer: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-pt-j-buffer applied: the overwrite allocates the artefact's apparent size again"
