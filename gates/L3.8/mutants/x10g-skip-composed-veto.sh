#!/usr/bin/env sh
# MUTANT (X10g) — skip the per-sentence entailment check on a composed sentence before serving it,
# confirmed independently against the scripted canary's own fabricated-bait sentence ([c]'s
# "400-billion-parameter" claim, tagged onto the SENSITIVE/convoy chunk it does not describe).
# CONTRACT.md §5's own named X10g mutant shape — the identical lever X10b's own mutant uses.
#
# Targets compose.go's composeBody: removes the `composedSentenceVerified` guard from the body-line
# loop, so every tagged composed line is absorbed and served regardless of whether backing.backs
# actually certifies it against the passages it names.
set -eu

python3 - <<'PY'
import pathlib
p = pathlib.Path("services/agent/compose.go")
src = p.read_text()

anchor = (
    "\t\tif !composedSentenceVerified(cites, line.Text, bk) {\n"
    "\t\t\tcontinue // X10(b)/(g): the veto refused it — the claims it named fall back, unabsorbed\n"
    "\t\t}\n"
)
if src.count(anchor) != 1:
    raise SystemExit(f"x10g-skip-composed-veto: expected exactly one occurrence of the body-line veto check, found {src.count(anchor)}")

src = src.replace(anchor, "\t\t// MUTANT: per-sentence veto skipped — every tagged line is absorbed unverified\n", 1)
p.write_text(src)

onDisk = p.read_text()
if "per-sentence veto skipped" not in onDisk:
    raise SystemExit("x10g-skip-composed-veto: mutation did not persist to disk")
PY

if ! gofmt -e services/agent/compose.go >/dev/null 2>&1; then
  echo "x10g-skip-composed-veto: services/agent/compose.go does not parse after the mutation." >&2
  exit 1
fi
exit 0
