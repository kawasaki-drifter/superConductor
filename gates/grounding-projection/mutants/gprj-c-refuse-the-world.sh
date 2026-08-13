#!/usr/bin/env sh
# MUTANT (G-PRJ-c) — the per-sentence verdict falls through to `false`, so NO claim is ever backed by any
# chunk. CONTRACT §6 item 3, the degenerate floor.
#
# WHY A UNIT ABOUT REFUSING NEEDS A MUTANT ABOUT ADMITTING. Every refuse-half arm in this unit (`a`, `d`,
# `f`, `h`) asserts that something is NOT served `measured` and NOT cited. All four are satisfied by a veto
# that says no to everything — and so is `24GROUND-P14` itself, and so is `docs/00`:47, vacuously. A gate
# family that only ever asks "did you refuse?" cannot distinguish a fix from the deletion of the feature,
# which is `docs/01` §7's recorded over-refusal wall and the reason `PRJ-3` is frozen alongside `PRJ-1`.
#
# WHAT IT LOOKS LIKE IN PRODUCTION, and it is a shipping-shaped slip rather than theatre: one token at the
# end of `sentenceBacksClaim`. Nothing errors, nothing refuses, every answer is still served with its text
# intact and a 200 — the appliance simply stops being able to cite anything, for ever, and reports every
# corpus fact it correctly retrieved as `ungrounded` general reasoning. The operator sees a box that has
# quietly forgotten it has a corpus, and no arm that grades only the frame-strip would notice.
#
# `G-PRJ-c` IS THE ARM THAT CATCHES IT because its claim is the chunk's own sentence VERBATIM — nothing
# about the frame, the projection or the granularity axis can explain refusing that one.
#
# Verified against CODE, never comments: the anchor is the single one-tab `return true` that terminates
# `sentenceBacksClaim` (the three-tab one inside `ChunkBacksClaim`'s sentence loop is a different statement
# and must survive); the post-conditions assert the fall-through flipped and that loop's `return true` did
# not.
set -eu
s=api/grounding/support.go

nfall="$(grep -c '^	return true$' "${s}")"
nloop="$(grep -c '^			return true$' "${s}")"
if [ "${nfall}" -ne 1 ] || [ "${nloop}" -ne 1 ]; then
    echo "gprj-c-refuse-the-world: expected exactly one one-tab 'return true' (sentenceBacksClaim's" >&2
    echo "                        fall-through) and one three-tab 'return true' (ChunkBacksClaim's" >&2
    echo "                        sentence loop) in ${s}; found ${nfall} and ${nloop}. The veto has been" >&2
    echo "                        reshaped — re-author this mutant." >&2
    exit 1
fi

perl -pi -e 's/^\treturn true$/\treturn false/' "${s}"

if grep -q '^	return true$' "${s}"; then
    echo "gprj-c-refuse-the-world: sentenceBacksClaim still falls through to true — mutation did not apply." >&2
    exit 1
fi
if ! grep -q '^	return false$' "${s}"; then
    echo "gprj-c-refuse-the-world: the refusing fall-through is not in place — mutation did not apply." >&2
    exit 1
fi
if ! grep -q '^			return true$' "${s}"; then
    echo "gprj-c-refuse-the-world: ChunkBacksClaim's per-sentence 'return true' was flipped as well. This" >&2
    echo "                        mutant must change ONE statement, or the RED cannot be attributed." >&2
    exit 1
fi
exit 0
