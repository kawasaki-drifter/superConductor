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
# Verified against CODE, never comments: the anchor is the fall-through `return true` that terminates the
# body of `sentenceBacksClaim`, located BY THAT FUNCTION rather than by its indentation; the post-conditions
# assert the fall-through flipped and that neither of the other two `return true`s in the file did.
#
# RE-AUTHORED 2026-08-13 (REVIEW-r127 §4) AFTER THIS MUTANT ROTTED AT `4161373a`. The original anchored on
# there being exactly ONE one-tab `return true` in the file. `24GROUND-P15`'s fix added `dropsFrontedAdjunct`,
# whose own fall-through is also a one-tab `return true`, so the count became 2 and this mutant stopped
# applying — silently uncertifying `G-PRJ-c` ONE COMMIT after `G-PRJ` was accepted 5/5 (`24GROUND-P16`,
# prover pass 155, measured both sides: EXIT 0 at `f2b497f7`, EXIT 1 at HEAD).
#
# THE LESSON, AND IT IS WHY THE REPAIR IS SHAPED THIS WAY: A UNIQUENESS COUNT OVER A LEXICAL SHAPE IS NOT AN
# ANCHOR — IT IS A BET THAT NOBODY ADDS A SECOND FUNCTION. The file's indentation is a property of the FILE;
# `sentenceBacksClaim`'s terminator is a property of the STATEMENT this mutant is about. Anchoring on the
# enclosing function makes a third and fourth helper harmless, and makes the guard fail loudly (not silently)
# if the function itself is renamed or restructured — which IS a reason to re-author.
#
# ⭐ RE-AUTHORED AGAIN 2026-08-14 (REVIEW-r128 §4), AND THE SECOND ROT IS THE SAME DEFECT AS THE FIRST, ONE
# INDENTATION LEVEL OVER AND IN THE PARAGRAPH ABOVE THIS ONE. The r127 repair replaced the one-tab uniqueness
# count with a structural anchor for the MUTATION — and left a THREE-tab uniqueness count (`^\t\t\treturn
# true$`) standing as the pre-check and the survivor assertion. `24GROUND-P16`'s fix added `dropsScopeAdjunct`,
# whose head loop returns `true` at three tabs, so the count became 2 and this mutant rotted AGAIN, on the very
# next commit that touched the file (`0d4c292b`), while its own comment was explaining why counting is not an
# anchor. **A lesson recorded in prose does not bind the lines the author did not think of as instances of it.**
# The count is now gone from this script entirely: both the pre-check and the survivor assertion anchor on the
# STATEMENT — the `if sentenceBacksClaim(...)` block in `ChunkBacksClaim`'s sentence loop — which is what they
# were always about. MEASURED at re-authoring: `--verify-applies` EXIT 1 (ROTTED) before, EXIT 0 after.
#
# ⭐ RE-AUTHORED A THIRD TIME 2026-10-12 (24CONF-P33), AND THIS ROT IS A DIFFERENT SHAPE FROM THE FIRST TWO:
# not a second instance of the same lexical pattern, but `ChunkBacksClaim`'s PER-SENTENCE LOOP ITSELF
# relocating. `sentenceBacksClaim`'s only caller used to be the bare `if sentenceBacksClaim(sentence, claim)`
# inside `(Veto).ChunkBacksClaim`'s own `for _, sentence := range splitSentences(chunkText)` loop; the veto
# was restructured (24GROUND-P30/ticket #8's entityGuard/claimContentFloor hoist, then the Entailer seam) so
# that loop now calls `v.factBacks`/`v.sentenceContradicts`, and `sentenceBacksClaim` is reached ONLY through
# `lexicalEntailer.Entails(_, premise, hypothesis)` — same statement, same fall-through, different enclosing
# function and different parameter names (`24GROUND-P41` names this exact relocation as a live safety gap in
# the OTHER direction: these guards go silently inert once a REAL entailer replaces `lexicalEntailer`). The
# mutation target (`sentenceBacksClaim`'s own fall-through) is unchanged and still correct — gates run against
# `defaultVeto == NewLexicalVeto()`, so `lexicalEntailer` is still what this gate exercises. Only the
# structural pre-check and survivor assertion, which named the OLD call site, needed to move to the new one.
set -eu
s=api/grounding/support.go

nfunc="$(grep -c '^func sentenceBacksClaim(' "${s}")"
nloop="$(grep -c -F '	if sentenceBacksClaim(premise, hypothesis) {' "${s}")"
if [ "${nfunc}" -ne 1 ] || [ "${nloop}" -ne 1 ]; then
    echo "gprj-c-refuse-the-world: expected exactly one 'func sentenceBacksClaim(' and one" >&2
    echo "                        'if sentenceBacksClaim(premise, hypothesis) {' (lexicalEntailer.Entails'" >&2
    echo "                        own call site) in ${s}; found ${nfunc} and ${nloop}. The veto has been" >&2
    echo "                        reshaped — re-author this mutant." >&2
    exit 1
fi

# From the function header to the `return true` at one tab immediately before its closing brace: that is
# sentenceBacksClaim's own fall-through. Every earlier `return` in the function is deeper-indented.
#
# `(?:(?!\n\}\n).)*` is a TEMPERED dot — it consumes anything EXCEPT a function-closing brace, so the scan
# cannot leave `sentenceBacksClaim` and find some other function's fall-through. Writing this as a plain
# non-greedy `.*?` is the bug that rotted the original in a different costume: it happens to match the right
# statement while the neighbouring function is below, and matches the WRONG one the moment the intended
# statement changes — which is exactly the state a post-condition exists to detect.
match='^func sentenceBacksClaim\((?:(?!\n\}\n).)*'
perl -0pi -e "s/(${match}\n)\treturn true\n\}/\${1}\treturn false\n}/sm" "${s}"

if perl -0ne "exit(/${match}\n\treturn true\n\}/sm ? 0 : 1)" "${s}"; then
    echo "gprj-c-refuse-the-world: sentenceBacksClaim still falls through to true — mutation did not apply." >&2
    exit 1
fi
if ! perl -0ne "exit(/${match}\n\treturn false\n\}/sm ? 0 : 1)" "${s}"; then
    echo "gprj-c-refuse-the-world: the refusing fall-through is not in place — mutation did not apply." >&2
    exit 1
fi
# The survivor assertion, anchored on the STATEMENT rather than on an indentation count — see the re-authoring
# note above; the count that used to stand here is what rotted this script the second time. Re-anchored a
# third time (2026-10-12) on lexicalEntailer.Entails' own call site — see the note above the pre-check.
if ! perl -0ne 'exit(/func \(lexicalEntailer\) Entails\(_ context\.Context, premise, hypothesis string\) \(Label, float64, error\) \{\n\tif sentenceBacksClaim\(premise, hypothesis\) \{\n\t\treturn LabelEntailment, 1, nil\n\t\}\n/s ? 0 : 1)' "${s}"; then
    echo "gprj-c-refuse-the-world: lexicalEntailer.Entails' 'return LabelEntailment' arm was flipped or" >&2
    echo "                        reshaped as well. This mutant must change ONE statement, or the RED" >&2
    echo "                        cannot be attributed." >&2
    exit 1
fi
if ! perl -0ne 'exit(/^func dropsFrontedAdjunct\((?:(?!\n\}\n).)*\n\treturn true\n\}/sm ? 0 : 1)' "${s}"; then
    echo "gprj-c-refuse-the-world: dropsFrontedAdjunct's fall-through was flipped as well — the very" >&2
    echo "                        collision that rotted this mutant, now made into an assertion. This" >&2
    echo "                        mutant must change ONE statement, or the RED cannot be attributed." >&2
    exit 1
fi
exit 0
