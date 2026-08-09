#!/usr/bin/env sh
# MUTANT (G-COR-b) — ⭐ A VERDICT COMPUTED IS NOT A VERDICT PUBLISHED.
#
# The whole mechanism is present and correct: the corpus is attested from memory at the promotion, framed
# into the seal, split off at the decrypt, measured again at the reopen, compared as a struct, and
# corpusLossRefusal composes the operator's sentence with both counts and both digests in it. The one thing
# that does not happen is the refusal REACHING the caller — checkSealedMission drops it on the floor and
# OpenSealed answers nil.
#
# THIS IS THIS FAMILY'S MOST-REPEATED DEFECT, NOT AN INVENTED ONE. 24REC-P4 (a verdict computed and never
# published) and 24OPLOG-P1 (a message perfected and never delivered) are both live rows against this
# product, and seal_corpus.go's own comment cites the first of them as the reason it chose REFUSE over
# report. It is also the shape a "soften the refusal for now" change takes: one line, and every log line,
# every digest and every test of the mechanism itself still passes.
#
# G-COR-b must go RED — the box reopens over a corpus it sealed with three chunks and carries two, and says
# nothing. (G-COR-a goes red for the same reason; the delete arm gets this mutant because it is the arm
# whose failure is SILENCE about extent, which is docs/00 §3's "the system reports its own truth" exactly.)
# G-COR-c and G-COR-d must NOT: nothing an honest mission does passes through the dropped return.
set -eu

# ⚠️ ANCHOR RE-POINTED 2026-08-09 (REVIEW r70 §1, hand-back 1 of b69). The mutation is UNCHANGED in
# substance; only the statement it replaces moved. b69 added the 24SPILL-P30 index custody call to
# checkSealedMission, which HAS to run after the corpus comparison (a rebuild from an unchecked content table
# launders a tamper), so `return checkSealedCorpus(...)` became `if err := checkSealedCorpus(...); err != nil
# { return err }`. The builder measured, before reporting the rot, that the EQUIVALENT mutation applied by
# hand reds TestGCorB and ONLY TestGCorB; the reviewer re-measured it after re-pointing (⭐ REPAIR A ROT BY
# MEASURING THE PROPERTY, NEVER BY RE-POINTING A GREP ON FAITH — r46).
perl -0pi -e 's#\n\tif err := \QcheckSealedCorpus(ctx, sealedPath, sdb, st)\E; err != nil \{\n\t\treturn err\n\t\}\n#\n\t_ = checkSealedCorpus(ctx, sealedPath, sdb, st)\n#s' \
    services/knowledge/seal_corpus.go

# Verify against CODE.
if grep -qF 'if err := checkSealedCorpus(ctx, sealedPath, sdb, st); err != nil {' services/knowledge/seal_corpus.go; then
    echo "g-cor-b-the-corpus-verdict-is-computed-and-the-box-opens-anyway: mutation did not apply — the corpus verdict is still returned to the caller" >&2
    exit 1
fi
if ! grep -qF '_ = checkSealedCorpus(ctx, sealedPath, sdb, st)' services/knowledge/seal_corpus.go; then
    echo "g-cor-b-the-corpus-verdict-is-computed-and-the-box-opens-anyway: mutation did not apply — the corpus check is not being called at all, which is a different defect" >&2
    exit 1
fi

# OVER-APPLICATION, MEASURED AS PROPERTIES. THE VERDICT MUST STILL BE COMPUTED — that is the entire point of
# this mutant. If the comparison or the refusal had gone with the return, this would be "the check was
# deleted", which is a defect a reader notices.
if ! grep -qF 'if carried && attested != found {' services/knowledge/seal_corpus.go; then
    echo "g-cor-b-the-corpus-verdict-is-computed-and-the-box-opens-anyway: over-applied — the comparison itself is gone; this mutant must leave the verdict COMPUTED and only stop it being PUBLISHED" >&2
    exit 1
fi
if ! grep -qF 'return corpusLossRefusal(sealedPath, attested, found)' services/knowledge/seal_corpus.go; then
    echo "g-cor-b-the-corpus-verdict-is-computed-and-the-box-opens-anyway: over-applied — the refusal is no longer composed" >&2
    exit 1
fi
# The RECORD's verdict must still be published — a mutant that silenced both would be caught by
# gates/seal-checkpoint and would tell this unit nothing about its own arm.
if ! grep -qF 'if err := checkSealedRecord(ctx, sealedPath, sdb, st); err != nil {' services/knowledge/seal_corpus.go; then
    echo "g-cor-b-the-corpus-verdict-is-computed-and-the-box-opens-anyway: over-applied — the RECORD check's verdict was silenced too" >&2
    exit 1
fi
# And the statement this anchor now sits ABOVE must survive. If a future re-point swallowed the 24SPILL-P30
# index custody call along with the corpus return, this would be "two checks were deleted" and the arm would
# be red for a reason that is not this mutant's.
if ! grep -qF 'if err := st.takeCorpusIndexCustody(ctx, corpusIndexSeamOpen); err != nil {' services/knowledge/seal_corpus.go; then
    echo "g-cor-b-the-corpus-verdict-is-computed-and-the-box-opens-anyway: over-applied — the 24SPILL-P30 index custody call went with the corpus return" >&2
    exit 1
fi
# And OpenSealed must still be asking the question at all.
if ! grep -qF 'if err := checkSealedMission(context.Background(), sealedPath, sdb, st); err != nil {' services/knowledge/sealed_open.go; then
    echo "g-cor-b-the-corpus-verdict-is-computed-and-the-box-opens-anyway: over-applied — the reopen no longer asks the mission question" >&2
    exit 1
fi
exit 0
