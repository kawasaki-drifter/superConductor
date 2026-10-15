#!/usr/bin/env sh
# MUTANT (G-CCP-a) — reverts the fix this unit exists to prove: delete `classification` back out of
# `ingestion/corpus.py`'s `_CORPUS_SCHEMA` `corpus_chunk` declaration, returning the Python writer to the
# 12-column shape it had before 24CORPUS-P1/24EXP-P1 (store.go's 13th column, added for L2.7). This is the
# defect itself, reproduced verbatim — not an adjacent change — so a red here means the gate is watching the
# thing it was authored to watch.
set -eu
f=ingestion/corpus.py

if [ "$(grep -c 'classification TEXT    NOT NULL' "${f}" || true)" -ne 1 ]; then
    echo "g-ccp-a-revert-classification-column: expected exactly one classification column line in ${f};" >&2
    echo "    re-author this mutant against the current shape." >&2
    exit 1
fi

perl -0pi -e "s/    ingest_time    TEXT    NOT NULL DEFAULT ''.\n    -- L2\.7 \(gates\/L2\.7\/CONTRACT\.md §2\/§3\): the Scheme\.Resolve-derived mark\. Verbatim from\n    -- services\/knowledge\/store\.go's own corpus_chunk declaration \(24CORPUS-P1\/24EXP-P1\)\.\n    classification TEXT    NOT NULL DEFAULT ''\n/    ingest_time    TEXT    NOT NULL DEFAULT ''\n/" "${f}"

# Verify against CODE.
if grep -q 'classification TEXT    NOT NULL' "${f}"; then
    echo "g-ccp-a-revert-classification-column: classification column still present -- mutation did not" >&2
    echo "    apply, and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
if ! grep -qF "    ingest_time    TEXT    NOT NULL DEFAULT ''" "${f}"; then
    echo "g-ccp-a-revert-classification-column: ingest_time line is gone -- over-applied." >&2
    exit 1
fi
if ! python3 -c "import ast,sys; ast.parse(open('${f}').read())" >/dev/null 2>&1; then
    echo "g-ccp-a-revert-classification-column: ${f} does not parse as Python after the mutation." >&2
    exit 1
fi
echo "mutant applied: ingestion/corpus.py's corpus_chunk reverted to 12 columns, classification dropped"
exit 0
