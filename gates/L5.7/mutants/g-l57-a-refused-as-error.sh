#!/usr/bin/env sh
# MUTANT (G-L57-a) — the terminal answer terminates as an `error` event instead of `result`.
#
# P3 (docs/design/L5.7-unified-shell.md): "grounding badge from `class`, refusal renders as a result
# not an error." G-L57-a's whole point is that the shell has exactly one signal to key ANY badge
# from: the terminal `result` event. An `error` event in the same slot leaves the badge nothing to
# render from and shows a transport failure where the product actually answered.
#
# Conditioning this on `allRefused` (the literal "a REFUSAL specifically becomes error" reading of
# the CONTRACT bullet) would be VACUOUS against this gate's own fixture: bootAndAsk always asks a
# question that grounds against the corpus (docs coolant-spec.txt), so `allRefused` is false on
# every live run this gate can make, and a mutation gated on it would never fire — measured, not
# assumed, from reading TestGL57a's own question. Applied UNCONDITIONALLY instead: the ONE terminal
# answer event this test's real query produces now arrives as `error`, which G-L57-a's unconditional
# `sawError` check catches regardless of refusal state.
set -eu

perl -pi -e 's/\tsw\.event\("result", wireAnswer\{/\tsw.event("error", wireAnswer{/' \
    cmd/scd/verbs.go

if ! grep -qF 'sw.event("error", wireAnswer{' cmd/scd/verbs.go; then
    echo "g-l57-a-refused-as-error: mutation did not apply" >&2
    exit 1
fi
exit 0
