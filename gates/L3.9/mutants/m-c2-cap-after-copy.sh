#!/usr/bin/env sh
# MUTANT (m-c2-cap-after-copy) — NewMirror must check the byte cap BEFORE copying, never leave a
# partial copy under base.
#
# Reorder NewMirror (services/codeagent/mirror.go) so copyTree runs FIRST and the maxBytes check
# runs AFTER it, refusing (but not cleaning up) once the copy has already landed. An over-cap
# workspace then leaves a full copy under base before NewMirror returns its error.
# TestGL39C2c_OverCapWorkspaceRefusedNeverPartial must go RED.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/L3.9/mutants/m-c2-cap-after-copy.sh   (gate, deterministic)
set -eu

target=services/codeagent/mirror.go
if [ ! -f "${target}" ]; then
    echo "m-c2-cap-after-copy: ${target} missing — L3.9 unbuilt." >&2
    exit 1
fi

if [ "$(grep -c 'if total > maxBytes {' "${target}")" != "1" ]; then
    echo "m-c2-cap-after-copy: the cap check is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	if total > maxBytes {
		return nil, fmt.Errorf("codeagent: workspace is %d bytes, exceeds the %d byte cap — refusing, nothing created under %q", total, maxBytes, base)
	}

	if err := copyTree(ws.Root(), base); err != nil {
		return nil, fmt.Errorf("codeagent: NewMirror: copying workspace: %w", err)
	}'''
replacement = '''	if err := copyTree(ws.Root(), base); err != nil { // MUTANT m-c2-cap-after-copy: copy before the cap check
		return nil, fmt.Errorf("codeagent: NewMirror: copying workspace: %w", err)
	}
	if total > maxBytes {
		return nil, fmt.Errorf("codeagent: workspace is %d bytes, exceeds the %d byte cap — refusing, nothing created under %q", total, maxBytes, base)
	}'''
with open(path) as f:
    src = f.read()
if anchor not in src:
    print("m-c2-cap-after-copy: anchor block not found verbatim", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT m-c2-cap-after-copy' "${target}" || { echo "m-c2-cap-after-copy: marker absent — the mutation applied to nothing" >&2; exit 1; }
exit 0
