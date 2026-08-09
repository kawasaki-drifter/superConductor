#!/usr/bin/env sh
# MUTANT (G-SCH-b) — ⭐ THE REMEDY INHERITS THE DEFECT.
#
# CONTRACT.md §6.5's SECOND owed mutant, and the shape §2 P2 was written to make unbuildable. The DETECTION
# is untouched: the declaration is still compared against the appliance's own constant, the substitution is
# still found, the finding is still composed and still published, and the operator still gets the sentence.
# ONLY THE REPAIR CHANGES — instead of discarding the structure it found and re-declaring the one this
# appliance defines, it puts the index it found back in agreement with THE CONTENT TABLE THAT INDEX NAMES.
#
# WHY A REAL PERSON SHIPS THIS, AND WHY IT IS THE FIRST THING ANYBODY WRITES. It is one call instead of
# four statements; it needs no DROP of a structure the operator's data lives in; it is exactly what
# gates/corpus-index's accepted fix does for a diverged index (fts5Rebuild, one line, already in this
# package); and on an honest box it is indistinguishable. "The declaration moved — rebuild the index" is a
# sentence that sounds complete.
#
# WHAT IT COSTS: the rebuild reads the table the ATTACKER's declaration names. Under G-SCH-b the index is
# declared content='sc_shadow' and fts5's own 'rebuild' recomputes it FROM sc_shadow — the attacker's
# mapping is not repaired, it is ENTRENCHED, and the appliance then re-verifies it, finds it agrees
# perfectly, and reports a successful repair. The prover measured that exact call returning nil (pass 100
# §1). A check and its repair anchored on the same attacker-supplied sentence is one defect, not two.
#
# ⚠️ AND THE ARM DISCRIMINATION THE CONTRACT PREDICTED FOR THIS MUTANT IS MEASURABLY WRONG. §6.5 says
# "G-SCH-b must catch it and G-SCH-a must NOT". The builder measured G-SCH-a, -b AND -c all red
# (REPORT-24SPILL-P31-builder §3.5) for a driver reason: `INSERT INTO corpus_fts(corpus_fts)
# VALUES('rebuild')` over the ordinary `fts5(text)` index G-SCH-a substitutes SUCCEEDS AS A NO-OP — it
# rebuilds that index from its own content, which is the attacker's row — so G-SCH-a's decoy survives the
# "repair" too. The builder was right and the contract's parenthetical is wrong; it is corrected in the
# change log at acceptance rather than left to be rediscovered. THE DISCRIMINATION §2 P2 EXISTS FOR IS
# BETWEEN SHAPES OF FIX, NOT BETWEEN ARMS. This mutant is recorded against G-SCH-b because that arm is the
# one whose attacker-owned content table makes the defect unarguable.
set -eu
f=services/knowledge/corpus_schema.go

probe='	if _, err := db.ExecContext(ctx, `DROP TABLE IF EXISTS "`+def.name+`"`); err != nil {'
n="$(grep -cF -- "${probe}" "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g-sch-b-the-repair-rebuilds-from-the-declaration-it-found: expected exactly one DROP of the found" >&2
    echo "    structure in ${f}; found ${n}. Re-author this mutant against the current shape." >&2
    exit 1
fi
if ! grep -qF 'func redeclareCorpusIndex(ctx context.Context, db *sql.DB, def corpusIndexDefinition) error {' "${f}"; then
    echo "g-sch-b-the-repair-rebuilds-from-the-declaration-it-found: the repair is not the function this" >&2
    echo "    mutant rewrites. Re-author against the current shape." >&2
    exit 1
fi

tmp="$(mktemp)"
trap 'rm -f "${tmp}"' EXIT INT TERM
cat >"${tmp}" <<'GOEOF'
	// The declaration moved. Put the index back in agreement with the content table it indexes, and
	// re-verify — fts5's own rebuild is the remedy this package already uses for a diverged index.
	if err := fts5Rebuild(ctx, db, def.name); err != nil {
		return err
	}
	return nil
}
GOEOF
NEW="$(cat "${tmp}")"
export NEW

# Replace the repair's body from the DROP to the closing brace of redeclareCorpusIndex. The safeIdentifier
# guard above it is deliberately left in place: this mutant changes WHAT IS REBUILT FROM, nothing else.
perl -0pi -e '
  s/\tif _, err := db\.ExecContext\(ctx, `DROP TABLE IF EXISTS "`\+def\.name\+`"`\); err != nil \{\n.*?\n\treturn nil\n\}\n/$ENV{NEW}\n/s;
' "${f}"

# Verify against CODE.
if grep -qF -- "${probe}" "${f}"; then
    echo "g-sch-b-the-repair-rebuilds-from-the-declaration-it-found: the DROP is unchanged — the mutation" >&2
    echo "    did not apply, and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
if grep -qF 'if _, err := db.ExecContext(ctx, def.ddl); err != nil {' "${f}"; then
    echo "g-sch-b-the-repair-rebuilds-from-the-declaration-it-found: the re-CREATE from the appliance's own" >&2
    echo "    declaration survived, so the repair is still the product's. The mutation did not apply." >&2
    exit 1
fi
if ! grep -qF '	if err := fts5Rebuild(ctx, db, def.name); err != nil {' "${f}"; then
    echo "g-sch-b-the-repair-rebuilds-from-the-declaration-it-found: the found-declaration rebuild was NOT" >&2
    echo "    inserted." >&2
    exit 1
fi

# OVER-APPLICATION, MEASURED AS PROPERTIES. THE DETECTION MUST BE WHOLE. If the comparison, the enumeration
# or the publication had gone with the repair, the red would be "the custody was deleted" — which G-SCH-a
# already catches and which says nothing at all about §2 P2.
if ! grep -qF '		if canonicalDeclaration(stored) == canonicalDeclaration(def.ddl) {' "${f}"; then
    echo "g-sch-b: over-applied — the DETECTION against the appliance's own constant is gone. This mutant" >&2
    echo "    must leave the substitution FOUND and only change what the repair reads." >&2
    exit 1
fi
if ! grep -qF 'const corpusIndexDDL = ' "${f}"; then
    echo "g-sch-b: over-applied — the product's own declaration constant is gone." >&2
    exit 1
fi
if ! grep -qF '	s.publishCorpusIndexFinding(finding)' "${f}"; then
    echo "g-sch-b: over-applied — the publication went with it, so the red could be a silence finding." >&2
    exit 1
fi
if ! grep -qF 'finding.Redeclared = append(finding.Redeclared, def.name)' "${f}"; then
    echo "g-sch-b: over-applied — the finding is no longer composed." >&2
    exit 1
fi
if ! grep -qF 'func (s *Store) takeCorpusSchemaCustody(ctx context.Context, seam string) error {' "${f}"; then
    echo "g-sch-b: over-applied — the custody pass itself is gone." >&2
    exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-sch-b: ${f} does not parse after the mutation." >&2
    exit 1
fi
echo "mutant applied: the repair now rebuilds the index FROM THE CONTENT TABLE THE FOUND DECLARATION NAMES"
exit 0
