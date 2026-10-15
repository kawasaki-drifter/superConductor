#!/usr/bin/env sh
# MUTANT (G-CODEbj, D-28, D-C15, 24CODE-P62 third measurement) -- reverts editDataWindowRef back to
# the pre-fix negation-shaped text ("[omitted: data applied earlier, tool_call_id %q op %d]") that
# the hand measured live causes the model to read a completed edit as "this didn't happen" and
# re-issue it. A real shippable regression: a future edit to this one function ("tidy up the
# reference string", "add back the tool_call_id for debugging") that reintroduces a word a reader
# could parse as a negation.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codebj-reference-negation-restored.sh
set -eu

target=services/agent/loop.go
if [ ! -f "${target}" ]; then
    echo "g-codebj-reference-negation-restored: ${target} missing -- D-28 unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''func editDataWindowRef(path string, byteLen int) string {
	return fmt.Sprintf("<applied: %d bytes to %s>", byteLen, path)
}'''
replacement = '''func editDataWindowRef(path string, byteLen int) string {
	// MUTANT g-codebj-reference-negation-restored
	return fmt.Sprintf("[omitted: data applied earlier, tool_call_id %q op %d]", path, byteLen)
}'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codebj-reference-negation-restored: anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codebj-reference-negation-restored' "${target}" || { echo "g-codebj-reference-negation-restored: marker absent -- mutation did not apply" >&2; exit 1; }
exit 0
