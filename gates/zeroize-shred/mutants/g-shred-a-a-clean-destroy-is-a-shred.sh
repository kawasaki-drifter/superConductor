#!/usr/bin/env sh
# MUTANT (G-SHRED-a) — 24ZERO-P2 ITSELF, inside the package written to stop it.
#
# The survivor is recorded only when the destroy ALSO complained. A half whose Destroy returned nil is
# taken at its word and never has to be observed at all.
#
# This is the shipping defect verbatim, one layer in: `keyShred` was three statements whose whole content
# was "the destroy was issued, so it is destroyed". Here it reads as a tidy-up — the `!gone` arm looks
# redundant next to the `derr != nil` arm, and merging them removes a branch. What it removes is the only
# branch that can tell an ISSUED command from an OBSERVED absence, which is the entire reason this package
# exists. On the box: DeletePersistentKey returns -25308 from a locked data-protection keychain, the key
# survives, and /v1/operator/zeroize answers 200 {"zeroized":true} to an operator at the confirm boundary.
#
# G-SHRED-a must go RED.
set -eu

perl -0pi -e 's#\Qcase !gone:\E\n(\s*)\Qsurvivors = append(survivors, survivor{name: name, cause: derr}) // derr may be nil: THE finding\E#case !gone \&\& derr != nil:\n$1survivors = append(survivors, survivor{name: name, cause: derr})#' \
    core/cryptoshred/cryptoshred.go

# Verify against CODE. The package doc comment still describes the observed-absence rule ON PURPOSE — a
# check that read the prose would report success over a gutted branch (docs/04 #5).
if ! grep -qF 'case !gone && derr != nil:' core/cryptoshred/cryptoshred.go; then
    echo "g-shred-a-a-clean-destroy-is-a-shred: mutation did not apply — the !gone arm still stands alone" >&2
    exit 1
fi

# Over-application, positionally: the other two arms of the same switch are G-SHRED-e's and H-shred-2's
# subjects and must be untouched, or this mutant is wider than the gate it certifies.
if ! grep -qF 'case gerr != nil:' core/cryptoshred/cryptoshred.go; then
    echo "g-shred-a-a-clean-destroy-is-a-shred: over-applied — the unobservable-half arm (G-SHRED-e) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'case derr != nil:' core/cryptoshred/cryptoshred.go; then
    echo "g-shred-a-a-clean-destroy-is-a-shred: over-applied — the destroyed-with-an-error arm was disturbed" >&2
    exit 1
fi

# And it must COMPILE. A payload that does not build reds its gate at the build step while certifying
# nothing, and that RED is indistinguishable from a real catch in the runner's output (H-runner-1,
# measured on g-l23j: a `func()` injected where the contract had mandated `func() error`).
if ! buildout=$(go build ./core/cryptoshred/ 2>&1); then
    echo "g-shred-a-a-clean-destroy-is-a-shred: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
exit 0
