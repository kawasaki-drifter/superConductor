#!/usr/bin/env sh
# MUTANT for G-REOPEN-f (a FAILED sealed reopen leaves the served store intact and serving).
# Reintroduces the exact 24PROV-P3 defect: close the currently-served store BEFORE writing/opening the new
# corpus. When the reopen then fails in its write/open window (corrupt staging corpus, or ENOSPC on the RAM
# scratch), s.Store points at a CLOSED sqlite handle — fail-NOT-closed, contradicting the code's own
# "the served store is left unchanged" claim. /v1/library, /v1/transparency and retrieval are down.
# EFFECT: after a forced reopen failure the served store errors "sql: database is closed" -> G-REOPEN-f RED.
set -e
f="services/knowledge/sealed_open.go"
[ -f "$f" ] || { echo "mutant f: $f missing" >&2; exit 1; }
grep -qF 'oldWork := s.sealed.WorkPath()' "$f" || { echo "mutant f: ReopenCorpus anchor not found" >&2; exit 1; }

perl -0pi -e 's/(\toldWork := s\.sealed\.WorkPath\(\))/\t_ = s.Store.Close() \/\/ MUTANT g-reopen-f: tear down served store BEFORE write\/open (24PROV-P3 fail-NOT-closed)\n$1/' "$f"

grep -qF 'MUTANT g-reopen-f' "$f" || { echo "mutant f: marker not present after mutation" >&2; exit 1; }
grep -qF '_ = s.Store.Close() // MUTANT g-reopen-f' "$f" || { echo "mutant f: early-close not inserted" >&2; exit 1; }
echo "mutant f applied: served store closed before the new corpus is validated"
