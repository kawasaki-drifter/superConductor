#!/usr/bin/env sh
# MUTANT (G-CODEc) — the terminal result is served without ever being recorded.
#
# The pre-named acceptance mutant (CONTRACT.md "Mutants"): serve the terminal result regardless of the
# record append — reproduced here as the sharpest observable form, skip the record call entirely, the
# `24REC-P4` shape on a new verb. The handler still stamps and serves the Code envelope exactly as
# before; it simply never appends it to the append-only record first. A real ship-able bug: an "early
# return" refactor that drops the record call while leaving the serve path intact.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codec: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

perl -0pi -e 's/\t\/\/ THE RECORD, before the one channel this verb has \(C9, 24REC-P4\)\.\n\tif rerr := record\(ctx, env\); rerr != nil \{\n\t\tsw\.event\("error", map\[string\]string\{"error": "code: the result could not be recorded, so it is " \+\n\t\t\t"not served: " \+ rerr\.Error\(\)\}\)\n\t\treturn\n\t\}\n/\t\/\/ MUTANT g-codec: the record is never appended; the handler serves anyway.\n\t_ = record\n/' "${target}"

# Verify against CODE (docs/04 #5), not a comment.
if ! grep -q 'MUTANT g-codec' "${target}"; then
    echo "g-codec: the skip-record substitution did not land in ${target} — mutation did not apply" >&2
    exit 1
fi
if grep -q 'if rerr := record(ctx, env); rerr != nil {' "${target}"; then
    echo "g-codec: the original record-gating block is still present in ${target} — mutation did not apply" >&2
    exit 1
fi
exit 0
