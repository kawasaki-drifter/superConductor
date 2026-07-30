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

# RE-ANCHORED 2026-07-30 (24STAGE-P5 acceptance, reviewer). Obligation 5 rewrote this line —
# `derr := h.Destroy()` became `derr := attempt(name, "destruction", h.Destroy)`, because a half that DIES
# is now a survivor rather than an escaping panic — so the old anchor stopped applying and the gate it
# certifies was certified by nothing. The MUTATION is unchanged: the destruction runs and its error goes
# nowhere. A contract amendment that changes a line rots every mutant anchored to it, by construction
# (REPORT-24STAGE-P5-builder.md §4, and the builder was right that no guard can prevent this — only a
# rot check can notice it, which is what `--verify-applies` now is).
perl -0pi -e 's#\Qderr := attempt(name, "destruction", h.Destroy)\E#_ = attempt(name, "destruction", h.Destroy)\n\t\tvar derr error#' \
    core/cryptoshred/cryptoshred.go

# Verify against CODE.
if ! grep -qF '_ = attempt(name, "destruction", h.Destroy)' core/cryptoshred/cryptoshred.go; then
    echo "g-shred-b-destroy-error-discarded: mutation did not apply — Destroy's error is still captured" >&2
    exit 1
fi
if grep -qF 'derr := attempt(name, "destruction", h.Destroy)' core/cryptoshred/cryptoshred.go; then
    echo "g-shred-b-destroy-error-discarded: mutation did not apply — the capturing call is still there" >&2
    exit 1
fi

# Over-application: the OBSERVATION must survive intact, or this stops being "the destroy's error was
# swallowed" and becomes G-SHRED-a's mutation as well.
if ! grep -qF 'gone, gerr := observe(name, h.Gone)' core/cryptoshred/cryptoshred.go; then
    echo "g-shred-b-destroy-error-discarded: over-applied — the independent observation was disturbed" >&2
    exit 1
fi

if ! buildout=$(go build ./core/cryptoshred/ 2>&1); then
    echo "g-shred-b-destroy-error-discarded: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
exit 0
