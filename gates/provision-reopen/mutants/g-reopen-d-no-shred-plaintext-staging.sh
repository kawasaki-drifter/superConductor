#!/usr/bin/env sh
# MUTANT for G-REOPEN-d (a SEALED mission reopens SEALED — no corpus plaintext at rest).
# Deletes the shred of the plaintext staging corpus on the sealed reopen path. The served store is still
# sealed, but the ingestion program's plaintext corpus.db is left behind in the staging dir at rest — a
# real seal breach (docs/00 §3: no mission corpus plaintext survives at rest, run-dir OR staging-dir; the
# code comment right above the shred says exactly this).
# EFFECT: after a sealed ingest+reopen+shutdown, a corpus canary is readable in the clear -> G-REOPEN-d RED.
# (livegate: sealed boot needs hdiutil + ingest shells to the embedder.)
set -e
f="cmd/scd/main.go"
[ -f "$f" ] || { echo "mutant d: $f missing" >&2; exit 1; }
grep -qF 'knowledge.ShredCorpusFile(stagingCorpusPath)' "$f" || { echo "mutant d: shred call not found" >&2; exit 1; }

perl -0pi -e 's/\Qknowledge.ShredCorpusFile(stagingCorpusPath)\E/_ = stagingCorpusPath \/\/ MUTANT g-reopen-d: plaintext staging corpus NOT shredded (seal breach at rest)/' "$f"

if grep -qF 'knowledge.ShredCorpusFile(stagingCorpusPath)' "$f"; then echo "mutant d: shred still present after mutation" >&2; exit 1; fi
grep -qF 'MUTANT g-reopen-d' "$f" || { echo "mutant d: marker not present after mutation" >&2; exit 1; }
echo "mutant d applied: plaintext staging corpus no longer shredded"
