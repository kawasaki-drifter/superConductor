#!/usr/bin/env sh
# MUTANT (G-CODEj) — the `side=workspace` file pane reads through to the mirror, leaking the agent's
# pre-apply draft onto the pane that is supposed to show the operator's own, untouched folder.
#
# readFile correctly routes "workspace" through ws.Resolve (the real folder) and "mirror" through the
# RegisterTools `read` tool (the agent's draft). The sharpest observable form of "a file pane that...
# cannot tell mirror from workspace" (CONTRACT.md's own words) is the workspace branch calling the
# SAME mirror-reading helper the other branch uses — a real ship-able bug: a copy-paste or a lazy
# "they're both just reads" refactor that wires the wrong side to the wrong source, exactly the
# laundering C10 already forbids on the task stream, now a second door via the file pane.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
#
# .gate pattern is the top-level `TestCode$`, not the narrower GCODEj subtest alone: this subtest's
# `sessionID` comes from a closure variable assigned inside an EARLIER t.Run (GCODEh_workspace_and_
# session_after_registration). `go test -run` skips non-matching subtests entirely — including that
# assignment — so a narrower pattern sends session="" and the baseline itself 422s before the
# mutation ever runs (measured: INCONCLUSIVE, not a product defect). The full TestCode$ anchor runs
# every t.Run in sequence, preserving sessionID, and still observes this subtest's own PASS->FAIL.
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codej: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	case "workspace":
		target, err := ws.Resolve(path)
		if err != nil {
			return wireCodeFile{}, fmt.Errorf("file: %w", err)
		}
		data, err := os.ReadFile(target)
		if err != nil {
			return wireCodeFile{}, fmt.Errorf("file: reading %q: %w", path, err)
		}
		content = data'''
replacement = '''	case "workspace":
		data, err := e.readMirrorFile(ctx, session, ws, path) // MUTANT g-codej: workspace side leaks the mirror's pre-apply content
		if err != nil {
			return wireCodeFile{}, fmt.Errorf("file: %w", err)
		}
		content = data'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codej: anchor not found exactly once — rotted against the source it targets", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codej' "${target}" || { echo "g-codej: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
