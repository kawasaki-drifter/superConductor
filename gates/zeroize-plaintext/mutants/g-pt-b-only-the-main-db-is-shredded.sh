#!/usr/bin/env sh
# MUTANT (G-PT-b, second half) — THE SIDECARS ARE LEFT BEHIND. The original crypto-shred hole, restored.
#
# The destruction walks the main path alone. The OBSERVATION is untouched and still walks the full working
# set, which is what makes this mutant honest: it deletes the DESTRUCTION of the sidecars, not the
# project's knowledge that they exist.
#
# It is the v1 defect verbatim (`docs/00` §3, and the comment on shredDBFiles): sqlite writes committed
# pages to `-wal`/`-shm`/`-journal`, so shredding `work.db` and stopping leaves the mission's content
# recoverable beside it. MEASURED on a real mission scratch: `work.db-wal`, 103032 bytes, mission canary
# present, with the main DB already gone — and a sandboxed compute job read it out (24SBOX-P1). The
# sidecar is not debris beside the plaintext; it IS the plaintext.
#
# `for _, p := range []string{path}` is also exactly what a well-meant "simplify this" produces: the helper
# looks like path-building ceremony next to a loop that only ever seems to matter for the main file.
#
# G-PT-b must go RED.
set -eu

perl -0pi -e 's#\Qfor _, p := range dbWorkingSet(path) {\E#for _, p := range []string{path} { // MUTANT g-pt-b: the sidecars are no longer destroyed#' \
    services/knowledge/seal_db.go

# Verify against CODE.
if ! grep -qF 'MUTANT g-pt-b: the sidecars are no longer destroyed' services/knowledge/seal_db.go; then
    echo "g-pt-b-only-the-main-db-is-shredded: mutation did not apply — the destruction still walks the working set" >&2
    exit 1
fi

# Over-application: the OBSERVATION's loop must be untouched — it is G-PT-d's subject, and if it went too
# this mutant would red G-PT-d and G-PT-b together while certifying neither cleanly. The dbSidecars list
# and the working-set helper must both survive, or the sidecars stop existing as a concept rather than
# stopping being destroyed.
if ! grep -qF 'for _, p := range dbWorkingSet(workPath) {' services/knowledge/seal_db.go; then
    echo "g-pt-b-only-the-main-db-is-shredded: over-applied — the observation's working set (G-PT-d) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'var dbSidecars = []string{"-wal", "-shm", "-journal"}' services/knowledge/seal_db.go; then
    echo "g-pt-b-only-the-main-db-is-shredded: over-applied — the sidecar list itself was disturbed" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "g-pt-b-only-the-main-db-is-shredded: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
exit 0
