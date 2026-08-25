#!/usr/bin/env sh
# MUTANT (G-FTS-a) — ftsQuery goes back to OR-joining EVERY whitespace term, function words included.
#
# This is 24INGEST-P5 as it shipped: `"What is the Go version?"` becomes
#
#	"What" OR "is" OR "the" OR "Go" OR "version?"
#
# and `"the"` alone admits 345 of the 361 docs/ chunks into a candidate set that is cut at
# knowledge.FinalMax = 5. The chunk `| Go | **1.26.4** |` falls to rank 7 and the appliance answers
# that the corpus does not state a Go version, over a corpus that states it.
#
# G-FTS-a must go RED under this mutant. G-FTS-b and G-FTS-c must stay GREEN: the unfiltered join
# never empties a MATCH expression and never eats a content word, so this mutant is a test of the
# CROWDING axis alone and not of retrieval in general.
set -eu

python3 - <<'PY'
import re, sys

path = "services/knowledge/store.go"
src = open(path).read()

# The filter block: from the "Content words first." comment through the fallback, plus the
# quoted-loop header that reads from `kept`. Replaced by a loop that reads from `fields`.
pattern = re.compile(
    r"\t// Content words first\..*?\n"
    r"\tif len\(kept\) == 0 \{\n"
    r"\t\tkept = fields\n"
    r"\t\}\n"
    r"\n"
    r"\tquoted := make\(\[\]string, 0, len\(kept\)\)\n"
    r"\tfor _, f := range kept \{\n",
    re.S,
)
replacement = (
    "\tquoted := make([]string, 0, len(fields))\n"
    "\tfor _, f := range fields {\n"
)

new, n = pattern.subn(replacement, src, count=1)
if n != 1:
    sys.stderr.write("gfts-a-or-joins-every-term: pattern did not match ftsQuery's filter block\n")
    sys.exit(1)
open(path, "w").write(new)
PY

# Verify the mutation landed: the filter is gone and the raw join is back.
if grep -qF 'kept = fields' services/knowledge/store.go; then
    echo "gfts-a-or-joins-every-term: mutation did not apply — the stopword filter is still present" >&2
    exit 1
fi
if ! grep -qF 'quoted := make([]string, 0, len(fields))' services/knowledge/store.go; then
    echo "gfts-a-or-joins-every-term: mutation did not apply — the unfiltered join is not present" >&2
    exit 1
fi
exit 0
