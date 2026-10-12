#!/usr/bin/env sh
# MUTANT (m-c13d-write-after-close-lands) — WriteFile must refuse once Close has run: a Mirror handle
# obtained BEFORE Close must not be able to resurrect content through that same handle AFTERWARD
# (CONTRACT.md §C13, G-L39-C13d, 24CODE-P4: "an ended session has no mirror and cannot be resumed"
# must hold for a caller already holding the pointer).
#
# Delete the closed-refusal in Mirror.WriteFile (services/codeagent/mirror.go) — the write proceeds
# even after Close has set m.closed. TestGL39C13d_WriteAfterCloseMustNotResurrect must go RED (the
# write-after-close lands, so the mirror root is non-empty afterward).
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/L3.9/mutants/m-c13d-write-after-close-lands.sh   (gate, deterministic)
set -eu

target=services/codeagent/mirror.go
if [ ! -f "${target}" ]; then
    echo "m-c13d-write-after-close-lands: ${target} missing — L3.9 unbuilt." >&2
    exit 1
fi

if [ "$(grep -c 'return fmt.Errorf("codeagent: WriteFile: mirror is closed — the session has ended")' "${target}")" != "1" ]; then
    echo "m-c13d-write-after-close-lands: the closed-refusal is not where this mutant expects it —" >&2
    echo "  it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	if m.closed {
		return fmt.Errorf("codeagent: WriteFile: mirror is closed — the session has ended")
	}'''
replacement = '''	_ = m.closed // MUTANT m-c13d-write-after-close-lands: the closed-refusal is deleted'''
with open(path) as f:
    src = f.read()
if anchor not in src:
    print("m-c13d-write-after-close-lands: anchor block not found verbatim", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT m-c13d-write-after-close-lands' "${target}" || { echo "m-c13d-write-after-close-lands: marker absent — the mutation applied to nothing" >&2; exit 1; }
exit 0
