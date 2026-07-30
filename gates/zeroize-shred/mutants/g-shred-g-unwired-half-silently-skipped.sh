#!/usr/bin/env sh
# MUTANT (G-SHRED-g) — A HALF THAT CANNOT RUN IS SKIPPED INSTEAD OF REPORTED.
#
# `if h.Destroy == nil || h.Gone == nil { continue }` — nothing to do here, move along.
#
# This is the most innocent-looking line in the set and the reasoning behind it is almost right: a nil
# function cannot be called, so guarding it is defensive programming. What it silently converts is a
# MIS-WIRED composition into a successful one. Nothing was destroyed, nothing was observed, and `Shred`
# returns nil — which at the handler is indistinguishable from a shred that worked, and the endpoint
# answers {"zeroized":true}.
#
# The shape is live in this product, not hypothetical: `keyShred` is nil in PBKDF2 mode by design, the two
# halves are assembled by hand in provision.go, and a refactor that drops one argument or wires a half to a
# branch that never sets its closure produces exactly this. `operator.ErrNothingToShred` is the honest
# answer for a cold box and it lives one layer up; a silent skip is the dishonest one, and it wears the
# same 200 as a real shred.
#
# G-SHRED-g must go RED.
set -eu

perl -0pi -e 's#\Qif h.Destroy == nil || h.Gone == nil {\E\n\s*\Qsurvivors = append(survivors, survivor{name: name, cause: fmt.Errorf(\E\n.*?\n.*?\n\s*\Qcontinue\E#if h.Destroy == nil || h.Gone == nil {\n\t\t\tcontinue#s' \
    core/cryptoshred/cryptoshred.go

# Verify against CODE.
if grep -qF 'half is not wired' core/cryptoshred/cryptoshred.go; then
    echo "g-shred-g-unwired-half-silently-skipped: mutation did not apply — an unwired half is still reported" >&2
    exit 1
fi
if ! grep -qF 'if h.Destroy == nil || h.Gone == nil {' core/cryptoshred/cryptoshred.go; then
    echo "g-shred-g-unwired-half-silently-skipped: the guard itself vanished — the mutation did not land where it was aimed" >&2
    exit 1
fi

# Over-application: the ZERO-HALVES refusal is the other half of G-SHRED-g and is certified by its own
# mutant. It must survive this one, or neither is certified honestly.
if ! grep -qF 'if len(halves) == 0 {' core/cryptoshred/cryptoshred.go; then
    echo "g-shred-g-unwired-half-silently-skipped: over-applied — the zero-halves refusal was disturbed" >&2
    exit 1
fi
# ...and the loop's judgement of a WIRED half is untouched.
if ! grep -qF 'case !gone:' core/cryptoshred/cryptoshred.go; then
    echo "g-shred-g-unwired-half-silently-skipped: over-applied — the still-there arm (G-SHRED-a) was disturbed" >&2
    exit 1
fi

if ! buildout=$(go build ./core/cryptoshred/ 2>&1); then
    echo "g-shred-g-unwired-half-silently-skipped: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
exit 0
