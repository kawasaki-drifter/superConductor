#!/usr/bin/env sh
# MUTANT (G-SCH-c) — ⭐ THE FRONT DOOR IS THE ONE NOBODY CHECKS.
#
# CONTRACT.md §6.5's THIRD owed mutant. The whole mechanism is intact — the authority, the comparison, the
# repair that rebuilds from the appliance's own content table, the re-verification, the finding, the
# operator's sentence — and it runs AT THE BOOT-TIME OPEN OF A SEALED MISSION ONLY. The promotion of an
# ingested corpus is let through unexamined.
#
# WHY A REAL PERSON SHIPS THIS, AND WHY IT IS THE MOST LIKELY OF THE THREE. The reasoning writes itself and
# it is nearly right: at the promotion seam the artefact was just written out by this process from a file
# knowledge.Open created, so "the declaration in it is ours by construction" — and every OTHER at-rest
# mechanism in this family really is a boot-time comparison against a seal-time value, so a check that runs
# only at the open matches the shape of everything around it. It is also cheaper on the path an operator
# actually waits on.
#
# WHAT IT COSTS IS THE CHEAPEST REACH IN THE WHOLE FINDING (24SPILL-P31 P-c, CONTRACT.md §2 P3). The
# artefact is written by a SEPARATE INGESTION PROGRAM (docs/02 L2.4, G2.2b) and is an ordinary file on an
# ordinary volume before it is anybody's mission: substituting its index declaration needs NO live box, NO
# RAM scratch and NO mission key. An operator who physically secured the appliance has done nothing about
# it. G-SCH-c must go RED at the promotion seam; G-SCH-a, -b and -d must stay GREEN, because the boot-time
# open still bites for the attacks that land on the live scratch.
#
# ⭐ AN ARM THAT DRIVES ONE SEAM GRADES HALF THE REACH — and this mutant is that sentence executed. The
# builder's prediction and the contract's agree here and both were MEASURED right (REPORT §3.5): exactly
# G-SCH-c red.
set -eu
f=services/knowledge/corpus_schema.go

probe='	finding := CorpusIndexFinding{Seam: seam, WellFormed: true, Repaired: true}'
n="$(grep -cF -- "${probe}" "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g-sch-c-the-declaration-is-checked-at-the-boot-seam-only: expected exactly one composition of the" >&2
    echo "    schema finding in ${f}; found ${n}. Re-author this mutant against the current shape." >&2
    exit 1
fi
if ! grep -qF 'corpusIndexSeamOpen ' services/knowledge/corpus_index.go; then
    echo "g-sch-c-the-declaration-is-checked-at-the-boot-seam-only: the boot seam constant this mutant" >&2
    echo "    narrows to is not where it was. Re-author against the current shape." >&2
    exit 1
fi

tmp="$(mktemp)"
trap 'rm -f "${tmp}"' EXIT INT TERM
cat >"${tmp}" <<'GOEOF'
	if seam != corpusIndexSeamOpen {
		// The promoted artefact's schema was created by knowledge.Open a few lines ago, so its declaration
		// is this appliance's by construction. Only a SEALED mission can have been reached between two
		// runs of this process.
		return nil
	}
	finding := CorpusIndexFinding{Seam: seam, WellFormed: true, Repaired: true}
GOEOF
NEW="$(cat "${tmp}")"
export NEW

perl -0pi -e '
  s/\tfinding := CorpusIndexFinding\{Seam: seam, WellFormed: true, Repaired: true\}\n/$ENV{NEW}\n/s;
' "${f}"

# Verify against CODE.
if ! grep -qF '	if seam != corpusIndexSeamOpen {' "${f}"; then
    echo "g-sch-c-the-declaration-is-checked-at-the-boot-seam-only: the seam narrowing was NOT inserted, and" >&2
    echo "    an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
if [ "$(grep -cF -- "${probe}" "${f}")" -ne 1 ]; then
    echo "g-sch-c-the-declaration-is-checked-at-the-boot-seam-only: the finding composition was duplicated" >&2
    echo "    or destroyed by the substitution." >&2
    exit 1
fi
# THE NARROWING MUST BE INSIDE takeCorpusSchemaCustody AND NOWHERE ELSE — verified by ORDER against the
# function it belongs to, because a guard spliced into the wrong function would be a different defect.
if [ "$(grep -n 'func (s \*Store) takeCorpusSchemaCustody' "${f}" | cut -d: -f1)" -ge \
     "$(grep -n 'if seam != corpusIndexSeamOpen {' "${f}" | cut -d: -f1)" ]; then
    echo "g-sch-c-the-declaration-is-checked-at-the-boot-seam-only: the narrowing did not land inside the" >&2
    echo "    schema custody pass." >&2
    exit 1
fi

# OVER-APPLICATION, MEASURED AS PROPERTIES. Everything except WHERE IT RUNS must be whole: if the check, the
# repair or the publication had gone too, G-SCH-a would red as well and this mutant would say nothing about
# §2 P3.
if ! grep -qF '		if canonicalDeclaration(stored) == canonicalDeclaration(def.ddl) {' "${f}"; then
    echo "g-sch-c: over-applied — the detection is gone." >&2
    exit 1
fi
if ! grep -qF 'db.ExecContext(ctx, `DROP TABLE IF EXISTS "`+def.name+`"`)' "${f}"; then
    echo "g-sch-c: over-applied — the repair no longer discards the structure it found." >&2
    exit 1
fi
if ! grep -qF '	s.publishCorpusIndexFinding(finding)' "${f}"; then
    echo "g-sch-c: over-applied — the publication went with it." >&2
    exit 1
fi
if ! grep -qF 'const corpusIndexDDL = ' "${f}"; then
    echo "g-sch-c: over-applied — the product's own declaration constant is gone." >&2
    exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-sch-c: ${f} does not parse after the mutation." >&2
    exit 1
fi
echo "mutant applied: the declaration is checked at the boot-time open only; the promotion is unexamined"
exit 0
