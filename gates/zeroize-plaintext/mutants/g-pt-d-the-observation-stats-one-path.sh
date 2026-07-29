#!/usr/bin/env sh
# MUTANT (G-PT-d) — THE MEASURED SHAPE. The observation asks about the main DB and answers for the mission.
#
# `WorkingPlaintextGone` walks `[]string{workPath}` instead of the working set. The DESTRUCTION still
# takes the sidecars, so the two halves disagree in the direction that matters: a scrub that got the file
# it aimed at and left the `-wal` behind is reported as a completed shred.
#
# This is not a hypothetical. MEASURED on a real mission scratch (prover pass 35 / 24SBOX-P1):
# `/Volumes/sc-*/work.db-wal`, 103032 bytes, mission canary present, with the main DB already gone — and
# a sandboxed compute job read it out and returned it as an answer. sqlite's write-ahead log holds
# committed mission content that has not been checkpointed into the main file.
#
# The line is plausible because the FUNCTION READS AS AN ANSWER ABOUT workPath. Its own parameter is one
# path; walking a derived list of four looks like defensive noise to anyone who has not been told what a
# WAL is. That is exactly how the sidecars got left out of the shred in v1.
#
# G-PT-d must go RED.
set -eu

perl -0pi -e 's#\Qfor _, p := range dbWorkingSet(workPath) {\E#for _, p := range []string{workPath} { // MUTANT g-pt-d: the sidecars are no longer looked for#' \
    services/knowledge/seal_db.go

# Verify against CODE.
if ! grep -qF 'MUTANT g-pt-d: the sidecars are no longer looked for' services/knowledge/seal_db.go; then
    echo "g-pt-d-the-observation-stats-one-path: mutation did not apply — the observation still walks the working set" >&2
    exit 1
fi

# Over-application: the DESTRUCTION's loop must be untouched. If it went too, the sidecars would be
# neither shredded nor looked for and the two halves would agree again — which is G-PT-b's mutant, not
# this one, and the disagreement is the whole subject here.
if ! grep -qF 'for _, p := range dbWorkingSet(path) {' services/knowledge/seal_db.go; then
    echo "g-pt-d-the-observation-stats-one-path: over-applied — the destruction's working set (G-PT-b) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'var dbSidecars = []string{"-wal", "-shm", "-journal"}' services/knowledge/seal_db.go; then
    echo "g-pt-d-the-observation-stats-one-path: over-applied — the sidecar list itself was disturbed" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "g-pt-d-the-observation-stats-one-path: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
exit 0
