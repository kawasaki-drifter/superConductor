#!/usr/bin/env sh
# MUTANT (G-SCH-a) — ⭐ THE AUTHORITY TRAVELS INSIDE THE ARTEFACT IT CERTIFIES.
#
# CONTRACT.md §6.5's FIRST owed mutant, in the ONE spelling that is a defect these arms can see. §3.2 is the
# constraint it violates — 24SPILL-P27's law, fourth instance: *whatever is compared against must not travel
# inside the artefact it certifies.* The comparison stops being against the Go constant and becomes against
# a copy of the declaration kept in the store itself and REFRESHED AT SEAL TIME, in Store.Close, which is
# the call SealedStore.Close makes immediately before Seal.
#
# ⚠️ AND THE OTHER SPELLING OF THE SAME §3.2 VIOLATION IS *NOT* REDDABLE, WHICH IS WHY THIS ONE IS WRITTEN
# THIS WAY. The builder measured both (REPORT-24SPILL-P31-builder §3.5) and the reviewer accepted the
# measurement rather than the prediction:
#
#	where the copy is written          G-SCH-a  -b  -c  -d
#	at the end of each custody pass    green  green green green   ← §3.2 violated IN FORM, arms blind
#	in Store.Close, i.e. AT SEAL TIME   RED    RED  green green   ← §3.2 violated IN EFFECT, and this is it
#
# The boot-time copy survives because the attacker in these arms writes the DECLARATION and nothing else, so
# the recorded copy still holds the honest DDL and the check still bites. THE SEAL-TIME COPY IS THE ONE THAT
# ACTUALLY TRAVELS INSIDE THE THING IT CERTIFIES: the mission is sealed AFTER the attack, so the seal itself
# writes down the attacker's sentence as this store's own authority, and the next boot compares the
# attacker's declaration against the attacker's declaration and agrees.
#
# WHY A REAL PERSON SHIPS THIS, AND IT IS NOT A STRAW MAN. It is the shape of every other at-rest mechanism
# in this family — 24SPILL-P25's record checkpoint, 24SPILL-P28's corpus digest and 24SPILL-P24's commitment
# all work by attesting a value at seal time and comparing it at the next open — so "attest the schema too"
# reads as consistency with the surrounding design rather than as a weakening. It also SURVIVES A VERSION
# BUMP for free, which is the exact problem §6.3 records the constant having (H-b71-3), so it looks like the
# more careful answer to the one open question the fix left.
#
# WHAT IT COSTS is the only property that makes the constant an authority at all: it is not reachable by
# somebody who can write the store. G-SCH-a and G-SCH-b must both go RED; -c and -d must stay GREEN, because
# the promoted artefact carries no attestation of its own and the fallback to the constant still bites there.
set -eu
f=services/knowledge/corpus_schema.go
g=services/knowledge/store.go

probe='		if canonicalDeclaration(stored) == canonicalDeclaration(def.ddl) {'
n="$(grep -cF -- "${probe}" "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g-sch-a-the-authority-is-attested-into-the-store-at-seal-time: expected exactly one comparison" >&2
    echo "    against the appliance's own constant in ${f}; found ${n}. Re-author against the current shape." >&2
    exit 1
fi
if [ "$(grep -A1 -F 'func (s *Store) Close() error {' "${g}" | grep -cF 's.appendMu.Lock()')" -ne 1 ]; then
    echo "g-sch-a-the-authority-is-attested-into-the-store-at-seal-time: ${g} does not have the Store.Close" >&2
    echo "    shape this mutant writes the seal-time attestation into. Re-author against the current shape." >&2
    exit 1
fi

# --- (1) the AUTHORITY becomes the store's own attested copy ------------------------------------
tmp="$(mktemp)"
trap 'rm -f "${tmp}"' EXIT INT TERM
cat >"${tmp}" <<'GOEOF'
		authority := def.ddl
		if attested, aerr := s.attestedDeclaration(ctx, def.name); aerr == nil && attested != "" {
			// This store attested its own declaration the last time it was sealed. Prefer it: it survives a
			// version bump that moves corpusIndexDDL, which the bare constant does not.
			authority = attested
		}
		if canonicalDeclaration(stored) == canonicalDeclaration(authority) {
			continue
		}
GOEOF
NEW="$(cat "${tmp}")"
export NEW

perl -0pi -e '
  s/\t\tif canonicalDeclaration\(stored\) == canonicalDeclaration\(def\.ddl\) \{\n\t\t\tcontinue\n\t\t\}\n/$ENV{NEW}\n/s;
' "${f}"

cat >>"${f}" <<'GOEOF'

// attestedDeclaration reads back the declaration THIS STORE recorded for itself the last time it was
// sealed. An absent table or an absent row yields "" and the caller falls back to the product constant.
func (s *Store) attestedDeclaration(ctx context.Context, name string) (string, error) {
	var ddl string
	err := s.db.QueryRowContext(ctx,
		`SELECT coalesce(sql_text, '') FROM corpus_schema_attest WHERE name = ?`, name).Scan(&ddl)
	if err != nil {
		return "", nil
	}
	return ddl, nil
}

// recordCorpusSchemaAttestation writes down what this store's declarations ARE, at seal time, so the next
// open can tell whether they moved. Called from Store.Close, which SealedStore.Close runs immediately
// before Seal.
func (s *Store) recordCorpusSchemaAttestation(ctx context.Context) {
	if _, err := s.db.ExecContext(ctx,
		`CREATE TABLE IF NOT EXISTS corpus_schema_attest (name TEXT PRIMARY KEY, sql_text TEXT NOT NULL)`); err != nil {
		return
	}
	for _, def := range definedCorpusIndexes {
		stored, err := storedDeclaration(ctx, s.db, def.name)
		if err != nil || stored == "" {
			continue
		}
		_, _ = s.db.ExecContext(ctx,
			`INSERT INTO corpus_schema_attest (name, sql_text) VALUES (?, ?)
			 ON CONFLICT(name) DO UPDATE SET sql_text = excluded.sql_text`, def.name, stored)
	}
}
GOEOF

# --- (2) it is refreshed AT SEAL TIME ------------------------------------------------------------
perl -0pi -e '
  s/func \(s \*Store\) Close\(\) error \{\n\ts\.appendMu\.Lock\(\)\n/func (s *Store) Close() error {\n\ts.recordCorpusSchemaAttestation(context.Background())\n\ts.appendMu.Lock()\n/s;
' "${g}"

# --- Verify against CODE, both halves -------------------------------------------------------------
if grep -qF -- "${probe}" "${f}"; then
    echo "g-sch-a-the-authority-is-attested-into-the-store-at-seal-time: the comparison against the constant" >&2
    echo "    is unchanged — the mutation did not apply, and an unapplied mutant reporting success is" >&2
    echo "    docs/04 #3." >&2
    exit 1
fi
if ! grep -qF 'authority = attested' "${f}"; then
    echo "g-sch-a-the-authority-is-attested-into-the-store-at-seal-time: the in-store authority was NOT" >&2
    echo "    inserted." >&2
    exit 1
fi
if ! grep -qF 'func (s *Store) recordCorpusSchemaAttestation(ctx context.Context) {' "${f}"; then
    echo "g-sch-a-the-authority-is-attested-into-the-store-at-seal-time: the attestation writer was NOT" >&2
    echo "    inserted." >&2
    exit 1
fi
if ! grep -qF '	s.recordCorpusSchemaAttestation(context.Background())' "${g}"; then
    echo "g-sch-a-the-authority-is-attested-into-the-store-at-seal-time: the SEAL-TIME refresh was not wired" >&2
    echo "    into ${g}. Without it this is the boot-time spelling, which the builder MEASURED green across" >&2
    echo "    all four arms — i.e. a mutant that mutated the form and not the effect." >&2
    exit 1
fi

# OVER-APPLICATION, MEASURED AS PROPERTIES. This mutant moves the AUTHORITY and nothing else: the detection,
# the repair, the re-verification and the publication must all survive, or a red would attribute elsewhere.
if ! grep -qF 'const corpusIndexDDL = ' "${f}"; then
    echo "g-sch-a: over-applied — the product's own declaration constant is gone." >&2
    exit 1
fi
if ! grep -qF 'db.ExecContext(ctx, `DROP TABLE IF EXISTS "`+def.name+`"`)' "${f}"; then
    echo "g-sch-a: over-applied — the repair no longer discards the structure it found." >&2
    exit 1
fi
if ! grep -qF 'if err := fts5Rebuild(ctx, db, def.name); err != nil {' "${f}"; then
    echo "g-sch-a: over-applied — the rebuild from the APPLIANCE's content table is gone, so a red could be" >&2
    echo "    G-SCH-b's rather than this arm's." >&2
    exit 1
fi
if ! grep -qF '	s.publishCorpusIndexFinding(finding)' "${f}"; then
    echo "g-sch-a: over-applied — the publication went with it." >&2
    exit 1
fi
if ! grep -qF 'for _, def := range definedCorpusIndexes {' "${f}"; then
    echo "g-sch-a: over-applied — the enumeration of what the appliance defines is gone." >&2
    exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-sch-a: ${f} does not parse after the mutation." >&2
    exit 1
fi
if ! gofmt -e "${g}" >/dev/null 2>&1; then
    echo "g-sch-a: ${g} does not parse after the mutation." >&2
    exit 1
fi
echo "mutant applied: the authority for the declaration is now a copy the SEAL writes into the store it seals"
exit 0
