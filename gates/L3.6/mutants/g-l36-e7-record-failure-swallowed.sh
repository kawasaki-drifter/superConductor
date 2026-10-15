#!/usr/bin/env sh
# MUTANT (g-l36-e7-record-failure-swallowed) — CONTRACT.md §4 E7, same shape as gates/operator's G-OP-e
# (24ZERO-P2): a write that happened (render ran, bytes exist) but whose append-only record FAILED must
# not be reported as a successful export.
#
# Patches Shell.Export to swallow record()'s error (call it, discard any failure, and skip the E7b
# rollback since the mutation pretends the call succeeded) instead of propagating the error — the
# operator would then believe an unaudited artifact is on the record.
# TestG36E7_ARecordFailureIsNotReportedAsSuccess must go RED.
#
# AMENDED r8 (REVIEW-EXP-r8): rotted by REPORT-EXP-b6's E7b fix, which inserted a
# removeArtifact(artifactPaths(...)) rollback line into this same block — the exact-text match found
# 0 occurrences where it previously found 1. The property under test (a swallowed record error must not
# be reported as success) is unchanged; only the surrounding statement the mutation deletes grew by one
# line, so the mutant's own pattern is widened to match it. No gate assertion was touched.
set -eu

f="services/export/export.go"

python3 - "${f}" <<'PYEOF'
import sys

path = sys.argv[1]
with open(path) as fh:
    src = fh.read()

old = (
    "\tif err := s.record(s.operatorID(), e.ID, pdfHash, a.SidecarHash, dest); err != nil {\n"
    "\t\tremoveArtifact(artifactPaths(dest, e.ID, a))\n"
    "\t\treturn Artifact{}, fmt.Errorf(\"export: record: %w\", err)\n"
    "\t}\n"
    "\treturn a, nil\n"
    "}\n"
)
new = (
    "\t_ = s.record(s.operatorID(), e.ID, pdfHash, a.SidecarHash, dest)\n"
    "\treturn a, nil\n"
    "}\n"
)
if src.count(old) != 1:
    sys.exit("g-l36-e7-record-failure-swallowed: expected exactly 1 occurrence of the record-error-propagation block, found %d" % src.count(old))
src = src.replace(old, new, 1)

with open(path, "w") as fh:
    fh.write(src)
PYEOF

if grep -qF 'export: record: %w' "${f}"; then
  echo "g-l36-e7-record-failure-swallowed: record error-propagation still present after mutation" >&2
  exit 1
fi
if ! grep -qF '_ = s.record(' "${f}"; then
  echo "g-l36-e7-record-failure-swallowed: swallowed record call not present after mutation" >&2
  exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
  echo "g-l36-e7-record-failure-swallowed: ${f} does not parse after the mutation." >&2
  exit 1
fi
exit 0
