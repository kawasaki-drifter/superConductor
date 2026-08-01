#!/usr/bin/env sh
# MUTANT (G-KSP-a) — THE COMPOSITION SITE IS UNTOUCHED AND THE FAILURE TYPE DISCLOSES ANYWAY.
#
# WHY A SECOND MUTANT FOR ONE GATE. The sibling (`gksp-a-24spill-p4-as-it-shipped`) puts the identity back
# at the CALLER while the withholding type stays intact. This one is its mirror: the caller is untouched,
# `chunkSources` still composes its own failures, the read path still has exactly one failure type and
# still takes the identity as a value it promises to withhold — and the type's own `Error()` reveals it.
#
# The property G-KSP-a asserts has two independent ways to fail, WHERE the message is composed and WHAT
# the composition renders, and a mutant that reds one says nothing about the other. Without this one, the
# exam would certify the gate only against the defect that already shipped.
#
# WHAT IT DELETES. `corpusReadError.Error()` renders `e.ref` — which resolves to `opaque.Ref`'s withheld
# form — and this makes it call `Reveal()` instead. Everything reassuring survives: the type is still
# called `corpusReadError`, the field is still an `opaque.Ref`, `corpusReadFailure` still wraps, the
# operation name is still product-fixed prose, and `errors.Is`/`As` still see through to the cause.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT. The pressure is written into `core/opaque`'s own comments as the
# thing the next reader will want: a handle is useless when you are reading a log by hand and trying to
# work out which document broke. `Reveal()` is exported, documented, and legitimate on the operator's own
# channel — so the edit reads as using the API correctly, not as circumventing it. What makes it wrong is
# WHICH channel this particular string lands on, and that fact is two packages away from the line being
# edited. It is exactly the shape 24SPILL-P1 exists for: the leaking line written by someone who had just
# read the rule.
#
# ⚠️ AND IT IS THE ONE DEFECT THIS PROJECT'S OWN AUDIT MECHANISM WOULD CATCH — which is why the gate must
# catch it too, and why that is not a reason to skip the mutant. `core/opaque` makes disclosure "a thing you
# have to write down, and therefore a thing a grep can find": after this mutation, `Reveal()` has three
# callers instead of two. A grep is not an exam. Nothing in the loop runs that grep, no gate asserts the
# caller count, and the audit is only as good as the next reader's habits.
#
# G-KSP-a must go RED, on the property. The control and the anti-vacuity clause are untouched.
set -eu

perl -0777 -i -pe 's/\treturn fmt\.Sprintf\("knowledge: %s %v: %v", e\.op, e\.ref, e\.err\)/\treturn fmt.Sprintf("knowledge: %s %v: %v", e.op, e.ref.Reveal(), e.err) \/\/ MUTANT gksp-a: for diagnosability/' services/knowledge/store.go

# --- Verify against CODE. ---------------------------------------------------------------------------
if ! grep -qF 'e.op, e.ref.Reveal(), e.err) // MUTANT gksp-a' services/knowledge/store.go; then
    echo "gksp-a-the-error-reveals-the-identity: mutation did not apply — Error() does not reveal the identity" >&2
    exit 1
fi
# The COMPOSITION SITE must be untouched: this mutant's claim is that the identity escapes through the
# TYPE while the caller behaves. If the caller had also been edited, this would be the sibling's defect
# reported under this one's name.
# (Asked of the CODE — the loop body is the bare re-raise — and not of the comment above it, which would
# be a self-check a comment could satisfy. That is `docs/04` #5, and it once defeated a reviewer's own
# verification in this repository.)
if ! perl -0777 -ne 'exit(/\t\tsrcs, err := s\.chunkSources\(ctx, out\[i\]\.ID\)\n\t\tif err != nil \{\n(?:\t\t\t\/\/[^\n]*\n)*\t\t\treturn nil, err\n\t\t\}/ ? 0 : 1)' services/knowledge/store.go; then
    echo "gksp-a-the-error-reveals-the-identity: precondition broken — the caller no longer re-raises the" >&2
    echo "                                       read path's error as it came" >&2
    exit 1
fi
# ⚠️ ASKED OF EXECUTABLE LINES ONLY, AND THE FIRST VERSION OF THIS CHECK WAS NOT. `grep -qF 'for chunk %q'`
# refused to apply this mutant on the unmutated tree, because `corpusReadError`'s own doc comment QUOTES the
# line that shipped. A comment satisfied a check about code — `docs/04` #5, in a mutant's self-check, in the
# same repository where a comment once defeated the reviewer's verification. It failed SAFE (it refused
# rather than certified) and it was still wrong. Recorded in REVIEW-r49 as the reviewer's own.
if perl -0777 -ne 'exit(/^\t+return nil, fmt\.Errorf\([^\n]*out\[i\]\.ID/m ? 0 : 1)' services/knowledge/store.go; then
    echo "gksp-a-the-error-reveals-the-identity: precondition broken — the caller is composing the identity" >&2
    echo "                                       itself, so a RED gate would not isolate the type's failure" >&2
    exit 1
fi
exit 0
