#!/bin/sh
# g22g — the regression G2.2g exists to catch, that G2.2a (a Go-source regex) CANNOT see.
#
# Someone removes the two append-only triggers from the schema — the actual runtime enforcement.
# No Go Update/Delete method is added, so G2.2a stays GREEN; but a raw connection to the file can
# now UPDATE/DELETE the audit trail. This is the "even raw SQL is refused" claim (store.go:99)
# going silently false at the DML level. Mutates CODE (the CREATE TRIGGER statements), not a
# comment. Run from the repo root.
set -eu
f=services/knowledge/store.go

if ! grep -qF 'CREATE TRIGGER IF NOT EXISTS record_no_update' "$f"; then
	echo "g22g: record_no_update trigger not present — cannot mutate; store.go changed shape" >&2
	exit 1
fi

# Neutralise both BEFORE triggers by renaming them to CREATE TABLE-of-a-throwaway so the DDL still
# parses and Open() still succeeds, but no BEFORE UPDATE / BEFORE DELETE trigger is installed.
# (A plain deletion of the lines would also work; this keeps the surrounding SQL string valid
# regardless of trailing-comma / statement-split details across the CREATE block.)
perl -0pi -e 's/CREATE TRIGGER IF NOT EXISTS record_no_update\s*\n\s*BEFORE UPDATE ON record\s*\n\s*BEGIN SELECT RAISE\(ABORT, .record is append-only \(docs\/02 L2\.2\).\); END;/-- MUTANT g22g-drop-triggers: record_no_update removed;/s' "$f"
perl -0pi -e 's/CREATE TRIGGER IF NOT EXISTS record_no_delete\s*\n\s*BEFORE DELETE ON record\s*\n\s*BEGIN SELECT RAISE\(ABORT, .record is append-only \(docs\/02 L2\.2\).\); END;/-- MUTANT g22g-drop-triggers: record_no_delete removed;/s' "$f"

if grep -qF 'BEFORE UPDATE ON record' "$f" || grep -qF 'BEFORE DELETE ON record' "$f"; then
	echo "g22g: mutation did not apply — the BEFORE triggers are still present in $f" >&2
	exit 1
fi
