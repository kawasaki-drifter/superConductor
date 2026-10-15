#!/usr/bin/env sh
# MUTANT (G-WALR-b) — resolveWorthALookDocID stops checking the record's class/kind/citations at all
# and just hands back the first document id it finds in the live corpus, regardless of whether the
# record was ever cited, grounded, or even an Answer/Report at all.
#
# This is the CONTRACT's own named defect shape (gates/worthalook-resolve/CONTRACT.md §4,
# "fabricated-doc-id" — "resolve doc_id from the FIRST admitted/retrieved chunk regardless of whether
# it was actually cited (or regardless of whether the record has any citation at all)"): a resolver
# that always returns SOME real document id passes G-WALR-a (a grounded answer still resolves to a
# real doc) but must fail G-WALR-b, which asks the honest-absence question a resolver that never says
# "I don't know" cannot answer correctly — an ungrounded record has nothing to point at, and this
# mutation points at something anyway.
#
# REPAIRED 2026-09-22 (reviewer): R3-1-LIVE's fix (c50fb8249) moved the class gate from e.Class (once,
# before the loop) to c.Class (per claim, inside the loop) — ROTTED this mutant's anchor.
# REPAIRED AGAIN 2026-10-14 (reviewer, arc slot 2, acceptance pass for G-WALR-d): `ed1dfb9dd` extracted
# the per-claim filtering into `measuredClaims(e)` (shared with `measuredCitationChunkIDs`), rotting
# this anchor a second time (`sh scripts/mutants.sh --apply-all`: "function anchor not found"). Re-derived
# below against cmd/scd/worthalook.go as it now stands. The MUTATION's intent (strip every honesty check
# — class, kind, citation membership, all of it — and hand back the first doc id found in the map) is
# unchanged.
set -eu

python3 - <<'PY'
import pathlib
p = pathlib.Path("cmd/scd/worthalook.go")
src = p.read_text()

old_fn = ('func resolveWorthALookDocID(e envelope.Envelope, docIDByChunk map[string]string) string {\n'
          '\tfor _, c := range measuredClaims(e) {\n'
          '\t\tfor _, chunkID := range c.Citations {\n'
          '\t\t\tif docID := docIDByChunk[chunkID]; docID != "" {\n'
          '\t\t\t\treturn docID\n'
          '\t\t\t}\n'
          '\t\t}\n'
          '\t}\n'
          '\treturn ""\n'
          '}\n')
new_fn = ('func resolveWorthALookDocID(e envelope.Envelope, docIDByChunk map[string]string) string {\n'
          '\tfor _, docID := range docIDByChunk {\n'
          '\t\tif docID != "" {\n'
          '\t\t\treturn docID\n'
          '\t\t}\n'
          '\t}\n'
          '\treturn ""\n'
          '}\n')
if old_fn not in src:
    raise SystemExit("g-walr-b-fabricated-doc-id: function anchor not found")
src = src.replace(old_fn, new_fn, 1)

p.write_text(src)
onDisk = p.read_text()
if new_fn not in onDisk:
    raise SystemExit("g-walr-b-fabricated-doc-id: mutation did not persist to disk")
PY

if ! gofmt -e cmd/scd/worthalook.go >/dev/null 2>&1; then
  echo "g-walr-b-fabricated-doc-id: cmd/scd/worthalook.go does not parse after the mutation." >&2
  exit 1
fi
exit 0
