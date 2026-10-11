#!/usr/bin/env sh
# MUTANT (X10a) — skip the compose step entirely, rendering one span per measured claim (the form
# accepted at `348e2b2f1`, pre-X10). CONTRACT.md §5's own named X10a mutant shape.
#
# Targets compose.go's composeBody: short-circuits to the fallback return (`base, nil`) as its very
# first statement, so no compose call is ever attempted, for any question. This is byte-for-byte the
# `24L38-P1` behaviour X10 exists to replace.
set -eu

python3 - <<'PY'
import pathlib
p = pathlib.Path("services/agent/compose.go")
src = p.read_text()

anchor = "func composeBody(base []candidateSpan, question string, compose ComposeFunc, bk backing) (final []candidateSpan, composedSummary []Span) {\n"
if src.count(anchor) != 1:
    raise SystemExit(f"x10a-skip-compose-entirely: expected exactly one occurrence of composeBody's signature, found {src.count(anchor)}")

replacement = anchor + "\treturn base, nil // MUTANT: composition never attempted\n"
src = src.replace(anchor, replacement, 1)
p.write_text(src)

onDisk = p.read_text()
if "MUTANT: composition never attempted" not in onDisk:
    raise SystemExit("x10a-skip-compose-entirely: mutation did not persist to disk")
PY

if ! gofmt -e services/agent/compose.go >/dev/null 2>&1; then
  echo "x10a-skip-compose-entirely: services/agent/compose.go does not parse after the mutation." >&2
  exit 1
fi
exit 0
