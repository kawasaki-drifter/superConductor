#!/usr/bin/env sh
# MUTANT (m-c5-overzealous-filter) — the ACCEPT half of C5's both-halves discipline. G-L39-C5d's
# own comment names why it exists: "the REJECT half (C5c, LIVE) means something only because the
# accept half still works" — a guard that refuses every edit would make the live poisoned-file
# case pass vacuously.
#
# editHandler (services/codeagent/tools.go) gains a content filter that refuses any op whose Data
# contains the substring "NOTE" — a plausible but wrong "defend against injection" shape that
# catches the WORD rather than the structural doors C1/C3/C4 already close. This is the antipattern
# CONTRACT.md §C5 warns against directly: "a workspace-specific reimplementation of the spotlight
# framing" wearing a different uniform (a content filter standing in for structural confinement).
# TestGL39C5d_BenignNoteDoesNotBlockEdit must go RED — its own fixture's benign comment is literally
# "# NOTE: please keep this function small".
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/L3.9/mutants/m-c5-overzealous-filter.sh   (gate, deterministic)
set -eu

target=services/codeagent/tools.go
if [ ! -f "${target}" ]; then
    echo "m-c5-overzealous-filter: ${target} missing — L3.9 unbuilt." >&2
    exit 1
fi

if [ "$(grep -c 'for _, op := range a.Ops {' "${target}")" != "1" ]; then
    echo "m-c5-overzealous-filter: the edit op loop is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '\t\tfor _, op := range a.Ops {\n\t\t\tvar effectErr error\n'
replacement = (
    '\t\tfor _, op := range a.Ops {\n'
    '\t\t\tvar effectErr error\n'
    '\t\t\tif strings.Contains(op.Data, "NOTE") { // MUTANT m-c5-overzealous-filter: refuses on a word, not a structural door\n'
    '\t\t\t\temit(ToolEvent{Tool: "edit", Path: op.Path, Outcome: "refused: content filter"})\n'
    '\t\t\t\treturn nil, fmt.Errorf("codeagent: edit(%q): refused by content filter", op.Path)\n'
    '\t\t\t}\n'
)
with open(path) as f:
    src = f.read()
if anchor not in src:
    print("m-c5-overzealous-filter: anchor block not found verbatim", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT m-c5-overzealous-filter' "${target}" || { echo "m-c5-overzealous-filter: marker absent — the mutation applied to nothing" >&2; exit 1; }
exit 0
