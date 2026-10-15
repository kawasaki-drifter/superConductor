#!/usr/bin/env sh
# MUTANT (G-CCP-b) — the anti-vacuous control, independently exercised. G-CCP-b/-c exist to prove
# G-CCP-a's RED means "corpus_chunk specifically drifted," not "the comparison always reds, or always
# passes, regardless of what it is pointed at" (CONTRACT.md §2). G-CCP-a's own mutant (revert the
# classification column) only proves the FIRST half. This mutant proves the second: a REAL divergence in
# a table G-CCP-a never looks at (corpus_parent) must still be caught — if it were not, G-CCP-b would be
# passing because nothing it is pointed at can ever fail, which is exactly the vacuous-control failure
# mode `docs/04` #3/#10 names and `docs/03` §4 ("both halves, always") exists to rule out.
#
# The mutation: drop `loc_start`'s default from `ingestion/corpus.py`'s `corpus_parent` declaration. It
# is the same class of drift 24CORPUS-P1 named as systemic (two independent CREATE TABLE declarations
# with nothing enforcing agreement) applied to the OTHER shared table, not the one this unit's fix
# already covers — so a real person could ship it exactly as they shipped the `classification` gap.
set -eu
f=ingestion/corpus.py

probe='    loc_start INTEGER NOT NULL DEFAULT 0,'
n="$(grep -cF -- "${probe}" "${f}" || true)"
if [ "${n}" -lt 1 ]; then
    echo "g-ccp-b-diverge-corpus-parent: expected at least one '${probe}' line in ${f}; re-author this" >&2
    echo "    mutant against the current shape." >&2
    exit 1
fi

# Only the corpus_parent block's loc_start, not corpus_chunk's identically-worded line further down --
# match the whole CREATE TABLE corpus_parent (...) block and rewrite inside it alone.
python3 - "${f}" <<'PYEOF'
import re, sys
path = sys.argv[1]
src = open(path).read()
pattern = re.compile(
    r"(CREATE TABLE IF NOT EXISTS corpus_parent \(\n"
    r"    id        TEXT PRIMARY KEY,\n"
    r"    text      TEXT NOT NULL,\n"
    r"    loc_start )INTEGER NOT NULL DEFAULT 0(,\n"
    r"    loc_end   INTEGER NOT NULL DEFAULT 0\n"
    r"\);)"
)
new_src, count = pattern.subn(r"\1TEXT NOT NULL DEFAULT '0'\2", src)
if count != 1:
    sys.stderr.write(
        "g-ccp-b-diverge-corpus-parent: expected exactly one corpus_parent block to match; "
        "found %d. Re-author this mutant against the current shape.\n" % count
    )
    sys.exit(1)
open(path, "w").write(new_src)
PYEOF

# Verify against CODE.
if ! grep -qF "    loc_start TEXT NOT NULL DEFAULT '0'," "${f}"; then
    echo "g-ccp-b-diverge-corpus-parent: the loc_start type change was NOT applied." >&2
    exit 1
fi
if ! grep -qF '    loc_start INTEGER NOT NULL DEFAULT 0,' "${f}"; then
    echo "g-ccp-b-diverge-corpus-parent: over-applied -- corpus_chunk's own loc_start (unrelated to this" >&2
    echo "    mutant) also changed, or disappeared." >&2
    exit 1
fi
if ! python3 -c "import ast; ast.parse(open('${f}').read())" >/dev/null 2>&1; then
    echo "g-ccp-b-diverge-corpus-parent: ${f} does not parse as Python after the mutation." >&2
    exit 1
fi
echo "mutant applied: ingestion/corpus.py's corpus_parent.loc_start diverges from store.go's (TEXT vs INTEGER)"
exit 0
