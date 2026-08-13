#!/usr/bin/env sh
# MUTANT (G-VCV-w/a) — a SECOND, more permissive backing test at the assembly, instead of asking the one
# home.
#
# THE STORY, AND IT IS THE PLAUSIBLE ONE. `grounding.ChunkBacksClaim` is the lexical veto, and it is
# expensive-looking, over-refuses paraphrases (`24GROUND-Q1`'s Wall B, measured) and is mid-redirect onto a
# meaning-aware axis. So someone at the assembly writes the "obvious" cheap local test instead — *the cited
# chunk exists in the backing, therefore it backs the claim* — and every symptom disappears: the box stops
# over-refusing, the honest answers come back, `G-VCV-b`/`-d`'s floors stay green, and the `24GROUND-P12`
# call site is still THERE in the diff. It is the same substitution the codebase has already caught twice by
# name — a second decider growing beside the one home.
#
# WHAT IT DELETES IS EXACTLY WHAT THE GATE GUARDS. `gates/grounding-support/CONTRACT.md` §2 makes
# `ChunkBacksClaim` *"the ONE home of that decision"*, and `gates/grounding-veto-coverage/CONTRACT.md` §2
# item 1 freezes it: *"A second, differently-behaved backing test introduced at the assembly is a contract
# breach, and the census arm `G-VCV-a` will catch it: it adjudicates with `ChunkBacksClaim` itself, so any
# second opinion that disagrees reds the gate."* This mutant is that breach, and the RED it must produce is
# the ONE thing no other mutant here proves: that the census's verdict comes from the product's own veto and
# not from a rule the gate re-implemented.
#
# NOTE WHAT SURVIVES. Coverage is untouched (the veto is still consulted for every measured citation, from
# both assemblers), the resolution check stands, the fail-closed miss stands. Only the ANSWER differs — which
# is why this mutant, unlike `gvcv-a`, cannot be caught by any arm that merely counts call sites.
#
# Verified against CODE, never comments: the anchor is the return statement with its punctuation, and the
# post-conditions assert the one home is no longer asked while the surrounding structure is intact.
set -eu
f=services/agent/backing.go

nask="$(grep -c 'return grounding.ChunkBacksClaim(text, claim)' "${f}")"
nsupplied="$(grep -c 'if !b.supplied {' "${f}")"
if [ "${nask}" -ne 1 ] || [ "${nsupplied}" -ne 1 ]; then
    echo "gvcv-w-second-backing-test: expected exactly one ChunkBacksClaim consultation and one supplied" >&2
    echo "                            guard in ${f}; found ${nask} and ${nsupplied}. backing.backs has" >&2
    echo "                            been reshaped — re-author this mutant." >&2
    exit 1
fi

perl -pi -e 's/\treturn grounding\.ChunkBacksClaim\(text, claim\)/\treturn text != ""/' "${f}"

if grep -q 'ChunkBacksClaim(text, claim)' "${f}"; then
    echo "gvcv-w-second-backing-test: the one home is still asked — mutation did not apply" >&2
    exit 1
fi
if ! grep -q 'return text != ""' "${f}"; then
    echo "gvcv-w-second-backing-test: the second, permissive backing test is not in place — mutation did" >&2
    echo "                            not apply." >&2
    exit 1
fi
if ! grep -q 'if !b.supplied {' "${f}"; then
    echo "gvcv-w-second-backing-test: the supplied guard was removed too. This mutant must change only the" >&2
    echo "                            VERDICT's source, or a RED cannot attribute to the second opinion." >&2
    exit 1
fi
exit 0
