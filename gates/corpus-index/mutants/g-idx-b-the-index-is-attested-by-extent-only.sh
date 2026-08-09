#!/usr/bin/env sh
# MUTANT (G-IDX-b) — ⭐ THE INDEX IS ATTESTED BY ITS EXTENT, AND A REPOINT CHANGES NO EXTENT ANYWHERE.
#
# CONTRACT.md §6.5's first owed mutant, in the direction that MATTERS. The against-content check is replaced
# by a count: how many documents the index holds against how many chunks the attested corpus holds. That is
# a real integrity check, it is cheap, it is the shape 24SPILL-P28 itself uses one structure over, and it
# catches the DELETE — G-IDX-a stays GREEN, and that is the point, not an accident.
#
# IT DOES NOT CATCH THE REPOINT. Re-pointing an index entry from one attested rowid to another changes no
# count in any table, so the counts agree, no divergence is found, nothing is rebuilt and nothing is
# reported — and the box answers the victim's own sentence out of the document the attacker chose, with
# genuine provenance, correctly cited. G-IDX-b must go RED, ALONE.
#
# ⭐ THIS IS WHY CONTRACT.md §2 RUNS BOTH ARMS. An attestation of EXTENT catches suppression and not
# selection; the two failures are not the same failure, and a fix that bought one and left the other would
# pass a unit gated on the finding's headline. Under P1 the box says it does not know. Under P2 it answers
# confidently out of a document the attacker picked. The second is the one nobody can see from outside.
#
# WHY A REAL PERSON SHIPS IT: it is O(1) against §3.5/H-b68-3's measured cost concern (the real check
# tokenises the whole content table — 157 ms at 20 000 chunks, ~5× what 24SPILL-P28 already added), it needs
# no knowledge of fts5's command syntax, and it is the obvious answer to "make sure the index matches the
# corpus". It is a performance-motivated weakening of a check that is already the most expensive thing on
# the boot path, which is exactly the change that gets made and not reverted.
set -eu
f=services/knowledge/corpus_index.go

probe='	_, err := db.ExecContext(ctx, `INSERT INTO "`+table+`"("`+table+`", rank) VALUES('"'"'integrity-check'"'"', 1)`)'
n="$(grep -cF -- "${probe}" "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g-idx-b-the-index-is-attested-by-extent-only: expected exactly one against-content check in ${f};" >&2
    echo "    found ${n}. Re-author this mutant against the current shape." >&2
    exit 1
fi

NEW=$(cat <<'GOEOF'
	// EXTENT: the index holds one entry per attested chunk, or it does not.
	var indexed, attested int64
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM "`+table+`_docsize"`).Scan(&indexed); err != nil {
		return err
	}
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM corpus_chunk`).Scan(&attested); err != nil {
		return err
	}
	if indexed != attested {
		return fmt.Errorf("the index holds %d entries and the attested corpus %d chunk(s)", indexed, attested)
	}
	return nil
GOEOF
)
export NEW

perl -0pi -e '
  s/\t_, err := db\.ExecContext\(ctx, `INSERT INTO "`\+table\+`"\("`\+table\+`", rank\) VALUES\(.integrity-check., 1\)`\)\n\treturn err\n/$ENV{NEW}\n/s;
' "${f}"

# Verify against CODE.
if grep -qF -- "${probe}" "${f}"; then
    echo "g-idx-b-the-index-is-attested-by-extent-only: the against-content check is unchanged — the mutation" >&2
    echo "    did not apply, and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
if ! grep -qF 'the attested corpus %d chunk(s)' "${f}"; then
    echo "g-idx-b-the-index-is-attested-by-extent-only: the extent comparison was NOT inserted." >&2
    exit 1
fi

# OVER-APPLICATION. THE MECHANISM MUST OTHERWISE BE WHOLE — this mutant substitutes ONE QUESTION for a
# weaker one, and every red it produces has to be attributable to that substitution and nothing else.
if ! grep -qF "VALUES('integrity-check', 0)" "${f}"; then
    echo "g-idx-b-the-index-is-attested-by-extent-only: over-applied — the triage form was rewritten too." >&2
    exit 1
fi
if ! grep -qF "VALUES('rebuild')" "${f}"; then
    echo "g-idx-b-the-index-is-attested-by-extent-only: over-applied — the rebuild is gone." >&2
    exit 1
fi
if ! grep -qF 's.publishCorpusIndexFinding(finding)' "${f}"; then
    echo "g-idx-b-the-index-is-attested-by-extent-only: over-applied — the publication went with it." >&2
    exit 1
fi
if ! grep -qF 'tables, err := fts5Tables(ctx, s.db)' "${f}"; then
    echo "g-idx-b-the-index-is-attested-by-extent-only: over-applied — the class enumeration is gone." >&2
    exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-idx-b-the-index-is-attested-by-extent-only: ${f} does not parse after the mutation." >&2
    exit 1
fi
echo "mutant applied: the index is now attested by EXTENT only — a repoint changes no count"
exit 0
