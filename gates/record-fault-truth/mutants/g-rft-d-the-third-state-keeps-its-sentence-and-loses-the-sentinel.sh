#!/usr/bin/env sh
# MUTANT (G-RFT-d) — THE THIRD STATE KEEPS EVERY WORD OF ITS SENTENCE AND LOSES THE ONE DISCRIMINATOR.
#
# ⭐ A VERDICT COMPUTED IS NOT A VERDICT PUBLISHED. This is 24REC-P8's defect, reproduced against the NEW
# member of the published set: `attestationOutcome` still reaches its last line, still composes the whole
# 24REC-P11 paragraph, still hands it back — and no longer wraps it in `unattested`. So
# `errors.Is(err, ErrRecordUnattested)` stops holding, `cmd/scd/main.go:135`'s guard never fires,
# `recordFault` is never set, and the operator's five recordBacked surfaces stay up over a record the
# appliance has just told itself it cannot read.
#
# THE STORY, AND IT IS THE MOST SHIPPABLE OF THIS UNIT'S MUTANTS. Everything a human reviewer looks at is
# RIGHT. The sentence is there, in full, correct, and it reaches the log verbatim. A reviewer reading the
# diff sees a beautiful operator message and a `fmt.Errorf` — which is what the other ~40 error returns in
# this package are — and the `&unattested{...}` wrapper looks like the leftover of an earlier draft. It
# compiles; `gofmt` and `go vet` are clean; every non-gate test passes; the LOG LINE IS IDENTICAL. The only
# thing that changed is a type nobody reads, and the whole consequence rides on it.
#
# WHAT IT DELETES IS EXACTLY WHAT THE GATE GUARDS. G-RFT-d asks `publishable(err)` — which is
# `errors.Is(err, knowledge.ErrRecordUnattested)` and NOT a message match, because CONTRACT.md §2 says this
# unit does not get to choose the discriminator and `ErrRecordUnattested`'s own doc rejects prose matching
# by name. Under this mutation every third-state cell in d1 and every graded page in d2 goes `not-pub ✗`
# while the printed sentence is unchanged — which is precisely the reading a gate that matched on prose
# would have got wrong, and is why this mutant is the one that certifies the DISCRIMINATOR rather than the
# marking.
#
# ⚠️ IT MUST NOT TOUCH `unattestedf`. That is how every ordinary tamper verdict is minted; taking the
# sentinel off it would red G-RFT-a as well and this RED would attribute to "the sentinel is gone from the
# package" instead of "the third state is not in the published set". `unattestedf` is asserted intact after.
#
# Verified against CODE: the anchor is the CONSTRUCTION EXPRESSION and its closing brace, checked
# present-then-absent, with the bare form checked present and `unattestedf` checked surviving. No comment is
# consulted.
set -eu
f=services/knowledge/record_chain.go

open='return &unattested{fmt.Errorf("THE RECORD COULD NOT BE READ'
close='"cannot be read: %w", err)}'
bareopen='return fmt.Errorf("THE RECORD COULD NOT BE READ'
bareclose='"cannot be read: %w", err)'

if [ "$(grep -cF "${open}" "${f}")" -ne 1 ]; then
    echo "g-rft-d-the-third-state-keeps-its-sentence-and-loses-the-sentinel: attestationOutcome's third-" >&2
    echo "    state construction is not in ${f} in the shape this mutant rewrites (expected exactly 1" >&2
    echo "    occurrence of '${open}'). Re-author." >&2
    exit 1
fi
if [ "$(grep -cF "${close}" "${f}")" -ne 1 ]; then
    echo "g-rft-d-the-third-state-keeps-its-sentence-and-loses-the-sentinel: the construction's CLOSING" >&2
    echo "    brace is not in ${f} in the shape this mutant rewrites. The sentence has been reworded and" >&2
    echo "    this mutant must be re-anchored, not repaired by widening." >&2
    exit 1
fi
if [ "$(grep -cF 'return &unattested{fmt.Errorf(format, a...)}' "${f}")" -ne 1 ]; then
    echo "g-rft-d-the-third-state-keeps-its-sentence-and-loses-the-sentinel: unattestedf is not in ${f} in" >&2
    echo "    the shape this mutant asserts it leaves alone. Re-author." >&2
    exit 1
fi

perl -0pi -e 's/return &unattested\{fmt\.Errorf\("THE RECORD COULD NOT BE READ/return fmt.Errorf("THE RECORD COULD NOT BE READ/' "${f}"
perl -0pi -e 's/"cannot be read: %w", err\)\}/"cannot be read: %w", err)/' "${f}"

if grep -qF "${open}" "${f}"; then
    echo "g-rft-d-the-third-state-keeps-its-sentence-and-loses-the-sentinel: the wrapped construction" >&2
    echo "    survived — the mutation did not apply." >&2
    exit 1
fi
if [ "$(grep -cF "${bareopen}" "${f}")" -ne 1 ]; then
    echo "g-rft-d-the-third-state-keeps-its-sentence-and-loses-the-sentinel: the unwrapped construction is" >&2
    echo "    not there either — the edit landed somewhere unintended." >&2
    exit 1
fi
if [ "$(grep -cF "${bareclose}" "${f}")" -ne 1 ]; then
    echo "g-rft-d-the-third-state-keeps-its-sentence-and-loses-the-sentinel: the closing brace was not" >&2
    echo "    removed (or was removed more than once) — the file will not compile and a build failure is" >&2
    echo "    not a gate verdict." >&2
    exit 1
fi
# THE SENTENCE MUST BE INTACT. If this mutant changed a word of it, the RED could be read as "the operator's
# message moved" rather than "the classification stopped being published", and that is the whole point.
if ! grep -qF 'SO IT CANNOT BE ATTESTED (24REC-P11)' "${f}"; then
    echo "g-rft-d-the-third-state-keeps-its-sentence-and-loses-the-sentinel: the operator's sentence did" >&2
    echo "    not survive. This mutant must change the TYPE and nothing else." >&2
    exit 1
fi
# EVERY ORDINARY TAMPER VERDICT MUST STILL CARRY THE SENTINEL, or the RED does not attribute.
if [ "$(grep -cF 'return &unattested{fmt.Errorf(format, a...)}' "${f}")" -ne 1 ]; then
    echo "g-rft-d-the-third-state-keeps-its-sentence-and-loses-the-sentinel: unattestedf lost the sentinel" >&2
    echo "    too. This mutant must remove the THIRD STATE from the published set, nothing else." >&2
    exit 1
fi
exit 0
