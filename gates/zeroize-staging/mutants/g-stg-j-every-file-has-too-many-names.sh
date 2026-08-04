#!/usr/bin/env sh
# MUTANT for G-STG-j's ANTI-VACUITY CONTROL (an ordinary staging directory still shreds clean and reports nil).
#
# THE DEFECT: the name count is off by one, so EVERY regular file
# under the staging directory is refused, nothing is ever destroyed, and every zeroize and every boot reports a
# staging directory it could not certify. This is the too-strong direction, and on this appliance it is not the
# smaller failure: docs/00 §3 is "one zeroize renders the whole workspace unrecoverable", and an appliance that
# can never complete a zeroize is 24STAGE-P1's outcome reached deliberately (CONTRACT.md §7's anti-vacuity
# clause, and §5's obligation-3 sentence about a shred that is too strong).
#
# It is the cheapest possible way to pass the finding's own half — refuse everything and no hard link is ever
# followed — which is exactly why the control exists in the same gate file. This project has now measured the
# too-strong direction three times (24STAGE-P3's second effect overwrote 83 bytes of the operator's notes;
# 24SWEEP-P3 detached a live mission's scratch), and each time the gate that saw it was the anti-vacuity half.
#
# An off-by-one on a link count is also the most ordinary bug in this file: a hard-link count of 1 is a file
# with ONE name, and reading `> 1` as "more than none" is a single keystroke.
#
# EFFECT: the ordinary staging directory (four single-named artefacts) is refused wholesale and
# cryptoshred.Shred returns non-nil -> G-STG-j's control subtest RED.
set -eu

# RE-ANCHORED 2026-08-04 (r61) — 24SPILL-P19's CENSUS, AND THIS ONE IS NOT A PURE RE-ANCHOR: THE OLD
# MUTATION WOULD NOW BE A NO-OP, WHICH IS WORSE THAN ROT. The bound this script used to widen (`names > 1`
# -> `names >= 1`, in the traversal) no longer exists there; its successor is containmentRefusal's
# `e.names <= 1` early return, and widening THAT changes nothing, because the census's second discharge
# (`censusComplete && foundInRoot == e.names`) catches an ordinary single-named file one line later and
# returns nil anyway. A mutation that applies, compiles and mutates NOTHING is exactly docs/04 #3 — a name
# pointing at nothing — and it would have been recorded as evidence that the gate is sound.
#
#   ⭐ WHEN THE CODE A MUTANT TARGETS IS REPLACED, RE-ASK WHETHER THE MUTATION STILL EXPRESSES THE DEFECT
#     — NOT ONLY WHETHER IT STILL APPLIES.
#
# THE DEFECT IS RE-EXPRESSED AT THE COUNT ITSELF, which is where it now lives and where an off-by-one is
# most ordinary: the traversal reads the link count and records it on the entry. Add one, and every
# single-named file claims a name the census cannot account for (tallied 1, claimed 2), so containmentRefusal
# refuses every regular file in the tree, nothing is destroyed, and the zeroize can never complete. That is
# the same too-strong direction the script has always encoded, one level down from the vanished bound.

f="services/knowledge/staging_shred.go"
[ -f "${f}" ] || { echo "mutant g-stg-j-names: ${f} missing" >&2; exit 1; }

anchor='			entry.names = names'
if ! grep -qxF "${anchor}" "${f}"; then
    echo "mutant g-stg-j-names: the traversal's link-count record not found — the mutant has ROTTED against" >&2
    echo "  the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q			entry.names = names\E\n#\t\t\tentry.names = names + 1 // MUTANT g-stg-j-names: the count is off by one, so every regular file claims a name the census cannot account for and nothing is ever destroyed\n#' "${f}"

grep -qF 'MUTANT g-stg-j-names' "${f}" || { echo "mutant g-stg-j-names: marker not present after mutation" >&2; exit 1; }
if [ "$(grep -cF 'entry.names = names + 1' "${f}")" != "1" ]; then
    echo "mutant g-stg-j-names: the off-by-one count is not present exactly once — the mutation did not land." >&2
    exit 1
fi
if grep -qxF "${anchor}" "${f}"; then
    echo "mutant g-stg-j-names: the original count record SURVIVES — the mutation did not land." >&2
    exit 1
fi
# The COUNT is what this mutant changes. The READ, the tally and the refusal itself must be untouched, or
# the gate would red for a reason this mutant did not name.
if [ "$(grep -cF 'names, ok := hardLinkCount(info)' "${f}")" != "1" ]; then
    echo "mutant g-stg-j-names: the link-count read was disturbed — this mutant changes the COUNT only." >&2
    exit 1
fi
if [ "$(grep -cF 'nameCensus[entry.id]++' "${f}")" != "1" ]; then
    echo "mutant g-stg-j-names: the census tally was disturbed — this mutant changes the COUNT only." >&2
    exit 1
fi
grep -qF 'if censusComplete && foundInRoot == e.names {' "${f}" ||
    { echo "mutant g-stg-j-names: over-applied — the census's discharge was disturbed" >&2; exit 1; }
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant g-stg-j-names: the mutation's diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation replaces exactly the count record:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-j-names: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-stg-j-names applied: a file with one name claims two, so nothing is ever destroyed"
