#!/bin/sh
# g22f — a SECOND storage engine.
#
# The appliance principle (docs/01 §7): one file the disk governor watches, one thing that can
# corrupt. "A second storage engine for a marginal win is how that becomes two things that can
# corrupt independently." This is the faithful regression from REPORT-L2.2 HOLE 1 — a separate
# vec file beside the store — made real: Open now materialises `<path>.vec`. Run from the repo root.
set -eu
f=services/knowledge/store.go

anchor='s := &Store{db: db}'
if ! grep -qF "$anchor" "$f"; then
	echo "g22f-second-file: anchor '$anchor' not found in $f" >&2
	exit 1
fi
if grep -qF 'MUTANT g22f-second-file' "$f"; then
	echo "g22f-second-file: already applied — refusing to double-apply" >&2
	exit 1
fi

perl -0777 -i -pe 's/(\ts := &Store\{db: db\}\n)/$1\tvdb, _ := sql.Open("sqlite", "file:"+path+".vec") \/\/ MUTANT g22f-second-file\n\t_, _ = vdb.Exec("CREATE TABLE IF NOT EXISTS vec(id TEXT)")\n/' "$f"

if ! grep -qF 'MUTANT g22f-second-file' "$f"; then
	echo "g22f-second-file: mutation did not apply — second-engine code not in $f" >&2
	exit 1
fi
