#!/usr/bin/env sh
# MUTANT for G-REOPEN-c (store reopen takes effect on the SERVED library without a restart).
# Deletes the in-process served-store pointer swap on a successful ingest — the reopen still runs (the
# staging corpus is opened), but s.store (read by handleLibrary) keeps the cold snapshot. Reproduces the
# pre-Q2 next-boot behaviour: "ingested" true only after a restart (docs/04 timestamp-lie).
# EFFECT: after a 200 ingest, GET /v1/library still carries none of the corpus -> G-REOPEN-c must go RED.
# (livegate: ingest shells to the resident embedder.)
set -e
f="cmd/scd/provision_ingest.go"
[ -f "$f" ] || { echo "mutant c: $f missing" >&2; exit 1; }
grep -qF 's.store.Store(newStore)' "$f" || { echo "mutant c: target 's.store.Store(newStore)' not found" >&2; exit 1; }

perl -0pi -e 's/\Qs.store.Store(newStore)\E/_ = newStore \/\/ MUTANT g-reopen-c: served store NOT swapped (next-boot timestamp-lie)/' "$f"

if grep -qF 's.store.Store(newStore)' "$f"; then echo "mutant c: swap still present after mutation" >&2; exit 1; fi
grep -qF 'MUTANT g-reopen-c' "$f" || { echo "mutant c: marker not present after mutation" >&2; exit 1; }
echo "mutant c applied: served-store swap removed"
