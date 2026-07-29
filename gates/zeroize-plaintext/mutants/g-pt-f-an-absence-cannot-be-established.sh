#!/usr/bin/env sh
# MUTANT (G-PT-f) — THE MIRROR OF G-PT-e, AND THE BOX THAT CAN NEVER SAY IT IS CLEAN.
#
# The observation's fs.ErrNotExist arm is deleted, so an ABSENT file — the outcome a completed zeroize
# produces — is recorded as a path the box cannot tell about. `WorkingPlaintextGone` then returns
# (false, err) over an empty working path.
#
# It is the same one-line slip as the G-PT-b mutant, in the observer instead of the destroyer, and it is
# the more tempting of the two: `os.Lstat` failing looks like a problem, and the arm that says "this
# particular failure is the answer we wanted" is the least obvious line in the function.
#
# THE FAILURE IS FAIL-SAFE-LOOKING AND IT IS NOT SAFE. cryptoshred reads a half whose Gone says otherwise
# as a SURVIVOR, so every successful shred becomes a 500 naming "working plaintext", on a mission that is
# demonstrably destroyed. An operator at the confirm boundary — on a box they are about to lose, having
# just fired the one irreversible act — is told the mission is still readable and has no way to find out
# otherwise. `docs/00` §2's never-fired/working distinction, on the one control where guessing is not
# available.
#
# COLLATERAL, stated: this also reds G-PT-d, whose fixture has the main DB genuinely absent. G-PT-d's own
# certification is the main-path-only mutant, which leaves G-PT-f green.
#
# G-PT-f must go RED.
set -eu

perl -0pi -e 's#\Qif errors.Is(err, fs.ErrNotExist) {\E\n\s*\Qcontinue\E\n\s*\Q}\E\n(\s*)\Qunknown = append(unknown\E#$1// MUTANT g-pt-f: an absence is no longer the answer this function exists to give\n$1unknown = append(unknown#' \
    services/knowledge/seal_db.go

# Verify against CODE.
if ! grep -qF 'MUTANT g-pt-f: an absence is no longer the answer' services/knowledge/seal_db.go; then
    echo "g-pt-f-an-absence-cannot-be-established: mutation did not apply — the marker is absent" >&2
    exit 1
fi
if grep -qF 'if errors.Is(err, fs.ErrNotExist) {' services/knowledge/seal_db.go; then
    echo "g-pt-f-an-absence-cannot-be-established: mutation did not apply — the observation still treats ENOENT as an absence" >&2
    exit 1
fi

# Over-application: the cannot-tell recording itself (G-PT-e's subject) must survive — this mutant widens
# what lands in it, it does not delete it. And the DESTRUCTION's absence arm must survive, or this also
# reds G-PT-b and certifies neither cleanly.
if ! grep -qF 'unknown = append(unknown, fmt.Errorf(' services/knowledge/seal_db.go; then
    echo "g-pt-f-an-absence-cannot-be-established: over-applied — the cannot-tell recording (G-PT-e) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'observed absent: whatever the attempts above said' services/knowledge/seal_db.go; then
    echo "g-pt-f-an-absence-cannot-be-established: over-applied — the destruction's absence arm (G-PT-b) was disturbed" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "g-pt-f-an-absence-cannot-be-established: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
exit 0
