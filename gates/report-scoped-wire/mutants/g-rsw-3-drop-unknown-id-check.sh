#!/usr/bin/env sh
# MUTANT (RSW-3 of CONTRACT.md §6) -- disable scopeError's unknown-id refusal entirely (the loop's own
# `if !known[id]` becomes unreachable), so a `documents` value naming no fixture document at all is never
# refused -- the exact "silently widened" docs/07 §3 forbids. RSW-5 (both /v1/ask and /v1/report) must go
# RED: the unknown-id request now streams a real (degraded, but served) answer instead of refusing before
# the stream opens.
set -eu
f=cmd/scd/verbs.go

n="$(grep -c 'if !known\[id\] {' "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-rsw-3-drop-unknown-id-check: expected exactly one unknown-id guard line in ${f}; found ${n}." >&2
    echo "                               scopeError has been reshaped -- re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/if !known\[id\] \{/if false \&\& !known[id] {/' "${f}"

if grep -qF 'if !known[id] {' "${f}"; then
    echo "g-rsw-3-drop-unknown-id-check: the live guard survived -- mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'if false && !known[id] {' "${f}"; then
    echo "g-rsw-3-drop-unknown-id-check: the disabled guard was not found -- mutation did not apply as" >&2
    echo "                               expected." >&2
    exit 1
fi
exit 0
