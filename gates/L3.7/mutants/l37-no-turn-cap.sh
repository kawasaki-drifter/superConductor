#!/usr/bin/env sh
# MUTANT (l37-no-turn-cap) — CONTRACT.md §5 item 3: disables the threadContextN ceiling entirely, so
# resolveThreadContext hands EVERY matching prior turn forward regardless of thread length.
# PREDICTED EFFECT: T7 goes RED (the echoed prior-question marker count grows from turn 10 to turn 20
# instead of staying fixed). T1-T4/T5/T6/T8 unaffected: none of their fixtures build a thread longer
# than threadContextN turns, so the cap was never reached in those paths either way.
set -eu

f="cmd/scd/verbs.go"
[ -f "${f}" ] || { echo "l37-no-turn-cap: ${f} missing" >&2; exit 1; }

before='			if len(turns) >= threadContextN {'
after='			if false && len(turns) >= threadContextN { // MUTANT l37-no-turn-cap: the N-turn ceiling is never enforced'

if [ "$(grep -cF "${before}" "${f}")" != "1" ]; then
    echo "l37-no-turn-cap: anchor not found exactly once in ${f} — ROTTED" >&2
    exit 1
fi
BEFORE="${before}" AFTER="${after}" perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

grep -qF 'MUTANT l37-no-turn-cap' "${f}" || { echo "l37-no-turn-cap: marker absent" >&2; exit 1; }
if ! buildout=$(CGO_ENABLED=1 go build ./cmd/scd/... 2>&1); then
    echo "l37-no-turn-cap: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "l37-no-turn-cap: applied and compiles"
