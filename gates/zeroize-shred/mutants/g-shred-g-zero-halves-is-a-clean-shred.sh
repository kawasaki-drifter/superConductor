#!/usr/bin/env sh
# MUTANT (G-SHRED-g, second half) — SHRED() WITH NOTHING TO DESTROY REPORTS SUCCESS.
#
# The zero-halves refusal is deleted. The loop then has nothing to iterate, no survivor is recorded, and
# the function returns nil — a composition that destroyed nothing, answering exactly as a composition that
# destroyed everything.
#
# Deleting it is a natural tidy-up: an empty range is already a no-op in Go, so the guard reads as
# redundant to anyone who has not asked what `nil` MEANS at the caller. Here it means
# `200 {"zeroized":true}`. The reachable route is a mis-wired caller rather than an operator action —
# `cryptoshred.Shred(halves...)` where the slice was built by a branch that did not run — and the point of
# the guard is that the two are indistinguishable from inside the function, so the safe answer is the only
# answer.
#
# G-SHRED-g must go RED.
set -eu

perl -0pi -e 's#\Qif len(halves) == 0 {\E\n\s*\Qreturn &ShredError{survivors: []survivor{{\E\n.*?\n.*?\n\s*\}\}\}\n\s*\}\n##s' \
    core/cryptoshred/cryptoshred.go

# Verify against CODE.
if grep -qF 'if len(halves) == 0 {' core/cryptoshred/cryptoshred.go; then
    echo "g-shred-g-zero-halves-is-a-clean-shred: mutation did not apply — Shred still refuses an empty composition" >&2
    exit 1
fi
if grep -qF 'Shred was called with nothing to destroy' core/cryptoshred/cryptoshred.go; then
    echo "g-shred-g-zero-halves-is-a-clean-shred: mutation did not apply — the refusal's message is still there" >&2
    exit 1
fi

# Over-application: the UNWIRED-half refusal is the other half of G-SHRED-g, certified by its own mutant,
# and must survive this one.
if ! grep -qF 'half is not wired' core/cryptoshred/cryptoshred.go; then
    echo "g-shred-g-zero-halves-is-a-clean-shred: over-applied — the unwired-half refusal was disturbed" >&2
    exit 1
fi
# ...and the success return must still be guarded by the survivor count (G-SHRED-c's subject), or this
# mutant reds the anti-vacuity control too and certifies nothing cleanly.
if ! grep -qF 'if len(survivors) == 0 {' core/cryptoshred/cryptoshred.go; then
    echo "g-shred-g-zero-halves-is-a-clean-shred: over-applied — the success return (G-SHRED-c) was disturbed" >&2
    exit 1
fi

if ! buildout=$(go build ./core/cryptoshred/ 2>&1); then
    echo "g-shred-g-zero-halves-is-a-clean-shred: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
exit 0
