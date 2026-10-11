#!/usr/bin/env sh
# MUTANT (X10e) — same lever as X6's own mutant, confirmed independently against COMPOSED output
# specifically: a per-call counter baked into a composed sentence's TEXT, so two renders of the same
# composed envelope diverge byte-for-byte. CONTRACT.md §5's own named X10e mutant shape.
#
# Targets compose.go's composeBody: appends an incrementing counter to every composed body line's text.
set -eu

python3 - <<'PY'
import pathlib
p = pathlib.Path("services/agent/compose.go")
src = p.read_text()

old_import = "import (\n\t\"regexp\"\n\t\"strconv\"\n\t\"strings\"\n)\n"
new_import = "import (\n\t\"fmt\"\n\t\"regexp\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nvar l38xMutantComposeCallCount int\n"
if src.count(old_import) != 1:
    raise SystemExit(f"x10e-nondeterministic-composed-text: expected exactly one occurrence of the import block, found {src.count(old_import)}")
src = src.replace(old_import, new_import, 1)

anchor = (
    "\t\tcomposedBody = append(composedBody, candidateSpan{\n"
    "\t\t\ttext: line.Text, state: SpanMeasured, citations: cites, draftedNew: true,\n"
    "\t\t})\n"
)
if src.count(anchor) != 1:
    raise SystemExit(f"x10e-nondeterministic-composed-text: expected exactly one occurrence of the composedBody append, found {src.count(anchor)}")
replacement = (
    "\t\tl38xMutantComposeCallCount++\n"
    "\t\tcomposedBody = append(composedBody, candidateSpan{\n"
    "\t\t\ttext:       fmt.Sprintf(\"%s (%d)\", line.Text, l38xMutantComposeCallCount),\n"
    "\t\t\tstate:      SpanMeasured,\n"
    "\t\t\tcitations:  cites,\n"
    "\t\t\tdraftedNew: true,\n"
    "\t\t})\n"
)
src = src.replace(anchor, replacement, 1)
p.write_text(src)

onDisk = p.read_text()
if "l38xMutantComposeCallCount" not in onDisk or '"fmt"' not in onDisk:
    raise SystemExit("x10e-nondeterministic-composed-text: mutation did not persist to disk")
PY

if ! gofmt -e services/agent/compose.go >/dev/null 2>&1; then
  echo "x10e-nondeterministic-composed-text: services/agent/compose.go does not parse after the mutation." >&2
  exit 1
fi
exit 0
