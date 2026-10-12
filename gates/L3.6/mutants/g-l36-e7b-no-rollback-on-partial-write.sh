#!/usr/bin/env sh
# MUTANT (g-l36-e7b-no-rollback-on-partial-write) — CONTRACT.md §4 E7 (strengthened, REVIEW-EXP-r7):
# restores the other half of the pre-fix shape 24EXP-P3 measured — writeArtifact stops rolling back
# forms it already wrote to dest when a LATER form in the same call fails to write (e.g. the PDF lands,
# the sidecar write then fails). All three removeArtifact(written) call sites inside writeArtifact are
# deleted; the early `return err` on each write failure is otherwise unchanged, so g36e7's own
# caller-visible assertions (the call still reports failure) stay green.
# TestG36E7b_APartialWriteFailureLeavesNoArtifactOnDisk must go RED.
set -eu

f="services/export/export.go"

python3 - "${f}" <<'PYEOF'
import sys

path = sys.argv[1]
with open(path) as fh:
    src = fh.read()

old = "\t\tremoveArtifact(written)\n\t\treturn err\n"
new = "\t\treturn err\n"
n = src.count(old)
if n != 3:
    sys.exit("g-l36-e7b-no-rollback-on-partial-write: expected exactly 3 occurrences of the per-write rollback block, found %d" % n)
src = src.replace(old, new)

with open(path, "w") as fh:
    fh.write(src)
PYEOF

if grep -qF 'removeArtifact(written)' "${f}"; then
  echo "g-l36-e7b-no-rollback-on-partial-write: a removeArtifact(written) call is still present after mutation" >&2
  exit 1
fi
if [ "$(grep -c 'return err' "${f}")" -ne 3 ]; then
  echo "g-l36-e7b-no-rollback-on-partial-write: expected exactly 3 bare 'return err' sites after mutation" >&2
  exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
  echo "g-l36-e7b-no-rollback-on-partial-write: ${f} does not parse after the mutation." >&2
  exit 1
fi
exit 0
