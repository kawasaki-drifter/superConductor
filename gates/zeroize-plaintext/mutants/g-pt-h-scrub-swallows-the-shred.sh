#!/usr/bin/env sh
# MUTANT (G-PT-h, second half) — THE SWALLOW IDIOM, one link down the same chain.
#
# `_ = shredDBFiles(s.workPath)`. Scrub still closes the sqlite handle, still reports a close failure,
# still returns `error` — and the shred whose failure is the ONLY thing that can tell an operator their
# mission is still readable goes nowhere.
#
# BUILDER-MEASURED GREEN, 7/7, AGAINST THE ACCEPTED GATE SET (REPORT-24ZERO-P3 §3, H-pt-7 row 2). It is
# the same hole as the Zeroize mutant beside it at a different link of shredFile -> shredDBFiles -> Scrub
# -> Zeroize, and both are invisible to the discipline 24ZERO-P2 installed: `_ =` on an error is precisely
# what that rule forbids, but A04 scans the justfile, the pre-commit config and scripts/ for the SHELL
# form of the idiom, and this is Go. Go swallows are invisible to it (the a04-a05 ledger entry, measured).
#
# `_ = seal.DeletePersistentKey(...)` at provision.go:58 is this exact line, and it survived nine commits.
#
# G-PT-h must go RED.
set -eu

perl -0pi -e 's#\Qif err := shredDBFiles(s.workPath); err != nil {\E\n\s*\Qproblems = append(problems, err)\E\n\s*\Q}\E#_ = shredDBFiles(s.workPath) // MUTANT g-pt-h: the shred failure goes nowhere#' \
    services/knowledge/seal_db.go

# Verify against CODE.
if ! grep -qF 'MUTANT g-pt-h: the shred failure goes nowhere' services/knowledge/seal_db.go; then
    echo "g-pt-h-scrub-swallows-the-shred: mutation did not apply — Scrub still collects the shred failure" >&2
    exit 1
fi
# COUNTED, not merely absent — measured 2026-07-29, and the runner caught this check being wrong before
# the mutant was ever certified. `Seal()` opens with the SAME line as `Scrub()`
# (`if err := shredDBFiles(s.workPath); err != nil {`) and keeps it legitimately; a bare "is it gone"
# grep therefore reports the mutation as not applied over a tree where it applied perfectly. perl replaces
# the FIRST match, and the anchor's second and third lines are what disambiguate the two blocks — so what
# must be asserted is that exactly ONE of them is left, and that the one left is Seal's.
if [ "$(grep -cF 'if err := shredDBFiles(s.workPath); err != nil {' services/knowledge/seal_db.go)" != "1" ]; then
    echo "g-pt-h-scrub-swallows-the-shred: mutation did not apply — Scrub still collects the shred failure (expected exactly one such call left, Seal's)" >&2
    exit 1
fi
if ! grep -qF 'problems = append(problems, err)' services/knowledge/seal_db.go; then
    :   # Scrub's collecting append is gone, which is this mutation
else
    echo "g-pt-h-scrub-swallows-the-shred: mutation did not apply — the collecting append is still there" >&2
    exit 1
fi

# Over-application: the CLOSE failure must still be collected (it is a plaintext-survival condition in its
# own right, REPORT-24ZERO-P3 H-pt-4), and Seal's own shred report must be untouched — Seal is a different
# path with its own obligation and this mutant is about the emergency scrub.
if ! grep -qF 'problems = append(problems, fmt.Errorf(' services/knowledge/seal_db.go; then
    echo "g-pt-h-scrub-swallows-the-shred: over-applied — the sqlite-close failure is no longer collected" >&2
    exit 1
fi
if ! grep -qF 'sealed at rest, but the working plaintext survived the seal' services/knowledge/seal_db.go; then
    echo "g-pt-h-scrub-swallows-the-shred: over-applied — Seal's shred report was disturbed" >&2
    exit 1
fi
# ...and the shred itself must still HAPPEN: the plaintext is still destroyed, only the report is lost.
if ! grep -qF '_ = shredDBFiles(s.workPath)' services/knowledge/seal_db.go; then
    echo "g-pt-h-scrub-swallows-the-shred: the shred call itself vanished — that is a different defect" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "g-pt-h-scrub-swallows-the-shred: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
exit 0
