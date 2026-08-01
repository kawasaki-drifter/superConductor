#!/usr/bin/env sh
# MUTANT (G-GO-wire-f) — reintroduce the exact 24REDACT-P2 defect (prover pass 13, MEASURED): stream the
# provisional `token` deltas BEFORE screenAndMaybeBlock in streamAnswer. The block still withholds the
# `result` and still fires `screened` (the precondition -f asserts), but the answer of record has already
# crossed the wire as tokens — the second delivery channel the terminal-only block never covers.
#
# This is the whole property G-GO-wire-f guards: in the BLOCK case, NO token may carry the withheld answer.
# The fix's teeth is the ORDERING (screen precedes the stream, early return on block); this mutant puts a
# token stream back in front of the screen, so the sentinel ("air-gapped and serves only over loopback")
# leaks despite the block. G-GO-wire-f must go RED. The binary still builds and serves.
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

# Insert a provisional token stream immediately BEFORE the ask screen call (uniquely anchored on
# answerText(ans)). Reproduces "streamAnswer streams `proposed` as tokens before screenAndMaybeBlock".
perl -0pi -e 's/(\n\toutcome, depth := e\.screen\(entry\.Tier, answerText\(ans\)\)\n)/\n\tfor _, c := range proposed {\n\t\tsw.event("token", tokenDelta{Text: c.Text})\n\t}$1/' cmd/scd/verbs.go

after="$(grep -c 'sw.event("token"' cmd/scd/verbs.go)"

# Verify against CODE: exactly one extra token-stream was inserted (2 -> 3), and it sits before the ask screen.
if [ "${after}" -ne $((before + 1)) ]; then
    echo "g-go-wire-f-leak-before-screen: insertion did not apply (token emits ${before} -> ${after}, expected +1)" >&2
    exit 1
fi
# Positional: the FIRST token loop must now sit before the ask screen (answerText(ans)) line.
loop_ln="$(grep -n 'range proposed' cmd/scd/verbs.go | head -1 | cut -d: -f1)"
ask_screen_ln="$(grep -n 'e.screen(entry.Tier, answerText(ans))' cmd/scd/verbs.go | head -1 | cut -d: -f1)"
if [ -z "${loop_ln}" ] || [ -z "${ask_screen_ln}" ] || [ "${loop_ln}" -ge "${ask_screen_ln}" ]; then
    echo "g-go-wire-f-leak-before-screen: inserted loop (line ${loop_ln}) is not before the ask screen (line ${ask_screen_ln})" >&2
    exit 1
fi
exit 0
