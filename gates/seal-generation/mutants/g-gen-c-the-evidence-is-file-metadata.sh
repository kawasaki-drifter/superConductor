#!/usr/bin/env sh
# MUTANT (G-GEN-c) — THE SECOND-CHEAPEST GREEN: THE EVIDENCE IS FILE METADATA (CONTRACT.md §2 P3).
#
# ⭐ THE EVIDENCE THAT A STORE IS THIS MISSION'S NEWEST MUST BE SOMETHING THE MISSION WRITES, NOT A PROPERTY
# OF THE FILESYSTEM IT HAPPENS TO BE SITTING ON.
#
# This mutant does not remove anything. It ADDS the check a careful engineer reaches for first, because it
# is obvious, cheap, needs no format change and catches the finding's own measured attack: if the sealed
# store's mtime is behind the commitment's, someone put an older file here. It is the wrong fix, and the
# only arm in this unit that can tell is the one that exists for it.
#
# WHY A MUTANT THAT ADDS CODE IS THE ONLY WAY TO EXPRESS THIS. G-GEN-c guards a NEGATIVE — "the fix must not
# be keyed on metadata" — and a negative has no statement to delete. The mutation therefore reproduces the
# defect rather than removing the guard, which is gates/seal-checkpoint's
# `g-chk-a-the-checkpoint-is-taken-from-the-artefact-it-seals` shape: freeze the most likely wrong fix so the
# next engineer who reaches for it is caught by a mechanism instead of by a paragraph.
#
# WHAT IT COSTS IN THE FIELD, WHICH IS THE POINT. `cp`, `rsync`, `tar -x`, an APFS volume restore and every
# backup tool produce a file whose mtime bears no relation to the one it replaced. This fix refuses the
# operator who restored one file correctly, on a box docs/00 §5 gives no terminal — a brick bought with a
# backup, and the failure nobody would attribute to this round.
#
# G-GEN-c must go RED. G-GEN-a must NOT (it refuses either way, which is exactly the trap: the arm this fix
# was written for goes green and stays green). G-GEN-b/-d must NOT: an untouched seal writes the store and
# then the commitment milliseconds later, and a coherent restore back-dates every file together.
set -eu

# The tolerance is a full minute, deliberately generous: without it this mutant would refuse the ORDINARY
# reopen too (Seal writes the ciphertext first and the commitment second), G-GEN-b would go red as well, and
# the red would be "this fix is broken" rather than "this fix reads the copying tool instead of the mission".
perl -0pi -e 's#\Qimport "fmt"\E\n#import (\n\t"fmt"\n\t"os"\n\t"time"\n)\n#s' services/knowledge/seal_generation.go

perl -0pi -e 's#\Qfunc checkSealGeneration(sealedPath string, storeGen int64, c commitmentReading) error {\E\n\t\Qswitch {\E\n#func checkSealGeneration(sealedPath string, storeGen int64, c commitmentReading) error {\n\tif si, serr := os.Stat(sealedPath); serr == nil {\n\t\tif ci, cerr := os.Stat(commitmentPathFor(sealedPath)); cerr == nil {\n\t\t\tif si.ModTime().Add(time.Minute).Before(ci.ModTime()) {\n\t\t\t\treturn generationRefusal(sealedPath, storeGen, "it is OLDER ON DISK than the commitment beside it",\n\t\t\t\t\t"the sealed store at this path was last written more than a minute before the commitment "+\n\t\t\t\t\t\t"beside it, so the file standing here is not the one the newest seal wrote.")\n\t\t\t}\n\t\t}\n\t}\n\tswitch {\n#s' \
    services/knowledge/seal_generation.go

# Verify against CODE.
if ! grep -qF 'si.ModTime().Add(time.Minute).Before(ci.ModTime())' services/knowledge/seal_generation.go; then
    echo "g-gen-c-the-evidence-is-file-metadata: mutation did not apply — the metadata-keyed refusal is not in the tree" >&2
    exit 1
fi
if ! grep -qF 'os.Stat(commitmentPathFor(sealedPath))' services/knowledge/seal_generation.go; then
    echo "g-gen-c-the-evidence-is-file-metadata: mutation did not apply — the commitment's metadata is not being read" >&2
    exit 1
fi
if grep -qF 'import "fmt"' services/knowledge/seal_generation.go; then
    echo "g-gen-c-the-evidence-is-file-metadata: mutation did not apply — the import block was not rewritten, so this file cannot compile against os/time" >&2
    exit 1
fi

# Over-application, measured as properties. This mutant ADDS a wrong check; it must remove none of the right
# ones, or its red could be the missing comparison rather than the metadata.
if ! grep -qF 'case storeGen < c.gen:' services/knowledge/seal_generation.go; then
    echo "g-gen-c-the-evidence-is-file-metadata: over-applied — the real generation comparison was removed" >&2
    exit 1
fi
if ! grep -qF 'checkSealGeneration(sealedPath, gen, reading)' services/knowledge/seal_db.go; then
    echo "g-gen-c-the-evidence-is-file-metadata: over-applied — the reopen no longer calls the decision at all" >&2
    exit 1
fi
if ! grep -qF 'next := s.generation + 1' services/knowledge/seal_db.go; then
    echo "g-gen-c-the-evidence-is-file-metadata: over-applied — the generation no longer advances at Seal" >&2
    exit 1
fi
if ! grep -qF 'publishSealCommitment(s.sealedPath, s.key, next)' services/knowledge/seal_db.go; then
    echo "g-gen-c-the-evidence-is-file-metadata: over-applied — the commitment no longer carries the generation" >&2
    exit 1
fi
exit 0
