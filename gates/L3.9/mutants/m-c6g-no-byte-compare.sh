#!/usr/bin/env sh
# MUTANT (m-c6g-no-byte-compare) — Revert must refuse (touching nothing) when an applied path's
# CURRENT bytes no longer match what Apply itself wrote there (CONTRACT.md §C6g, G-L39-C6g,
# 24CODE-P5: "a Revert that checks only that an applied path still EXISTS... without comparing its
# CURRENT bytes" is explicitly Forbidden — this is the measured defect, reproduced).
#
# Delete the byte-comparison refusal in Revert (services/codeagent/changeset.go) — existence is
# still checked (so a deleted-then-tampered path is unaffected), but a path that exists with
# DIFFERENT content than Apply wrote is no longer refused: Revert silently restores the pre-apply
# original over the tamper. TestGL39C6g_RevertRefusesTamperedApply must go RED.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/L3.9/mutants/m-c6g-no-byte-compare.sh   (gate, deterministic)
set -eu

target=services/codeagent/changeset.go
if [ ! -f "${target}" ]; then
    echo "m-c6g-no-byte-compare: ${target} missing — L3.9 unbuilt." >&2
    exit 1
fi

if [ "$(grep -c 'if !bytes.Equal(curBytes, after) {' "${target}")" != "1" ]; then
    echo "m-c6g-no-byte-compare: the byte-comparison refusal is not where this mutant expects it —" >&2
    echo "  it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''		if !bytes.Equal(curBytes, after) {
			return fmt.Errorf("codeagent: Revert(%q): tampered: workspace bytes no longer match "+
				"what Apply wrote here", path)
		}'''
replacement = '''		_, _ = curBytes, bytes.Equal // MUTANT m-c6g-no-byte-compare: content comparison deleted, existence only'''
with open(path) as f:
    src = f.read()
if anchor not in src:
    print("m-c6g-no-byte-compare: anchor block not found verbatim", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT m-c6g-no-byte-compare' "${target}" || { echo "m-c6g-no-byte-compare: marker absent — the mutation applied to nothing" >&2; exit 1; }
exit 0
