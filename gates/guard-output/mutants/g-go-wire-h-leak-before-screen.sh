#!/usr/bin/env sh
# MUTANT (G-GO-wire-h) — the /v1/report twin of the -f defect: stream the provisional `token` deltas BEFORE
# screenAndMaybeBlock in streamReport. streamReport has the identical stream-then-screen obligation; a fix
# to streamAnswer alone leaves this channel open. The block still withholds the report `result` and fires
# `screened` (the precondition -h asserts), but the withheld report content has already crossed the wire as
# tokens. G-GO-wire-h must go RED — and this is the gate that proves the report verb is covered too, not
# just ask. The binary still builds and serves.
# ⚠️ RE-AUTHORED 2026-08-02 (REVIEW r51). This mutant ROTTED and reported it loudly ("insertion did not
# apply") for eight rounds. The cause is not a defect: `screenAndMaybeBlock` — which emitted the `screened`
# event AND returned a bool — was SPLIT into `e.screen` (decide) plus an explicit emit at the call site, so
# that a refusal could be RECORDED before the operator was told (24REC-P4, verbs.go:610-620). The anchor
# named the old helper. THE PROPERTY IS UNCHANGED and so is this mutation: a provisional token stream
# inserted in FRONT of the screen. The self-check that matters was always the POSITIONAL one below — the
# inserted loop must sit before the screen — and that is a statement about the ordering, which is the fix's
# actual teeth, not about which function performs it.
set -eu

before="$(grep -c 'sw.event("token"' cmd/scd/verbs.go)"

# Insert a provisional token stream immediately BEFORE the report screen call (anchored on reportText(rep)).
perl -0pi -e 's/(\n\toutcome, depth := e\.screen\(entry\.Tier, reportText\(rep\)\)\n)/\n\tfor _, c := range proposed {\n\t\tsw.event("token", tokenDelta{Text: c.Text})\n\t}$1/' cmd/scd/verbs.go

after="$(grep -c 'sw.event("token"' cmd/scd/verbs.go)"

# Verify against CODE: exactly one extra token-stream inserted (2 -> 3), positioned before the report screen.
if [ "${after}" -ne $((before + 1)) ]; then
    echo "g-go-wire-h-leak-before-screen: insertion did not apply (token emits ${before} -> ${after}, expected +1)" >&2
    exit 1
fi
rep_screen_ln="$(grep -n 'e.screen(entry.Tier, reportText(rep))' cmd/scd/verbs.go | head -1 | cut -d: -f1)"
# The token loop nearest above the report screen must be the freshly inserted one.
loop_before_rep="$(grep -n 'range proposed' cmd/scd/verbs.go | awk -F: -v s="${rep_screen_ln}" '$1 < s {ln=$1} END {print ln}')"
if [ -z "${rep_screen_ln}" ] || [ -z "${loop_before_rep}" ] || [ "${loop_before_rep}" -ge "${rep_screen_ln}" ]; then
    echo "g-go-wire-h-leak-before-screen: inserted loop (line ${loop_before_rep}) is not before the report screen (line ${rep_screen_ln})" >&2
    exit 1
fi
exit 0
