#!/usr/bin/env sh
# MUTANT (g-l36-e7b-no-rollback-on-record-failure) — CONTRACT.md §4 E7 (strengthened, REVIEW-EXP-r7):
# restores the pre-fix shape 24EXP-P3 measured — Export's record-failure branch stops rolling back the
# artifact it already wrote. render() and writeArtifact() still succeed; only the append-only record
# fails. Without the rollback, a complete signed PDF+sidecar is left reachable on dest with zero record
# entry — exactly the unaccounted-artifact defect this gate exists to catch.
# TestG36E7b_ARecordFailureLeavesNoArtifactOnDisk must go RED. TestG36E7_ARecordFailureIsNotReportedAsSuccess
# (g36e7, the caller-visible half) must stay GREEN — this mutant does not touch the error return.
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
)
new = (
    "\tif err := s.record(s.operatorID(), e.ID, pdfHash, a.SidecarHash, dest); err != nil {\n"
    "\t\treturn Artifact{}, fmt.Errorf(\"export: record: %w\", err)\n"
    "\t}\n"
)
if src.count(old) != 1:
    sys.exit("g-l36-e7b-no-rollback-on-record-failure: expected exactly 1 occurrence of the record-failure rollback block, found %d" % src.count(old))
src = src.replace(old, new, 1)

with open(path, "w") as fh:
    fh.write(src)
PYEOF

if grep -qF 'removeArtifact(artifactPaths(dest, e.ID, a))' "${f}"; then
  echo "g-l36-e7b-no-rollback-on-record-failure: rollback call still present after mutation" >&2
  exit 1
fi
if ! grep -qF 'export: record: %w' "${f}"; then
  echo "g-l36-e7b-no-rollback-on-record-failure: record error-propagation unexpectedly removed" >&2
  exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
  echo "g-l36-e7b-no-rollback-on-record-failure: ${f} does not parse after the mutation." >&2
  exit 1
fi
exit 0
