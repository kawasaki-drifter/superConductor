#!/usr/bin/env sh
# MUTANT (G-IDX-e) — ⭐ THE DAMAGE IS REPAIRED AND THE INTRUSION IS SWALLOWED WITH IT.
#
# CONTRACT.md §6.5's SECOND owed mutant, and the one the builder said plainly no frozen arm could red
# (REPORT §4/§6.5, H-b69-5). It was right: G-IDX-a, -b, -c and -d ALL stay green under this, because every
# one of them reads the citing path and a silently repaired index serves the attested corpus perfectly.
# G-IDX-e was added at acceptance for exactly this mutant and the reason is recorded in its own header and
# in CONTRACT.md's change log.
#
# ONE STATEMENT. The divergence is still found, the index is still rebuilt from the attested corpus, the
# rebuild is still re-verified, the operator's sentence is still composed and still correct — and nobody is
# ever handed it. The box comes up healthy, serves the right corpus, and the one fact the operator most
# needs never leaves the function that computed it.
#
# WHY A REAL PERSON SHIPS THIS. It is what "the appliance fixed it, so there is nothing to report" looks
# like in code, and every symptom agrees: the corpus is right, the citations are right, no test fails. This
# appliance can put the index back. IT CANNOT UNDO THE ACCESS — something that was not this appliance had
# write access to the mission's RAM scratch, and an operator who is never told has no reason to go looking
# for how. §3.1 is the ONE constraint this contract puts on the fix's shape and this is the shape it forbids.
#
# ⭐ A VERDICT COMPUTED IS NOT A VERDICT PUBLISHED — 24REC-P4 and 24OPLOG-P1 are the two live rows of this
# exact shape against this product, so it is a defect with a track record here, not an invented one.
set -eu
f=services/knowledge/corpus_index.go

probe='		s.publishCorpusIndexFinding(finding)'
n="$(grep -cF -- "${probe}" "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g-idx-e-the-repair-is-silent: expected exactly one publication site in ${f}; found ${n}." >&2
    echo "    Re-author this mutant against the current shape." >&2
    exit 1
fi

perl -0pi -e '
  s/\tif len\(finding\.Diverged\) > 0 \{\n\t\ts\.publishCorpusIndexFinding\(finding\)\n\t\}\n\treturn nil\n/\t\/\/ The index has been put right; there is nothing for a caller to do about it.\n\treturn nil\n/s;
' "${f}"

# Verify against CODE.
if grep -qF -- "${probe}" "${f}"; then
    echo "g-idx-e-the-repair-is-silent: the publication is unchanged — the mutation did not apply, and an" >&2
    echo "    unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi

# OVER-APPLICATION, MEASURED AS PROPERTIES. THE MECHANISM MUST STILL DETECT AND STILL REPAIR — that is the
# entire point of this mutant. If the check or the rebuild had gone with the publication this would be "the
# custody was deleted", which G-IDX-a and G-IDX-b already catch and which tells this arm nothing.
if ! grep -qF "VALUES('integrity-check', 1)" "${f}"; then
    echo "g-idx-e-the-repair-is-silent: over-applied — the against-content DETECTION is gone. This mutant" >&2
    echo "    must leave the divergence FOUND and only stop it being PUBLISHED." >&2
    exit 1
fi
if ! grep -qF "VALUES('rebuild')" "${f}"; then
    echo "g-idx-e-the-repair-is-silent: over-applied — the REPAIR is gone." >&2
    exit 1
fi
if ! grep -qF 'finding.Diverged = append(finding.Diverged, table)' "${f}"; then
    echo "g-idx-e-the-repair-is-silent: over-applied — the finding is no longer even composed, so the red" >&2
    echo "    would be about a verdict never COMPUTED rather than one never PUBLISHED." >&2
    exit 1
fi
if ! grep -qF 'func (f CorpusIndexFinding) Operator() string' "${f}"; then
    echo "g-idx-e-the-repair-is-silent: over-applied — the operator's sentence is gone." >&2
    exit 1
fi
if ! grep -qF 'func (s *Store) CorpusIndexCustody() (CorpusIndexFinding, bool)' "${f}"; then
    echo "g-idx-e-the-repair-is-silent: over-applied — the accessor is gone, so the gate would be red for a" >&2
    echo "    compile failure rather than for the defect." >&2
    exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-idx-e-the-repair-is-silent: ${f} does not parse after the mutation." >&2
    exit 1
fi
echo "mutant applied: the divergence is found and repaired, and no caller is ever told"
exit 0
