#!/usr/bin/env sh
# MUTANT (G2.2e) — the BM25 arm stops filtering, and the Go re-check goes with it as "dead code".
#
# THE STORY, AND IT IS THE ORDINARY ONE. Retrieve's FTS statement gets reworked — a ranking change,
# a column added, a query builder. The `AND c.provenance <> ''` does not survive the rewrite. The Go
# re-check three lines down is annotated in the source as "Unreachable given the SQL filter", which
# is an invitation to delete it as dead code, so it goes too. Nothing about the resulting function
# looks wrong: it still returns chunks, still ranks by bm25, still honours TopK. An uncitable row
# planted in the corpus by anything other than the sanctioned ingester now reaches AssembleAnswer,
# and docs/00 §2 calls a cited answer whose source cannot be named the worst failure this platform
# can have.
#
# WHY BOTH SITES IN ONE MUTANT AND NOT ONE EACH. The two defences are in depth: deleting either
# alone leaves the invariant intact, so a single-site mutant would leave the gate GREEN and would be
# read as vacuity when it is actually correct defence-in-depth. The unit of the invariant is what is
# mutated. The SLICE arm's guard is deliberately LEFT STANDING — that is what makes this mutant
# attribute to the BM25 arm specifically, and its sibling g-l22e-slice-arm-uncitable-escapes does
# the mirror. Between them they prove the gate drives BOTH statements, which the vacuous version of
# G2.2e never did (24CITE-P2: "the existing gate drives only one").
#
# Verified against CODE: `c.provenance` is the qualified form that appears only inside the FTS
# statement — the prose above it says `provenance <> ''` unqualified and cannot satisfy this anchor.
set -eu
f=services/knowledge/store.go

nfts="$(grep -c "AND c.provenance <> ''" "${f}")"
if [ "${nfts}" -ne 1 ]; then
    echo "g-l22e-fts-arm-uncitable-escapes: expected exactly 1 FTS-arm provenance guard in ${f}," >&2
    echo "                                  found ${nfts}. Retrieve has been reshaped — re-author." >&2
    exit 1
fi
if ! perl -0ne 'exit(/\t\tif c\.Provenance == "" \{\n(\t\t\t\/\/[^\n]*\n)+\t\t\tcontinue\n\t\t\}\n/ ? 0 : 1)' "${f}"; then
    echo "g-l22e-fts-arm-uncitable-escapes: the Go re-check does not match its recorded shape in ${f}" >&2
    echo "                                  — re-author this mutant against it." >&2
    exit 1
fi

perl -0pi -e "s/ AND c\.provenance <> ''//" "${f}"
perl -0pi -e 's/\t\tif c\.Provenance == "" \{\n(?:\t\t\t\/\/[^\n]*\n)+\t\t\tcontinue\n\t\t\}\n//' "${f}"

if grep -q "AND c.provenance <> ''" "${f}"; then
    echo "g-l22e-fts-arm-uncitable-escapes: the FTS-arm guard survived — mutation did not apply" >&2
    exit 1
fi
if grep -q 'if c.Provenance == "" {' "${f}"; then
    echo "g-l22e-fts-arm-uncitable-escapes: the Go re-check survived — mutation did not apply" >&2
    exit 1
fi
if ! grep -q "WHERE provenance <> '' ORDER BY id" "${f}"; then
    echo "g-l22e-fts-arm-uncitable-escapes: the SLICE arm's guard was removed too — this mutant must" >&2
    echo "                                  leave it standing, or it cannot attribute to the BM25 arm." >&2
    exit 1
fi
exit 0
