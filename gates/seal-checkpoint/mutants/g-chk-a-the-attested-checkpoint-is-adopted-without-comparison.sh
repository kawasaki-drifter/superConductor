#!/usr/bin/env sh
# MUTANT (G-CHK-a) — THE COMPARISON IS DELETED (CONTRACT.md §6 obligation 3, mutant 2 of 3).
#
# The checkpoint is still maintained by the record's writer, still captured inside Seal from memory, still
# framed into the plaintext, still split off at the decrypt, and still ADOPTED as the mark the mission
# continues from. The one thing that goes is the three lines that put it beside the record that actually
# arrived and refuse when they disagree.
#
# THIS IS THE SHAPE THE PROJECT HAS SHIPPED BEFORE AND IT HAS A NAME: ⭐ A VERDICT COMPUTED IS NOT A VERDICT
# PUBLISHED (24REC-P4, 24OPLOG-P1). Everything here computes. The evidence is carried, decoded and used —
# the box even continues from the attested value rather than from the table, which LOOKS like the careful
# thing to do — and no code ever asks whether the two agree. A reviewer reading this diff sees a checkpoint
# threaded end to end through five functions.
#
# It is also the plausible half of a two-commit fix: "wire the evidence" lands, "check the evidence" is left
# for the follow-up. gates/record-wiring was GREEN over a FALSE property for exactly this kind of reason.
#
# G-CHK-a must go RED. G-CHK-b/-c/-d must NOT: with no comparison there is nothing to refuse, so every
# honest mission round-trips.
set -eu

# ⚠️ NEWLINES AND TABS LIVE OUTSIDE \Q...\E — \Q quotes the backslash too, and a multi-line pattern that
# forgets it matches nothing at all.
perl -0pi -e 's#\t\Qif carried && attested != extent {\E\n\t\t\Qreturn recordLossRefusal(sealedPath, attested, extent)\E\n\t\Q}\E\n##s' \
    services/knowledge/sealed_open.go

# Verify against CODE.
if grep -qF 'if carried && attested != extent {' services/knowledge/sealed_open.go; then
    echo "g-chk-a-the-attested-checkpoint-is-adopted-without-comparison: mutation did not apply — the reopen still compares the attested checkpoint against the record" >&2
    exit 1
fi
if grep -qF 'return recordLossRefusal(sealedPath, attested, extent)' services/knowledge/sealed_open.go; then
    echo "g-chk-a-the-attested-checkpoint-is-adopted-without-comparison: mutation did not apply — the refusal is still reachable" >&2
    exit 1
fi

# Over-application, measured as properties. The claim is that the defect is EXACTLY the missing comparison:
# capture, framing, decode and adoption must all be found intact, or this mutant is one of the others.
if ! grep -qF 'mark, marked = s.recordMark()' services/knowledge/seal_db.go; then
    echo "g-chk-a-the-attested-checkpoint-is-adopted-without-comparison: over-applied — Seal no longer captures the mark" >&2
    exit 1
fi
# ⚠️ REPAIRED r66 (H-r46-1, found by REPORT-24SPILL-P29-builder.md §5). This read
# `grep -qF 'pt, err = encodeSealEnvelope(mark, pt); err != nil {'`; 24SPILL-P27 widened the encoder to
# `encodeSealEnvelope(mark, marked, next, pt)` so the literal stopped matching, and ALL FIVE MUTANTS OF THIS
# UNIT REPORTED ROTTED over a Seal that frames the checkpoint perfectly.
# ⭐ IT IS THE OVER-APPLY SELF-CHECK THAT ROTS, NOT THE MUTATION. The repair measures THE PROPERTY — the
# checkpoint `mark` is among the things Seal hands the envelope encoder — and is deliberately
# ORDER- AND ARITY-INDEPENDENT, so the next parameter this envelope grows cannot rot it again.
if ! perl -0ne 'exit(!(/encodeSealEnvelope\(([^)]*)\)/ && $1 =~ /(?:^|[\s,])mark(?:[\s,]|$)/))' \
        services/knowledge/seal_db.go; then
    echo "g-chk-a-the-attested-checkpoint-is-adopted-without-comparison: over-applied — the checkpoint is no longer framed into the sealed plaintext" >&2
    exit 1
fi
if ! grep -qF 'attested, carried := sdb.sealedCheckpoint()' services/knowledge/sealed_open.go; then
    echo "g-chk-a-the-attested-checkpoint-is-adopted-without-comparison: over-applied — the reopen no longer reads the attested checkpoint at all; it must still be READ and ADOPTED, only never checked" >&2
    exit 1
fi
if ! grep -qF 'st.adoptRecordMark(attested)' services/knowledge/sealed_open.go; then
    echo "g-chk-a-the-attested-checkpoint-is-adopted-without-comparison: over-applied — the attested mark is no longer adopted" >&2
    exit 1
fi
# recordExtent must still be measured: a mutation that stopped asking the record its own extent would have
# removed the other operand as well, and its red could be "the extent could not be measured".
if ! grep -qF 'extent, err := st.recordExtent(ctx)' services/knowledge/sealed_open.go; then
    echo "g-chk-a-the-attested-checkpoint-is-adopted-without-comparison: over-applied — the record's own extent is no longer measured" >&2
    exit 1
fi
exit 0
