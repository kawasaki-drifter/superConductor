#!/usr/bin/env sh
# MUTANT (G-PT-e) — "I COULD NOT LOOK" IS ACCEPTED AS "IT IS GONE".
#
# The observation's error handling collapses to one line: any stat failure is a skip. fs.ErrNotExist was
# already a skip, so the change reads as removing a special case that does nothing — the two arms both end
# in `continue`, and merging them deletes a branch.
#
# What that branch was doing is the entire difference between an absence and a blind spot. The plaintext
# is sitting there, unchanged, behind a directory this process cannot enter; the mutated function reports
# it GONE, cryptoshred finds no survivor, and the confirm boundary answers 200 {"zeroized":true} because
# it could not look. This is the same rule as gates/zeroize-shred's G-SHRED-e and gates/provision-dek's
# row 7, in the direction where being wrong is unrecoverable — and it is the shape 24ZERO-P2's own
# reviewer draft got wrong (REPORT-24ZERO-P2 §4.2), so it is not a hypothetical slip in this codebase.
#
# The reachable state is not exotic: a locked or captured appliance is exactly where a directory read is
# refused, which is exactly when the operator fires zeroize.
#
# G-PT-e must go RED.
set -eu

perl -0pi -e 's#\Qif errors.Is(err, fs.ErrNotExist) {\E\n\s*\Qcontinue\E\n\s*\Q}\E\n\s*\Qunknown = append(unknown, fmt.Errorf("%s: cannot tell whether the plaintext is still there: %w", p, err))\E\n\s*\Qcontinue\E#continue // MUTANT g-pt-e: any stat failure is read as an absence#' \
    services/knowledge/seal_db.go

# Verify against CODE.
if grep -qF 'cannot tell whether the plaintext is still there' services/knowledge/seal_db.go; then
    echo "g-pt-e-cannot-tell-is-an-absence: mutation did not apply — an unexaminable path is still unknown" >&2
    exit 1
fi
if ! grep -qF 'MUTANT g-pt-e: any stat failure is read as an absence' services/knowledge/seal_db.go; then
    echo "g-pt-e-cannot-tell-is-an-absence: mutation did not apply — the marker is absent" >&2
    exit 1
fi

# Over-application: the PRESENT arm (G-PT-c) must survive, or this stops being "a blind spot reads as an
# absence" and becomes "the observation answers a constant". And the destruction's own cannot-tell branch
# must survive: it is the same rule one layer down and it is not this mutant's subject.
if ! grep -qF 'present = append(present, p)' services/knowledge/seal_db.go; then
    echo "g-pt-e-cannot-tell-is-an-absence: over-applied — the present arm (G-PT-c) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'it cannot be confirmed gone' services/knowledge/seal_db.go; then
    echo "g-pt-e-cannot-tell-is-an-absence: over-applied — the destruction's cannot-tell branch was disturbed" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "g-pt-e-cannot-tell-is-an-absence: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
exit 0
