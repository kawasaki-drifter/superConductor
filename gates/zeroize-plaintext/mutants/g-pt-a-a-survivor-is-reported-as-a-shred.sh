#!/usr/bin/env sh
# MUTANT (G-PT-a) — 24ZERO-P3 ITSELF: THE FILE SURVIVED AND THE SHRED SAYS IT DID NOT.
#
# The final verdict — the one branch that reads the FILESYSTEM after the attempt and refuses when the
# entry is still there — returns nil. Everything else stays: the overwrite, the fsync, the unlink, the
# collected causes, the doc comment saying the oracle is os.Lstat. What is deleted is the only line that
# can turn an observed survivor into a refusal.
#
# This is the shipping defect restored in the one place it still fits after the signature change. Before
# 24ZERO-P3 the function returned VOID and every failure on it was invisible by construction; a `return
# error` that answers nil over a file it can see is the same claim wearing the new signature, and it is
# the more likely regression NOW — the type says the failure is reported, so nobody re-reads the body.
#
# MEASURED on the box (prover pass 35): over a non-writable file in a non-unlinkable directory the main
# file AND its -wal survive BYTE-IDENTICAL with the mission canary in them, Zeroize returns nil,
# shredEffect returns nil, and /v1/operator/zeroize answers 200 {"zeroized":true} to an operator at the
# confirm boundary while the mission is readable on the still-mounted scratch.
#
# G-PT-a must go RED.
set -eu

perl -0pi -e 's#\Qreturn fmt.Errorf("%s IS STILL THERE after the shred: %w", t.display,\E\n\s*\Qerrors.Join(append(causes, errors.New("the plaintext survived the destruction"))...))\E#return nil // MUTANT g-pt-a: an observed survivor is reported as a successful shred#' \
    services/knowledge/seal_db.go

# Verify against CODE. The doc comment above shredFile still says "THE ORACLE IS THE FILESYSTEM
# AFTERWARDS" on purpose — a check that read the prose would report success over a gutted verdict
# (docs/04 #5, and the reviewer's own mutant #5 that a comment fooled).
if grep -qF 'IS STILL THERE after the shred' services/knowledge/seal_db.go; then
    echo "g-pt-a-a-survivor-is-reported-as-a-shred: mutation did not apply — a survivor is still refused" >&2
    exit 1
fi
if ! grep -qF 'MUTANT g-pt-a: an observed survivor is reported as a successful shred' services/knowledge/seal_db.go; then
    echo "g-pt-a-a-survivor-is-reported-as-a-shred: mutation did not apply — the marker is absent" >&2
    exit 1
fi

# Over-application, positionally: the CANNOT-TELL branch is G-PT-e's rule one layer down and the
# absent-is-nil branch is G-PT-b's, and both must survive. If they went too, this mutant would red half
# the file and certify nothing cleanly.
if ! grep -qF 'it cannot be confirmed gone' services/knowledge/seal_db.go; then
    echo "g-pt-a-a-survivor-is-reported-as-a-shred: over-applied — the cannot-be-confirmed branch was disturbed" >&2
    exit 1
fi
if ! grep -qF 'observed absent: whatever the attempts above said' services/knowledge/seal_db.go; then
    echo "g-pt-a-a-survivor-is-reported-as-a-shred: over-applied — the observed-absent branch (G-PT-b) was disturbed" >&2
    exit 1
fi

# And it must COMPILE. A payload that does not build reds its gate at the build step while certifying
# nothing, and that RED is indistinguishable from a real catch in the runner's output (H-runner-1).
if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "g-pt-a-a-survivor-is-reported-as-a-shred: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
exit 0
