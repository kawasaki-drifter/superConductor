#!/usr/bin/env sh
# MUTANT (G-ABS-a) — THE EVIDENCE HALF: THE COMMITMENT IS PUBLISHED, AND IT IS PUBLISHED WHERE NOTHING
# LOOKS.
#
# `publishSealCommitment` writes to `<store>.mission-commitment`; `missionWasSealedHere` still reads
# `<store>.mission`. Every seal still succeeds, every legitimate reopen still round-trips, every first
# provision still provisions — and the one question the artefact exists to answer is answered "no mission
# was ever sealed here" for every mission that ever was. The box returns to `rows=0 verifyErr=<nil>`
# with the whole of the fix present in the tree.
#
# THIS IS NOT A HYPOTHETICAL SHAPE IN THIS REPOSITORY. 24ZERO-P2 was a DESTROY and an OBSERVATION keyed by
# two spellings of the same string, and `commitmentPathFor` exists — with a comment saying so — precisely
# because this file has a publish and a read in exactly that relationship. This mutant is the defect that
# comment claims to prevent, and it is the one a later refactor introduces for free: change a suffix at one
# of two call sites and every gate that does not cross a WRITE with a READ stays green.
#
# It is also the mutant that separates the two halves of G-ABS-a. Its sibling
# (g-abs-a-absent-store-is-still-a-first-provision) deletes the CONSULTATION; this one leaves the
# consultation and deletes the EVIDENCE. A fix could be re-broken in either direction independently.
#
# G-ABS-a must go RED.
set -eu

perl -0pi -e 's#(func publishSealCommitment.*?)\tpath := commitmentPathFor\(sealedPath\)#${1}\tpath := sealedPath + ".mission-commitment"#s' \
    services/knowledge/seal_commitment.go

# Verify against CODE, and verify BOTH SIDES — the point of this mutant is the divergence, so a check that
# only saw the write would report success over a mutation that had (say) moved both.
if ! grep -qF 'path := sealedPath + ".mission-commitment"' services/knowledge/seal_commitment.go; then
    echo "g-abs-a-commitment-published-under-a-name-nothing-reads: mutation did not apply — the publish still uses commitmentPathFor" >&2
    exit 1
fi
# ⚠️ REPAIRED r66 (H-r46-1). This counted `path := commitmentPathFor(sealedPath)` and required exactly ONE
# survivor. 24SPILL-P27 split the reader out as `readSealCommitment` and 24SPILL-P29 split the write half out
# as `publishCommitmentPlaintext` — and the builder's comment above that split QUOTES the anchor line to
# explain why it must stay put, so the literal now appears three times (one comment, one write, one read) and
# twice after the mutation. ⭐ A COUNT OVER A LITERAL COUNTS COMMENTS TOO. The property was never an
# arithmetic one: it is that THE WRITE MOVED AND THE READ DID NOT, so it is measured inside the reader's own
# body, where a doc comment cannot reach it.
if ! perl -0ne 'exit(!(/^func readSealCommitment\b.*?\n\}/sm && $& =~ /commitmentPathFor\(sealedPath\)/))' \
        services/knowledge/seal_commitment.go; then
    echo "g-abs-a-commitment-published-under-a-name-nothing-reads: the READ side is not where this mutant needs it —" >&2
    echo "  readSealCommitment must still compute its path through commitmentPathFor. A mutation that moved BOTH" >&2
    echo "  spellings is not this defect: the point of this mutant is the DIVERGENCE between writer and reader." >&2
    exit 1
fi
# And exactly one writer moved — measured on the mutated name, which no comment in the tree carries.
if [ "$(grep -cF 'path := sealedPath + ".mission-commitment"' services/knowledge/seal_commitment.go)" != "1" ]; then
    echo "g-abs-a-commitment-published-under-a-name-nothing-reads: the mutation landed at more than one site" >&2
    exit 1
fi

# Over-application, measured as properties.
#
# 1. The read must still HAPPEN, and still be the Lstat-first read: this mutant is about the name, not
#    about the check (24PROV-P5 — a dangling symlink is not an absence, and that rule is a different arm's).
if ! grep -qF 'if _, lerr := os.Lstat(path); lerr != nil {' services/knowledge/seal_commitment.go; then
    echo "g-abs-a-commitment-published-under-a-name-nothing-reads: over-applied — missionWasSealedHere's entry check was disturbed" >&2
    exit 1
fi
# 2. The publish must still be CALLED from Seal, and still be the whole temp-then-rename write: a mutation
#    that stopped the write happening at all is g-abs-a's sibling wearing this name.
# ⚠️ REPAIRED r66 (H-r46-1, and it is REPORT-24SPILL-P29-builder.md §5 that found it). This read
# `grep -qF 'publishSealCommitment(s.sealedPath, s.key)'`; 24SPILL-P27 widened the call to
# `(s.sealedPath, s.key, next)` and the trailing `)` made the two-argument literal stop being a substring,
# so this check accused a Seal that publishes perfectly and ALL SIX MUTANTS OF THIS UNIT REPORTED ROTTED.
# ⭐ IT IS THE OVER-APPLY SELF-CHECK THAT ROTS, NOT THE MUTATION — so the repair MEASURES THE PROPERTY (the
# seal path calls the publisher) instead of re-pointing the grep at today's argument list, which would rot
# again at the next parameter.
if ! grep -qE '(^|[^[:alnum:]_])publishSealCommitment\(' services/knowledge/seal_db.go; then
    echo "g-abs-a-commitment-published-under-a-name-nothing-reads: over-applied — Seal no longer publishes at all" >&2
    exit 1
fi
if ! grep -qF 'os.Rename(tmpName, path)' services/knowledge/seal_commitment.go; then
    echo "g-abs-a-commitment-published-under-a-name-nothing-reads: over-applied — the temp-then-rename publish was disturbed" >&2
    exit 1
fi
# 3. The consultation in the open must survive — otherwise this mutant proves nothing about the READ.
if ! grep -qF 'missionWasSealedHere(sealedPath, key)' services/knowledge/seal_db.go; then
    echo "g-abs-a-commitment-published-under-a-name-nothing-reads: over-applied — the absent-store arm no longer consults the commitment" >&2
    exit 1
fi
exit 0
