#!/usr/bin/env sh
# MUTANT (G-WALR-d) — CONTRACT.md §4 "scan-not-lookup", owed at acceptance: reverts
# handleWorthALook's doc_id resolution from the targeted knowledge.Store.DocIDsForChunks lookup
# (`WHERE id IN (...)`, sized to the ids actually cited) back to chunkDocIDs's ORIGINAL shape
# (pre-ed1dfb9dd14f1764e0c9c1816da2495c8fb65b69) — a corpus-wide bulk scan capped at
# knowledge.MaxLimit, ordered by chunk id, that ignores the specific ids being resolved.
#
# This is not an adjacent or hypothetical defect — it is byte-for-byte the shape 24WALR-P3 measured
# live and ed1dfb9dd's diff replaced. A cited chunk id sorting past the MaxLimit boundary is invisible
# to a bulk scan regardless of how genuinely it resolves, so G-WALR-d (whose fixture seeds exactly
# MaxLimit filler rows all sorting before the cited chunk) must go RED. G-WALR-a/b/c's fixtures sit far
# under the cap, so every cited chunk they use is still inside the first MaxLimit rows the reverted scan
# returns — they must stay GREEN, proving this mutation is a scale regression, not a correctness one.
set -eu

python3 - <<'PY'
import pathlib
p = pathlib.Path("cmd/scd/worthalook.go")
src = p.read_text()

old_block = (
	'\t\t\tvar wantChunks []string\n'
	'\t\t\tfor _, sf := range surfaced {\n'
	'\t\t\t\twantChunks = append(wantChunks, measuredCitationChunkIDs(sf.Entry)...)\n'
	'\t\t\t}\n'
	'\t\t\tdocIDByChunk, derr := st.DocIDsForChunks(r.Context(), wantChunks)\n'
	'\t\t\tif derr != nil {\n'
	'\t\t\t\tdocIDByChunk = map[string]string{}\n'
	'\t\t\t}\n'
)
new_block = (
	'\t\t\tvar wantChunks []string\n'
	'\t\t\tfor _, sf := range surfaced {\n'
	'\t\t\t\twantChunks = append(wantChunks, measuredCitationChunkIDs(sf.Entry)...)\n'
	'\t\t\t}\n'
	'\t\t\t_ = wantChunks\n'
	'\t\t\tdocIDByChunk := map[string]string{}\n'
	'\t\t\tif scanned, serr := st.Retrieve(r.Context(), knowledge.RetrieveQuery{TopK: knowledge.MaxLimit}); serr == nil {\n'
	'\t\t\t\tfor _, c := range scanned {\n'
	'\t\t\t\t\tdocIDByChunk[c.ID] = c.DocID\n'
	'\t\t\t\t}\n'
	'\t\t\t}\n'
)
if old_block not in src:
    raise SystemExit("g-walr-d-scan-not-lookup: targeted-lookup block not found")
src = src.replace(old_block, new_block, 1)

p.write_text(src)
onDisk = p.read_text()
if new_block not in onDisk:
    raise SystemExit("g-walr-d-scan-not-lookup: mutation did not persist to disk")
PY

if ! gofmt -e cmd/scd/worthalook.go >/dev/null 2>&1; then
  echo "g-walr-d-scan-not-lookup: cmd/scd/worthalook.go does not parse after the mutation." >&2
  exit 1
fi
exit 0
