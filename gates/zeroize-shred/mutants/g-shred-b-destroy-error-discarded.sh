#!/usr/bin/env sh
# MUTANT (G-SHRED-b) — THE SWALLOW IDIOM, in Go, on the irreversible path.
#
# `_ = h.Destroy()`. The destruction is attempted, its error goes nowhere, and the report is assembled from
# the observation alone.
#
# This is `_ = seal.DeletePersistentKey(...)` (provision.go:58) and `_ = os.Remove(wrappedPath)` — the two
# lines 24ZERO-P2 was written about — moved one layer in, and it is plausible precisely BECAUSE the
# observation is still there: someone reasoning "Gone is the oracle, so the destroy's status is noise"
# would write this and believe they had kept the property. What it costs is the CAUSE. The half is still
# reported as a survivor, so the endpoint still refuses; the operator is just told "it is still there" with
# no reason, and -25308 (a locked keychain: unlock and retry) is indistinguishable from -34018 (a missing
# entitlement: this binary can NEVER shred) at the worst possible moment to guess.
#
# A04 cannot see this one: it scans the justfile, the pre-commit config and scripts/ for the shell form of
# the idiom, and this is Go. That blindness is a third of why 24ZERO-P2 survived nine commits.
#
# G-SHRED-b must go RED.
set -eu

perl -0pi -e 's#\Qderr := h.Destroy()\E#_ = h.Destroy()\n\t\tvar derr error#' \
    core/cryptoshred/cryptoshred.go

# Verify against CODE.
if ! grep -qF '_ = h.Destroy()' core/cryptoshred/cryptoshred.go; then
    echo "g-shred-b-destroy-error-discarded: mutation did not apply — Destroy's error is still captured" >&2
    exit 1
fi
if grep -qF 'derr := h.Destroy()' core/cryptoshred/cryptoshred.go; then
    echo "g-shred-b-destroy-error-discarded: mutation did not apply — the capturing call is still there" >&2
    exit 1
fi

# Over-application: the OBSERVATION must survive intact, or this stops being "the destroy's error was
# swallowed" and becomes G-SHRED-a's mutation as well.
if ! grep -qF 'gone, gerr := h.Gone()' core/cryptoshred/cryptoshred.go; then
    echo "g-shred-b-destroy-error-discarded: over-applied — the independent observation was disturbed" >&2
    exit 1
fi

if ! buildout=$(go build ./core/cryptoshred/ 2>&1); then
    echo "g-shred-b-destroy-error-discarded: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
exit 0
