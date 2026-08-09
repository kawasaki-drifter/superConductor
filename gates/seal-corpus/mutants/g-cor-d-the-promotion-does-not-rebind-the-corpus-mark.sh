#!/usr/bin/env sh
# MUTANT (G-COR-d) — THE SEAL ATTESTS THE CORPUS OF A STORE TORN DOWN FORTY LINES AGO.
#
# THE BUILDER ASKED FOR THIS ONE AND PREDICTED IT WOULD NOT BE CAUGHT (REPORT-24SPILL-P28-builder.md
# H-b68-8): "If s.sealed.bindCorpusMark(st.corpusMark) were deleted from ReopenCorpus, the SealedDB would
# keep reporting the mark of a store torn down forty lines earlier … G-COR-d does not catch it (I checked
# the shape: its promotion advances the mark on the store object either way)."
#
# ⭐ MEASURE THE MUTATION, NEVER REASON IT. This mutant exists to settle that by running it. The reviewer's
# reading is the opposite: the *SealedDB*'s reader is the thing that stayed bound to the OLD store, and the
# old store's mark is corpus A's, so a Seal after a legitimate promotion of corpus B attests A over an image
# containing B, and the very next reopen REFUSES a mission nobody attacked. That is an availability defect
# on the routine provisioning path — docs/00 §3's "an unattended appliance that can destroy its own data on
# a misread signal is a worse failure than capture" — and G-COR-d is the arm that exists for it.
#
# G-COR-d must go RED. If it does not, this mutant has found a hole in §4's arms rather than in the code,
# the builder was right, and the reviewer owes an arm — recorded either way in REVIEW-r68.
#
# The DEFECT IS REAL EITHER WAY: it is the corpus's copy of the sentence 24SPILL-P25 wrote for the record
# mark, and the two lines sit adjacent in ReopenCorpus precisely so that forgetting one is visible. Deleting
# it is what a rebase or a "duplicate call" cleanup does.
set -eu

perl -0pi -e 's#\n\ts\.sealed\.bindCorpusMark\(st\.corpusMark\)##s' services/knowledge/sealed_open.go

# Verify against CODE. The definition of bindCorpusMark and OpenSealed's own call both contain the name, so
# the check is on the CALL COUNT in this file: two before (the promotion's and the first open's), one after,
# and the survivor must be the first open's.
if grep -qF 's.sealed.bindCorpusMark(st.corpusMark)' services/knowledge/sealed_open.go; then
    echo "g-cor-d-the-promotion-does-not-rebind-the-corpus-mark: mutation did not apply — the promotion still rebinds the corpus mark" >&2
    exit 1
fi
if ! grep -qF 'sdb.bindCorpusMark(st.corpusMark)' services/knowledge/sealed_open.go; then
    echo "g-cor-d-the-promotion-does-not-rebind-the-corpus-mark: over-applied — the FIRST open no longer binds a corpus mark either, which is a different defect (nothing would ever be attested)" >&2
    exit 1
fi

# OVER-APPLICATION, MEASURED AS PROPERTIES. Everything else about the promotion must be intact: this mutant
# forgets ONE line of the commit block.
if ! grep -qF 's.sealed.bindRecordMark(st.recordMark)' services/knowledge/sealed_open.go; then
    echo "g-cor-d-the-promotion-does-not-rebind-the-corpus-mark: over-applied — the RECORD mark's rebind went with it; that is 24SPILL-P25's line and gates/seal-checkpoint's subject" >&2
    exit 1
fi
if ! grep -qF 'st.adoptCorpusMark(promoted)' services/knowledge/sealed_open.go; then
    echo "g-cor-d-the-promotion-does-not-rebind-the-corpus-mark: over-applied — the promotion no longer establishes the mark at all; the point of this mutant is that it IS established and simply not published to the sealer" >&2
    exit 1
fi
if ! grep -qF 'corpus, corpusMarked = s.corpusMark()' services/knowledge/seal_db.go; then
    echo "g-cor-d-the-promotion-does-not-rebind-the-corpus-mark: over-applied — the seal no longer reads the bound mark" >&2
    exit 1
fi
if ! grep -qF 'if carried && attested != found {' services/knowledge/seal_corpus.go; then
    echo "g-cor-d-the-promotion-does-not-rebind-the-corpus-mark: over-applied — the comparison at the reopen was disturbed" >&2
    exit 1
fi
exit 0
