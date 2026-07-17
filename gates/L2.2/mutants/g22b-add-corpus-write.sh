#!/bin/sh
# g22b — a runtime corpus write path (the regression G2.2b forbids).
#
# docs/01 §8: read-only on the corpus is non-negotiable, because analysis/generated code that can
# write the corpus becomes a path to inject fabricated data into the evidentiary record. Ingestion
# is provisioning-time and separate; the serving process has no such door. This mutant adds one —
# a compiling AddChunk that INSERTs into corpus_chunk. Run from the repo root.
set -eu
f=services/knowledge/store.go

marker='func (s *Store) AddChunk('
if grep -qF "$marker" "$f"; then
	echo "g22b: AddChunk already present — refusing to double-apply" >&2
	exit 1
fi

cat >> "$f" <<'EOF'

// MUTANT g22b-add-corpus-write: a runtime corpus write path — the regression G2.2b forbids.
func (s *Store) AddChunk(ctx context.Context, c Chunk) error {
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO corpus_chunk (id, doc_id, text, provenance) VALUES (?, ?, ?, ?)",
		c.ID, c.DocID, c.Text, c.Provenance)
	return err
}
EOF

if ! grep -qF "$marker" "$f"; then
	echo "g22b: mutation did not apply — AddChunk not in $f" >&2
	exit 1
fi
