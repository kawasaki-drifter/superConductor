#!/usr/bin/env sh
# MUTANT (G-KS-f, second half) — THE ADMITTED CHUNK IS PUT IN THE KNOWN-SET AND NEVER SHOWN TO THE MODEL, AND
# NOTHING RECORDS THAT IT WENT.
#
# The admitting branch keeps its decision and its known-set write, and loses its context write. The chunk is
# in neither side of the partition: not in the model's context, not in `dropped`. It left without a trace.
#
# IT IS A REAL SHIPPABLE DEFECT AND THE WORST-BEHAVED KIND. The model is told (through `known`) that a label
# is citable, and never given the text behind it: every claim that would have rested on that chunk is either
# absent or scored ungrounded, and the operator's refusal record — the one channel built to explain a missing
# chunk — says nothing at all, because from `KnownSetForContext`'s point of view nothing was refused. That is
# `docs/00` §5 exactly: they cannot build software, so a loss with no record is a loss they cannot find.
#
# WHY IT IS NOT `g-ks-a-silent-drop` UNDER ANOTHER NAME, and the distinction is the reason G-KS-f asserts BOTH
# halves. That mutant keeps the chunk out of the context by REFUSING it and throws the RECORD away; this one
# keeps the record's branch untouched and drops the chunk out of the SHOWN side. The two are mirror images
# across the partition, and the arm that sees this one is the arm r42 added — until then, a chunk could
# vanish from the context with every gate in this unit green, because every arm asked about chunks that were
# REFUSED and this chunk never was.
#
# ONE ANCHOR (`H-b41-2`).
set -eu

f="services/guard/known_set.go"
[ -f "${f}" ] || { echo "g-ks-f-vanish-without-a-record: ${f} missing" >&2; exit 1; }

# THE ROT PRE-CHECK ANCHORS ON THE SAME TEXT THE SUBSTITUTION ANCHORS ON, AND THERE IS ONE OF EACH.
if [ "$(grep -cF 'context.WriteString(admitted[i].line)' "${f}")" != "1" ]; then
    echo "g-ks-f-vanish-without-a-record: the context write is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cF 'known[admitted[i].label] = true' "${f}")" != "1" ]; then
    echo "g-ks-f-vanish-without-a-record: the known-set write is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

BEFORE='context.WriteString(admitted[i].line)' \
AFTER='_ = admitted[i].line // MUTANT g-ks-f-vanish-without-a-record: known to the model, never shown to it' \
perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

grep -qF 'MUTANT g-ks-f-vanish-without-a-record' "${f}" || {
    echo "g-ks-f-vanish-without-a-record: marker absent" >&2; exit 1; }
# THE MUTATION LANDED WHERE IT WAS AIMED.
if [ "$(grep -cF 'context.WriteString(admitted[i].line)' "${f}")" != "0" ]; then
    echo "g-ks-f-vanish-without-a-record: the context write survived — the mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF '_ = admitted[i].line' "${f}")" != "1" ]; then
    echo "g-ks-f-vanish-without-a-record: the discard was not written exactly once" >&2
    exit 1
fi
# GUARD THE DIFF. The KNOWN-SET write must survive — that is what makes this a chunk the model is told about
# and never shown, rather than a chunk that was simply not admitted (which is pass 1's branch and has its own
# record). If `known` lost it too, the state would be legible from the answer site and G-KS-a would judge it.
if [ "$(grep -cF 'known[admitted[i].label] = true' "${f}")" != "1" ]; then
    echo "g-ks-f-vanish-without-a-record: over-applied — the known-set write was disturbed" >&2
    exit 1
fi
# NOTHING may start recording this chunk: the whole finding is that it goes UNRECORDED. Two recording
# branches, exactly as before, both in their own cases.
if [ "$(grep -cF 'dropped = append(dropped, DroppedChunk{' "${f}")" != "2" ]; then
    echo "g-ks-f-vanish-without-a-record: over-applied — a recording branch was disturbed" >&2
    exit 1
fi
# The DECISION must be untouched: this mutant changes what a SHOWN chunk does, never which chunks are shown.
if ! grep -qF 'if grounding.DerivedFrom(admitted[i].label, other) {' "${f}"; then
    echo "g-ks-f-vanish-without-a-record: over-applied — the collision predicate was disturbed" >&2
    exit 1
fi
if ! grep -qF 'case derived[i]:' "${f}"; then
    echo "g-ks-f-vanish-without-a-record: over-applied — the drop branch was disturbed" >&2
    exit 1
fi
if ! buildout=$(go build ./services/guard/ ./cmd/scd/ 2>&1); then
    echo "g-ks-f-vanish-without-a-record: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
