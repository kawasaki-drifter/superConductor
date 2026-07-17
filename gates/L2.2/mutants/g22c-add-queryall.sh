#!/bin/sh
# g22c — reintroduce an unbounded query VARIANT.
#
# G2.2c has a static half too: no `func (s *Store) ...All(` may exist, because an unbounded variant
# beside the bounded one is how the bound gets bypassed ("there is no unbounded variant"). This
# adds a compiling QueryAll — the exact escape hatch the gate forbids. Run from the repo root.
set -eu
f=services/knowledge/store.go

marker='func (s *Store) QueryAll('
if grep -qF "$marker" "$f"; then
	echo "g22c-add-queryall: QueryAll already present — refusing to double-apply" >&2
	exit 1
fi

cat >> "$f" <<'EOF'

// MUTANT g22c-add-queryall: an unbounded query variant — the escape hatch G2.2c's static half forbids.
func (s *Store) QueryAll(ctx context.Context) ([]envelope.Envelope, error) {
	return s.Query(ctx, Query{Limit: MaxLimit})
}
EOF

if ! grep -qF "$marker" "$f"; then
	echo "g22c-add-queryall: mutation did not apply — QueryAll not in $f" >&2
	exit 1
fi
