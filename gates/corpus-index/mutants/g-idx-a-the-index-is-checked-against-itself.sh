#!/usr/bin/env sh
# MUTANT (G-IDX-a) — ⭐ THE CHECK IS ASKED WHETHER THE INDEX AGREES WITH ITSELF INSTEAD OF WITH THE CORPUS.
#
# One argument is deleted. `INSERT INTO t(t, rank) VALUES('integrity-check', 1)` becomes
# `INSERT INTO t(t) VALUES('integrity-check')` — the spelling in fts5's own documentation and the one
# anybody would write first. Without the explicit rank argument fts5 checks the index against ITSELF and
# never looks at the external content table, so an attacker who rewrote the index CONSISTENTLY is invisible.
#
# WHY A REAL PERSON SHIPS THIS, AND IT IS NOT HYPOTHETICAL. The builder MEASURED it against this driver
# before writing a line of the fix (REPORT §2, and the table is in corpus_index.go's own file comment):
#
#	act                 integrity-check (no arg)   ('integrity-check', 1)
#	honest index        nil                        nil
#	G-IDX-a's DELETE    nil  ← PASSES THE ATTACK   malformed (267)
#	G-IDX-b's repoint   nil  ← PASSES THE ATTACK   malformed (267)
#
# It is not a typo — it is the shorter form, it looks complete, it passes every test of an honest store, and
# it is what a future editor tidying an "unnecessary" argument will produce. Both attacking arms must go RED.
#
# THE REST OF THE MECHANISM IS UNTOUCHED, which is what makes the red attributable. The enumeration, the
# rebuild, the re-verification, the publication and the operator's sentence are all still there; only the
# QUESTION changed, and it changed to one an attacker can answer honestly.
set -eu
f=services/knowledge/corpus_index.go

probe='	_, err := db.ExecContext(ctx, `INSERT INTO "`+table+`"("`+table+`", rank) VALUES('"'"'integrity-check'"'"', 1)`)'
n="$(grep -cF -- "${probe}" "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g-idx-a-the-index-is-checked-against-itself: expected exactly one against-content check in ${f};" >&2
    echo "    found ${n}. Re-author this mutant against the current shape." >&2
    exit 1
fi

perl -0pi -e '
  s/\t_, err := db\.ExecContext\(ctx, `INSERT INTO "`\+table\+`"\("`\+table\+`", rank\) VALUES\(.integrity-check., 1\)`\)\n/\t_, err := db.ExecContext(ctx, `INSERT INTO "`+table+`"("`+table+`") VALUES(\x27integrity-check\x27)`)\n/;
' "${f}"

# Verify against CODE.
if grep -qF -- "${probe}" "${f}"; then
    echo "g-idx-a-the-index-is-checked-against-itself: the against-content check is unchanged — the mutation" >&2
    echo "    did not apply, and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
if ! grep -qF "VALUES('integrity-check')" "${f}"; then
    echo "g-idx-a-the-index-is-checked-against-itself: the bare-form check was NOT inserted." >&2
    exit 1
fi

# OVER-APPLICATION, MEASURED AS PROPERTIES. This mutant weakens ONE QUESTION and nothing else — if it had
# removed the check, the rebuild or the report, the RED would attribute to a different defect entirely.
if ! grep -qF "VALUES('integrity-check', 0)" "${f}"; then
    echo "g-idx-a-the-index-is-checked-against-itself: over-applied — the internal-consistency (triage) form" >&2
    echo "    was rewritten too. Only the against-CONTENT question may change." >&2
    exit 1
fi
if ! grep -qF "VALUES('rebuild')" "${f}"; then
    echo "g-idx-a-the-index-is-checked-against-itself: over-applied — the rebuild is gone; this mutant must" >&2
    echo "    leave the remedy intact and weaken only the DETECTION." >&2
    exit 1
fi
if ! grep -qF 's.publishCorpusIndexFinding(finding)' "${f}"; then
    echo "g-idx-a-the-index-is-checked-against-itself: over-applied — the publication went with it, so a red" >&2
    echo "    could be G-IDX-e's rather than this arm's." >&2
    exit 1
fi
if ! grep -qF 'tables, err := fts5Tables(ctx, s.db)' "${f}"; then
    echo "g-idx-a-the-index-is-checked-against-itself: over-applied — the class enumeration is gone." >&2
    exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-idx-a-the-index-is-checked-against-itself: ${f} does not parse after the mutation." >&2
    exit 1
fi
echo "mutant applied: the index is now checked against ITSELF, never against the corpus it indexes"
exit 0
