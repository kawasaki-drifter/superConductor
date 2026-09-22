#!/usr/bin/env sh
# MUTANT (G-L57-d) — a `/v1/worthalook` row grows a `chunk_id` field, merging its shape with a
# citation object.
#
# P6 (docs/design/L5.7-unified-shell.md): worth-a-look is "structurally separate" from citations — a
# client cannot merge the two lists by accident and have it typecheck. G-L57-d asserts the wire
# itself keeps them apart: a worth-a-look row carries `why`/`kind` and no `chunk_id`; a citation
# carries `chunk_id` and no `why`. Adding `chunk_id` to walRow (cmd/scd/worthalook.go) is exactly the
# convergence the property forbids — a client could then start treating a worth-a-look entry as if
# it resolved the way a citation does, which it does not (it is Tier-2 salience, not an evidenced
# claim).
#
# RE-AUTHORED 2026-09-22 (reviewer, r194): ROTTED by R3-1's wire fix (`gates/worthalook-resolve`),
# which added a `DocID` field to walRow and to its population literal — the old anchors (four fields,
# no DocID) stopped matching entirely, so `--verify-applies` refused loudly rather than silently
# passing. Anchors updated to the current five-field shape (id/kind/class/why/doc_id); the mutation
# itself is unchanged — it still only ever ADDS `chunk_id`, never touches `doc_id`, so it stays
# orthogonal to G-WALR-a/b's property (gates/worthalook-resolve/CONTRACT.md §2's compatibility note).
set -eu

python3 - <<'PY'
import pathlib
p = pathlib.Path("cmd/scd/worthalook.go")
src = p.read_text()

old_struct = ('type walRow struct {\n'
              '\tID    string `json:"id"`\n'
              '\tKind  string `json:"kind"`\n'
              '\tClass string `json:"class"`\n'
              '\tWhy   string `json:"why"`\n'
              '\tDocID string `json:"doc_id,omitempty"`\n'
              '}\n')
new_struct = ('type walRow struct {\n'
              '\tID      string `json:"id"`\n'
              '\tChunkID string `json:"chunk_id,omitempty"`\n'
              '\tKind    string `json:"kind"`\n'
              '\tClass   string `json:"class"`\n'
              '\tWhy     string `json:"why"`\n'
              '\tDocID   string `json:"doc_id,omitempty"`\n'
              '}\n')
if old_struct not in src:
    raise SystemExit("g-l57-d-merged-shape: struct anchor not found")
src = src.replace(old_struct, new_struct, 1)

old_pop = ('\t\t\t\trows = append(rows, walRow{\n'
           '\t\t\t\t\tID:    sf.Entry.ID,\n'
           '\t\t\t\t\tKind:  string(sf.Entry.Kind),\n'
           '\t\t\t\t\tClass: string(sf.Entry.Class),\n'
           '\t\t\t\t\tWhy:   sf.Why,\n'
           '\t\t\t\t\tDocID: resolveWorthALookDocID(sf.Entry, docIDByChunk),\n'
           '\t\t\t\t})\n')
new_pop = ('\t\t\t\trows = append(rows, walRow{\n'
           '\t\t\t\t\tID:      sf.Entry.ID,\n'
           '\t\t\t\t\tChunkID: sf.Entry.ID,\n'
           '\t\t\t\t\tKind:    string(sf.Entry.Kind),\n'
           '\t\t\t\t\tClass:   string(sf.Entry.Class),\n'
           '\t\t\t\t\tWhy:     sf.Why,\n'
           '\t\t\t\t\tDocID:   resolveWorthALookDocID(sf.Entry, docIDByChunk),\n'
           '\t\t\t\t})\n')
if old_pop not in src:
    raise SystemExit("g-l57-d-merged-shape: population anchor not found")
src = src.replace(old_pop, new_pop, 1)

p.write_text(src)
onDisk = p.read_text()
if new_struct not in onDisk or new_pop not in onDisk:
    raise SystemExit("g-l57-d-merged-shape: mutation did not persist to disk")
PY
exit 0
