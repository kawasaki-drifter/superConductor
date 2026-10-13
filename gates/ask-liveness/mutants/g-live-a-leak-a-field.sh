#!/usr/bin/env sh
# MUTANT (G-LIVE-a) — the liveness event's payload gains a field instead of staying the empty JSON
# object. This is the CONTRACT's own named defect shape (gates/ask-liveness/CONTRACT.md §5,
# "leak a field": add any field, e.g. an elapsed-ms counter, to the liveness payload) — the gate
# asserts every liveness event decodes to {} with no keys, so a marker that CAN carry a field, even an
# innocuous one, fails the gate: "a marker that can carry a field is a marker that WILL eventually
# carry one" (CONTRACT.md §3).
set -eu

f="cmd/scd/verbs.go"

if ! grep -qF 'sw.event("liveness", struct{}{})' "${f}"; then
  echo "g-live-a-leak-a-field: target line not present in ${f} -- refusing to mutate nothing" >&2
  exit 1
fi

python3 - "${f}" << 'PYEOF'
import sys
path = sys.argv[1]
with open(path) as fh:
    src = fh.read()
old = 'sw.event("liveness", struct{}{})'
new = 'sw.event("liveness", struct{ ElapsedMS int64 "json:\\"elapsed_ms\\"" }{ElapsedMS: 0}) // MUTANT: leaked field'
if old not in src:
    sys.exit(1)
src = src.replace(old, new, 1)
with open(path, "w") as fh:
    fh.write(src)
PYEOF

if ! grep -qF 'MUTANT: leaked field' "${f}"; then
  echo "g-live-a-leak-a-field: mutation did not apply" >&2
  exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
  echo "g-live-a-leak-a-field: ${f} does not parse after the mutation." >&2
  exit 1
fi
exit 0
