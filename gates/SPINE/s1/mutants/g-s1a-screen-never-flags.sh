#!/usr/bin/env sh
# MUTANT (G-S1a) — Screen never flags anything (the deterministic screen goes blind).
#
# The signal loop still runs, but no signal can ever match: the classic "someone gated the
# check behind a condition that is always false" regression. Injection defence is meant to be
# always on; this is it silently doing nothing. G-S1a must go RED.
#
# Verified against CODE (not the comment): the match guard now reads `if false && ...`, so the
# loop returns Verdict{} for every input including the canonical injection payload.
set -eu

perl -0pi -e 's/\t\tif s\.re\.MatchString\(text\) \{/\t\tif false \&\& s.re.MatchString(text) {/' services/guard/injection.go

if ! grep -q 'if false && s.re.MatchString(text) {' services/guard/injection.go; then
    echo "g-s1a: the match guard was not neutralised — mutation did not apply" >&2
    exit 1
fi
exit 0
