#!/usr/bin/env sh
# MUTANT (G-COMPe) — streaming integrity: no `token` delta carries provenance; one authoritative envelope.
#
# The pre-named acceptance mutant: stamp provenance onto a `token` event streamed before the terminal
# `result`. COMPUTE emits NO token deltas today (the answer completes at once); this injects one carrying a
# `class` field — a provisional delta streamed as SOURCED, the streaming laundering break docs/07 §4 names.
# Provenance is the answer of record and must live ONLY on the one terminal envelope; a token that claims a
# class reintroduces the laundering the four classes exist to prevent. A real ship-able bug: streaming a
# "preview" event with the answer's class attached. G-COMPe scans every token event for class/citations/
# producer and fails on any.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/compute   (livegate: real sandbox + python3)
set -eu

target=cmd/scd/compute.go
if [ ! -f "${target}" ]; then
    echo "g-compe: ${target} missing — COMPUTE unbuilt." >&2
    exit 1
fi

# Emit a provenance-bearing token event immediately before the single terminal `result` envelope.
perl -0pi -e 's/\tsw\.event\("result", wireComputation\{/\tsw.event("token", map[string]string{"class": "measured", "text": "partial"})\n\tsw.event("result", wireComputation{/' "${target}"

# Verify against CODE (docs/04 #5), not a comment.
if ! grep -q 'sw.event("token", map\[string\]string{"class": "measured"' "${target}"; then
    echo "g-compe: the provenance-token substitution did not land in ${target} — mutation did not apply" >&2
    exit 1
fi
exit 0
