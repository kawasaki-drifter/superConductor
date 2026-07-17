#!/bin/sh
# g22a — the record-mutation path G2.2a forbids.
#
# The regression: someone adds a Delete method to the append-only record. The store's trigger
# would still ABORT the DELETE at runtime, but the *surface* — a door on the audit trail — is the
# thing G2.2a exists to forbid. "An audit trail you can edit is a diary." This mutant reintroduces
# the door as a real, compiling method (not a comment — the gate strips comments before scanning).
# Run from the repo root.
set -eu
f=services/knowledge/store.go

marker='func (s *Store) DeleteEnvelope('
if grep -qF "$marker" "$f"; then
	echo "g22a: DeleteEnvelope already present — refusing to double-apply" >&2
	exit 1
fi

cat >> "$f" <<'EOF'

// MUTANT g22a-add-delete-method: a record-mutation path — the regression G2.2a forbids.
func (s *Store) DeleteEnvelope(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM record WHERE id = ?", id)
	return err
}
EOF

if ! grep -qF "$marker" "$f"; then
	echo "g22a: mutation did not apply — DeleteEnvelope not in $f" >&2
	exit 1
fi
