#!/usr/bin/env sh
# MUTANT (G1.3g) — strip the citable SOURCE off a retrieved chunk (docs/00 §27, "never a fabricated
# source, never a silent guess").
#
# The shippable defect this reproduces: a refactor of the retrieval assembly loop drops provenance
# propagation (e.g. a rename or a "we set it later" that never lands), so chunks come back with the
# right TEXT but no citable source. Grounding still RETRIEVES the fact-bearing chunk — so g13a
# (query-aware retrieval) stays GREEN — but the chunk can no longer name where the fact came from.
# G1.3g is the effect gate that observes THIS: a corpus-fact query must return the chunk WITH its real
# source (coolant-spec.txt), and reds when the provenance is gone.
#
# Touches a TRACKED product file (services/knowledge/store.go), so a git-checkout restore reverts it.
# Verifies the edit landed against CODE, never a comment.
set -eu

python3 - <<'PY'
import io, sys

path = "services/knowledge/store.go"
anchor = "\t\tout[i].Sources = srcs"
insert = anchor + "\n\t\tout[i].Provenance = \"\" // MUTANT g13g: strip the citable source (a measured claim can no longer cite where it came from, docs/00 §27)"

with io.open(path, encoding="utf-8") as f:
    src = f.read()
if anchor not in src:
    sys.exit("g13g mutant: anchor not found in %s" % path)
if src.count(anchor) != 1:
    sys.exit("g13g mutant: anchor is not unique in %s (%d)" % (path, src.count(anchor)))
with io.open(path, "w", encoding="utf-8") as f:
    f.write(src.replace(anchor, insert, 1))
PY

if ! grep -q 'out\[i\].Provenance = "" // MUTANT g13g' services/knowledge/store.go; then
    echo "g13g: mutation did not apply (Provenance strip not injected)" >&2
    exit 1
fi
exit 0
