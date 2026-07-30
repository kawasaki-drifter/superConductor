#!/usr/bin/env sh
# MUTANT for G-STG-l (an artefact the destruction cannot process is a REFUSAL, not a dead appliance —
# 24STAGE-P5, prover pass 40). THE FINDING AS IT SHIPPED, both halves of it.
#
# THE DEFECT: the overwrite allocates the artefact's APPARENT size and nothing asks whether the overwrite can
# be carried out at all. Two lines, and they are the two the fix added — the window clamp and the feasibility
# refusal. This mutant restores the exact state prover pass 40 measured:
#
#	BOOT (cmd/scd/main.go, every boot, unauthenticated): scd dies before the registry, before /v1/status,
#	     before it BINDS. Run dir empty, no address file, the artefact untouched. Under superd's launchd
#	     KeepAlive that is a PERMANENT CRASH LOOP with the mission plaintext still readable — self-sustaining,
#	     because the artefact that kills the process is the one the process would have had to destroy.
#	ZEROIZE: the staging half is LAST, so the key halves have already run. net/http recovers per connection,
#	     so the operator receives a bare EOF — no status, no body, no survivor list — with the key destroyed
#	     and this corpus readable.
#
# The fixture that reaches it is a REGULAR FILE with exactly ONE name, mission plaintext in it, on the staging
# root's own filesystem: every other bound this contract has says CONTAINED, correctly. Sparse files are
# routine on macOS (.sparseimage, container VM disks, simulator images), so this needs no adversary.
#
# BOTH lines, in ONE mutant, deliberately: this is one defect class — "the destruction is unbounded again" —
# and separating them would produce a mutant that reds through the TIMEOUT arm by streaming petabytes to the
# operator's disk. The panic arrives in microseconds and writes nothing.
#
# EFFECT: cryptoshred.Shred over the fourth half dies inside the allocator -> G-STG-l RED on its escaped-panic
# arm, with the ordinary corpus beside it never reached.
set -eu

f="services/knowledge/seal_db.go"
[ -f "${f}" ] || { echo "mutant g-stg-l-as-shipped: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'window := int64(shredWindowBytes)' "${f}")" != "1" ]; then
    echo "mutant g-stg-l-as-shipped: the fixed window is not where this mutant expects it — ROTTED; re-author" >&2
    exit 1
fi
if [ "$(grep -cF 'if need := fi.Size() - allocated; need > available {' "${f}")" != "1" ]; then
    echo "mutant g-stg-l-as-shipped: the feasibility refusal is not where this mutant expects it — ROTTED; re-author" >&2
    exit 1
fi

# (1) the window IS the artefact again
perl -0pi -e 's#\Q	window := int64(shredWindowBytes)\E\n\Q	if size < window {\E\n\Q		window = size\E\n\Q	}\E#\twindow := size // MUTANT g-stg-l-as-shipped: the window IS the artefact#' "${f}"
# (2) ...and nothing refuses an overwrite the volume could never carry out
perl -0pi -e 's#\Q	if need := fi.Size() - allocated; need > available {\E#\tif need := fi.Size() - allocated; false \&\& need > available { // MUTANT g-stg-l-as-shipped: nothing is unprocessable#' "${f}"

# --- Verify against CODE, both halves -----------------------------------------------------------------
if [ "$(grep -cF 'MUTANT g-stg-l-as-shipped' "${f}")" != "2" ]; then
    echo "mutant g-stg-l-as-shipped: both halves of the mutation must land; markers found:" >&2
    grep -nF 'MUTANT g-stg-l-as-shipped' "${f}" >&2 || true
    exit 1
fi
if grep -qF 'window := int64(shredWindowBytes)' "${f}"; then
    echo "mutant g-stg-l-as-shipped: the fixed window SURVIVES — half of the mutation did not land." >&2
    exit 1
fi
if ! grep -qF 'false && need > available' "${f}"; then
    echo "mutant g-stg-l-as-shipped: the feasibility refusal is still live — half of the mutation did not land." >&2
    exit 1
fi

# Over-application: the overwrite must still happen, the unlink must still happen, and the TRAVERSAL's own
# bounds (entry type, link count, filesystem — 24STAGE-P3/P4/P5's fifth axis) must be untouched. They have
# their own gates and their own mutants; a mutation that disturbed them would red G-STG-l for a reason it did
# not name.
if ! grep -qF 'if _, werr := f.WriteAt(buf[:n], off); werr != nil {' "${f}"; then
    echo "mutant g-stg-l-as-shipped: over-applied — the overwrite itself was disturbed" >&2
    exit 1
fi
if ! grep -qF 'if rerr := os.Remove(path); rerr != nil && !errors.Is(rerr, fs.ErrNotExist) {' "${f}"; then
    echo "mutant g-stg-l-as-shipped: over-applied — the unlink was disturbed" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/knowledge/staging_shred.go)" ]; then
    echo "mutant g-stg-l-as-shipped: over-applied — the traversal's bounds were disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: five lines out, two in, in this file only.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "5" ] || [ "${added}" != "2" ]; then
    echo "mutant g-stg-l-as-shipped: the mutation's diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation removes the four-line window clamp and the refusal's condition, adding one line for each:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-l-as-shipped: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-stg-l-as-shipped applied: the destruction allocates what the file claims and refuses nothing"
