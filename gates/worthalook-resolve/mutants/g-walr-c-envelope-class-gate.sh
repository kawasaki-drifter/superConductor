#!/usr/bin/env sh
# MUTANT (G-WALR-c) — reintroduces R3-1-LIVE itself: resolveWorthALookDocID gates on the WHOLE
# ENVELOPE's derived class (e.Class, the lattice MEET over every claim) before it ever looks at an
# individual claim, instead of gating per claim (c.Class) inside the citation loop.
#
# This is not an adjacent or hypothetical defect — it is byte-for-byte the shape the operator hit live
# (OPEN-FINDINGS.md R3-1-LIVE, HIGH) and the exact diff c50fb8249 reverted (git show c50fb8249 --
# cmd/scd/worthalook.go). A mixed-class answer (one genuinely Measured claim with a citation that
# resolves, one sibling claim downgraded to Ungrounded) has e.Class == Ungrounded (the MEET), so this
# mutation makes the function return "" before it ever reaches the surviving claim's citation — G-WALR-c
# red. G-WALR-a/b are single-class-shape fixtures (every claim shares one class), so e.Class and c.Class
# agree on them; this mutation leaves both green, exactly why the CONTRACT's own §2a records that
# G-WALR-a/b never caught this in the first place.
set -eu

python3 - <<'PY'
import pathlib
p = pathlib.Path("cmd/scd/worthalook.go")
src = p.read_text()

old_fn = ('func resolveWorthALookDocID(e envelope.Envelope, docIDByChunk map[string]string) string {\n'
          '\tif e.Kind != envelope.Answer && e.Kind != envelope.Report {\n'
          '\t\treturn ""\n'
          '\t}\n'
          '\tvar claims []grounding.Claim\n'
          '\tif err := json.Unmarshal(e.Body, &claims); err != nil {\n'
          '\t\treturn ""\n'
          '\t}\n'
          '\tfor _, c := range claims {\n'
          '\t\tif c.Class != envelope.Measured {\n'
          '\t\t\tcontinue\n'
          '\t\t}\n'
          '\t\tfor _, chunkID := range c.Citations {\n'
          '\t\t\tif docID := docIDByChunk[chunkID]; docID != "" {\n'
          '\t\t\t\treturn docID\n'
          '\t\t\t}\n'
          '\t\t}\n'
          '\t}\n'
          '\treturn ""\n'
          '}\n')
new_fn = ('func resolveWorthALookDocID(e envelope.Envelope, docIDByChunk map[string]string) string {\n'
          '\tif e.Class != envelope.Measured {\n'
          '\t\treturn ""\n'
          '\t}\n'
          '\tif e.Kind != envelope.Answer && e.Kind != envelope.Report {\n'
          '\t\treturn ""\n'
          '\t}\n'
          '\tvar claims []grounding.Claim\n'
          '\tif err := json.Unmarshal(e.Body, &claims); err != nil {\n'
          '\t\treturn ""\n'
          '\t}\n'
          '\tfor _, c := range claims {\n'
          '\t\tfor _, chunkID := range c.Citations {\n'
          '\t\t\tif docID := docIDByChunk[chunkID]; docID != "" {\n'
          '\t\t\t\treturn docID\n'
          '\t\t\t}\n'
          '\t\t}\n'
          '\t}\n'
          '\treturn ""\n'
          '}\n')
if old_fn not in src:
    raise SystemExit("g-walr-c-envelope-class-gate: function anchor not found")
src = src.replace(old_fn, new_fn, 1)

p.write_text(src)
onDisk = p.read_text()
if new_fn not in onDisk:
    raise SystemExit("g-walr-c-envelope-class-gate: mutation did not persist to disk")
PY

if ! gofmt -e cmd/scd/worthalook.go >/dev/null 2>&1; then
  echo "g-walr-c-envelope-class-gate: cmd/scd/worthalook.go does not parse after the mutation." >&2
  exit 1
fi
exit 0
