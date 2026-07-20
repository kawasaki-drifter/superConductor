#!/usr/bin/env sh
# MUTANT (G-VSUB-d, second form) — the stream emits TWO terminal `result` envelopes instead of exactly
# one. In streamAnswer (cmd/scd/verbs.go) an extra empty result is emitted immediately before the real
# one: `sw.event("result", wireAnswer{` becomes `sw.event("result", wireAnswer{}); sw.event("result",
# wireAnswer{`. Two authoritative envelopes is a stream with no single answer of record (docs/07 §5.4) —
# a client cannot tell which is the truth, and the "exactly one terminal envelope" invariant is broken.
#
# G-VSUB-d observes the EFFECT (exactly one `result` event) and goes RED: the Ask stream now carries two.
# Only the Ask result matches (Report emits wireReport), so this isolates the Ask streaming invariant.
# `wireAnswer{}` is a valid empty literal, so cmd/scd STILL BUILDS — the gate catches the duplicate by
# counting result events on the wire, not a build break.
set -eu

perl -pi -e 's#sw\.event\("result", wireAnswer\{#sw.event("result", wireAnswer{}); sw.event("result", wireAnswer{#' cmd/scd/verbs.go

# Verify against CODE: a second result emit must now precede the real one.
if ! grep -qF 'sw.event("result", wireAnswer{}); sw.event("result", wireAnswer{' cmd/scd/verbs.go; then
    echo "gvsub-d-duplicate-result: mutation did not apply — no duplicate result emit" >&2
    exit 1
fi
exit 0
