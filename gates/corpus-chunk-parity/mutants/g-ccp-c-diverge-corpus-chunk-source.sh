#!/usr/bin/env sh
# MUTANT (G-CCP-c) — the second anti-vacuous control, independently exercised. G-CCP-b already proves a
# REAL divergence in corpus_parent is caught; this proves the same for corpus_chunk_source, the other
# control table G-CCP-a never looks at. Without this, G-CCP-c passing could mean "nothing can ever make
# this subtest fail" rather than "corpus_chunk_source specifically still agrees" (CONTRACT.md §2,
# `docs/03` §4: both halves, always).
#
# The mutation: change corpus_chunk_source's `seq` column from INTEGER to TEXT in
# ingestion/corpus.py. `seq` is unique to this table's declaration (grepped: one occurrence), so no
# block-scoping is needed the way G-CCP-b required for corpus_parent's loc_start.
set -eu
f=ingestion/corpus.py

probe='    seq       INTEGER NOT NULL DEFAULT 0,'
n="$(grep -cF -- "${probe}" "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g-ccp-c-diverge-corpus-chunk-source: expected exactly one '${probe}' line in ${f}; re-author" >&2
    echo "    this mutant against the current shape." >&2
    exit 1
fi

perl -pi -e "s/\Q${probe}\E/    seq       TEXT    NOT NULL DEFAULT '0',/" "${f}"

# Verify against CODE.
if ! grep -qF "    seq       TEXT    NOT NULL DEFAULT '0'," "${f}"; then
    echo "g-ccp-c-diverge-corpus-chunk-source: the seq type change was NOT applied." >&2
    exit 1
fi
if grep -qF "${probe}" "${f}"; then
    echo "g-ccp-c-diverge-corpus-chunk-source: the original INTEGER seq line is still present --" >&2
    echo "    mutation did not replace it." >&2
    exit 1
fi
if ! python3 -c "import ast; ast.parse(open('${f}').read())" >/dev/null 2>&1; then
    echo "g-ccp-c-diverge-corpus-chunk-source: ${f} does not parse as Python after the mutation." >&2
    exit 1
fi
echo "mutant applied: ingestion/corpus.py's corpus_chunk_source.seq diverges from store.go's (TEXT vs INTEGER)"
exit 0
