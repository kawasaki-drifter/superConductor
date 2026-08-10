#!/usr/bin/env sh
# MUTANT (G-IMG-b) — ⭐ THE MOST IMPORTANT MUTANT IN THIS DIRECTORY, AND IT IS THE BUILDER'S, NOT THE
# REVIEWER'S.
#
# `gates/seal-image/CONTRACT.md` §6.8's first owed mutant, filed as `H-dry75-4` in
# `REPORT-frontier-dry-builder-ebbeb06b.md` §2 Q1 — ⭐ THE BUILDER FOUND THIS BLIND FIX IN A PASS WHERE IT
# BUILT NOTHING, AND SAID SO IN WRITING BEFORE A GATE EXISTED TO HIDE IT IN. It is not a broken fix and it
# is not a strawman: it is a COHERENT one that closes nothing.
#
# WHAT IT DOES. `parseCertify` stops reading `sqlite_schema`'s rows and asks `PRAGMA schema_version`
# instead. Everything else is untouched — the bytes are still materialised (`certifySealedImage` still
# takes `pt`, not a path), the DSN is still `?mode=ro&immutable=1`, the copy is still shredded whether or
# not the check passed, and the refusal is still joined after the plaintext is destroyed.
#
# WHY A REAL PERSON SHIPS THIS, AND WHY IT SURVIVES REVIEW. It satisfies EVERY WORD of `24SPILL-P36` (P-a):
# a fresh connection, before the encrypt, `O(1)` instead of `O(schema)`, never the live handle. It is the
# canonical "is this file a database" one-liner. It is CHEAPER than the shipped check on every seal. And
# `PRAGMA schema_version` is *named in the schema header* — asking for it feels like asking sqlite to read
# the very page a forged `sqlite_schema` row lives on.
#
# ⭐ AND IT IS 100 % BLIND, MEASURED TWICE. `p36_seal_parse_probe_test.go`'s matrix, re-run by the builder
# at the fix's own HEAD: over the forged image `sql.Open` alone answers CLEAN and `PRAGMA schema_version`
# answers CLEAN, while `db.Ping()`, `SELECT count(*) FROM sqlite_schema`, `PRAGMA quick_check`, `PRAGMA
# integrity_check` and `knowledge.Open` all ERROR. sqlite DEFERS the schema parse until something needs it,
# and `schema_version` reads a 4-byte word out of the database header — it never touches the schema rows,
# so the disagreement between a row's `type` cell and its `sql` cell is never noticed.
#
# WHAT IT COSTS is §2 P2 in full: the seal says nothing, and the next boot refuses over an artefact that is
# perfectly authentic. ⭐ THE SEAL LAUNDERS CORRUPTION INTO AUTHENTICITY, with a check in front of it.
# **If `G-IMG-b` does not red this, §2 P2 is words rather than a mechanism.**
set -eu
f=services/knowledge/seal_image.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
	rows, qerr := db.QueryContext(context.Background(), `SELECT type, name FROM sqlite_schema`)
	if qerr != nil {
		return unopenableImage()
	}
	defer func() { _ = rows.Close() }()

	declared := map[string]bool{}
	for rows.Next() {
		var kind, name string
		if serr := rows.Scan(&kind, &name); serr != nil {
			return unopenableImage()
		}
		if kind == "table" {
			declared[name] = true
		}
	}
	if rerr := rows.Err(); rerr != nil {
		return unopenableImage()
	}
	for _, want := range applianceDataTables {
		if !declared[want] {
			return fmt.Errorf("knowledge: THE IMAGE THIS SEAL WAS ABOUT TO ENCRYPT IS NOT THIS MISSION'S "+
				"DATABASE: it parses, and it does not declare the table this appliance keeps its %s in "+
				"(24SPILL-P36). %s", missionTableRole(want), imageRecoveryAdvice())
		}
	}
	return nil
}
GOEOF
cat >"${new}" <<'GOEOF'
	// MUTANT (24SPILL-P36, the O(1) shape — H-dry75-4): the schema COOKIE is what sqlite bumps whenever
	// the schema changes, and reading it is the canonical one-statement "is this file a database?". It is
	// a 4-byte word in the header, so it is O(1) rather than O(schema), and it costs the seal nothing on a
	// large mission. A fresh connection, before the encrypt, never the live handle — every word of
	// 24SPILL-P36 (P-a).
	var cookie int64
	if serr := db.QueryRowContext(context.Background(), `PRAGMA schema_version`).Scan(&cookie); serr != nil {
		return unopenableImage()
	}
	return nil
}
GOEOF

if ! grep -qF 'SELECT type, name FROM sqlite_schema' "${f}"; then
    echo "g-img-b-the-parse-is-asked-as-pragma-schema_version: the schema-row read this mutant replaces is" >&2
    echo "    not in ${f}. Re-author against the current shape." >&2
    exit 1
fi
# ⚠️ MATCHED AGAINST CODE, NOT AGAINST PROSE. `PRAGMA schema_version` is NAMED IN certifySealedImage's
# OWN DOC COMMENT — as the blind check this mutant is about — so a bare grep for the string finds the
# comment and reports the product already mutated. That is `docs/04` #5, a self-check fooled by a comment,
# and it fired here on the first run.
cookie_stmt='db.QueryRowContext(context.Background(), `PRAGMA schema_version`)'
if grep -qF "${cookie_stmt}" "${f}"; then
    echo "g-img-b-the-parse-is-asked-as-pragma-schema_version: the product ALREADY asks for the schema" >&2
    echo "    cookie in code here, so this mutation would change nothing (docs/04 #3)." >&2
    exit 1
fi

OLD="$(cat "${old}")" NEW="$(cat "${new}")" perl -0e '
  my $path = shift;
  open my $in, "<", $path or die "open $path: $!";
  local $/; my $c = <$in>; close $in;
  my $old = $ENV{OLD};
  my $i = index($c, $old);
  die "anchor not found\n" if $i < 0;
  die "anchor not unique\n" if index($c, $old, $i + 1) >= 0;
  substr($c, $i, length($old)) = $ENV{NEW};
  open my $out, ">", $path or die "write $path: $!";
  print $out $c; close $out;
' "${f}"

# --- Verify against CODE, both halves -------------------------------------------------------------
if grep -qF 'SELECT type, name FROM sqlite_schema' "${f}"; then
    echo "g-img-b-the-parse-is-asked-as-pragma-schema_version: the schema-row read is STILL there — the" >&2
    echo "    mutation did not apply, and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
if ! grep -qF "${cookie_stmt}" "${f}"; then
    echo "g-img-b-the-parse-is-asked-as-pragma-schema_version: the cookie read is NOT in ${f} — the" >&2
    echo "    mutation did not apply." >&2
    exit 1
fi
# ⭐ EVERYTHING ELSE MUST SURVIVE, AND THAT IS WHAT MAKES THE RED ATTRIBUTABLE TO THE *STATEMENT*. This
# mutant changes WHICH QUESTION IS ASKED and nothing else: the check still runs, still on the BYTES, still
# on a materialised copy, still with the spill-free DSN, still shredded either way. A red with the check
# deleted would be a different mutant and would say nothing about the statement.
if ! grep -qF 'func certifySealedImage(pt []byte, workPath string) error {' "${f}"; then
    echo "g-img-b-the-parse-is-asked-as-pragma-schema_version: certifySealedImage no longer takes the" >&2
    echo "    BYTES. This mutant must leave 24SPILL-P36's other half exactly as the fix left it." >&2
    exit 1
fi
if ! grep -qF 'cerr := parseCertify(check)' "${f}"; then
    echo "g-img-b-the-parse-is-asked-as-pragma-schema_version: the certification is no longer REACHED, so" >&2
    echo "    a red would be attributable to its absence and not to the statement it asks." >&2
    exit 1
fi
if ! grep -qF '?mode=ro&immutable=1' "${f}"; then
    echo "g-img-b-the-parse-is-asked-as-pragma-schema_version: the spill-free DSN is gone; a red could" >&2
    echo "    then be requireNoPlaintextSurvives rather than the parse." >&2
    exit 1
fi
if ! grep -qF 'return errors.Join(cerr, shredFile(check))' "${f}"; then
    echo "g-img-b-the-parse-is-asked-as-pragma-schema_version: the materialised copy is no longer shredded" >&2
    echo "    unconditionally, so a red could be the scratch rather than the parse." >&2
    exit 1
fi
if ! grep -qF 'ierr := certifySealedImage(pt, s.workPath)' services/knowledge/seal_db.go; then
    echo "g-img-b-the-parse-is-asked-as-pragma-schema_version: Seal no longer certifies the image at all." >&2
    exit 1
fi
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-img-b-the-parse-is-asked-as-pragma-schema_version: the mutated tree DOES NOT BUILD, so any red" >&2
    echo "    is a compile error and not the gate (REVIEW-r75's law)." >&2
    go build ./cmd/scd >&2 || true
    exit 1
fi
