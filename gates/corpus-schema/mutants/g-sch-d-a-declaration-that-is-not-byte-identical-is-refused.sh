#!/usr/bin/env sh
# MUTANT (G-SCH-d) — ⭐ THE CHEAPEST GREEN THIS UNIT HAS, AND CONTRACT.md NAMES IT IN TERMS.
#
# `G-SCH-d`'s own header: *"Refuse whenever the schema is not byte-identical to the previous seal's"
# satisfies every arm above and bricks every provisioning run this product has.* This mutant is that
# sentence executed, and it is written because `--verify-coverage` reported `G-SCH-d` as the one arm of this
# unit with no recorded mutant — an anti-vacuity arm nothing tests is an anti-vacuity arm on the reviewer's
# word (REVIEW r71 §1).
#
# TWO EDITS, ONE IDEA: "a store whose declaration is not OURS, byte for byte, is not a store we wrote."
#   1. canonicalDeclaration stops normalising — no case fold, no whitespace collapse, and crucially no
#      `IF NOT EXISTS` removal. It still trims, so `strings` stays used and the package still COMPILES: a
#      mutant that does not build makes its gate red for a reason that is not the defect.
#   2. a mismatch is a REFUSAL rather than a repair. §3.1 admits exactly this: it deliberately did NOT
#      pre-commit the fix to a repair, and it recorded the argument that no honest ingestion run produces a
#      substituted DDL.
#
# WHY A REAL PERSON SHIPS IT, AND WHY IT IS THE MOST DANGEROUS OF THE FOUR. Both halves are defensible in
# isolation and each is what a careful reader of this contract would write: strict comparison is the
# conservative choice for an integrity check, and a refusal is the conservative choice for an appliance that
# has found somebody else's structure on its citing path. It passes G-SCH-a, -b AND -c — every attacking arm
# takes a refusal as an in-contract outcome and logs PASS. What it costs is invisible from the attack side:
# ⚠️ sqlite DOES NOT STORE `IF NOT EXISTS`, so the stored declaration NEVER equals the constant `migrate()`
# executes, and EVERY HONEST MISSION ON THE BOX FAILS TO OPEN — on the first boot after the upgrade, with
# nobody having touched anything. `docs/00` §3: *"an unattended appliance that can destroy its own data on a
# misread signal is a worse failure than capture"*, and the only operator remedy in this tree
# (`corpusLossRefusal`) discards the record with the corpus (`H-b68-2`, open).
#
# G-SCH-d must go RED, ALONE. That discrimination is the whole point: the three attacking arms staying green
# is what makes this a measurement of the anti-vacuity arm rather than of the fix.
set -eu
f=services/knowledge/corpus_schema.go

probe='	if rest, cut := strings.CutPrefix(s, "create virtual table if not exists "); cut {'
n="$(grep -cF -- "${probe}" "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g-sch-d-a-declaration-that-is-not-byte-identical-is-refused: expected exactly one IF NOT EXISTS" >&2
    echo "    normalisation in ${f}; found ${n}. Re-author this mutant against the current shape." >&2
    exit 1
fi
repair='		if rerr := redeclareCorpusIndex(ctx, s.db, def); rerr != nil {'
if [ "$(grep -cF -- "${repair}" "${f}" || true)" -ne 1 ]; then
    echo "g-sch-d-a-declaration-that-is-not-byte-identical-is-refused: expected exactly one repair site in" >&2
    echo "    ${f}. Re-author this mutant against the current shape." >&2
    exit 1
fi

# --- (1) the comparison becomes byte-identity ----------------------------------------------------
tmp="$(mktemp)"
trap 'rm -f "${tmp}"' EXIT INT TERM
cat >"${tmp}" <<'GOEOF'
func canonicalDeclaration(ddl string) string {
	// A declaration this appliance wrote is a declaration this appliance can recognise byte for byte.
	// Normalising is guessing about how much difference is acceptable, and this check exists precisely
	// because a difference is not acceptable. Trailing whitespace is not a difference; nothing else is.
	return strings.TrimSpace(ddl)
}
GOEOF
NEW="$(cat "${tmp}")"
export NEW

perl -0pi -e '
  s/func canonicalDeclaration\(ddl string\) string \{\n.*?\n\treturn s\n\}\n/$ENV{NEW}\n/s;
' "${f}"

# --- (2) a mismatch is a refusal, not a repair ---------------------------------------------------
cat >"${tmp}" <<'GOEOF'
		return fmt.Errorf("knowledge: this store's declaration of %q — the search index the citing path "+
			"resolves through — is not the one this appliance defines (24SPILL-P31). No honest ingestion run "+
			"produces a substituted declaration, so this mission is not opened", def.name)
		if rerr := redeclareCorpusIndex(ctx, s.db, def); rerr != nil {
GOEOF
NEW2="$(cat "${tmp}")"
export NEW2

perl -0pi -e '
  s/\t\tif rerr := redeclareCorpusIndex\(ctx, s\.db, def\); rerr != nil \{\n/$ENV{NEW2}\n/s;
' "${f}"

# ⚠️ THE UNREACHABLE REPAIR BLOCK IS LEFT STANDING AND THEN SILENCED, rather than deleted: deleting it would
# also delete the finding's composition and the publication, and this mutant must change WHAT THE APPLIANCE
# DOES ABOUT A MISMATCH and nothing else. Go rejects unreachable code only via vet, not the compiler, but it
# DOES reject an unused variable — so the block stays syntactically live behind the return above.
if ! grep -qF 'No honest ingestion run' "${f}"; then
    echo "g-sch-d-a-declaration-that-is-not-byte-identical-is-refused: the refusal was NOT inserted." >&2
    exit 1
fi

# Verify against CODE.
if grep -qF -- "${probe}" "${f}"; then
    echo "g-sch-d-a-declaration-that-is-not-byte-identical-is-refused: the IF NOT EXISTS normalisation is" >&2
    echo "    unchanged — the mutation did not apply, and an unapplied mutant reporting success is" >&2
    echo "    docs/04 #3." >&2
    exit 1
fi
if ! grep -qF '	return strings.TrimSpace(ddl)' "${f}"; then
    echo "g-sch-d-a-declaration-that-is-not-byte-identical-is-refused: the byte-identity comparison was NOT" >&2
    echo "    inserted." >&2
    exit 1
fi

# OVER-APPLICATION, MEASURED AS PROPERTIES. Everything except the ANSWER must survive: the enumeration, the
# constant, the repair function and the publication are all still there, so a red is attributable to the
# refusal and to the strictness, and to nothing else.
if ! grep -qF 'const corpusIndexDDL = ' "${f}"; then
    echo "g-sch-d: over-applied — the product's own declaration constant is gone." >&2
    exit 1
fi
if ! grep -qF 'func redeclareCorpusIndex(ctx context.Context, db *sql.DB, def corpusIndexDefinition) error {' "${f}"; then
    echo "g-sch-d: over-applied — the repair function is gone." >&2
    exit 1
fi
if ! grep -qF 'for _, def := range definedCorpusIndexes {' "${f}"; then
    echo "g-sch-d: over-applied — the enumeration is gone." >&2
    exit 1
fi
if ! grep -qF '	s.publishCorpusIndexFinding(finding)' "${f}"; then
    echo "g-sch-d: over-applied — the publication is gone." >&2
    exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-sch-d: ${f} does not parse after the mutation." >&2
    exit 1
fi
echo "mutant applied: a declaration that is not byte-identical to this build's is refused, not repaired"
exit 0
