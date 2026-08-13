#!/usr/bin/env sh
# MUTANT (G-VCV-b) — the assembler REFUSES instead of CONSULTING: every `measured` citation is dropped and
# every self-cited claim is downgraded, whatever its chunk says.
#
# THE STORY, AND IT IS THE CHEAPEST GREEN AVAILABLE. `24GROUND-P12`'s census arm asks that no served
# `measured` citation be one the veto refuses. The laziest way to satisfy it is not to consult the veto at
# all but to refuse everything — and it would look like a fix: `docs/00:47`'s zero is reached, the live
# QX-1190 fabrication is gone, no fabricated footnote is served, the box "fails safe". It is the
# over-refusal wall `docs/01` §7 records as a real failure mode and `24GROUND-Q1` spent a whole arc on, and
# an appliance that cites nothing is useless in exactly the way `docs/00` §1 forbids.
#
# WHAT IT DELETES IS EXACTLY WHAT THE GATE GUARDS. `G-VCV-b`/`-d` are the ADMIT halves — the floors that
# make the census mean *"the veto is consulted"* rather than *"nothing is measured"*. The contract says so in
# terms: *"a fix that downgrades every self-cited claim greens `a` and `c` and reds `b` and `d` — it cannot
# pass."* This is that fix, and both floors must catch it: the answer floor (the verbatim claim still serves
# `measured` citing `fixture-known-1`) and the report floor (the backed line survives rather than becoming
# `UNKNOWN`).
#
# THE RESOLUTION AND FAIL-CLOSED ARMS ARE LEFT STANDING. Only the final consultation becomes a refusal, so a
# RED attributes to *the veto was not asked* and not to a wider demolition.
#
# `text` becomes unused once `ChunkBacksClaim` is not called with it, so its binding goes to `_` in the same
# edit — otherwise the package fails to COMPILE and the gate reds for a compile error rather than for the
# property, which certifies nothing.
#
# Verified against CODE, never comments: the anchors are the assignment and the return statement, matched
# with their punctuation, and the post-conditions assert the call is gone and the sibling paths remain.
set -eu
f=services/agent/backing.go

nask="$(grep -c 'return grounding.ChunkBacksClaim(text, claim)' "${f}")"
ntext="$(grep -c 'text, ok := b.texts\[id\]' "${f}")"
nresolve="$(grep -c 'grounding.ResolveCitation(cite, known)' "${f}")"
if [ "${nask}" -ne 1 ] || [ "${ntext}" -ne 1 ] || [ "${nresolve}" -ne 1 ]; then
    echo "gvcv-b-downgrade-every-self-cited-claim: expected exactly one ChunkBacksClaim consultation, one" >&2
    echo "                                         text lookup and one citation resolution in ${f}; found" >&2
    echo "                                         ${nask}, ${ntext} and ${nresolve}. backing.backs has" >&2
    echo "                                         been reshaped — re-author this mutant." >&2
    exit 1
fi

perl -pi -e 's/\treturn grounding\.ChunkBacksClaim\(text, claim\)/\treturn false/' "${f}"
perl -pi -e 's/\ttext, ok := b\.texts\[id\]/\t_, ok := b.texts[id]/' "${f}"

if grep -q 'ChunkBacksClaim(text, claim)' "${f}"; then
    echo "gvcv-b-downgrade-every-self-cited-claim: the veto consultation survived — mutation did not apply" >&2
    exit 1
fi
if grep -q 'text, ok := b.texts\[id\]' "${f}"; then
    echo "gvcv-b-downgrade-every-self-cited-claim: the now-unused binding survived; the package would fail" >&2
    echo "                                         to compile and the gate would red for the wrong reason." >&2
    exit 1
fi
if ! grep -q 'grounding.ResolveCitation(cite, known)' "${f}"; then
    echo "gvcv-b-downgrade-every-self-cited-claim: the citation RESOLUTION check was removed too. This" >&2
    echo "                                         mutant must leave it standing, or a RED cannot" >&2
    echo "                                         attribute to refusal-instead-of-consultation." >&2
    exit 1
fi
exit 0
